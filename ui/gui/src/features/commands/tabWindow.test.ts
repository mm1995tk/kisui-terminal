import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { tabKindOf } from "./tabWindow.ts";

describe("tabKindOf（出している中身の、タブの種類）", () => {
  it("ターミナルのタブは terminal", () => {
    assert.equal(
      tabKindOf({ kind: "term", target: "pc", ws: "w1", title: "" }),
      "terminal",
    );
  });

  it("ページのタブは、そのページの種類", () => {
    assert.equal(tabKindOf({ kind: "browser", id: "b1" }), "browser");
    assert.equal(
      tabKindOf({ kind: "db", id: "d1", target: "pc", connection: "main" }),
      "db",
    );
    assert.equal(tabKindOf({ kind: "empty", id: "e1", target: "pc" }), "empty");
  });

  it("何も出していなければ undefined", () => {
    assert.equal(tabKindOf(undefined), undefined);
  });
});
