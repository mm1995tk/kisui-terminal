import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { currentTabKind } from "./tabWindow.ts";

describe("currentTabKind（今出しているタブの種類）", () => {
  const focus = { target: "pc", id: "w1" };

  it("ターミナルのタブだけを出していれば terminal", () => {
    assert.equal(currentTabKind({ page: undefined, focus }), "terminal");
  });

  it("ページのタブを出している間は、裏にターミナルのタブがあっても、ページのタブの種類", () => {
    for (const page of ["browser", "db", "empty"] as const) {
      assert.equal(currentTabKind({ page, focus }), page);
      assert.equal(currentTabKind({ page, focus: null }), page);
    }
  });

  it("タブを出していなければ undefined", () => {
    assert.equal(currentTabKind({ page: undefined, focus: null }), undefined);
  });
});
