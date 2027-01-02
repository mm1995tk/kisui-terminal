# kisui-terminal（GUI）のパッケージ。Tauri の native 側（Rust）と、Solid の Web 画面（npm）を 1 つにする。
#   web … buildNpmPackage で vite build した dist
#   native 側  … buildRustPackage。dist を app/desktop/dist に置いてから cargo build する
#          （tauri が generate_context! で dist を実行ファイルに埋め込む）
# package.json と Cargo.toml（workspace）はリポジトリの根にあるので、src は根から native 側と画面に要るものだけを取る
#
# 自動更新（feature `updater`）は付けない。Nix で入れた GUI の更新は nix flake update と home-manager switch で行う。
# 版は Tauri の設定の `version` として TAURI_CONFIG で渡す（GUI はこれを自分の版として、リモートに入れる shj の版に使う）。
# channel = "nightly" は tauri.nightly.conf.json を重ね（名前 kisui-terminal-nightly）、実行ファイルを
# kisui-terminal-nightly にして、普通の版と並べて入れられるようにする。
{
  pkgs,
  version,
  channel ? "",
  # 同じ版の kisui（GUI が「ローカル」でつなぐサーバー）の実行ファイル。GUI から見つけられるよう libexec に入れる
  kisui,
  # 同梱する shj（flake の入力 shijimi-editor のもの）。欄の中で先に使われる。GUI は libexec/shj-bin に置いて kisui に渡す（bin/ に出さない）
  shj,
}:
let
  inherit (pkgs) lib stdenv;
  fs = lib.fileset;
  root = ../..;
  # kisui（Go）などほかの部分が変わっても画面を作り直さないよう、要るファイルだけにする
  webSrc = fs.toSource {
    inherit root;
    fileset = fs.unions [
      ../../package.json
      ../../package-lock.json
      ../../tsconfig.json
      ../../vite.config.ts
      ../../vitest.config.ts
      # tsconfig.json の include にあり、tsc --noEmit が Storybook の設定の型も検査する（アプリの成果物には入らない）
      ../../.storybook
      ../../app/desktop/index.html
      ../../app/desktop/src
      ../../app/desktop/tests
      # 画面のソースを読む検査（npm run lint と npm test）
      ../../oxlint.config.ts
      ../../tools/checks/window
      # App と Window の両方が使う、画面の部品と見た目
      ../../support/ui
      # Tab に並べる App の画面のコード（pane-apps/editor は、文字の幅の表と、shj とのやりとりの見本（テストが読む）も）
      ../../pane-apps/browser/ui
      ../../pane-apps/db-client/ui
      ../../pane-apps/editor/internal/core/internal/screen/cells/widths.json
      ../../pane-apps/editor/gui/frontend
      ../../pane-apps/editor/gui/schema/wire.ts
      ../../pane-apps/editor/gui/backend/testdata
      ../../pane-apps/media-viewer/ui
      ../../pane-apps/terminal/ui
      # npm test が拡張機能の JavaScript の型とテストも回す（テストは、受け口の許す Firefox の拡張機能の id を passkey.rs から読む）
      ../../pane-apps/browser/extension
      ../../pane-apps/browser/native/src/passkey.rs
      # tools/checks/window/startup_background.ts が窓の背景色を読む
      ../../app/desktop/src-tauri/tauri.conf.json
      # tools/checks/window/pane_gap.ts が、クリップボードの履歴の Window の角の丸みが画面と同じことを確かめる
      ../../app/desktop/native/src/clipboard_popup.rs
      # pane-apps/browser/ui/tests/page_script-favicon.ts が、native 側がページで動かす favicon のスクリプトの候補の順を確かめる（#237）
      ../../pane-apps/browser/native/src/browser_favicon.js
      # pane-apps/browser/ui/tests/page_script-keys.ts が、ページに入れるキーのスクリプトの、豆腐を止める処理（#285）とキーが来た知らせ（#753）を確かめる
      ../../pane-apps/browser/native/src/browser_keys.js
      # native 側が通す項目の表（app/desktop/src/features/serve_panes/detached_relay.ts のテストが、画面の送る項目と見比べる）
      ../../app/desktop/native/src/detached_term_methods.json
      # pane-apps/media-viewer/ui/features/media.ts のテストが、ペインに出すファイルの種類の表（FILE_MIME）が kisui の表（fileKinds）と同じことを確かめる
      ../../pane-apps/media-viewer/backend/kinds.go
      # pane-apps/browser/ui/features/loopback.ts のテストが、localhost の別名の付け方がプロキシ（Go）と同じことを確かめる
      ../../app/core/proxy/testdata/loopback.json
      # features/workspace_context/shape.ts のテストが、許す字の表の写しがもとの表と同じことと、
      # 正しい形の判定が kisui・native 側と同じ答えになることを確かめる
      ../../app/core/contextrule/allowed.json
      ../../app/core/contextrule/cases.json
    ];
  };
  shellSrc = fs.toSource {
    inherit root;
    fileset = fs.unions [
      ../../Cargo.toml
      ../../Cargo.lock
      ../../app/desktop/src-tauri
      ../../app/desktop/native
      ../../pane-apps/browser/native
      ../../pane-apps/db-client/native
      # workspace の member。native 側の build には使わないが、cargo は member の Cargo.toml を読む
      ../../pane-apps/terminal/backend/emulator/wasm
      # native 側のソースを読む検査。これも workspace の member
      ../../tools/checks/native
      # context_rule.rs のテストが、許す字の表の写しがもとの表と同じことと、正しい形の判定が kisui・画面と同じ答えになることを確かめる
      ../../app/core/contextrule/allowed.json
      ../../app/core/contextrule/cases.json
    ];
  };
  nightly = channel == "nightly";
  bin = "kisui-terminal" + lib.optionalString nightly "-nightly";
  tauriConfig =
    lib.optionalAttrs nightly (
      builtins.fromJSON (builtins.readFile ../../app/desktop/src-tauri/tauri.nightly.conf.json)
    )
    // {
      inherit version;
    };

  web = pkgs.buildNpmPackage {
    pname = "kisui-terminal-web";
    inherit version;
    src = webSrc;
    # 依存は package-lock.json から直接取る（各パッケージの resolved と integrity を使う）。ハッシュを書き直す生成物が
    # 無いので、package-lock.json だけを変える PR（Dependabot など）もそのまま作れる
    npmDeps = pkgs.importNpmLock {
      package = lib.importJSON ../../package.json;
      packageLock = lib.importJSON ../../package-lock.json;
    };
    npmConfigHook = pkgs.importNpmLock.npmConfigHook;
    # tauri の CLI は native 側のビルドには使わない（cargo を直接回す）。バイナリの取得を避ける
    # --legacy-peer-deps：importNpmLock の hook は npm ci でなく npm install を回し、依存を file: の tgz に書き換えた
    # package.json から peer の依存を解き直す。file: の依存は版が分からず、peer の版の条件（typescript@<7 など）で
    # 止まるので、解き直さずに package-lock.json のとおりに入れる
    npmFlags = [
      "--ignore-scripts"
      "--legacy-peer-deps"
    ];
    installPhase = ''
      runHook preInstall
      cp -r app/desktop/dist $out
      runHook postInstall
    '';
  };
