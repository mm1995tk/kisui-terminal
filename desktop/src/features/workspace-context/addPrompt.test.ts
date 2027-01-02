// `kisui workspace context add` の頼みを人に聞く列（addPrompt.ts）：1 つずつ順に出し、待っている数を数え、答えを覚えない。
// 出したばかりの頼みを許す答えは効かない（allowDelay.ts）。
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { ALLOW_DELAY_MS } from "../allowDelay.ts";
import { createContextAddPrompts, type ContextAddAsk } from "./addPrompt.ts";

const ask = (path: string): ContextAddAsk => ({
  machine: "dev",
  tab: "api",
  workspace: "w",
  item: { kind: "path", title: "", machine: "dev", path },
});

/** 出している頼みを、許せるようになるまで待つ。 */
const settle = () => vi.advanceTimersByTime(ALLOW_DELAY_MS);

describe("Workspace context に足す頼みの列", () => {
  beforeEach(() =>
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
  );
  afterEach(() => vi.useRealTimers());

  it("重なったら 1 つずつ順に出し、後ろで待っている数を数える", async () => {
    const p = createContextAddPrompts();
    expect(p.current()).toBeUndefined();
    expect(p.waiting()).toBe(0);
    const a = p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    const c = p.ask(ask("/c"));
    expect(p.current()?.item).toStrictEqual(ask("/a").item);
    expect(p.waiting()).toBe(2);
    settle();
    p.current()?.resolve(true);
    expect(await a.allowed).toBe(true);
    expect(p.current()?.item).toStrictEqual(ask("/b").item);
    expect(p.waiting()).toBe(1);
    p.current()?.resolve(false);
    expect(await b.allowed).toBe(false);
    expect(p.waiting()).toBe(0);
    c.cancel();
    expect(await c.allowed).toBe(false);
    expect(p.current()).toBeUndefined();
  });

  it("答えを覚えない（同じ頼みも、毎回聞く）", async () => {
    const p = createContextAddPrompts();
    const first = p.ask(ask("/a"));
    settle();
    p.current()?.resolve(true);
    await first.allowed;
    const again = p.ask(ask("/a"));
    expect(p.current()?.item).toStrictEqual(ask("/a").item);
    p.current()?.resolve(false);
    expect(await again.allowed).toBe(false);
  });

  it("待っている途中の頼みを取り下げると、列から外れ、今出しているものは変わらない", async () => {
    const p = createContextAddPrompts();
    p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    b.cancel();
    expect(await b.allowed).toBe(false);
    expect(p.current()?.item).toStrictEqual(ask("/a").item);
    expect(p.waiting()).toBe(0);
  });

  it("出したばかりの頼みを許す答えは効かず、少したつと効く", async () => {
    const p = createContextAddPrompts();
    const a = p.ask(ask("/a"));
    expect(p.canAllow()).toBe(false);
    p.current()?.resolve(true);
    expect(p.current()?.item).toStrictEqual(ask("/a").item);
    vi.advanceTimersByTime(ALLOW_DELAY_MS - 1);
    p.current()?.resolve(true);
    expect(p.canAllow()).toBe(false);
    expect(p.current()?.item).toStrictEqual(ask("/a").item);
    vi.advanceTimersByTime(1);
    expect(p.canAllow()).toBe(true);
    p.current()?.resolve(true);
    expect(await a.allowed).toBe(true);
  });

  it("出しているものが取り下げで替わった直後は、次の頼みを許す答えが効かない", async () => {
    const p = createContextAddPrompts();
    const a = p.ask(ask("/a"));
    const b = p.ask(ask("/b"));
    settle();
    expect(p.canAllow()).toBe(true);
    a.cancel();
    expect(await a.allowed).toBe(false);
    // 人が /a を見て押した許すが、替わったばかりの /b に届いても効かない
    const shown = p.current();
    expect(shown?.item).toStrictEqual(ask("/b").item);
    expect(p.canAllow()).toBe(false);
    shown?.resolve(true);
    expect(p.current()).toBe(shown);
    // 断る答えは、すぐに効く
    shown?.resolve(false);
    expect(await b.allowed).toBe(false);
  });

  it("答えて次が出た直後も、次の頼みを許す答えは効かない", async () => {
    const p = createContextAddPrompts();
    const a = p.ask(ask("/a"));
    p.ask(ask("/b"));
    settle();
    p.current()?.resolve(true);
    expect(await a.allowed).toBe(true);
    p.current()?.resolve(true);
    expect(p.current()?.item).toStrictEqual(ask("/b").item);
    settle();
    expect(p.canAllow()).toBe(true);
  });
});
