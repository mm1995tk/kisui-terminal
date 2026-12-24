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
const { createPaneFocus } = await import("./createPaneFocus.ts");

const pane = (id: string): PaneContent => ({ id, render: () => null });

/** 画面の代わり。キーのある所は activeElement で、並びの中の要素は inGrid。 */
const body = { name: "body" };
const page = { body, activeElement: undefined as unknown };
const inGrid = new Set<unknown>();
const frames: (() => void)[] = [];

beforeEach(() => {
  Object.assign(globalThis, {
    document: page,
    requestAnimationFrame: (f: () => void) => frames.push(f),
  });
  inGrid.clear();
  frames.length = 0;
});
afterEach(() => {
  for (const k of ["document", "requestAnimationFrame"])
    delete (globalThis as Record<string, unknown>)[k];
});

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
    const el = { name: p.id };
    inGrid.add(el);
    focus.register(p, () => {
      got.push(p.id);
      page.activeElement = el;
    });
  };
  ps.forEach(put);
  focus.focusActive();
  focus.on.focusIn();
  got.length = 0;
  return {
    focus,
    dispose,
    put,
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
    assert.deepEqual(await show(body), { name: "t2" });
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
});
