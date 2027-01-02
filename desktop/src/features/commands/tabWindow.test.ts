import { describe, expect, it } from "vitest";

import { tabKindOf } from "./tabWindow.ts";

describe("tabKindOf（出している中身の、タブの種類）", () => {
  it("ターミナルのタブは terminal", () => {
    expect(tabKindOf({ kind: "term", target: "pc", ws: "w1", title: "" })).toBe(
      "terminal",
    );
  });

  it("ページのタブは、そのページの種類", () => {
    expect(tabKindOf({ kind: "browser", id: "b1" })).toBe("browser");
    expect(
      tabKindOf({ kind: "db", id: "d1", target: "pc", connection: "main" }),
    ).toBe("db");
    expect(tabKindOf({ kind: "empty", id: "e1", target: "pc" })).toBe("empty");
  });

  it("何も出していなければ undefined", () => {
    expect(tabKindOf(undefined)).toBeUndefined();
  });
});
