_: {
  projectRootFile = "flake.nix";
  programs.nixfmt.enable = true;
  programs.gofmt.enable = true;
  programs.taplo.enable = true;
  programs.rustfmt = {
    enable = true;
    edition = "2021";
  };
  # Web 画面（app/desktop/・support/ui/ と pane-apps/ の Tab に並べる App。Solid + TypeScript）と、根に置いたその設定。Markdown などには触れない。設定は .oxfmtrc.json
  programs.oxfmt = {
    enable = true;
    includes = [
      "package.json"
      "tsconfig.json"
      "oxlint.config.ts"
      ".oxfmtrc.json"
      "vite.config.ts"
      "vitest.config.ts"
      ".storybook/*.ts"
      ".storybook/*.tsx"
      "pane-apps/*/ui/**/*.ts"
      "pane-apps/*/ui/**/*.tsx"
      "pane-apps/editor/gui/frontend/**/*.ts"
      "pane-apps/editor/gui/frontend/**/*.tsx"
      "pane-apps/editor/gui/schema/**/*.ts"
      "tools/checks/window/*.ts"
      "support/ui/**/*.ts"
      "support/ui/**/*.tsx"
      "app/desktop/**/*.ts"
      "app/desktop/**/*.tsx"
      "app/desktop/**/*.html"
      "app/desktop/**/*.json"
      # 外のブラウザの拡張機能
      "pane-apps/browser/extension/*.js"
      "pane-apps/browser/extension/*.mjs"
      "pane-apps/browser/extension/**/*.ts"
      "pane-apps/browser/extension/*.json"
      "pane-apps/browser/extension/**/*.json"
    ];
  };
  # gomod2nix writes this file; reformatting it only makes the next gomod2nix run show a diff.
  # package-lock.json は npm が書く。整形すると次の npm install で差分が出る
  settings.global.excludes = [
    "gomod2nix.toml"
    "package-lock.json"
    "app/desktop/src-tauri/icons/*"
    "app/desktop/src-tauri/gen/*"
  ];
}
