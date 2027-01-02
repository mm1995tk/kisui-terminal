// 画面の字の決まり。
import { assert, expect, it } from "vitest";

import { MONO_FONT_FAMILY } from "#support/ui/styles/mono_font.ts";
import { read } from "./files.ts";

it("字の土台は、どの Window の画面も読む index.tsx が読む（1 つの画面の CSS に置くと、ほかの Window の字が明朝系になる）", () => {
  expect(read("support/ui/styles/base.css")).toMatch(
    /body \{\n\s*font: .*var\(--font-ui\);/,
  );
  expect(read("app/desktop/src/index.tsx")).toMatch(
    /import "#support\/ui\/styles\/base\.css";/,
  );
});

// ターミナルの字の並び（MONO_FONT_FAMILY）と画面の等幅の字（theme.css の --gh-mono）がずれると、
// ターミナルで出る Nerd Font の字が、クリップボードの履歴などで豆腐になる。
it("theme.css の --gh-mono は MONO_FONT_FAMILY と同じ並び", () => {
  const css = /--gh-mono:\s*([^;]+);/.exec(read("support/ui/styles/theme.css"));
  assert(css, "theme.css に --gh-mono が無い");
  const names = (list: string) =>
    list.split(",").map((f) => f.trim().replace(/^["']|["']$/g, ""));
  expect(names(css[1]!)).toStrictEqual(names(MONO_FONT_FAMILY));
  // Symbols Nerd Font Mono が JetBrains Mono のすぐ次に無いと、私用領域の字（プロンプトの U+E0A0 など）が OS の代わりの字で出て豆腐になる
  expect(names(MONO_FONT_FAMILY).slice(0, 2)).toStrictEqual([
    "JetBrains Mono",
    "Symbols Nerd Font Mono",
  ]);
});
