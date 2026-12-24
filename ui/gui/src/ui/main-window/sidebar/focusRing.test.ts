// サイドバーの一覧（ファイルツリー・CHANGES・DB の木）は、キーのある行の枠を :focus で描く。
// shj の Space e・Space g c やリーダーは、行を focus() で選ぶだけ。マウスで何かを押した後だと、WebKit は
// それを focus-visible にしないので、:focus-visible で描くとキーの行き先が見えず、画面が固まったように見える。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

const files = [
  ["file-tree/tree.css", ".tree-row:focus {"],
  ["changes/changes.css", ".changes-row:focus {"],
  ["../../../../../../apps/db/ui/tree/DbTree.module.css", ".tree:focus {"],
] as const;

describe("サイドバーの一覧で、キーのある行の枠", () => {
  for (const [file, rule] of files) {
    it(`${file} は :focus で枠を描き、:focus-visible を使わない`, () => {
      const css = readFileSync(new URL(file, import.meta.url), "utf8");
      assert.ok(css.includes(rule), `${rule} が無い`);
      const visible = rule.replace(":focus {", ":focus-visible");
      assert.ok(!css.includes(visible), `${visible} が残っている`);
    });
  }
});
