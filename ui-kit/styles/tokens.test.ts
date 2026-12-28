// デザインシステムの基礎（tokens.css）の決まりの見張り（#315）。決まりは docs/design/design-system.md。
import assert from "node:assert/strict";
import { globSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { parseTokens, usedVars } from "./tokens.ts";

const read = (rel: string) =>
  readFileSync(new URL(rel, import.meta.url), "utf8");

const tokens = parseTokens(read("./tokens.css"));
const palette = parseTokens(read("./theme.css"));
const defined = new Set([...tokens, ...palette].map((t) => t.name));

/** リポジトリの根 */
const root = new URL("../../", import.meta.url);
/** 色と値を決める、2 つのファイル。ほかのどの CSS も、ここの名前を使う */
const DEFINES = /ui-kit\/styles\/(theme|tokens)\.css$/;
/** 画面でないもの（shj の案内のウェブサイト） */
const NOT_SCREEN = /^apps\/editor\/website\//;
/** 画面のすべての CSS（Main Window・Detached Window・常駐ツール・App・共通の部品・Storybook だけのもの） */
const cssFiles = globSync(
  ["ui-kit/**/*.css", "ui/gui/src/**/*.css", "apps/**/*.css"],
  { cwd: root },
)
  .map((f) => f.replaceAll("\\", "/"))
  .filter((f) => !DEFINES.test(f) && !NOT_SCREEN.test(f))
  .sort();
const tsxFiles = globSync(
  ["ui-kit/**/*.tsx", "ui/gui/src/**/*.tsx", "apps/**/*.tsx"],
  { cwd: root },
).sort();
const readRoot = (f: string) => readFileSync(new URL(f, root), "utf8");
/** コメントと、url(…) の中（ファイルの場所）を除いた CSS */
const code = (css: string) =>
  css.replace(/\/\*[\s\S]*?\*\//g, "").replace(/url\([^)]*\)/g, "url()");

/** 直に書いた色：#…・rgb() などの関数・色の名前（white など。transparent と currentColor は色を決めないので除く。
    ほかの値から作る色（`oklch(from var(--…) …)`）も、直に書いた色ではない） */
const RAW_COLOR =
  /#[0-9a-f]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch|color|light-dark)\((?!\s*from var\()|(?<![\w-])(?:white|black|red|green|blue|gray|grey|yellow|orange|purple|pink|silver|navy|teal|gold|crimson|tomato|whitesmoke|gainsboro)(?![\w-])/gi;
/** CSS の規則の中の、直に書いた色（値の所だけを見る。セレクタの #id などは見ない） */
const rawColors = (css: string): string[] =>
  [...code(css).matchAll(/([\w-]+)\s*:\s*([^;{}]+)(?=[;}])/g)].flatMap((m) =>
    (m[2]!.match(RAW_COLOR) ?? []).map((c) => `${m[1]}: ${c}`),
  );

describe("tokens.css", () => {
  it("値を読み取れる", () => {
    assert.ok(tokens.length > 30);
    assert.ok(tokens.some((t) => t.name === "--color-bg"));
  });

  it("どの値にも、すぐ上に説明があり、見出しの下にある（Storybook の styles/Tokens に出す）", () => {
    for (const t of tokens) {
      assert.notEqual(t.note, "", `${t.name} に説明が無い`);
      assert.notEqual(t.group, "", `${t.name} が見出しの下に無い`);
    }
  });

  it("名前は重ならない", () => {
    const names = tokens.map((t) => t.name);
    assert.deepEqual(names, [...new Set(names)]);
  });

  it("読む名前（パレット・ほかの値）はどれもある", () => {
    for (const t of tokens)
      for (const v of usedVars(t.value))
        assert.ok(defined.has(v), `${t.name} が読む ${v} が無い`);
  });

  it("パレットの色は 16 進の 6 桁か、ライトとダークの組（ほかの所は役割の名前で使う）", () => {
    const hex = "#[0-9a-f]{6}";
    const color = new RegExp(
      `^(?:${hex}|light-dark\\( ?${hex}, ${hex} ?\\))$`,
      "i",
    );
    for (const t of palette.filter(
      (t) => t.name.startsWith("--gh-") && t.name !== "--gh-mono",
    ))
      assert.match(t.value, color, t.name);
  });
});

describe("どの画面の CSS も、色を直に書かず、tokens.css の役割の名前を使う（docs/design/design-system.md）", () => {
  it("見張る CSS を集められる", () => {
    assert.ok(cssFiles.length > 30);
    for (const f of [
      "ui-kit/components/glass/glass.css",
      "ui/gui/src/ui/main-window/sidebar/sidebar.css",
      "apps/browser/ui/browser.css",
      "ui/gui/src/panes/pane.css",
    ])
      assert.ok(cssFiles.includes(f), f);
  });

  it("直に書いた色を見つける", () => {
    assert.deepEqual(
      rawColors(
        "/* #fff */ #id { color: #FFF; background: url(a.png) rgb(0 0 0 / 5%); border-color: white; outline-color: transparent; fill: oklch(from var(--a) 0.4 c h) }",
      ),
      ["color: #FFF", "background: rgb(", "border-color: white"],
    );
    assert.deepEqual(
      rawColors(".a { color: var(--gh-green); white-space: nowrap; }"),
      [],
    );
  });

  for (const file of cssFiles) {
    it(`${file} は、色を直に書かない`, () => {
      assert.deepEqual(rawColors(readRoot(file)), []);
    });

    it(`${file} は、パレット（--gh-*）を直に読まない`, () => {
      assert.deepEqual(
        usedVars(code(readRoot(file))).filter((v) => v.startsWith("--gh-")),
        [],
      );
    });
  }

  it("部品の style 属性にも、色を直に書かない", () => {
    for (const file of tsxFiles)
      for (const m of readRoot(file).matchAll(/style=\{\{([\s\S]*?)\}\}/g))
        assert.equal(m[1]!.match(RAW_COLOR), null, file);
  });

  it("CSS が読む名前は、tokens.css・ほかの CSS・部品のどこかで決めている（消した名前を読み続けない）", () => {
    const names = new Set(defined);
    for (const f of cssFiles)
      for (const m of code(readRoot(f)).matchAll(/(--[\w-]+)\s*:/g))
        names.add(m[1]!);
    for (const f of [
      ...tsxFiles,
      ...globSync(["ui-kit/**/*.ts", "ui/gui/src/**/*.ts", "apps/**/*.ts"], {
        cwd: root,
      }),
    ])
      for (const m of readRoot(f).matchAll(/["'`](--[\w-]+)/g))
        names.add(m[1]!);
    for (const f of cssFiles)
      for (const v of usedVars(code(readRoot(f))))
        // editor の色は、shj のテーマから起動のときに入れる（apps/editor/ui/gui/frontend/ui）
        assert.ok(names.has(v) || v.startsWith("--ed-"), `${f} の ${v}`);
  });
});

describe("リキッドグラスの面は、ui-kit/components/glass/glass.css だけが描く", () => {
  const glass = "ui-kit/components/glass/glass.css";
  const others = cssFiles.filter((f) => f !== glass);

  it("ほかの CSS は、後ろをぼかさず、面の色・縁の光・影を使わない（要素に glass() を付けて、面にする）", () => {
    for (const f of others) {
      const css = code(readRoot(f));
      assert.doesNotMatch(css, /backdrop-filter/, f);
      assert.doesNotMatch(
        css,
        /var\(--glass-(?:face|veil[\w-]*|edge[\w-]*|float-face|float-blur)\)|var\(--shadow-glass(?:-float)?\)/,
        f,
      );
    }
  });

  it("Dialog・メニュー・案内・知らせ・トースト・サイドバー・Pane の帯は、面の部品を使う", () => {
    for (const f of [
      "ui-kit/components/card/Card.tsx",
      "ui/gui/src/ui/modules/pane-head/PaneHead.tsx",
      "ui/gui/src/ui/modules/window-ground/WindowGround.tsx",
      "ui-kit/components/popup-menu/PopupMenu.tsx",
      "ui/gui/src/ui/main-window/commands/LeaderMenu.tsx",
      "ui/gui/src/ui/main-window/ResizeBar.tsx",
      "ui/gui/src/ui/main-window/notifications/Notices.tsx",
      "ui/gui/src/ui/main-window/notifications/UpdateBar.tsx",
      "ui/gui/src/ui/main-window/notifications/CopiedToast.tsx",
      "ui/gui/src/ui/main-window/notifications/ScaleToast.tsx",
      "ui/gui/src/ui/main-window/sidebar/Sidebar.tsx",
      "ui/gui/src/ui/detached-window/DetachedLeaderMenu.tsx",
      "ui/gui/src/ui/utilities/clipboard/page.tsx",
      "apps/browser/ui/FindBar.tsx",
    ])
      assert.match(readRoot(f), /\bglass\(|<Glass\b/, f);
  });

  it("カードの枠（class の card）は、いつも面の部品と一緒に使う", () => {
    for (const f of tsxFiles)
      for (const m of readRoot(f).matchAll(
        /<\w+(?:(?!\/?>)[\s\S])*?class="card[ "](?:(?!\/?>)[\s\S])*?>/g,
      ))
        assert.match(m[0], /^<Glass\b|\{\.\.\.glass\(/, `${f}: ${m[0]}`);
  });
});
