// 画面のコード（app/desktop/src・support/ui・pane-apps）の、依存の向きなどの決まり。`npm run lint` と CI（checks.web-test）が確かめる。
// 決まりの理由は docs/design/frontend-structure.md と docs/design/panes.md。
// 書き方の好みを見る規則は使わない（分類は全部 off にし、下に挙げた規則だけを使う）。
//
// 同じファイルに当たる overrides が複数あるとき、同じ規則は後のものが前のものを置き換える（足し合わせない）。
// そのため、置き場所ごとに、使う決まりを全部並べる。新しい置き場所には、先に書いた厳しい方の決まりがそのまま当たる。
import { defineConfig, type OxlintOverride } from "oxlint";

type Rules = NonNullable<OxlintOverride["rules"]>;

/** import してはいけないものと、その理由 */
type Ban = ({ regex: string } | { group: string[] }) & {
  importNames?: string[];
  message: string;
};

/** app/desktop/src の中の path（正規表現）。#desktop/ からでも、相対のパスからでも当たる */
const gui = (path: string) => `^(#desktop/|(\\./)?(\\.\\./)+)(${path})`;

// ---- import の決まり

const tauri: Ban = {
  regex: "^@tauri-apps/",
  message:
    "Tauri の API を読むのは infrastructure/tauri と App の画面のコードの infrastructure だけ",
};
/** 起動のファイル（app/desktop/src/index.tsx）。各フォルダの i18n/index.ts などとは別 */
const entry: Ban = {
  regex: gui("index\\.tsx$"),
  message: "起動の index.tsx は、どこからも読まない",
};
const screen: Ban = {
  regex: gui("views/"),
  message: "画面（views/）に依存しない",
};
const registry: Ban = {
  regex: gui("registry/"),
  message: "App の登録表（registry/）に依存しない",
};
/** kisui serve との取り決め（infrastructure/rpc）だけは使ってよい */
const outside: Ban = {
  group: ["**/infrastructure/**", "!**/infrastructure/rpc/**"],
  message:
    "外の実装（infrastructure）を直に読まない。受け口（Ports）で受け取り、本物は index.tsx と registry/os.ts が渡す",
};
const apps: Ban = {
  regex: "^#pane-apps/|^(\\.\\./)+pane-apps/",
  message: "App（pane-apps/）を読むのは、App の登録表（registry/）だけ",
};
const appOutside: Ban = {
  regex: "^#pane-apps/.+/infrastructure/",
  message: "App の外への頼みの本物を読むのは registry/os.ts だけ",
};
const kit: Ban = {
  group: ["#support/ui/**", "!#support/ui/ime.ts"],
  message: "画面の部品（support/ui/）を読まない（キーの見分け方 ime.ts だけ）",
};
const paneParts: Ban = {
  regex: gui("panes/(.+/)?([^/]+\\.(tsx|css)|app\\.ts)$"),
  message:
    "Pane の土台（panes/）の画面の部品を読まない（規則の .ts だけ。app.ts は部品の取り決め）",
};

/** views/ の中の画面（Window の種類）。互いを読まない */
const WINDOWS = ["main_window", "detached_window", "clipboard_window"];
const windows = (names: readonly string[]): Ban => ({
  regex: `^(#desktop/views/|(\\.\\./)+(views/)?)(${names.join("|")})(/|$)`,
  message:
    "ほかの画面を読まない。共に使う部品は views/modules か、根の support/ui/ に置く",
});

const importsOnly = (packages: readonly string[], message: string): Ban => ({
  group: [
    "**",
    "!.",
    "!..",
    "!./**",
    "!../**",
    ...packages.map((p) => `!${p}`),
  ],
  message,
});

// ---- ほかの決まり

/** webview の記録に直に触らない */
const noStorage: Rules = {
  "no-restricted-globals": [
    "error",
    {
      globals: ["localStorage", "sessionStorage", "indexedDB"].map((name) => ({
        name,
        message: "webview の記録に直に触らない（KeyValueStore で受け取る）",
      })),
      checkGlobalObject: true,
    },
  ],
};

type Property = { property: string; message: string };

