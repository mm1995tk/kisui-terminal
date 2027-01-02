import { describe, expect, it } from "vitest";

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { refocusAfterGone } from "./goneTabFocus.ts";

const f = (id: string) => ({ target: "local", id: id as WorkspaceId });
const gone = () => false;
const there = () => true;

describe("refocusAfterGone", () => {
  it("今のタブがマシンで閉じられ、キーがターミナルの欄にあったら、向け直す（Ctrl+D でシェルを終えた）", () => {
    expect(refocusAfterGone(f("a"), f("b"), gone, "terminal")).toBe(true);
  });
  it("ターミナルのタブが無くなった（ブラウザのタブ・空の画面を出す）ときも、向け直す", () => {
    expect(refocusAfterGone(f("a"), null, gone, "terminal")).toBe(true);
  });
  it("前のタブがまだあれば（ユーザーが移った）、向け直さない", () => {
    expect(refocusAfterGone(f("a"), f("b"), there, "terminal")).toBe(false);
  });
  it("キーが Dialog・サイドバー・ブラウザのタブの URL 欄やページにあれば、横取りしない", () => {
    expect(refocusAfterGone(f("a"), f("b"), gone, "other")).toBe(false);
  });
  it("フォーカスが変わっていない・前が無ければ、何もしない", () => {
    expect(refocusAfterGone(f("a"), f("a"), gone, "terminal")).toBe(false);
    expect(refocusAfterGone(undefined, f("a"), gone, "terminal")).toBe(false);
    expect(refocusAfterGone(null, f("a"), gone, "terminal")).toBe(false);
  });
});
