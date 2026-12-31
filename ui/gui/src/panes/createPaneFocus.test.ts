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
const { createPaneFocus, holdKeys } = await import("./createPaneFocus.ts");

const pane = (id: string): PaneContent => ({ id, render: () => null });

/** 要素の代わり（キーを外せる）。isConnected は画面にあるか、inDialog は Dialog の中の要素か。 */
class El {
  readonly name: string;
  readonly inDialog: boolean;
  isConnected = true;
  constructor(name: string, inDialog = false) {
    this.name = name;
    this.inDialog = inDialog;
  }
  closest() {
    return this.inDialog ? this : null;
  }
  blur() {
    if (page.activeElement === this) page.activeElement = body;
  }
}

/** 画面の代わり。キーのある所は activeElement で、並びの中の要素は inGrid。 */
const body = new El("body");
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

/** Dialog を開く（ModalCard の代わり）。返す close で閉じ、開く前の所に戻さず Pane に向けたら真。 */
function open(name = "dialog") {
  const from = page.activeElement as El;
  const take = holdKeys(from as unknown as Element);
  const el = new El(name, true);
  page.activeElement = el;
  return {
    el,
    async close() {
      const taken = take();
      el.isConnected = false;
      if (!taken && from.isConnected) page.activeElement = from;
      else if (page.activeElement === el) page.activeElement = body;
      await settle();
      return taken;
    },
  };
}