/** 日本語入力の変換のキーの見分け。macOS では、変換を確定する Enter が isComposing: false で来ることがある（#172・#298） */
const composing: Property[] = ["isComposing", "keyCode"].map((property) => ({
  property,
  message: "変換のキーは、support/ui/ime.ts の isComposingKey で見分ける",
}));
/** 画面の位置と大きさ。サイドバーは CSS の zoom の中にあり、画面の値と CSS の値が違う（#711・#721） */
const measured: Property[] = [
  "getBoundingClientRect",
  "clientX",
  "clientY",
  "pageX",
  "pageY",
  "screenX",
  "screenY",
].map((property) => ({
  property,
  message:
    "zoom の中では、画面の値を css_zoom.ts の screenBox・screenPoint で読み、CSS に書く前に screenToCss を通す",
}));

/** oxlint は、group の「!」に当たった import を、後ろの決まりで見ない。そのため regex を先に並べる */
const imports = (...bans: Ban[]): Rules => ({
  "no-restricted-imports": [
    "error",
    {
      patterns: [
        ...bans.filter((b) => "regex" in b),
        ...bans.filter((b) => "group" in b),
      ],
    },
  ],
});
const properties = (...list: Property[]): Rules => ({
  "no-restricted-properties": ["error", ...list],
});

// ---- App

/** 画面のコードを持つ App。足したら、packaging/nix/kisui-terminal.nix の webSrc にも足す。画面のコードは、pane-apps/<名前>/ui/（editor だけは gui/frontend/）に置く */
const APPS = ["browser", "db-client", "editor", "media-viewer", "terminal"];

/** App own の画面のファイルが、どこにあっても守る決まり */
function appCommon(own: string): Ban[] {
  const others = APPS.filter((n) => n !== own);
  return [
    {
      regex: `^(#pane-apps/|(\\.\\./)+(pane-apps/)?)(${others.join("|")})/`,
      message: "App は、ほかの App を読まない",
    },
    {
      regex: "^(\\.\\./)+app/desktop/src/",
      message: "app/desktop/src は #desktop/ で読む",
    },
    entry,
    registry,
    windows(WINDOWS),
  ];
}

/** App は、文を自分の i18n/ から引く。kisui の T では、App の表のキーを引けない */
const ownSentences: Ban = {
  regex: "^#desktop/i18n/",
  importNames: ["T", "Key"],
  message: "T と Key は、App の i18n/index.ts のものを使う",
};
const guiScreen: Ban = { regex: "^#desktop/views/", message: screen.message };
const ownScreen: Ban = {
  regex: "^(\\.\\./)+views/|^#pane-apps/[^/]+/(ui|gui/frontend)/views/",
  message: screen.message,
};
/** 自分の infrastructure/ から見た、kisui の外の実装 */
const guiOutside: Ban = {
  group: ["#desktop/infrastructure/**", "!#desktop/infrastructure/rpc/**"],
  message: outside.message,
};

const appRules = (own: string) => {
  const dir = `pane-apps/${own}/{ui,gui/frontend}`;
  const common = appCommon(own);
  return [
    {
      files: [`${dir}/**/*.{ts,tsx}`],
      rules: imports(
        ...common,
        tauri,
        outside,
        ownSentences,
        guiScreen,
        ownScreen,
        kit,
        paneParts,
      ),
    },
    {
      files: [`${dir}/views/**/*.{ts,tsx}`],
      rules: imports(...common, tauri, outside, ownSentences),
    },
    {
      files: [`${dir}/infrastructure/**/*.{ts,tsx}`],
      rules: imports(
        ...common,
        guiOutside,
        ownSentences,
        guiScreen,
        ownScreen,
        kit,
      ),
    },
    {
      files: [`${dir}/i18n/**/*.{ts,tsx}`],
      rules: imports({
        group: ["**", "!./**", "!#desktop/i18n/**"],
        message:
          "App の文の表は、自分のフォルダと kisui の文の表（#desktop/i18n/）だけを読む",
      }),
    },
    { files: [`${dir}/features/**/*.{ts,tsx}`], rules: noStorage },
  ];
};

