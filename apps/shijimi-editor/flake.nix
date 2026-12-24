{
  description = "shijimi: VS Code-style terminal IDE with Helix keybindings";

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
      # macOS on Intel (x86_64-darwin) is not supported.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      perSystem = flake-utils.lib.eachSystem systems (
        system:
        let
          project-name = "mm1995tk/shijimi-editor";
          pkgs = import nixpkgs {
            inherit system;
            overlays = [ gomod2nix.overlays.default ];
          };

          treefmtEval = treefmt-nix.lib.evalModule pkgs ./flake-treefmt.nix;

          # shj のビルド・テスト・devShell で使う Go。
          # Go 1.27.5 は標準ライブラリのセキュリティ修正（net/http・net/http/httputil・encoding/json・mime/multipart）を含む。
          # nixpkgs の go_1_27 がまだ 1.27.4 なので、それより古いあいだだけ 1.27.5 に差し替える。
          # nixpkgs が 1.27.5 以上になれば go_1_27 をそのまま使う。そうなったら、この差し替えは消してよい。
          # 版は goVersion に置き、`version = "X.Y.Z";` の行を書かない。その形の行は shj の version だけにする（下を見よ）。
          goVersion = "1.27.5";
          go =
            if pkgs.lib.versionOlder pkgs.go_1_27.version goVersion then
              pkgs.go_1_27.overrideAttrs (_: {
                version = goVersion;
                src = pkgs.fetchurl {
                  url = "https://go.dev/dl/go${goVersion}.src.tar.gz";
                  hash = "sha256-cri6xmlmaxpycG8HA7q/iTbzFhg6/UzcR5rbKlmzR3k=";
                };
              })
            else
              pkgs.go_1_27;

          # shj の版。.github/workflows/nightly.yml と release.yml は、この行を sed で読み書きする。
          # flake.nix の中で `version = "X.Y.Z";` の形の行は、この 1 行だけにしておく（2 行あると両方とも止まる）。
          version = "0.13.0";

          # dirtyShortRev ends in "-dirty" when built from uncommitted changes
          commit = self.shortRev or self.dirtyShortRev or "";

          # A nightly is the stable X.Y.Z plus "-nightly", the date of the
          # commit and its hash, like the npm version (see packaging/npm/pack.sh).
          nightlyVersion = "${version}-nightly.${
            builtins.substring 0 8 (self.lastModifiedDate or "00000000")
          }.${commit}";

          # One build for both channels. The stable shj and the nightly shj-nightly
          # are the same program; the channel is compiled in and only changes the
          # names that let the two be installed side by side (see ui/internal/buildinfo).
          mkApp =
            {
              channel ? "",
            }:
            let
              suffix = pkgs.lib.optionalString (channel != "") "-${channel}";
              bin = "shj${suffix}";
              alias = "shijimi${suffix}";
              # The binary itself gets X.Y.Z and the channel, and shows "vX.Y.Z-nightly".
              pkgVersion = if channel == "" then version else nightlyVersion;
            in
            pkgs.buildGoApplication {
              inherit go;
              pname = alias;
              version = pkgVersion;
              pwd = ./.;
              src = ./.;
              modules = ./gomod2nix.toml;
              subPackages = [ "cmd/shj" ];
              CGO_ENABLED = 0;
              ldflags = [
                "-X github.com/mm1995tk/shijimi-editor/ui/internal/buildinfo.Version=${version}"
                "-X github.com/mm1995tk/shijimi-editor/ui/internal/buildinfo.Commit=${commit}"
                "-X github.com/mm1995tk/shijimi-editor/ui/internal/buildinfo.Channel=${channel}"
              ];
              # The same binary also answers to "shijimi" (or "shijimi-nightly").
              postInstall = ''
                ${pkgs.lib.optionalString (bin != "shj") "mv $out/bin/shj $out/bin/${bin}"}
                ln -s ${bin} $out/bin/${alias}
              '';
              meta = {
                description = "VS Code-style terminal IDE with Helix keybindings";
                license = pkgs.lib.licenses.mit;
                mainProgram = bin;
              };
            };

          # golangci-lint（.golangci.yml）。shj と同じ Go でビルドする。golangci-lint は自分をビルドした Go より
          # 新しい go.mod の版を検査しないので、go を差し替えたあいだ（上の goVersion）は nixpkgs のものでは止まる。
          golangci-lint = pkgs.golangci-lint.override {
            buildGo127Module = pkgs.buildGo127Module.override { inherit go; };
          };

          appDrv = mkApp { };
          # The nightly build of main, installed as shj-nightly so it can sit next to shj.
          nightlyDrv = mkApp { channel = "nightly"; };
        in
        {
          packages = {
            default = appDrv;
            shijimi = appDrv;
            shj-nightly = nightlyDrv;
            treefmt = treefmtEval.config.build.configFile;
          };

          apps.default = flake-utils.lib.mkApp { drv = appDrv; };

          # リポジトリを整える（scripts/tidy.sh）。devShell に入らなくても nix run .#tidy で動かせる。
          # nix fmt は $PATH の nix を使う（runtimeInputs は PATH の前に足されるだけなので、システムの nix が見える）。
          apps.tidy = flake-utils.lib.mkApp {
            drv = pkgs.writeShellApplication {
              name = "tidy";
              runtimeInputs = [
                go
                pkgs.gomod2nix
                pkgs.gopls
                pkgs.git
              ];
              text = "exec ${./scripts/tidy.sh}";
            };
          };

          # LSP のヒントの自動修正を当てる（scripts/autofix.sh）。毎日 main で .github/workflows/autofix.yml が動かす。
          # gopls は PATH の go（ここでは shj と同じ Go）で go.mod を読むので、go を先に置く。
          apps.autofix = flake-utils.lib.mkApp {
            drv = pkgs.writeShellApplication {
              name = "autofix";
              runtimeInputs = [
                go
                pkgs.gopls
                pkgs.deadnix
                pkgs.git
                pkgs.coreutils
                # スクリプトは Bash 4 以上を使う（mapfile）。macOS の /bin/bash は 3.2 なので、env bash がこれを見つけるように置く
                pkgs.bash
              ];
              text = "exec ${./scripts/autofix.sh}";
            };
          };

          devShells = import ./flake-shell.nix {
            inherit
              pkgs
              project-name
              go
              golangci-lint
              ;
          };
          formatter = treefmtEval.config.build.wrapper;

          # nix flake check で回す検査。CI（check.yml）も同じものを回す
          checks = {
            formatting = treefmtEval.config.build.check self;
            # golangci-lint run（.golangci.yml）。依存は go-test と同じく gomod2nix が用意したものを使う
            lint = appDrv.overrideAttrs (old: {
              pname = "shijimi-lint";
              nativeCheckInputs = (old.nativeCheckInputs or [ ]) ++ [ golangci-lint ];
              checkPhase = ''
                runHook preCheck
                export HOME="$TMPDIR/home"
                export GOLANGCI_LINT_CACHE="$TMPDIR/golangci-lint"
                mkdir -p "$HOME"
                golangci-lint run ./...
                runHook postCheck
              '';
            });
          }
          # Go の全パッケージのテスト。packages の shj は subPackages が cmd/shj だけなので、
          # そのままでは core/・ui/ のテストが回らない。入れるときのビルドは重くしたくないので、ここだけで回す。
          # Linux だけ。macOS の Nix のビルド環境には PATH に ps が無く、ソケットのパスが長すぎ、
          # PTY のシェルも動かないので、テストが前提にする環境にならない。macOS では CI（check.yml）が
          # devShell の中で go test ./... を回す
          // pkgs.lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
            go-test = appDrv.overrideAttrs (_: {
              pname = "shijimi-go-test";
              nativeCheckInputs = [ pkgs.git ];
              checkPhase = ''
                runHook preCheck
                export HOME="$TMPDIR/home"
                mkdir -p "$HOME"
                go test ./...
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
      homeManagerModules.shijimi-editor = self.homeManagerModules.default;
    };
}
