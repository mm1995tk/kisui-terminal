import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { requestOf } from "./keys.ts";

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