/** 並び ps を出し、キーを active の Pane に置く。 */
function setup(ps: PaneContent[], active: string) {
  const got: string[] = [];
  const [tab, setTab] = createSignal<{
    ps: PaneContent[];
    active: string | undefined;
  }>({ ps, active });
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
      const d = open();
      await change();
      got.length = 0;
      return d.close();
    },
    /** p を、ページ（子の webview）の Pane にする：キーを受けると、画面からはキーが消え、focusIn は来ない */
    makePage(p: PaneContent) {
      focus.register(p, () => {
        got.push(p.id);
        page.activeElement = body;
      });
    },
    /** 向けた Pane の id（頼んだ順） */
    took: () => got.splice(0),
    /** 並びを変え、向け直した Pane の id を返す。キーは、変わったときに at にある */
    async show(next: PaneContent[], to: string | undefined, at?: unknown) {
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

  /** フレームを n 回進める */
  const step = (n: number) => {
    for (let i = 0; i < n; i++) for (const f of frames.splice(0)) f();
  };

  it("Pane が全部消えてから、また出たら（マシンを切って、つなぎ直した）、開くのを待って向ける", async () => {
    const s = setup([t1], "t1");
    await s.show([], undefined, body);
    step(5);
    const again: PaneContent = { ...pane("t1"), drawsLater: true };
    const shown = s.show([again], "t1", body);
    s.focus.register(again, () => {}); // まだ開いていない
    await shown;
    step(30);
    assert.equal(page.activeElement, body);
    s.put(again);
    step(1);
    assert.equal((page.activeElement as El).name, "t1");
    step(1);
    assert.equal(frames.length, 0);
    s.dispose();
  });

  it("Pane が無い間に、人がほかへ移っていれば、また出ても取り戻さない", async () => {
    const s = setup([t1], "t1");
    await s.show([], undefined, body);
    const field = new El("sidebar");
    assert.deepEqual(await s.show([t2], "t2", field), []);
    assert.equal(page.activeElement, field);
    // 開くのを待つ間に移った
    await s.show([], undefined, body);
    const late: PaneContent = { ...pane("t3"), drawsLater: true };
    const shown = s.show([late], "t3", body);
    s.focus.register(late, () => {});
    await shown;
    step(5);
    page.activeElement = field;
    s.put(late);
    step(5);
    assert.equal(page.activeElement, field);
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

  const runFrames = () => {
    while (frames.length > 0) frames.shift()!();
  };

  it("Dialog の中で Pane を足したら、閉じたとき、開く前の Pane でなく、足した Pane に向ける", async () => {
    const s = setup([t1], "t1");
    assert.equal(await s.dialog(() => s.show([t1, x1], "x1")), true);
    assert.equal(at(), "x1");
    // キーを向ける Pane が替わっていなければ、開く前の所へ戻してよい
    assert.equal(await s.dialog(() => s.show([t1, x1, t2], "x1")), false);
    assert.equal(at(), "x1");
    s.dispose();
    assert.equal(await s.dialog(() => Promise.resolve()), false);
  });

  it("ページにキーがあるときに開いた Dialog の中で、ほかの Pane に替えたら、閉じたとき、その Pane に向ける", async () => {
    const s = setup([t1], "t1");
    await s.show([t1, x1], "x1");
    s.makePage(x1);
    s.focus.focusActive();
    assert.equal(page.activeElement, body);
    // 替えていなければ、画面からは何もしない（ページが出たときに、pageViews.ts が戻す）
    assert.equal(await s.dialog(() => Promise.resolve()), false);
    assert.deepEqual(s.took(), []);
    // ページのタブを閉じて、ターミナルのタブが出た
    assert.equal(await s.dialog(() => s.show([t2], "t2")), true);
    assert.equal(at(), "t2");
    s.dispose();
  });

  it("ページから開いた Dialog の後に、続けて開いた Dialog をやめても、替えた Pane に向ける", async () => {
    const s = setup([x1], "x1");
    s.makePage(x1);
    s.focus.focusActive();
    const first = open();
    await s.show([t2, x1], "t2");
    const closing = first.close();
    const next = open(); // 前の Dialog から受けたキーを、まだ向けていない
    await closing;
    assert.equal(page.activeElement, next.el);
    assert.equal(await next.close(), true);
    assert.equal(at(), "t2");
    s.dispose();
  });

  it("Dialog の中でページの Pane に替えて閉じた後は、次の Dialog でまた向け直さない", async () => {
    const s = setup([t1, x1], "t1");
    s.makePage(x1);
    assert.equal(await s.dialog(() => s.show([t1, x1], "x1")), true);
    runFrames();
    assert.equal(s.took().at(-1), "x1");
    assert.equal(await s.dialog(() => Promise.resolve()), false);
    assert.deepEqual(s.took(), []);
    s.dispose();
  });

  it("入れ子の Dialog を閉じても、下の Dialog が出ている間は Pane に向けず、下の Dialog を閉じたときに向ける", async () => {
    const s = setup([x1], "x1");
    s.makePage(x1);
    s.focus.focusActive();
    const outer = open("outer");
    await s.show([t2], "t2");
    const inner = open("inner");
    assert.equal(await inner.close(), false);
    assert.equal(page.activeElement, outer.el);
    // 下の Dialog の中の、キーのあった要素が消えていて、body から開いた
    page.activeElement = body;
    const lost = open("lost");
    await s.show([t1], "t1");
    s.took();
    assert.equal(await lost.close(), true);
    assert.deepEqual(s.took(), []);
    assert.equal(await outer.close(), true);
    assert.equal(at(), "t1");
    s.dispose();
  });

  it("下の Dialog が先に閉じても、上の Dialog を閉じたとき、今の Pane に向ける", async () => {
    const s = setup([t1], "t1");
    const under = open("under");
    const over = open("over");
    await under.close();
    page.activeElement = over.el; // 上の Dialog が出ている間、後ろは触れない
    assert.equal(await over.close(), true);
    assert.equal(at(), "t1");
    s.dispose();
  });

  it("Pane の中の入力欄（URL バーなど）から開いた Dialog は、Pane が同じならそこへ戻し、替わっていれば今の Pane に向ける", async () => {
    const s = setup([x1, t1], "x1");
    const input = new El("url bar");
    const type = () => {
      inGrid.add(input);
      page.activeElement = input;
      s.focus.on.focusIn();
    };
    type();
    assert.equal(await s.dialog(() => Promise.resolve()), false);
    assert.equal(at(), "url bar");
    type();
    assert.equal(await s.dialog(() => s.show([x1, t1], "t1")), true);
    assert.equal(at(), "t1");
    s.dispose();
  });

  it("サイドバーから開いた Dialog は、Pane が替わっていても、サイドバーに戻す", async () => {
    const s = setup([t1], "t1");
    const row = new El("sidebar");
    page.activeElement = row;
    assert.equal(await s.dialog(() => s.show([t2], "t2")), false);
    assert.equal(at(), "sidebar");
    // サイドバーの行が消えたときの行き先は、サイドバーが決める
    const d = open();
    row.isConnected = false;
    assert.equal(await d.close(), false);
    s.dispose();
  });

  it("Dialog の間に、キーのあった要素が消えたら、同じ Pane でも向け直す", async () => {
    const s = setup([t1], "t1");
    const app = page.activeElement as El; // ターミナルの場所に出していた App
    const d = open();
    app.isConnected = false;
    s.put(t1);
    assert.equal(await d.close(), true);
    assert.equal(at(), "t1");
    assert.notEqual(page.activeElement, app);
    s.dispose();
  });

  it("向ける先がまだ無ければ、偽を返す（呼んだ側が、あとでもう一度向ける）", async () => {
    const a = pane("a");
    const s = setup([a], "a");
    assert.equal(s.focus.focusActive(), true);
    // 並びは届いたが、Pane の中身が、キーを受ける関数をまだ渡していない
    s.focus.register(a, undefined);
    assert.equal(s.focus.focusActive(), false);
    s.put(a);
    assert.equal(s.focus.focusActive(), true);
    await s.show([], undefined);
    assert.equal(s.focus.focusActive(), false);
    s.dispose();
  });

  it("Pane が 1 つも無くなったら、何もしない", async () => {
    const s = setup([t1], "t1");
    assert.equal(await s.dialog(() => s.show([], undefined)), false);
    s.dispose();
  });

  it("閉じた操作が、キーを並びの外へ向けたら、取り戻さない", async () => {
    const s = setup([t1], "t1");
    const d = open();
    await s.show([t1, x1], "x1");
    const closing = d.close();
    page.activeElement = new El("sidebar");
    assert.equal(await closing, true);
    assert.equal(at(), "sidebar");
    s.dispose();
  });

  it("Pane を足した Dialog の後に、続けて開いた Dialog をやめても、足した Pane に向ける", async () => {
    const s = setup([t1], "t1");
    const first = open();
    await s.show([t1, x1], "x1");
    const closing = first.close();
    const next = open("next dialog"); // 前の Dialog が消えた後の body から開いた
    await closing;
    assert.equal(at(), "next dialog");
    assert.equal(await next.close(), true);
    assert.equal(at(), "x1");
    assert.equal(await s.dialog(() => Promise.resolve()), false);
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
