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
  const { afterEach, beforeEach, describe, expect, it, onTestFinished, vi } =
    import.meta.vitest;
  const { createRoot, createSignal } = await import("solid-js");

  /** 要素の代わり（キーを外せる）。isConnected は画面にあるか、inDialog は Dialog の中の要素か */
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
  const body = new El("body");
  /** 画面の代わり。キーのある所は activeElement */
  const page = { body, activeElement: body };
  const at = () => page.activeElement.name;
  /** キーのあった要素が消えた・ページ（子の webview）へ移った */
  const lose = () => (page.activeElement = body);

  const frames: (() => void)[] = [];
  /** フレームを n 回進める */
  const step = (n: number) => {
    for (let i = 0; i < n; i++) for (const f of frames.splice(0)) f();
  };
  const settle = () => new Promise((r) => setTimeout(r));

  beforeEach(() => {
    vi.stubGlobal("document", page);
    vi.stubGlobal("HTMLElement", El);
    vi.stubGlobal("requestAnimationFrame", (f: () => void) => frames.push(f));
    frames.length = 0;
  });
  afterEach(() => void vi.unstubAllGlobals());

  /** Dialog を開く（ModalCard の代わり）。返す close で閉じ、開く前の所に戻さず Pane に向けたら真 */
  function open(name = "dialog") {
    const from = page.activeElement;
    const take = holdKeys(from as unknown as Element);
    const el = new El(name, true);
    page.activeElement = el;
    return {
      el,
      async close() {
        const taken = take();
        el.isConnected = false;
        if (!taken && from.isConnected) page.activeElement = from;
        else if (page.activeElement === el) lose();
        await settle();
        return taken;
      },
    };
  }

  /**
   * 並び tab（"t1* x1" のように、Pane の id を並べ、今の Pane に * を付ける）を出し、キーを今の Pane に置く。
   * later の Pane は、後から開くもの（ターミナルと App）
   */
  function setup(first: string, later = "") {
    const got: string[] = [];
    const inGrid = new Set<unknown>();
    const panes = new Map<string, PaneContent>();
    const pane = (id: string) => {
      const p = panes.get(id) ?? {
        id,
        drawsLater: id === later,
        render: () => null,
      };
      panes.set(id, p);
      return p;
    };
    const read = (tab: string) => ({
      ps: (tab.match(/\w+/g) ?? []).map(pane),
      active: /(\w+)\*/.exec(tab)?.[1],
    });
    const [tab, setTab] = createSignal(read(first));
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
    onTestFinished(dispose);
    /** 並びの中の要素 el にキーを移す */
    const type = (el: El) => {
      inGrid.add(el);
      page.activeElement = el;
      focus.on.focusIn();
    };
    /** Pane id の中身が、キーを受けられるようになった。page なら、受けるとキーが画面から消え、focusIn が来ない */
    const ready = (id: string, kind: "screen" | "page" = "screen") => {
      const el = new El(id);
      focus.register(pane(id), () => {
        got.push(id);
        if (kind === "page") lose();
        else type(el);
      });
    };
    /** Pane id の中身は、まだ開いていない */
    const opening = (id: string) => focus.register(pane(id), () => {});
    for (const p of tab().ps) ready(p.id);
    focus.focusActive();
    got.length = 0;
    return {
      focus,
      pane,
      ready,
      opening,
      type,
      dispose,
      /** 向けた Pane の id（頼んだ順） */
      took: () => got.splice(0),
      /** 並びを next に変える。足した Pane は、すぐにキーを受ける（opens なら、まだ開いていない） */
      async show(next: string, opens?: "opening") {
        const old = tab().ps;
        for (const p of read(next).ps)
          if (!old.includes(p)) (opens ? opening : ready)(p.id);
        setTab(read(next));
        await Promise.resolve();
      },
    };
  }

  describe("並びが変わったとき", () => {
    it("キーのあった Pane の代わりか、足した・戻した Pane が今の Pane になったら、その Pane に向ける。ほかは取り戻さない", async () => {
      const cases: [was: string, key: string, now: string, got: string[]][] = [
        // キーのある Pane が消えた
        ["t1* x1", "lost", "x1*", ["x1"]],
        // 消えると同時に、代わりの Pane が入った（数は同じ）
        ["t1* x1", "lost", "t2* x1", ["t2"]],
        // 前の Pane が、新しい Pane が描けるまで残っていて、キーもそこにある
        ["t1* x1", "pane", "t2* x1", ["t2"]],
        // 足した・戻した
        ["t1*", "pane", "t1 x1*", ["x1"]],
        // 足しただけ・ほかの Pane が消えただけ
        ["t1 x1*", "pane", "t1 t2 x1*", []],
        ["t1 x1*", "pane", "x1*", []],
        // キーが並びの外（Dialog など）にある
        ["t1* x1", "outside", "t2* x1", []],
      ];
      for (const [was, key, now, got] of cases) {
        const s = setup(was);
        if (key === "lost") lose();
        if (key === "outside") page.activeElement = new El("dialog");
        await s.show(now);
        expect(s.took(), `${was} → ${now}（${key}）`).toStrictEqual(got);
      }
    });

    it("キーが並びの外へ移った後に消えたら、取り戻さない", async () => {
      const s = setup("t1* x1");
      s.focus.on.focusOut({
        relatedTarget: new El("sidebar"),
      } as unknown as FocusEvent);
      lose();
      await s.show("x1*");
      expect(s.took()).toStrictEqual([]);
    });
  });

  describe("まだキーを受けない Pane", () => {
    it("足したばかりの Pane には、2 フレーム後にもう一度向ける。待つ間に人が移っていれば、取り戻さない", async () => {
      for (const moved of [false, true]) {
        const s = setup("t1* x1");
        lose();
        await s.show("t2* x1", "opening");
        s.ready("t2");
        if (moved) page.activeElement = new El("sidebar");
        step(2);
        expect(at()).toBe(moved ? "sidebar" : "t2");
      }
    });

    it("Pane が全部消えてから、また出たら（マシンを切って、つなぎ直した）、後から開く Pane が開くのを待って向ける", async () => {
      const s = setup("t1*", "t2");
      lose();
      await s.show("");
      await s.show("t2*", "opening");
      step(30);
      expect(at()).toBe("body");
      s.ready("t2");
      step(1);
      expect(at()).toBe("t2");
      step(1);
      expect(frames.length).toBe(0);
    });

    it("Pane が無い間や、開くのを待つ間に、人がほかへ移っていれば、取り戻さない", async () => {
      for (const when of ["無い間", "待つ間"]) {
        const s = setup("t1*", "t2");
        lose();
        await s.show("");
        if (when === "無い間") page.activeElement = new El("sidebar");
        await s.show("t2*", "opening");
        step(5);
        page.activeElement = new El("sidebar");
        s.ready("t2");
        step(5);
        expect(at(), when).toBe("sidebar");
      }
    });

    it("focusActive は、向ける先がまだ無ければ偽を返す（呼んだ側が、あとでもう一度向ける）", async () => {
      const s = setup("t1*");
      expect(s.focus.focusActive()).toBe(true);
      s.focus.register(s.pane("t1"), undefined);
      expect(s.focus.focusActive()).toBe(false);
      await s.show("");
      expect(s.focus.focusActive()).toBe(false);
    });

    it("今の Pane の中身がまだキーを受けなければ、前の Pane からキーを外す", async () => {
      const s = setup("t1* x1");
      s.opening("x1");
      await s.show("t1 x1*");
      s.focus.focusActive();
      expect(at()).toBe("body");
    });
  });

  describe("Dialog を閉じたとき", () => {
    it("開く前の所と、今の Pane がずれていれば、今の Pane に向ける。ずれていなければ、開く前の所に戻す", async () => {
      const cases: [from: string, now: string, taken: boolean, to: string][] = [
        ["pane", "t1*", false, "t1"],
        ["pane", "t1* x1", false, "t1"],
        ["pane", "t1 x1*", true, "x1"],
        // Pane が 1 つも無くなった
        ["pane", "", false, "t1"],
        // 替えていなければ、ページが出たときに、page_views.ts が戻す
        ["page", "t1*", false, "body"],
        ["page", "t2*", true, "t2"],
        // Pane の中の入力欄
        ["url bar", "t1*", false, "url bar"],
        ["url bar", "t1 x1*", true, "x1"],
        // 並びの外には、Pane が替わっていても戻す
        ["sidebar", "t2*", false, "sidebar"],
      ];
      for (const [from, now, taken, to] of cases) {
        const s = setup("t1*");
        if (from === "page") s.ready("t1", "page");
        if (from === "page") s.focus.focusActive();
        if (from === "url bar") s.type(new El(from));
        if (from === "sidebar") page.activeElement = new El(from);
        const d = open();
        await s.show(now);
        expect([await d.close(), at()], `${from}：${now}`).toStrictEqual([
          taken,
          to,
        ]);
        s.dispose();
      }
    });

    it("Dialog の間に、キーのあった要素が消えたら、同じ Pane でも向け直す。サイドバーの行が消えたときの行き先は、サイドバーが決める", async () => {
      const s = setup("t1*");
      for (const where of ["pane", "sidebar"]) {
        const el = new El("gone");
        if (where === "pane") s.type(el); // ターミナルの場所に出していた App
        else page.activeElement = el;
        const d = open();
        el.isConnected = false;
        expect(await d.close(), where).toBe(where === "pane");
        expect(at()).toBe(where === "pane" ? "t1" : "body");
      }
    });

    it("閉じた操作が、キーを並びの外へ向けたら、取り戻さない", async () => {
      const s = setup("t1*");
      const d = open();
      await s.show("t1 x1*");
      const closing = d.close();
      page.activeElement = new El("sidebar");
      expect(await closing).toBe(true);
      expect(at()).toBe("sidebar");
    });

    it.each(["screen", "page"] as const)(
      "Pane（%s）を替えた Dialog の後に、続けて開いた Dialog をやめても、替えた Pane に向け、その次からは向け直さない",
      async (kind) => {
        const s = setup("t1*");
        s.ready("t1", kind);
        s.focus.focusActive();
        const first = open();
        await s.show("t1 t2*");
        const closing = first.close();
        const next = open("next"); // 前の Dialog から受けたキーを、まだ向けていない
        await closing;
        expect(at()).toBe("next");
        expect(await next.close()).toBe(true);
        expect(at()).toBe("t2");
        expect(await open().close()).toBe(false);
      },
    );

    it("ページの Pane に替えて閉じた後は、次の Dialog でまた向け直さない", async () => {
      const s = setup("t1* x1");
      s.ready("x1", "page");
      const d = open();
      await s.show("t1 x1*");
      expect(await d.close()).toBe(true);
      step(3);
      expect(s.took().at(-1)).toBe("x1");
      expect(await open().close()).toBe(false);
      expect(s.took()).toStrictEqual([]);
    });

    it("入れ子の Dialog を閉じても、下の Dialog が出ている間は Pane に向けず、下の Dialog を閉じたときに向ける", async () => {
      const s = setup("x1*");
      s.ready("x1", "page");
      s.focus.focusActive();
      const outer = open("outer");
      await s.show("t2*");
      expect(await open("inner").close()).toBe(false);
      expect(at()).toBe("outer");
      // 下の Dialog の中の、キーのあった要素が消えていて、body から開いた
      lose();
      const lost = open("lost");
      await s.show("t1*");
      s.took();
      expect(await lost.close()).toBe(true);
      expect(s.took()).toStrictEqual([]);
      expect(await outer.close()).toBe(true);
      expect(at()).toBe("t1");
    });

    it("下の Dialog が先に閉じても、上の Dialog を閉じたとき、今の Pane に向ける", async () => {
      setup("t1*");
      const under = open("under");
      const over = open("over");
      await under.close();
      page.activeElement = over.el; // 上の Dialog が出ている間、後ろは触れない
      expect(await over.close()).toBe(true);
      expect(at()).toBe("t1");
    });

    it("並びが出ていなければ、呼んだ側に任せる", async () => {
      setup("t1*").dispose();
      expect(await open().close()).toBe(false);
    });
  });
}
