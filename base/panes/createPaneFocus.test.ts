import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { afterEach, beforeEach, describe, it } from "node:test";

import type { PaneContent } from "./app.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { batch, createRoot, createSignal } = await import("solid-js");
const { createPaneFocus, returnKeys } = await import("./createPaneFocus.ts");

const pane = (id: string): PaneContent => ({ id, render: () => null });

/** 要素の代わり（キーを外せる）。 */
class El {
  readonly name: string;
  constructor(name: string) {
    this.name = name;
  }
  blur() {
    if (page.activeElement === this) page.activeElement = body;
  }
}

/** 画面の代わり。キーのある所は activeElement で、並びの中の要素は inGrid。 */
const body = { name: "body" };
const page = { body, activeElement: undefined as unknown };
const inGrid = new Set<unknown>();
const frames: (() => void)[] = [];

beforeEach(() => {
  Object.assign(globalThis, {
    document: page,
    HTMLElement: El,
    requestAnimationFrame: (f: () => void) => frames.push(f),
  });
  inGrid.clear();
  frames.length = 0;
});
afterEach(() => {
  for (const k of ["document", "HTMLElement", "requestAnimationFrame"])
    delete (globalThis as Record<string, unknown>)[k];
});

/** 向け直すのを待つ。 */
const settle = () => new Promise((r) => setTimeout(r));

/** 並び ps を出し、キーを active の Pane に置く。 */
function setup(ps: PaneContent[], active: string) {
  const got: string[] = [];
  const [tab, setTab] = createSignal({ ps, active });
  const { focus, dispose } = createRoot((dispose) => ({
    dispose,
    focus: createPaneFocus({
      grid: () =>
        ({ contains: (e: unknown) => inGrid.has(e) }) as unknown as HTMLElement,
      panes: () => tab().ps,
      active: () => tab().active,
    }),
  }));
  const put = (p: PaneContent) => {
    const el = new El(p.id);
    inGrid.add(el);
    focus.register(p, () => {
      got.push(p.id);
      page.activeElement = el;
      focus.on.focusIn();
    });
  };
  ps.forEach(put);
  focus.focusActive();
  got.length = 0;
  return {
    focus,
    dispose,
    put,
    /** Dialog を開き、中で並びを変えてから閉じる。閉じた Dialog が、開く前の所に戻さなかったら真 */
    async dialog(change: () => Promise<unknown>) {
      const from = page.activeElement;
      page.activeElement = { name: "dialog" };
      focus.on.focusOut({
        relatedTarget: page.activeElement,
      } as unknown as FocusEvent);
      await change();
      got.length = 0;
      const taken = returnKeys(from as Element);
      page.activeElement = taken ? body : from;
      await settle();
      return taken;
    },
    /** 並びを変え、向け直した Pane の id を返す。キーは、変わったときに at にある */
    async show(next: PaneContent[], to: string, at?: unknown) {
      next.filter((p) => !tab().ps.includes(p)).forEach(put);
      if (at) page.activeElement = at;
      batch(() => setTab({ ps: next, active: to }));
      await Promise.resolve();
      return got.splice(0);
    },
  };
}

