{
  pkgs,
  project-name,
  go,
  gopls,
  golangci-lint,
  ...
}:
let
  inherit (pkgs) lib stdenv;
  goEnv = pkgs.mkGoEnv {
    pwd = ./.;
    inherit go;
  };
in
{
  default = pkgs.mkShell {
    nativeBuildInputs = [ pkgs.pkg-config ];
    buildInputs = [
      # kisui（Go）
      goEnv
      pkgs.gomod2nix
      gopls
      golangci-lint
      pkgs.git
      # DB に接続するテスト（pane-apps/db-client/backend/driver/dbtest）が手元に立てるサーバー。無ければ、そのテストは飛ばされる
      pkgs.postgresql
      pkgs.mysql84
      # Web 画面（package.json はリポジトリの根）
      pkgs.nodejs_26
      # エディタ（shj）で TypeScript と JavaScript を読み書きするときの言語サーバー（tsc --lsp。版が 7 以上のもの）。
      # npm の node_modules/.bin/tsc は、storybook の依存が連れてくる 6 になるので使えない。
      # 型の検査とビルドに使うのは、これでなく npm の版（package.json の scripts）
      pkgs.typescript
      # native 側（app/desktop/src-tauri と app/desktop/native。Cargo.toml の workspace はリポジトリの根）
      pkgs.cargo
      pkgs.rustc
      # エディタ（shj）で Rust を読み書きするときの言語サーバー。標準ライブラリのソースの場所（RUST_SRC_PATH）は、この包みが自分で渡す
      pkgs.rust-analyzer
      # rust-analyzer が整形に呼ぶ（nix fmt の rustfmt と同じもの）
      pkgs.rustfmt
      # emulator（wasm）のリンク
      pkgs.lld
      # 依存の既知の欠陥の検査（cargo audit。CI の audit.yml も devShell から使う）
      pkgs.cargo-audit
      # LSP のヒントの自動修正を当てる（scripts/autofix.sh。CI の autofix.yml も devShell から使う）
      pkgs.clippy
      pkgs.deadnix
    ]
    # Linux で native 側をビルドし tauri dev で動かすための WebView 周りのライブラリ（nix build .#kisui-terminal と同じもの）
    ++ lib.optionals stdenv.hostPlatform.isLinux [
      pkgs.webkitgtk_4_1
      pkgs.gtk3
      pkgs.libsoup_3
      pkgs.glib
      pkgs.openssl
      pkgs.glib-networking
      pkgs.librsvg
    ]
    # macOS で native 側をリンクする SDK。nixpkgs の既定（apple-sdk、14.x）でなく、配る版（build.yml。runner の Xcode）と
    # 同じ世代にする。古い SDK にリンクした native 側では、記録するプロキシに通したタブの HTTPS が NSURLErrorDomain -1200 で失敗する。
    # runner（macos-latest）の Xcode の SDK が上がったら、ここも上げる（packaging/nix/kisui-terminal.nix も同じ）
    ++ lib.optionals stdenv.hostPlatform.isDarwin [ pkgs.apple-sdk_26 ];

    CGO_ENABLED = "0";
    PROJECT_NAME = project-name;

    # nix build .#kisui-terminal では wrapGAppsHook3 が付ける環境。devShell では自分で足す
    # （GTK の設定のスキーマと、WebView が HTTPS に使う GIO のモジュール）
    shellHook = lib.optionalString stdenv.hostPlatform.isLinux ''
      export XDG_DATA_DIRS="${pkgs.gsettings-desktop-schemas}/share/gsettings-schemas/${pkgs.gsettings-desktop-schemas.name}:${pkgs.gtk3}/share/gsettings-schemas/${pkgs.gtk3.name}''${XDG_DATA_DIRS:+:$XDG_DATA_DIRS}"
      export GIO_MODULE_DIR="${pkgs.glib-networking}/lib/gio/modules/"
    '';
  };
}
