import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { requestOf } from "./keys.ts";
import { pickControl } from "./tabControl.ts";

describe("Detached Window のコマンドを、Main Window への頼みにする（#614）", () => {
  it("タブを戻す・切り替える・作る", () => {
    assert.equal(requestOf({ id: "tab.detach" }), "attach");
    assert.equal(requestOf({ id: "workspace.switch" }), "workspace");
    assert.equal(requestOf({ id: "workspace.switch", arg: "tab" }), "tab");
    assert.equal(
      requestOf({ id: "workspace.switch", arg: "newTab" }),
      "newTab",
    );
  });

  it("この Window でする操作や、ほかのコマンドは頼まない", () => {
    assert.equal(requestOf({ id: "tab.window" }), undefined);
    assert.equal(requestOf({ id: "pane.close" }), undefined);
  });
});

describe("Window のタブの中身から、キーの処理が使うものを選ぶ", () => {
  const open = () => {};
  const term = { openWindow: open, resizing: () => false };
  const page = { refocus: open };

  it("Terminal tab を持つ Window では、Database tab の部品が何も登録しなくても、ペインの Dialog（リーダーの a）がある", () => {
    const c = pickControl({ term, db: undefined, page: undefined });
    assert.equal(c, term);
    assert.ok(c?.openWindow);
  });

  it("Browser tab のページだけを持つ Window では、ページにキーを戻すものが選ばれる", () => {
    assert.equal(pickControl({ page }), page);
  });

  it("何も持っていない Window では、選ばれない", () => {
    assert.equal(pickControl({}), undefined);
  });
});
