// Enter と Esc は、かな漢字変換の確定と取り消しにも使うキー。これを見るファイルは、変換のキーを ui-kit/ime.ts の
// isComposingKey で除く。除き忘れると、変換を確定する Enter で送信やダイアログの決定が動く（#172・#298）。
// 「このキーを見るなら、この関数も呼ぶ」は oxlint の規則で書けないので、ここで確かめる。
// isComposing・keyCode を直に読まないことは、oxlint.config.ts が確かめる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { files, read } from "./files.ts";

/** Enter・Esc を見ているのに、isComposingKey を呼ばない */
const forgets = (src: string): boolean =>
  /\.key\s*[!=]==?\s*"(Enter|Escape)"|case\s+"(Enter|Escape)":/.test(src) &&
  !/\bisComposingKey\(/.test(src);

describe("Enter・Esc を見るファイル", () => {
  it("isComposingKey を呼ばないものを見つける", () => {
    assert.equal(forgets(`if (e.key === "Enter") submit();`), true);
    assert.equal(forgets(`switch (e.key) { case "Escape": close(); }`), true);
    assert.equal(
      forgets(`if (isComposingKey(e)) return; if (e.key === "Enter") go();`),
      false,
    );
  });

  it("isComposingKey で変換のキーを除く", () => {
    assert.deepEqual(
      [...files("ts"), ...files("tsx")]
        .filter((f) => !/\.test\.tsx?$/.test(f) && f !== "ui-kit/ime.ts")
        .filter((f) => forgets(read(f))),
      [],
    );
  });
});
