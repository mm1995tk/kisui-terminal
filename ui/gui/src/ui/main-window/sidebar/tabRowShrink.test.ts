// サイドバーを狭くしても、タブの行の 1 行目（名前・印・マシンの札）が、右に重ねて置く鉛筆と ✕ に潜らないこと。
// DOM を立てるテストの道具は無いので、CSS の文面で確かめる。見た目は TabRow.stories.tsx で見る。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

const css = readFileSync(new URL("./sidebar.css", import.meta.url), "utf8")
  // コメントは見ない
  .replace(/\/\*[\s\S]*?\*\//g, "");

/** セレクタが selector を含む規則の中身を、全部つなげたもの */
function rules(selector: string): string {
  const out = [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)]
    .filter((m) => m[1]!.split(",").some((s) => s.trim() === selector))
    .map((m) => m[2]!);
  assert.notEqual(out.length, 0, `${selector} の規則が無い`);
  return out.join("\n");
}

describe("狭いサイドバーのタブの行", () => {
  it("マシンの札と、題の前の札は、縮んで字を切る（縮まないと、鉛筆と ✕ に重なる）", () => {
    for (const s of [
      ".tab-machine",
      ".tab-incognito",
      ".tab-detached",
      ".tab-proxied",
    ]) {
      const r = rules(s);
      assert.doesNotMatch(r, /flex: none/, s);
      assert.match(r, /flex: 0 \d+ auto/, s);
      assert.match(r, /overflow: hidden/, s);
    }
  });

  it("縮めても入りきらない分は、鉛筆と ✕ の手前で切る（右を余白 padding で空けると、その中には切らずに描かれる）", () => {
    assert.match(rules(".tab-l1"), /margin-right: 46px/);
    assert.match(rules("button.tab-main > .tab-l1"), /overflow-x: clip/);
  });
});
