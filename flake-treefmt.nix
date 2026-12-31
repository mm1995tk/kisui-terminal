_: {
  projectRootFile = "flake.nix";
  programs.nixfmt.enable = true;
  programs.gofmt.enable = true;
  programs.taplo.enable = true;
  programs.rustfmt = {
    enable = true;
    edition = "2021";
  };
  # Web 画面（ui/gui/・ui-kit/ と apps/ の Tab に並べる App。Solid + TypeScript）と、根に置いたその設定。Markdown などには触れない。設定は .oxfmtrc.json
  programs.oxfmt = {
    enable = true;
    includes = [
      "package.json"
      "tsconfig.json"
      "oxlint.config.ts"
      ".oxfmtrc.json"
      "vite.config.ts"
      ".storybook/*.ts"
      ".storybook/*.tsx"
      "apps/*.ts"
      "apps/browser/**/*.ts"
      "apps/browser/**/*.tsx"
      "apps/db/**/*.ts"
      "apps/db/**/*.tsx"
      "apps/editor/ui/gui/frontend/**/*.ts"
      "apps/editor/ui/gui/frontend/**/*.tsx"
      "apps/editor/ui/gui/schema/**/*.ts"
      "apps/media/**/*.ts"
      "apps/media/**/*.tsx"
      "apps/terminal/**/*.ts"
      "apps/terminal/**/*.tsx"
      "tools/checks/window/*.ts"
      "ui-kit/**/*.ts"
      "ui-kit/**/*.tsx"
      "ui/gui/**/*.ts"
      "ui/gui/**/*.tsx"
      "ui/gui/**/*.html"
      "ui/gui/**/*.json"
      # 外のブラウザの拡張機能
      "extension/*.js"
      "extension/*.mjs"
      "extension/*.ts"
      "extension/*.json"
      "extension/**/*.json"
    ];
  };
  # gomod2nix writes this file; reformatting it only makes the next gomod2nix run show a diff.
  # package-lock.json は npm が書く。整形すると次の npm install で差分が出る
  settings.global.excludes = [
    "gomod2nix.toml"
    "package-lock.json"
    "ui/gui/src-tauri/icons/*"
    "ui/gui/src-tauri/gen/*"
  ];
}
