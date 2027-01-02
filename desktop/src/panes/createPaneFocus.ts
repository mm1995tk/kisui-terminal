// 並びの中で、キーを向ける先を持つ仕組み（PaneGrid が使う）。
import { createEffect, on, onCleanup, untrack, type Accessor } from "solid-js";

import type { PaneContent } from "./app.ts";

/** createPaneFocus が返す持ち物。 */
export interface PaneFocus {
  /** キーを向けている Pane の中身に、キーを向ける。中身がまだ、キーを受ける関数を渡していなければ、向けずに偽を返す */
  focusActive: () => boolean;
  /** Pane の中身から、キーを受ける関数を受け取る。undefined で外す */
  register: (p: PaneContent, focus: (() => void) | undefined) => void;
  /** 並びの要素に付ける操作 */
  on: {
    mouseDown: (e: MouseEvent) => void;
    focusIn: () => void;
    focusOut: (e: FocusEvent) => void;
  };
}

/** 後から開く Pane が、キーを受けるのを待つ、いちばん長いフレームの数（約 10 秒） */
const REFOCUS_FRAMES = 600;

/** 今出ている並びの、holdKeys の答え方 */
const grids = new Set<(from: Element | null) => () => boolean>();

/** 開いている Dialog の数。ほかの Dialog がまだ出ている間は、Pane にキーを向けない（最後の Dialog が閉じるときに向ける） */
let dialogs = 0;

/**
 * Dialog が開くときに呼ぶ。from は、開く前にキーがあった要素（どこにも無ければ body）。返す関数を、閉じるときに 1 回呼ぶ。
 * 閉じるときに、from へ戻すと枠とキーがずれるなら（開いている間に、キーを向ける Pane が替わった・from が消えた）、並びが今の Pane に
 * キーを向けて、真を返す。そのときは、呼んだ側は from に戻さない。偽なら、呼んだ側が from に戻す。
 * from がサイドバーなど並びの外にあれば、Pane が替わっていても偽を返す。
 */
export function holdKeys(from: Element | null): () => boolean {
  dialogs++;
  const takes = [...grids].map((hold) => hold(from));
  return () => {
    dialogs--;
    return takes.some((take) => take());
  };
}