export default defineConfig({
  categories: { correctness: "off" },
  plugins: [],
  // テストは、アプリに入らない。確かめるために何を読んでもよい
  ignorePatterns: ["**/tests/**"],
  overrides: [
    {
      files: ["{app/desktop/src,support/ui,pane-apps}/**/*.{ts,tsx}"],
      rules: properties(...composing),
    },
    {
      files: ["support/ui/ime.ts"],
      rules: { "no-restricted-properties": "off" },
    },
    {
      files: [
        "app/desktop/src/views/main_window/sidebar/**/*.{ts,tsx}",
        "pane-apps/db-client/ui/views/tree/**/*.{ts,tsx}",
      ],
      rules: properties(...composing, ...measured),
    },

    // app/desktop/src。どのフォルダにも当たる決まり（下に書いていない新しいフォルダにも、これが当たる）
    {
      files: ["app/desktop/src/**/*.{ts,tsx}"],
      rules: {
        ...imports(
          tauri,
          entry,
          screen,
          registry,
          outside,
          apps,
          kit,
          paneParts,
        ),
        ...noStorage,
      },
    },
    {
      files: ["app/desktop/src/index.tsx"],
      rules: { ...imports(tauri, apps), "no-restricted-globals": "off" },
    },
    {
      files: ["app/desktop/src/registry/**/*.{ts,tsx}"],
      rules: imports(tauri, entry, outside, appOutside),
    },
    {
      files: ["app/desktop/src/registry/os.ts"],
      rules: imports(tauri, entry, {
        message: outside.message,
        group: [
          "**/infrastructure/**",
          "!**/infrastructure/rpc/**",
          "!#pane-apps/**",
        ],
      }),
    },
    {
      files: ["app/desktop/src/infrastructure/**/*.{ts,tsx}"],
      rules: {
        ...imports(tauri, entry, screen, registry, apps, kit),
        "no-restricted-globals": "off",
      },
    },
    {
      files: ["app/desktop/src/infrastructure/tauri/**/*.{ts,tsx}"],
      rules: imports(entry, screen, registry, apps, kit),
    },
    {
      files: ["app/desktop/src/views/**/*.{ts,tsx}"],
      rules: imports(tauri, entry, outside, apps, windows(WINDOWS)),
    },
    ...WINDOWS.map((own) => ({
      files: [`app/desktop/src/views/${own}/**/*.{ts,tsx}`],
      rules: imports(
        tauri,
        entry,
        outside,
        apps,
        windows(WINDOWS.filter((w) => w !== own)),
      ),
    })),
    {
      files: ["app/desktop/src/panes/**/*.{ts,tsx}"],
      rules: imports(
        importsOnly(
          ["solid-js"],
          "panes/ は、panes/ の中と solid-js だけを読む",
        ),
        {
          regex:
            "^(\\.\\./)+(assets|features|i18n|index\\.tsx|infrastructure|registry|views)(/|$)",
          message: "panes/ は、panes/ の外を読まない（docs/design/panes.md）",
        },
      ),
    },

    // support/ui。App と Window の両方が使うので、どちらの状態も文も知らない
    {
      files: ["support/ui/**/*.{ts,tsx}"],
      rules: imports(
        importsOnly(
          ["solid-js", "solid-js/web", "@fontsource/**"],
          "support/ui/ は、support/ui/ の中と solid-js と字のパッケージだけを読む",
        ),
        {
          regex: "^(\\.\\./)+(app|pane-apps|cmd|tools)/",
          message: "support/ui/ は、support/ui/ の外を読まない",
        },
      ),
    },

    // pane-apps。APPS に無い App には、自分の infrastructure も含めて、外の実装と Tauri を読ませない
    {
      files: ["pane-apps/**/*.{ts,tsx}"],
      rules: imports(tauri, entry, registry, screen, outside, apps, kit),
    },
    ...APPS.flatMap(appRules),

    // 見本（Storybook）。アプリに入らないので、App も読んでよい。外の実装は、app/desktop/src の見本も読まない（docs/design/storybook.md）
    {
      files: ["app/desktop/src/**/*.stories.tsx"],
      rules: { ...imports(tauri, entry, outside), ...properties(...composing) },
    },
    {
      files: ["{support/ui,pane-apps}/**/*.stories.tsx"],
      rules: { "no-restricted-imports": "off" },
    },
  ],
});
