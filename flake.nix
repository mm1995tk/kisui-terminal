{
  description = "kisui-terminal, the terminal-centered workspace, and shijimi-editor (shj), the terminal IDE that works closely with it";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    gomod2nix.url = "github:nix-community/gomod2nix";
    gomod2nix.inputs.nixpkgs.follows = "nixpkgs";
    gomod2nix.inputs.flake-utils.follows = "flake-utils";
    treefmt-nix.url = "github:numtide/treefmt-nix";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
      gomod2nix,
      treefmt-nix,
    }:
    let
      perSystem = flake-utils.lib.eachDefaultSystem (
        system:
        let
          project-name = "mm1995tk/kisui-terminal";
          pkgs = import nixpkgs {
            inherit system;
            overlays = [ gomod2nix.overlays.default ];
          };

          # gofmt も go と同じ版にする（古い gofmt は、新しい書き方のファイルを読めない）
          treefmtEval = treefmt-nix.lib.evalModule pkgs {
            imports = [ ./flake-treefmt.nix ];
            programs.gofmt.package = go;
          };

          # kisui のビルド・テスト・devShell で使う Go と、それに合わせた gopls・golangci-lint
          inherit (import ./packaging/nix/go.nix { inherit pkgs; }) go gopls golangci-lint;

          # 版は Tauri の native 側の Cargo.toml にある。上げるにはそこを直す（docs/releasing.md）
          version =
            (builtins.fromTOML (builtins.readFile ./app/desktop/src-tauri/Cargo.toml)).package.version;

          # dirtyShortRev ends in "-dirty" when built from uncommitted changes
          commit = self.shortRev or self.dirtyShortRev or "";

          # nightly は X.Y.Z に -nightly、コミットの日付と、g を前に付けたハッシュを付けたもの（nightly.yml と同じ付け方）。
          # g は、ハッシュが数字だけで 0 から始まるとき（0408254 など）に semver の決まりに反するのを避けるため
          nightlyVersion = "${version}-nightly.${
            builtins.substring 0 8 (self.lastModifiedDate or "00000000")
          }.g${commit}";

          # shj（pane-apps/editor/。入り口は cmd/shj）。kisui-terminal に同梱するのも、shj だけを入れるのもこれ
          mkShijimiEditor =
            channel:
            import ./packaging/nix/shijimi-editor.nix {
              inherit
                pkgs
                go
                commit
                channel
                ;
              lastModifiedDate = self.lastModifiedDate or "00000000";
            };
          shijimiEditorDrv = mkShijimiEditor "";
          shijimiEditorNightlyDrv = mkShijimiEditor "nightly";

          # kisui のソース。kisui はペインで動かす App（pane-apps/editor/）の Go のコードを import するので、それも入れる。
          # 入り口の cmd/shj は、表示する文の検査（tools/checks/editor/dict）が読む。shj だけのテストと文書は除くので、
          # それだけを変えても kisui は作り直さない
          kisuiSrc =
            let
              inherit (pkgs) lib;
              editor = lib.fileset.unions [
                (lib.fileset.fileFilter (f: f.hasExt "go" && !lib.hasSuffix "_test.go" f.name) ./pane-apps/editor)
                # Go に埋め込むファイル
                ./pane-apps/editor/cli/ctlclient/skill/SKILL.md
                ./pane-apps/editor/VERSION
              ];
            in
            lib.fileset.toSource {
              root = ./.;
              fileset = lib.fileset.difference ./. (
                lib.fileset.unions [
                  (lib.fileset.difference ./pane-apps/editor editor)
                  (lib.fileset.fileFilter (f: lib.hasSuffix "_test.go" f.name) ./cmd/shj)
                ]
              );
            };

          # golangci-lint run（.golangci.yml）。依存は go test と同じく gomod2nix が用意したものを使う
          mkLint =
            drv: pname: packages:
            drv.overrideAttrs (old: {
              inherit pname;
              nativeCheckInputs = (old.nativeCheckInputs or [ ]) ++ [ golangci-lint ];
              checkPhase = ''
                runHook preCheck
                export HOME="$TMPDIR/home"
                export GOLANGCI_LINT_CACHE="$TMPDIR/golangci-lint"
                mkdir -p "$HOME"
                golangci-lint run ${packages}
                # テストのパッケージ名だけは、Linux の検査では見えない macOS 用のテストのファイルも見る
                GOOS=darwin golangci-lint run --enable-only testpackage ${packages}
                runHook postCheck
              '';
            });

          # kisui（GUI のサーバー。kisui serve / kisui attach）。安定版と nightly 版は同じプログラムで、
          # channel だけが違う（設定とソケットの置き場を shj と shj-nightly に合わせる。support/buildinfo）
          mkKisui =
            {
              channel ? "",
            }:
            pkgs.buildGoApplication {
              inherit go;
              pname = "kisui" + pkgs.lib.optionalString (channel != "") "-${channel}";
              version = if channel == "" then version else nightlyVersion;
              pwd = ./.;
              src = kisuiSrc;
              modules = ./gomod2nix.toml;
              subPackages = [ "cmd/kisui" ];
              CGO_ENABLED = 0;
              ldflags = [
                "-X github.com/mm1995tk/kisui-terminal/app/cli.Version=${version}"
                # commit と channel は、kisui の中で動く shj の画面（pane-apps/editor）も使う
                "-X github.com/mm1995tk/kisui-terminal/support/buildinfo.Commit=${commit}"
                "-X github.com/mm1995tk/kisui-terminal/support/buildinfo.Channel=${channel}"
              ];
              meta = {
                description = "kisui, the server of kisui-terminal";
                license = pkgs.lib.licenses.mit;
                mainProgram = "kisui";
              };
            };
          # kisui serve が欄ごとに動かす coneko-term の wasm（pane-apps/terminal/backend/emulator/wasm/ の Rust）。Go は pane-apps/terminal/backend/emulator/emulator.wasm
          # にコミットしたものを埋め込むので、Rust が無くても kisui は作れる。ソースを変えたら
          # scripts/build-emulator.sh でコミットし直す（食い違うと checks.emulator-wasm が落ちる）。
          # wasm のバイト列は作ったホスト（OS と CPU）で変わるので、作る場所は x86_64-linux に決めている。
          # macOS でも、この derivation は x86_64-linux のビルダー（linux-builder など）で作られる
          pkgsX86 = nixpkgs.legacyPackages.x86_64-linux;
          emulatorWasm = pkgsX86.stdenv.mkDerivation {
            pname = "kisui-emulator-wasm";
            version = "0.1.0";
            src = pkgsX86.lib.fileset.toSource {
              root = ./.;
              fileset = pkgsX86.lib.fileset.unions [
                ./Cargo.toml
                ./Cargo.lock
                ./app/desktop/src-tauri
                ./app/desktop/native
                ./pane-apps/browser/native
                ./pane-apps/db-client/native
                ./pane-apps/terminal/backend/emulator/wasm
                ./tools/checks/native
              ];
            };
            cargoDeps = pkgsX86.rustPlatform.importCargoLock { lockFile = ./Cargo.lock; };
            nativeBuildInputs = [
              pkgsX86.rustPlatform.cargoSetupHook
              pkgsX86.cargo
              pkgsX86.rustc
              pkgsX86.lld
            ];
            buildPhase = ''
              runHook preBuild
              # panic の位置などにソースのパスが入る。Nix の作業ディレクトリ（macOS は作るたびに名前が変わる）を
              # 固定の文字列にして、どこで作っても同じバイト列にする
              export RUSTFLAGS="--remap-path-prefix=$NIX_BUILD_TOP=/build"
              cargo build -p kisui-emulator --release --target wasm32-unknown-unknown --offline
              runHook postBuild
            '';
            installPhase = ''
              runHook preInstall
              install -Dm644 target/wasm32-unknown-unknown/release/kisui_emulator.wasm $out/emulator.wasm
              runHook postInstall
            '';
            dontFixup = true;
          };
          # 外のブラウザの拡張機能（パスキーのログインの Cookie を送る。pane-apps/browser/extension/）。ストアに上げる zip も作る
          extensionDrv = import ./packaging/nix/extension.nix { inherit pkgs; };
          kisuiDrv = mkKisui { };
          kisuiNightlyDrv = mkKisui { channel = "nightly"; };

          # kisui-terminal（GUI）。Nix で作る版に自動更新は無い（nix flake update で進める）
          guiDrv = import ./packaging/nix/kisui-terminal.nix {
            inherit pkgs version;
            kisui = "${kisuiDrv}/bin/kisui";
            shj = "${shijimiEditorDrv}/bin/shj";
          };
          # nightly 版。kisui-terminal-nightly として、普通の版と並べて入れられる
          guiNightlyDrv = import ./packaging/nix/kisui-terminal.nix {
            inherit pkgs;
            version = nightlyVersion;
            kisui = "${kisuiNightlyDrv}/bin/kisui";
            shj = "${shijimiEditorNightlyDrv}/bin/shj-nightly";
            channel = "nightly";
          };
        in
        {
          packages = {
            default = guiDrv;
            kisui-terminal = guiDrv;
            kisui-terminal-nightly = guiNightlyDrv;
            kisui = kisuiDrv;
            kisui-nightly = kisuiNightlyDrv;
            shijimi-editor = shijimiEditorDrv;
            shijimi-editor-nightly = shijimiEditorNightlyDrv;
            emulator-wasm = emulatorWasm;
            kisui-terminal-extension = extensionDrv;
            treefmt = treefmtEval.config.build.configFile;
          };

          apps.default = flake-utils.lib.mkApp { drv = guiDrv; };

          # リポジトリを整える（scripts/tidy.sh）。devShell に入らなくても nix run .#tidy で動かせる
          apps.tidy = flake-utils.lib.mkApp {
            drv = pkgs.writeShellApplication {
              name = "tidy";
              runtimeInputs = [
                go
                pkgs.gomod2nix
                gopls
                pkgs.git
              ];
              text = "exec ${./scripts/tidy.sh}";
            };
          };

          # GUI を開発用に起動する（tauri dev）。リポジトリのどこからでも nix run .#dev で動く。
          # devShell の中なら、根で go build -o target/dev/kisui ./cmd/kisui と npm run tauri dev と同じ
          apps.dev = flake-utils.lib.mkApp {
            drv = pkgs.writeShellApplication {
              name = "dev";
              runtimeInputs = [ pkgs.git ];
              # bash -c '…' の中の $PWD などは、devShell の中で展開させるためにわざと単一引用符にしている
              excludeShellChecks = [ "SC2016" ];
              text = ''
                root="$(git rev-parse --show-toplevel)"
                cd "$root"
                # node_modules が無いか package-lock.json より古ければ入れ直す
                exec nix develop "$root" --command bash -c '
                  if [ ! -f node_modules/.package-lock.json ] || [ package-lock.json -nt node_modules/.package-lock.json ]; then
                    npm ci
                  fi
                  # GUI をつなぐ kisui（同梱の代わり）。GUI は SHIJIMI_KISUI を先に見る（locate.rs）。
                  # 欄の中の shj は PATH のもの
                  go build -o target/dev/kisui ./cmd/kisui
                  export SHIJIMI_KISUI="$PWD/target/dev/kisui"
                  exec npm run tauri dev -- "$@"
                ' dev "$@"
              '';
            };
          };

          devShells = import ./flake-shell.nix {
            inherit
              pkgs
              project-name
              go
              gopls
              golangci-lint
              ;
          };
          formatter = treefmtEval.config.build.wrapper;

          # nix flake check で回す検査。CI（check.yml）も同じものを回す
          checks = {
            formatting = treefmtEval.config.build.check self;
            lint =
              mkLint kisuiDrv "kisui-lint"
                "./pane-apps/db-client/... ./pane-apps/media-viewer/... ./pane-apps/terminal/... ./app/cli/... ./cmd/... ./app/core/... ./app/dict/... ./support/... ./tools/...";
            shijimi-editor-lint =
              mkLint shijimiEditorDrv "shijimi-editor-lint"
                "./pane-apps/editor/... ./cmd/...";
            # home-manager のモジュールの評価（packaging/nix/home-manager-module-test.nix）
            home-manager-module = import ./packaging/nix/home-manager-module-test.nix {
              inherit pkgs self system;
            };

            # 外のブラウザの拡張機能の組み立て（npm run build:extension）
            extension = extensionDrv;

            # GUI の native 側（cargo test も回る）と Web 画面と拡張機能のテスト（npm test）
            kisui-terminal = guiDrv;
            web-test = guiDrv.web.overrideAttrs (_: {
              pname = "kisui-terminal-web-test";
              doCheck = true;
              checkPhase = ''
                runHook preCheck
                npm run lint
                npm test
                runHook postCheck
              '';
            });
          }
          // pkgs.lib.optionalAttrs (system == "x86_64-linux") {
            # コミットした pane-apps/terminal/backend/emulator/emulator.wasm が pane-apps/terminal/backend/emulator/wasm/ のソースから作ったものと同じ
            # （作る場所が x86_64-linux だけなので、検査もそこでだけ回す）
            emulator-wasm = pkgs.runCommand "check-emulator-wasm" { } ''
              if ! cmp ${emulatorWasm}/emulator.wasm ${./pane-apps/terminal/backend/emulator/emulator.wasm}; then
                echo "pane-apps/terminal/backend/emulator/emulator.wasm が pane-apps/terminal/backend/emulator/wasm/ のソースと食い違っています。scripts/build-emulator.sh でコミットし直してください" >&2
                exit 1
              fi
              touch $out
            '';
          }
          # Go のテスト（go test ./...）。Linux だけ。macOS の Nix のビルド環境には PATH に ps が無く、
          # ソケットのパスが長すぎ、PTY のシェルも動かないので、テストが前提にする環境にならない
          // pkgs.lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
            go-test = kisuiDrv.overrideAttrs (_: {
              pname = "kisui-go-test";
              # bashInteractive は readline 付きの bash（シェルの包みの幅のテストが使う）。zsh は包みの PTY のテストが使う
              # postgresql と mysql84 は、DB に接続するテスト（pane-apps/db-client/backend/driver/dbtest）が手元に立てるサーバー
              nativeCheckInputs = [
                pkgs.git
                pkgs.bashInteractive
                pkgs.zsh
                pkgs.postgresql
                pkgs.mysql84
              ];
              checkPhase = ''
                runHook preCheck
                export HOME="$TMPDIR/home"
                mkdir -p "$HOME"
                # DB のサーバーを立てられないときに、テストを飛ばさずに落とす
                export KISUI_TEST_DB=1
                go test ./...
                runHook postCheck
              '';
            });
            shijimi-editor-go-test = shijimiEditorDrv.overrideAttrs (_: {
              pname = "shijimi-editor-go-test";
              nativeCheckInputs = [ pkgs.git ];
              checkPhase = ''
                runHook preCheck
                export HOME="$TMPDIR/home"
                mkdir -p "$HOME"
                go test ./pane-apps/editor/... ./cmd/...
                runHook postCheck
              '';
            });
          };
        }
      );
    in
    perSystem
    // {
      homeManagerModules.default = import ./packaging/nix/home-manager-module.nix self;
      homeManagerModules.kisui-terminal = self.homeManagerModules.default;
      homeManagerModules.shijimi-editor = import ./packaging/nix/shijimi-editor-home-manager-module.nix self;
    };
}