/** キーの行き先の持ち物を作る。grid は並びの要素、panes は出している Tab の Pane、active はキーを向けている Pane の id。 */
export function createPaneFocus(deps: {
  grid: () => HTMLElement;
  panes: Accessor<readonly PaneContent[]>;
  active: Accessor<string | undefined>;
}): PaneFocus {
  const focusers = new Map<PaneContent, () => void>();
  const has = (ps: readonly PaneContent[], id: string | undefined) =>
    ps.some((p) => p.id === id);
  // この中にキーが向いていたか。Pane が消えるとフォーカスが外れるので、今の Pane に移すため
  let hadFocus = false;
  /** この中で最後にキーを受けた要素と、そのとき、キーを向けていた Pane の id */
  let last: { at: Element | null; pane: string | undefined } | undefined;
  /** 要素 el が、今の Pane でない Pane の、最後にキーを受けた要素か */
  const inOther = (el: Element | null) =>
    last !== undefined &&
    last.at === el &&
    last.pane !== untrack(() => deps.active());
  /** 閉じた Dialog から受けたキーを、まだどの Pane にも向けていない */
  let owed = false;
  const focusActive = () => {
    const p = deps.panes().find((x) => x.id === deps.active());
    if (!p) return false;
    const focus = focusers.get(p);
    focus?.();
    // 中身がまだキーを受けない（ページを開いている途中など）なら、前の Pane からキーを外す。残すと、打った字が、枠の無い Pane に入る
    const el = document.activeElement;
    if (el instanceof HTMLElement && inOther(el)) el.blur();
    return focus !== undefined;
  };
  const isLost = (el: Element | null) => !el || el === document.body;
  /** refocus を呼んだ回数。後から呼ばれたら、前の呼び出しの待ちをやめる */
  let turn = 0;
  let disposed = false;
  /** 今の Pane が、中身が開くまでキーを受けないもの（ターミナルと App）か */
  const opensLater = () =>
    untrack(deps.panes).find((p) => p.id === untrack(deps.active))
      ?.drawsLater === true;
  /**
   * 今の Pane にキーを向け直す。足したばかりの Pane は、開くまでキーを受けないので、届かなければ 2 フレーム後にもう一度向ける。
   * それでも届かず、今の Pane が後から開くものなら、REFOCUS_FRAMES まで 1 フレームごとに向ける（その間に人がほかへ移っていれば、
   * 取り戻さない）
   */
  const refocus = () => {
    const mine = ++turn;
    queueMicrotask(() => {
      const from = document.activeElement;
      const still = () => {
        const el = document.activeElement;
        return mine === turn && !disposed && (el === from || isLost(el));
      };
      const retry = (left: number) => {
        if (!still()) return;
        focusActive();
        if (left > 0 && isLost(document.activeElement) && opensLater())
          requestAnimationFrame(() => retry(left - 1));
        // ページ（子の webview）は、キーを受けても focusIn が来ない
        else owed = false;
      };
      focusActive();
      if (!still()) return;
      requestAnimationFrame(() =>
        requestAnimationFrame(() => retry(REFOCUS_FRAMES)),
      );
    });
  };
  createEffect(
    on(
      () => ({ panes: deps.panes(), active: deps.active() }),
      (now, was) => {
        if (!was || !hadFocus) return;
        const el = document.activeElement;
        const lost = isLost(el);
        if (!lost && !deps.grid().contains(el)) return;
        // 数でなく中身を比べる（消えると同時に、代わりの Pane が入ることがある）
        const gone = was.panes.some((p) => !now.panes.includes(p));
        // 同じ Tab のまま、キーを向ける Pane が、消えて別の Pane になった（消えた Pane は、新しい Pane が描けるまで残っていて、キーも
        // まだそこにあることがある）か、足した・戻した Pane になった
        const moved =
          now.panes.some((p) => was.panes.includes(p)) &&
          now.active !== was.active &&
          (!has(now.panes, was.active) || !has(was.panes, now.active));
        // Pane が 1 つも無くなってから、また出た（マシンを切って、つなぎ直した）。無い間は、キーを向ける先が無かった
        const back = was.panes.length === 0 && now.panes.length > 0;
        if (((gone || back) && lost) || moved) refocus();
      },
    ),
  );
  const hold = (from: Element | null) => {
    const was = untrack(deps.active);
    // ページ（子の webview）にキーがあった・前の Dialog から受けたキーを向ける前に、次の Dialog が開いた（Pane に足す DB を選ぶ、など）
    // ときは、from は body になる。どちらも、並びのキーとして扱う
    const lost = isLost(from);
    const mine = lost || deps.grid().contains(from);
    // 開いたときに、もう from が今の Pane のものでない
    const stale = lost ? owed : inOther(from);
    return () => {
      const now = untrack(deps.active);
      if (disposed || now === undefined) return false;
      // Dialog の間に、from が消えた（ターミナルの場所に出していた App が終わった、下の Dialog が先に閉じた、など）
      const gone =
        !lost && !from!.isConnected && (mine || !!from!.closest("dialog"));
      if (!gone && !(mine && (stale || now !== was))) return false;
      owed = true;
      // Dialog が消えてから向ける
      queueMicrotask(() => {
        if (dialogs > 0) return;
        if (isLost(document.activeElement)) refocus();
        // 閉じた操作がキーをほかへ向けたなら、取り戻さない
        else owed = false;
      });
      return true;
    };
  };
  grids.add(hold);
  onCleanup(() => {
    disposed = true;
    grids.delete(hold);
  });
  return {
    focusActive,
    register: (p, focus) =>
      void (focus ? focusers.set(p, focus) : focusers.delete(p)),
    on: {
      mouseDown(e) {
        // Pane の外（描けるまで隠している Pane と、前の Tab から残している Pane は押せないので、そこも含む）を
        // 押しても、キーの行き先を外さず、今の Pane に向ける
        if (e.target !== deps.grid()) return;
        e.preventDefault();
        focusActive();
      },
      focusIn() {
        hadFocus = true;
        owed = false;
        // Pane の中身が先に受けて、キーを向ける Pane は、もうその Pane になっている
        last = { at: document.activeElement, pane: untrack(deps.active) };
      },
      focusOut(e) {
        const to = e.relatedTarget as Node | null;
        if (to && !deps.grid().contains(to)) hadFocus = false;
      },
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it } = import.meta.vitest;

  const { batch, createRoot, createSignal } = await import("solid-js");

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
          ({
            contains: (e: unknown) => inGrid.has(e),
          }) as unknown as HTMLElement,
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
      expect(await s.show([x1], "x1", body)).toStrictEqual(["x1"]);
      s.dispose();
    });

    it("消えると同時に代わりの Pane が入っても（数が同じでも）、その Pane に向ける", async () => {
      const s = setup([t1, x1], "t1");
      expect(await s.show([t2, x1], "t2", body)).toStrictEqual(["t2"]);
      s.dispose();
      // 前の Pane が、新しい Pane が描けるまで残っていて、キーもそこにある
      const held = setup([t1, x1], "t1");
      expect(await held.show([t2, x1], "t2")).toStrictEqual(["t2"]);
      held.dispose();
    });

    it("足したばかりで、まだキーを受けない Pane には、2 フレーム後にもう一度向ける", async () => {
      const s = setup([t1, x1], "t1");
      const show = async (at: unknown) => {
        const late = pane("t2");
        const shown = s.show([late, x1], "t2", body);
        s.focus.register(late, () => {}); // まだ開いていない
        expect(await shown).toStrictEqual([]);
        s.put(late);
        page.activeElement = at;
        while (frames.length > 0) frames.shift()!();
        const el = page.activeElement;
        await s.show([t1, x1], "t1", body);
        return el;
      };
      expect(((await show(body)) as El).name).toBe("t2");
      const dialog = { name: "dialog" }; // 待つ間に人が移った
      expect(await show(dialog)).toBe(dialog);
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
      expect(page.activeElement).toBe(body);
      s.put(again);
      step(1);
      expect((page.activeElement as El).name).toBe("t1");
      step(1);
      expect(frames.length).toBe(0);
      s.dispose();
    });

    it("Pane が無い間に、人がほかへ移っていれば、また出ても取り戻さない", async () => {
      const s = setup([t1], "t1");
      await s.show([], undefined, body);
      const field = new El("sidebar");
      expect(await s.show([t2], "t2", field)).toStrictEqual([]);
      expect(page.activeElement).toBe(field);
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
      expect(page.activeElement).toBe(field);
      s.dispose();
    });

    it("消した Pane が、キーを向ける Pane として戻ってきたら、その Pane に向ける", async () => {
      const s = setup([t1, x1], "x1");
      expect(await s.show([t1], "t1", body)).toStrictEqual(["t1"]);
      expect(await s.show([t1, x1], "x1")).toStrictEqual(["x1"]);
      expect(await s.show([t1, t2, x1], "x1")).toStrictEqual([]); // 足しただけの Pane には向けない
      s.dispose();
    });

    it("ほかの Pane が消えても、キーは今の Pane のまま", async () => {
      const s = setup([t1, x1], "x1");
      expect(await s.show([t2, x1], "x1")).toStrictEqual([]);
      expect(await s.show([x1], "x1")).toStrictEqual([]);
      s.dispose();
    });

    it("キーが並びの外（Dialog など）にあれば、取り戻さない", async () => {
      const s = setup([t1, x1], "t1");
      expect(await s.show([t2, x1], "t2", { name: "dialog" })).toStrictEqual(
        [],
      );
      s.focus.on.focusOut({
        relatedTarget: { name: "sidebar" },
      } as unknown as FocusEvent);
      expect(await s.show([x1], "x1", body)).toStrictEqual([]);
      s.dispose();
    });

    const at = () => (page.activeElement as El).name;

    const runFrames = () => {
      while (frames.length > 0) frames.shift()!();
    };

    it("Dialog の中で Pane を足したら、閉じたとき、開く前の Pane でなく、足した Pane に向ける", async () => {
      const s = setup([t1], "t1");
      expect(await s.dialog(() => s.show([t1, x1], "x1"))).toBe(true);
      expect(at()).toBe("x1");
      // キーを向ける Pane が替わっていなければ、開く前の所へ戻してよい
      expect(await s.dialog(() => s.show([t1, x1, t2], "x1"))).toBe(false);
      expect(at()).toBe("x1");
      s.dispose();
      expect(await s.dialog(() => Promise.resolve())).toBe(false);
    });

    it("ページにキーがあるときに開いた Dialog の中で、ほかの Pane に替えたら、閉じたとき、その Pane に向ける", async () => {
      const s = setup([t1], "t1");
      await s.show([t1, x1], "x1");
      s.makePage(x1);
      s.focus.focusActive();
      expect(page.activeElement).toBe(body);
      // 替えていなければ、画面からは何もしない（ページが出たときに、pageViews.ts が戻す）
      expect(await s.dialog(() => Promise.resolve())).toBe(false);
      expect(s.took()).toStrictEqual([]);
      // ページのタブを閉じて、ターミナルのタブが出た
      expect(await s.dialog(() => s.show([t2], "t2"))).toBe(true);
      expect(at()).toBe("t2");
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
      expect(page.activeElement).toBe(next.el);
      expect(await next.close()).toBe(true);
      expect(at()).toBe("t2");
      s.dispose();
    });

    it("Dialog の中でページの Pane に替えて閉じた後は、次の Dialog でまた向け直さない", async () => {
      const s = setup([t1, x1], "t1");
      s.makePage(x1);
      expect(await s.dialog(() => s.show([t1, x1], "x1"))).toBe(true);
      runFrames();
      expect(s.took().at(-1)).toBe("x1");
      expect(await s.dialog(() => Promise.resolve())).toBe(false);
      expect(s.took()).toStrictEqual([]);
      s.dispose();
    });

    it("入れ子の Dialog を閉じても、下の Dialog が出ている間は Pane に向けず、下の Dialog を閉じたときに向ける", async () => {
      const s = setup([x1], "x1");
      s.makePage(x1);
      s.focus.focusActive();
      const outer = open("outer");
      await s.show([t2], "t2");
      const inner = open("inner");
      expect(await inner.close()).toBe(false);
      expect(page.activeElement).toBe(outer.el);
      // 下の Dialog の中の、キーのあった要素が消えていて、body から開いた
      page.activeElement = body;
      const lost = open("lost");
      await s.show([t1], "t1");
      s.took();
      expect(await lost.close()).toBe(true);
      expect(s.took()).toStrictEqual([]);
      expect(await outer.close()).toBe(true);
      expect(at()).toBe("t1");
      s.dispose();
    });

    it("下の Dialog が先に閉じても、上の Dialog を閉じたとき、今の Pane に向ける", async () => {
      const s = setup([t1], "t1");
      const under = open("under");
      const over = open("over");
      await under.close();
      page.activeElement = over.el; // 上の Dialog が出ている間、後ろは触れない
      expect(await over.close()).toBe(true);
      expect(at()).toBe("t1");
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
      expect(await s.dialog(() => Promise.resolve())).toBe(false);
      expect(at()).toBe("url bar");
      type();
      expect(await s.dialog(() => s.show([x1, t1], "t1"))).toBe(true);
      expect(at()).toBe("t1");
      s.dispose();
    });

    it("サイドバーから開いた Dialog は、Pane が替わっていても、サイドバーに戻す", async () => {
      const s = setup([t1], "t1");
      const row = new El("sidebar");
      page.activeElement = row;
      expect(await s.dialog(() => s.show([t2], "t2"))).toBe(false);
      expect(at()).toBe("sidebar");
      // サイドバーの行が消えたときの行き先は、サイドバーが決める
      const d = open();
      row.isConnected = false;
      expect(await d.close()).toBe(false);
      s.dispose();
    });

    it("Dialog の間に、キーのあった要素が消えたら、同じ Pane でも向け直す", async () => {
      const s = setup([t1], "t1");
      const app = page.activeElement as El; // ターミナルの場所に出していた App
      const d = open();
      app.isConnected = false;
      s.put(t1);
      expect(await d.close()).toBe(true);
      expect(at()).toBe("t1");
      expect(page.activeElement).not.toBe(app);
      s.dispose();
    });

    it("向ける先がまだ無ければ、偽を返す（呼んだ側が、あとでもう一度向ける）", async () => {
      const a = pane("a");
      const s = setup([a], "a");
      expect(s.focus.focusActive()).toBe(true);
      // 並びは届いたが、Pane の中身が、キーを受ける関数をまだ渡していない
      s.focus.register(a, undefined);
      expect(s.focus.focusActive()).toBe(false);
      s.put(a);
      expect(s.focus.focusActive()).toBe(true);
      await s.show([], undefined);
      expect(s.focus.focusActive()).toBe(false);
      s.dispose();
    });

    it("Pane が 1 つも無くなったら、何もしない", async () => {
      const s = setup([t1], "t1");
      expect(await s.dialog(() => s.show([], undefined))).toBe(false);
      s.dispose();
    });

    it("閉じた操作が、キーを並びの外へ向けたら、取り戻さない", async () => {
      const s = setup([t1], "t1");
      const d = open();
      await s.show([t1, x1], "x1");
      const closing = d.close();
      page.activeElement = new El("sidebar");
      expect(await closing).toBe(true);
      expect(at()).toBe("sidebar");
      s.dispose();
    });

    it("Pane を足した Dialog の後に、続けて開いた Dialog をやめても、足した Pane に向ける", async () => {
      const s = setup([t1], "t1");
      const first = open();
      await s.show([t1, x1], "x1");
      const closing = first.close();
      const next = open("next dialog"); // 前の Dialog が消えた後の body から開いた
      await closing;
      expect(at()).toBe("next dialog");
      expect(await next.close()).toBe(true);
      expect(at()).toBe("x1");
      expect(await s.dialog(() => Promise.resolve())).toBe(false);
      s.dispose();
    });

    it("今の Pane の中身がまだキーを受けなければ、前の Pane からキーを外す", async () => {
      const s = setup([t1, x1], "t1");
      s.focus.register(x1, () => {}); // 開いている途中
      await s.show([t1, x1], "x1");
      s.focus.focusActive();
      expect(at()).toBe("body");
      s.dispose();
    });
  });
}
