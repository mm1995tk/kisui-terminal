import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { appFiles } from "#apps/testFiles.ts";
import { kitFiles } from "./testFiles.ts";
import { isComposingKey } from "./ime.ts";

describe("isComposingKey", () => {
  it("変換中のキー（isComposing）は変換のキー", () => {
    assert.equal(isComposingKey({ key: "Enter", isComposing: true }), true);
    assert.equal(isComposingKey({ key: "Escape", isComposing: true }), true);
    assert.equal(isComposingKey({ key: "a", isComposing: true }), true);
  });

  it("compositionend の後に keyCode 229 で来る、変換を確定する Enter も変換のキー（macOS の WKWebView）", () => {
    assert.equal(
      isComposingKey({ key: "Enter", isComposing: false, keyCode: 229 }),
      true,
    );
    assert.equal(isComposingKey({ key: "Enter", keyCode: 229 }), true);
  });

  it("key が Process のキーも変換のキー", () => {
    assert.equal(isComposingKey({ key: "Process", keyCode: 13 }), true);
    assert.equal(isComposingKey({ key: "Process" }), true);
  });

  it("変換をしていない Enter・Esc・字は変換のキーではない", () => {
    assert.equal(isComposingKey({ key: "Enter" }), false);
    assert.equal(isComposingKey({ key: "Enter", keyCode: 13 }), false);
    assert.equal(
      isComposingKey({ key: "Escape", isComposing: false, keyCode: 27 }),
      false,
    );
    assert.equal(isComposingKey({ key: "a", keyCode: 65 }), false);
  });
});

// 入力欄やキーの判定を足した人が、変換のキーを isComposing だけで見分けて、同じ不具合（#172・#298）を繰り返さないための見張り。
describe("ui/gui/src と ui-kit/ と apps/ のキーの判定は isComposingKey を使う", () => {
  const root = new URL("../ui/gui/src/", import.meta.url);
  const files = readdirSync(root, { recursive: true, encoding: "utf8" })
    .filter((f) => /\.tsx?$/.test(f) && !/\.test\.tsx?$/.test(f))
    .sort()
    .map((f): [string, URL] => [f, new URL(f, root)]);
  const shared = [...kitFiles(/\.tsx?$/), ...appFiles(/\.tsx?$/)]
    .filter(([f]) => !/\.test\.tsx?$/.test(f))
    .filter(([f]) => f !== "ui-kit/ime.ts");

  it("ui/gui/src と ui-kit/ と apps/ の .ts・.tsx を読んでいる", () => {
    const names = [...files, ...shared].map(([f]) => f);
    assert.ok(names.includes("ui/main-window/page.tsx"));
    assert.ok(names.includes("features/commands/commands.ts"));
    assert.ok(names.includes("ui-kit/components/confirm/confirmKey.ts"));
    assert.ok(names.includes("apps/db/ui/DbConnectionPicker.tsx"));
  });

  for (const [file, url] of [...files, ...shared]) {
    const src = readFileSync(url, "utf8");

    it(`${file} は isComposing・keyCode を直に読まない（ime.ts の isComposingKey を使う）`, () => {
      const reads = src
        .split("\n")
        .filter((l) => /\.(isComposing|keyCode)\b/.test(l));
      assert.deepEqual(reads, []);
    });

    // Enter・Esc は、変換の確定・取り消しにも使うキー。これを見るファイルは、変換のキーを isComposingKey で除く
    if (
      /\.key\s*[!=]==?\s*"(Enter|Escape)"|case\s+"(Enter|Escape)":/.test(src)
    ) {
      it(`${file} は Enter・Esc を見るので、isComposingKey で変換のキーを除く`, () => {
        assert.match(src, /\bisComposingKey\(/);
      });
    }
  }
});