in
pkgs.rustPlatform.buildRustPackage {
  pname = bin;
  inherit version;
  src = shellSrc;
  cargoLock.lockFile = ../../Cargo.lock;
  # workspace の根で cargo を回し、native 側の実行ファイル（app/desktop/src-tauri）だけを作る。テストは、それが使う native 側の crate の分も回す
  buildAndTestSubdir = "app/desktop/src-tauri";
  cargoTestFlags = [
    "--package=kisui-terminal"
    "--package=kisui-native"
    "--package=kisui-browser-native"
    "--package=kisui-db-native"
    "--package=kisui-native-checks"
  ];

  # release の画面は埋め込んだ Web を使う（cargo tauri build が自動で付ける feature）
  buildFeatures = [ "custom-protocol" ];

  env.TAURI_CONFIG = builtins.toJSON tauriConfig;

  postPatch = ''
    mkdir -p app/desktop/dist
    cp -r ${web}/. app/desktop/dist/
  '';

  nativeBuildInputs = [
    pkgs.pkg-config
  ]
  ++ lib.optionals stdenv.hostPlatform.isLinux [ pkgs.wrapGAppsHook3 ];
  # Firefox のブックマーク（bookmarks.rs の rusqlite）。buildRustPackage は LIBSQLITE3_SYS_USE_PKG_CONFIG を立て、
  # crate に入れた SQLite（bundled）でなく、pkg-config で見つけた SQLite を使わせるので、Nix の sqlite を渡す
  buildInputs = [
    pkgs.sqlite
  ]
  ++ lib.optionals stdenv.hostPlatform.isLinux [
    pkgs.webkitgtk_4_1
    pkgs.gtk3
    pkgs.libsoup_3
    pkgs.glib
    pkgs.openssl
    pkgs.glib-networking
  ]
  # macOS で native 側をリンクする SDK。nixpkgs の既定（apple-sdk、14.x）でなく、配る版（build.yml。runner の Xcode）と
  # 同じ世代にする。古い SDK にリンクした native 側では、記録するプロキシに通したタブの HTTPS が NSURLErrorDomain -1200 で失敗する。
  # runner（macos-latest）の Xcode の SDK が上がったら、ここも上げる（flake-shell.nix も同じ）
  ++ lib.optionals stdenv.hostPlatform.isDarwin [ pkgs.apple-sdk_26 ];

  # ssh_config のパース・ホスト名の検査などの単体テスト（cargo test）
  doCheck = true;

  # kisui は PATH に出さない（kisui は GUI だけが使う）。GUI は実行ファイルの ../libexec/kisui を見る（locate.rs）
  postInstall = ''
    mkdir -p $out/libexec
    ln -s ${kisui} $out/libexec/kisui
    # shj も PATH の bin/ には出さない（home-manager などで別に入れた shj の bin/shj とぶつからないよう）。
    # GUI は ../libexec/shj-bin を KISUI_SHJ_DIR として kisui に渡し、kisui が欄の中の PATH の先頭に足す（locate.rs）
    mkdir -p $out/libexec/shj-bin
    ln -s ${shj} $out/libexec/shj-bin/shj
  ''
  + lib.optionalString nightly ''
    mv $out/bin/kisui-terminal $out/bin/${bin}
  '';

  # Web 画面だけのビルド。flake の checks が npm test を足して使う（入れるときのビルドではテストを回さない）
  passthru = { inherit web; };

  meta = {
    description = "kisui-terminal (Tauri), the terminal-centered workspace that works closely with shijimi-editor";
    license = lib.licenses.mit;
    mainProgram = bin;
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
