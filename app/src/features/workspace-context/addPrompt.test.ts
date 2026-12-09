// `kisui workspace context add` の頼みを人に聞く列（addPrompt.ts）：1 つずつ順に出し、待っている数を数え、答えを覚えない。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { createContextAddPrompts, type ContextAddAsk } from "./addPrompt.ts";

const ask = (path: string): ContextAddAsk => ({
  machine: "dev",
  tab: "api",
  workspace: "w",
  item: { kind: "path", title: "", machine: "dev", path },
});

describe("Workspace context に足す頼みの列", () => {
  it("重なったら 1 つずつ順に出し、後ろで待っている数を数える", async () => {
    const p = createContextAddPrompts();
    assert.equal(p.current(), undefined);
    assert.equal(p.waiting(), 0);
    const a = p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    const c = p.ask(ask("/c"));
    assert.deepEqual(p.current()?.item, ask("/a").item);
    assert.equal(p.waiting(), 2);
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
});
