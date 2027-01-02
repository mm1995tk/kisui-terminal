_: {
  projectRootFile = "flake.nix";
  programs.nixfmt.enable = true;
  programs.gofmt.enable = true;
  programs.taplo.enable = true;
  programs.rustfmt = {
    enable = true;
    edition = "2021";
  };
  # Web 画面（desktop/・ui-kit/ と apps/ の Tab に並べる App。Solid + TypeScript）と、根に置いたその設定。Markdown などには触れない。設定は .oxfmtrc.json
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
      "apps/*/ui/**/*.ts"
      "apps/*/ui/**/*.tsx"
      "apps/editor/gui/frontend/**/*.ts"
      "apps/editor/gui/frontend/**/*.tsx"
      "apps/editor/gui/schema/**/*.ts"
      "tools/checks/window/*.ts"
      "ui-kit/**/*.ts"
      "ui-kit/**/*.tsx"
      "desktop/**/*.ts"
      "desktop/**/*.tsx"
      "desktop/**/*.html"
      "desktop/**/*.json"
      # 外のブラウザの拡張機能
      "apps/browser/extension/*.js"
      "apps/browser/extension/*.mjs"
      "apps/browser/extension/**/*.ts"
      "apps/browser/extension/*.json"
      "apps/browser/extension/**/*.json"
    ];
  };
  # gomod2nix writes this file; reformatting it only makes the next gomod2nix run show a diff.
  # package-lock.json は npm が書く。整形すると次の npm install で差分が出る
  settings.global.excludes = [
    "gomod2nix.toml"
    "package-lock.json"
    "desktop/src-tauri/icons/*"
    "desktop/src-tauri/gen/*"
  ];
}
