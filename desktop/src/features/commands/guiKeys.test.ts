import { describe, expect, it } from "vitest";

import { closeTarget, isFocusLost, isMac } from "./guiKeys.ts";

describe("isFocusLost", () => {
  it("body・html・null は、どこにも向いていない", () => {
    const doc = { body: {}, documentElement: {} } as unknown as Document;
    expect(isFocusLost(doc.body, doc)).toBe(true);
    expect(isFocusLost(doc.documentElement, doc)).toBe(true);
    expect(isFocusLost(null, doc)).toBe(true);
    expect(isFocusLost({}, doc)).toBe(false);
  });
});

describe("closeTarget", () => {
  const doc = { body: {}, documentElement: {} } as unknown as Document;
  const inside = {};
  const card = { contains: (n: unknown) => n === inside };
  it("ターミナルの欄の中（PDF の iframe を含む）とどこにも向いていないときは、欄", () => {
    expect(closeTarget(inside, card, true, doc)).toBe("pane");
    expect(closeTarget(doc.body, card, true, doc)).toBe("pane");
    expect(closeTarget(null, null, true, doc)).toBe("pane");
  });
  it("欄の外（サイドバー・入力欄など）や、欄が無いときは、Dialog", () => {
    expect(closeTarget({}, card, true, doc)).toBe("window");
    expect(closeTarget({}, null, true, doc)).toBe("window");
  });
  it("欄を持つ画面が無いときは、どこにも向いていなくても Dialog", () => {
    expect(closeTarget(doc.body, card, false, doc)).toBe("window");
    expect(closeTarget(inside, card, false, doc)).toBe("window");
  });
});

describe("isMac", () => {
  it("macOS だけ true", () => {
    expect(isMac("MacIntel")).toBe(true);
    expect(isMac("Linux x86_64")).toBe(false);
    expect(isMac("Win32")).toBe(false);
  });
});
