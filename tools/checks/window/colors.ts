// 画面の色の検査（#315。決まりは docs/design/design-system.md）。色を直に書くと、ライトとダークの片方で読めない色が出る。無い名前を読むと、
// 色も大きさも付かない。
import { describe, expect, it } from "vitest";

import { parseTokens, usedVars } from "#support/ui/styles/tokens.ts";
import { files, read } from "./files.ts";

/** 色と値を決める、2 つのファイル。ほかのどの CSS も、ここの名前を使う */
const DEFINES = ["support/ui/styles/theme.css", "support/ui/styles/tokens.css"];
const cssFiles = files("css").filter((f) => !DEFINES.includes(f));
const tsxFiles = files("tsx");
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

describe("画面の CSS は、色を直に書かず、tokens.css の役割の名前を使う", () => {
  it("CSS を集められる", () => {
    for (const f of [
      "support/ui/components/glass/glass.css",
      "app/desktop/src/views/main_window/sidebar/sidebar.css",
      "pane-apps/browser/ui/views/browser.css",
    ])
      expect(cssFiles.includes(f), f).toBeTruthy();
  });

  it("直に書いた色を見つける", () => {
    expect(
      rawColors(
        "/* #fff */ #id { color: #FFF; background: url(a.png) rgb(0 0 0 / 5%); border-color: white; outline-color: transparent; fill: oklch(from var(--a) 0.4 c h) }",
      ),
    ).toStrictEqual(["color: #FFF", "background: rgb(", "border-color: white"]);
    expect(
      rawColors(".a { color: var(--gh-green); white-space: nowrap; }"),
    ).toStrictEqual([]);
  });

  for (const file of cssFiles)
    it(`${file} は、色もパレット（--gh-*）も直に書かない`, () => {
      const css = read(file);
      expect(rawColors(css)).toStrictEqual([]);
      expect(
        usedVars(code(css)).filter((v) => v.startsWith("--gh-")),
      ).toStrictEqual([]);
    });

  it("部品の style 属性にも、色を直に書かない", () => {
    for (const file of tsxFiles)
      for (const m of read(file).matchAll(/style=\{\{([\s\S]*?)\}\}/g))
        expect(m[1]!.match(RAW_COLOR), file).toBeNull();
  });

  it("CSS が読む名前は、tokens.css・ほかの CSS・部品のどこかで決めている（消した名前を読み続けない）", () => {
    const names = new Set<string>();
    for (const f of [...DEFINES, ...cssFiles])
      for (const m of code(read(f)).matchAll(/(--[\w-]+)\s*:/g))
        names.add(m[1]!);
    expect(
      parseTokens(read(DEFINES[1]!)).every((t) => names.has(t.name)),
      "tokens.css の名前を読めていない",
    ).toBeTruthy();
    for (const f of [...tsxFiles, ...files("ts")])
      for (const m of read(f).matchAll(/["'`](--[\w-]+)/g)) names.add(m[1]!);
    for (const f of [...DEFINES, ...cssFiles])
      for (const v of usedVars(code(read(f))))
        // editor の色は、shj のテーマから起動のときに入れる（pane-apps/editor/gui/frontend/views）
        expect(
          names.has(v) || v.startsWith("--ed-"),
          `${f} の ${v}`,
        ).toBeTruthy();
  });
});
