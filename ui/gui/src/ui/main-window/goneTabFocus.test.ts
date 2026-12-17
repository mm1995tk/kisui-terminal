import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { refocusAfterGone } from "./goneTabFocus.ts";

const f = (id: string) => ({ target: "local", id: id as WorkspaceId });
const gone = () => false;
const there = () => true;

describe("refocusAfterGone", () => {
  it("今のタブがマシンで閉じられ、キーが body に落ちたら、向け直す（Ctrl+D でシェルを終えた）", () => {
    assert.equal(refocusAfterGone(f("a"), f("b"), gone, "body"), true);
  });
  it("消える欄がまだキーを持っていても、向け直す", () => {
    assert.equal(refocusAfterGone(f("a"), f("b"), gone, "main"), true);
  });
  it("ターミナルのタブが無くなった（ブラウザのタブ・空の画面を出す）ときも、向け直す", () => {
    assert.equal(refocusAfterGone(f("a"), null, gone, "body"), true);
  });
  it("前のタブがまだあれば（ユーザーが移った）、向け直さない", () => {
    assert.equal(refocusAfterGone(f("a"), f("b"), there, "body"), false);
  });
  it("キーが Dialog やファイルツリーにあれば、横取りしない", () => {
    assert.equal(refocusAfterGone(f("a"), f("b"), gone, "other"), false);
  });
  it("フォーカスが変わっていない・前が無ければ、何もしない", () => {
    assert.equal(refocusAfterGone(f("a"), f("a"), gone, "body"), false);
    assert.equal(refocusAfterGone(undefined, f("a"), gone, "body"), false);
    assert.equal(refocusAfterGone(null, f("a"), gone, "body"), false);
  });
});
