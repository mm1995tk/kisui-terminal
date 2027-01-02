import { describe, expect, it } from "vitest";

import { SelectionCopy } from "./selectionCopy.ts";

describe("SelectionCopy", () => {
  it("押している間に選択が変わったら、離したときにコピーする", () => {
    const s = new SelectionCopy();
    s.press();
    s.selectionChanged();
    expect(s.release()).toBe(true);
  });

  it("クリックだけ（選択が変わらない）ならコピーしない", () => {
    const s = new SelectionCopy();
    s.press();
    expect(s.release()).toBe(false);
  });

  it("押していないときの選択の変化と離しはコピーしない", () => {
    const s = new SelectionCopy();
    s.selectionChanged();
    expect(s.release()).toBe(false);
  });

  it("前の選択の変化を引きずらない", () => {
    const s = new SelectionCopy();
    s.press();
    s.selectionChanged();
    s.release();
    s.press();
    expect(s.release()).toBe(false);
  });
});
