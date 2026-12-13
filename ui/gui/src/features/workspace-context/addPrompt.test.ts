// `kisui workspace context add` の頼みを人に聞く列（addPrompt.ts）：1 つずつ順に出し、待っている数を数え、答えを覚えない。
// 出したばかりの頼みを許す答えは効かない（allowDelay.ts）。
import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it, mock } from "node:test";

import { ALLOW_DELAY_MS } from "../allowDelay.ts";
import { createContextAddPrompts, type ContextAddAsk } from "./addPrompt.ts";

const ask = (path: string): ContextAddAsk => ({
  machine: "dev",
  tab: "api",
  workspace: "w",
  item: { kind: "path", title: "", machine: "dev", path },
});

/** 出している頼みを、許せるようになるまで待つ。 */
const settle = () => mock.timers.tick(ALLOW_DELAY_MS);

describe("Workspace context に足す頼みの列", () => {
  beforeEach(() => mock.timers.enable({ apis: ["setTimeout"] }));
  afterEach(() => mock.timers.reset());

  it("重なったら 1 つずつ順に出し、後ろで待っている数を数える", async () => {
    const p = createContextAddPrompts();
    assert.equal(p.current(), undefined);
    assert.equal(p.waiting(), 0);
    const a = p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    const c = p.ask(ask("/c"));
    assert.deepEqual(p.current()?.item, ask("/a").item);
    assert.equal(p.waiting(), 2);
    settle();
    p.current()?.resolve(true);
    assert.equal(await a.allowed, true);
    assert.deepEqual(p.current()?.item, ask("/b").item);
    assert.equal(p.waiting(), 1);
    p.current()?.resolve(false);
    assert.equal(await b.allowed, false);
    assert.equal(p.waiting(), 0);
    c.cancel();
    assert.equal(await c.allowed, false);
    assert.equal(p.current(), undefined);
  });

  it("答えを覚えない（同じ頼みも、毎回聞く）", async () => {
    const p = createContextAddPrompts();
    const first = p.ask(ask("/a"));
    settle();
    p.current()?.resolve(true);
    await first.allowed;
    const again = p.ask(ask("/a"));
    assert.deepEqual(p.current()?.item, ask("/a").item);
    p.current()?.resolve(false);
    assert.equal(await again.allowed, false);
  });

  it("待っている途中の頼みを取り下げると、列から外れ、今出しているものは変わらない", async () => {
    const p = createContextAddPrompts();
    p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    b.cancel();
    assert.equal(await b.allowed, false);
    assert.deepEqual(p.current()?.item, ask("/a").item);
    assert.equal(p.waiting(), 0);
  });

  it("出したばかりの頼みを許す答えは効かず、少したつと効く", async () => {
    const p = createContextAddPrompts();
    const a = p.ask(ask("/a"));
    assert.equal(p.canAllow(), false);
    p.current()?.resolve(true);
    assert.deepEqual(p.current()?.item, ask("/a").item);
    mock.timers.tick(ALLOW_DELAY_MS - 1);
    p.current()?.resolve(true);
    assert.equal(p.canAllow(), false);
    assert.deepEqual(p.current()?.item, ask("/a").item);
    mock.timers.tick(1);
    assert.equal(p.canAllow(), true);
    p.current()?.resolve(true);
    assert.equal(await a.allowed, true);
  });

  it("出しているものが取り下げで替わった直後は、次の頼みを許す答えが効かない", async () => {
    const p = createContextAddPrompts();
    const a = p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    settle();
    assert.equal(p.canAllow(), true);
    a.cancel();
    assert.equal(await a.allowed, false);
    // 人が /a を見て押した許すが、替わったばかりの /b に届いても効かない
    const shown = p.current();
    assert.deepEqual(shown?.item, ask("/b").item);
    assert.equal(p.canAllow(), false);
    shown?.resolve(true);
    assert.equal(p.current(), shown);
    // 断る答えは、すぐに効く
    shown?.resolve(false);
    assert.equal(await b.allowed, false);
  });

  it("答えて次が出た直後も、次の頼みを許す答えは効かない", async () => {
    const p = createContextAddPrompts();
    const a = p.ask(ask("/a"));
    p.ask(ask("/b"));
    settle();
    p.current()?.resolve(true);
    assert.equal(await a.allowed, true);
    p.current()?.resolve(true);
    assert.deepEqual(p.current()?.item, ask("/b").item);
    settle();
    assert.equal(p.canAllow(), true);
  });
});
