import { describe, expect, it } from "vitest";

import { requestOf } from "./keys.ts";

describe("Detached Window のコマンドを、Main Window への頼みにする（#614）", () => {
  it("タブを戻す・切り替える・作る", () => {
    expect(requestOf({ id: "tab.detach" })).toBe("attach");
    expect(requestOf({ id: "workspace.switch" })).toBe("workspace");
    expect(requestOf({ id: "workspace.switch", arg: "tab" })).toBe("tab");
    expect(requestOf({ id: "tab.create" })).toBe("newTab");
  });

  it("この Window でする操作や、ほかのコマンドは頼まない", () => {
    expect(requestOf({ id: "tab.panes" })).toBeUndefined();
    expect(requestOf({ id: "pane.close" })).toBeUndefined();
  });
});