describe("createPaneFocus", () => {
  const [t1, t2, x1] = [pane("t1"), pane("t2"), pane("x1")];

  it("キーのある Pane が消えたら、今の Pane に向ける", async () => {
    const s = setup([t1, x1], "t1");
    assert.deepEqual(await s.show([x1], "x1", body), ["x1"]);
    s.dispose();
  });

  it("消えると同時に代わりの Pane が入っても（数が同じでも）、その Pane に向ける", async () => {
    const s = setup([t1, x1], "t1");
    assert.deepEqual(await s.show([t2, x1], "t2", body), ["t2"]);
    s.dispose();
    // 前の Pane が、新しい Pane が描けるまで残っていて、キーもそこにある
    const held = setup([t1, x1], "t1");
    assert.deepEqual(await held.show([t2, x1], "t2"), ["t2"]);
    held.dispose();
  });

  it("足したばかりで、まだキーを受けない Pane には、2 フレーム後にもう一度向ける", async () => {
    const s = setup([t1, x1], "t1");
    const show = async (at: unknown) => {
      const late = pane("t2");
      const shown = s.show([late, x1], "t2", body);
      s.focus.register(late, () => {}); // まだ開いていない
      assert.deepEqual(await shown, []);
      s.put(late);
      page.activeElement = at;
      while (frames.length > 0) frames.shift()!();
      const el = page.activeElement;
      await s.show([t1, x1], "t1", body);
      return el;
    };
    assert.equal(((await show(body)) as El).name, "t2");
    const dialog = { name: "dialog" }; // 待つ間に人が移った
    assert.equal(await show(dialog), dialog);
    s.dispose();
  });

  it("消した Pane が、キーを向ける Pane として戻ってきたら、その Pane に向ける", async () => {
    const s = setup([t1, x1], "x1");
    assert.deepEqual(await s.show([t1], "t1", body), ["t1"]);
    assert.deepEqual(await s.show([t1, x1], "x1"), ["x1"]);
    assert.deepEqual(await s.show([t1, t2, x1], "x1"), []); // 足しただけの Pane には向けない
    s.dispose();
  });

  it("ほかの Pane が消えても、キーは今の Pane のまま", async () => {
    const s = setup([t1, x1], "x1");
    assert.deepEqual(await s.show([t2, x1], "x1"), []);
    assert.deepEqual(await s.show([x1], "x1"), []);
    s.dispose();
  });

  it("キーが並びの外（Dialog など）にあれば、取り戻さない", async () => {
    const s = setup([t1, x1], "t1");
    assert.deepEqual(await s.show([t2, x1], "t2", { name: "dialog" }), []);
    s.focus.on.focusOut({
      relatedTarget: { name: "sidebar" },
    } as unknown as FocusEvent);
    assert.deepEqual(await s.show([x1], "x1", body), []);
    s.dispose();
  });

  const at = () => (page.activeElement as El).name;

  it("Dialog の中で Pane を足したら、閉じたとき、開く前の Pane でなく、足した Pane に向ける", async () => {
    const s = setup([t1], "t1");
    assert.equal(await s.dialog(() => s.show([t1, x1], "x1")), true);
    assert.equal(at(), "x1");
    // キーを向ける Pane が替わっていなければ、開く前の所へ戻してよい
    assert.equal(await s.dialog(() => s.show([t1, x1, t2], "x1")), false);
    assert.equal(at(), "x1");
    s.dispose();
    assert.equal(returnKeys({ name: "x1" } as unknown as Element), false);
  });

  it("閉じた操作が、キーを並びの外へ向けたら、取り戻さない", async () => {
    const s = setup([t1], "t1");
    const from = page.activeElement as Element;
    await s.show([t1, x1], "x1", { name: "dialog" });
    assert.equal(returnKeys(from), true);
    page.activeElement = { name: "sidebar" };
    await settle();
    assert.equal(at(), "sidebar");
    s.dispose();
  });

  it("Pane を足した Dialog の後に、続けて開いた Dialog をやめても、足した Pane に向ける", async () => {
    const s = setup([t1], "t1");
    const from = page.activeElement as Element;
    await s.show([t1, x1], "x1", { name: "dialog" });
    assert.equal(returnKeys(from), true);
    page.activeElement = { name: "next dialog" }; // 前の Dialog が消えた後の body から開いた
    await settle();
    assert.equal(at(), "next dialog");
    assert.equal(returnKeys(body as unknown as Element), true);
    page.activeElement = body;
    await settle();
    assert.equal(at(), "x1");
    assert.equal(returnKeys(body as unknown as Element), false);
    s.dispose();
  });

  it("今の Pane の中身がまだキーを受けなければ、前の Pane からキーを外す", async () => {
    const s = setup([t1, x1], "t1");
    s.focus.register(x1, () => {}); // 開いている途中
    await s.show([t1, x1], "x1");
    s.focus.focusActive();
    assert.equal(at(), "body");
    s.dispose();
  });
});
