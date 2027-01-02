// Detached Window に置いた、内蔵ブラウザのタブのページ（#608）の置き場所の世話。ページは、native 側がこの Window に移した子の webview で、
// 画面（DOM）の上に重なる。Pane の四角を測って native 側に渡し、隠す間（1 つの Pane だけを出している間・Dialog の間）は隠す。
// 上に重なるものは、Main Window（pageViews.ts）と同じく、画面から探す（../overlay.ts の決まり）。出す側は、ページのことを気にしなくてよい。
// - Dialog（<dialog> が開いている）：どれでも、出ている間はページを隠す。
// - 浮かべるもの（data-overlay。リーダーの案内・右クリックのメニュー・知らせ）：macOS ではページを縮めずに、画面をページより前に
//   出して重ねる。重ねられない OS では、ページの下の端を上げて避ける（リーダーとリサイズモードの案内は、置く側（page.tsx）が、
//   先に Pane を縮める）。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  type Accessor,
} from "solid-js";

import type { DetachedPageOs } from "../../features/detachedPage.ts";
import type { Placement } from "../../features/os.ts";
import type { PageAnswer, PageAsk } from "../../features/pageAsk.ts";
import { samePlace } from "../../features/placement.ts";
import {
  createLinger,
  floatsOver,
  groundPath,
  OVERLAY_SELECTORS,
  pageBounds,
  placeIn,
  type Bounds,
} from "../overlay.ts";
import { nothingFocused, releaseScreenKeys } from "../pageKeys.ts";

/** 置けなかったページ（まだこの Window に移っていない）を、置き直してみるまでの時間（ミリ秒）。 */
const RETRY_MS = 200;

/** createDetachedPages が返す持ち物。 */
export type DetachedPages = ReturnType<typeof createDetachedPages>;

/** ページを置く場所 1 つ。 */
interface Area {
  /** 今、ページを出す四角（出さない間は undefined）。上に重なるもののことは、含めない */
  rect: () => Bounds | undefined;
  /** ページの角の丸み（CSS ピクセル） */
  radius: () => number;
  /** native 側に渡した場所。隠していれば null、まだ何も渡していなければ undefined */
  placed?: Placement | null;
  /** これより前には、置き直さない（置けなかったあと） */
  retryAt: number;
}

/** この Window のページの世話を始める。Solid の所有者の中で 1 回だけ呼ぶ。 */
export function createDetachedPages(deps: {
  os: DetachedPageOs;
  /** ページの上に重ねるもの（リーダーかリサイズモードの案内）が出ているか */
  floating: Accessor<boolean>;
  /** ページのまわりの地の要素。画面をページの前に出す間だけ、ページの所に穴を空ける */
  ground: () => HTMLElement | undefined;
  /** ページを前に戻した（キーを、向けている Pane に戻す） */
  onBack: () => void;
}) {
  const { os } = deps;
  /** Dialog が出ていて、ページを隠しているか */
  const [covered, setCovered] = createSignal(false);
  /** 案内のほかに、浮かべるものがページに重なっているか */
  const [over, setOver] = createSignal(false);
  // 消えた画面が描かれるまで、Dialog と浮かべるものを、まだ出ているものとして扱う（overlay.ts の PAINT_FRAMES）
  const modalLingers = createLinger();
  const floatLingers = createLinger();
  const areas = new Map<string, Area>();
  const [count, setCount] = createSignal(0);
  // 案内を重ねられるか（macOS）。答えが来るまでは、重ねられるものとして縮めない
  const [canFloat, setCanFloat] = createSignal(true);
  /** ページの地の色（タブの id → CSS の色） */
  const [grounds, setGrounds] = createSignal<ReadonlyMap<string, string>>(
    new Map(),
  );
  /** ページの問い（タブの id → 答えを待っている問い） */
  const [asks, setAsks] = createSignal<ReadonlyMap<string, PageAsk>>(new Map());
  /** 問いの帯にキーを向ける関数（タブの id →。PagePane.tsx が渡す） */
  const askFocus = new Map<string, () => void>();
  function setAsk(id: string, ask: PageAsk | null): void {
    setAsks((was) => {
      // native 側は、ページを置き直すたびに同じ問いを送り直す（番号が同じなら、入れかけの字を残す）
      if (was.get(id)?.id === ask?.id) return was;
      const now = new Map(was);
      if (ask) now.set(id, ask);
      else now.delete(id);
      return now;
    });
  }
  /** 画面をページより前に出しておく間か */
  const uiInFront = () => deps.floating() || over();
  /** 出したらキーを向けるページ（Dialog の間などで、隠している間に頼まれた） */
  let wantFocus: string | undefined;

  /** タブ id のページにキーを向ける。隠していれば、出したときに向ける。 */
  function focus(id: string): void {
    releaseScreenKeys();
    // 問いを出しているページは、問いにキーを向ける（ページは、答えるまで動かない）
    askFocus.get(id)?.();
    const shown = areas.get(id)?.placed;
    wantFocus = shown ? undefined : id;
    if (shown) void os.focusPage(id).catch(() => {});
  }

  /** ページを出す四角 area から、上に重なるものを避ける（隠すなら undefined）。 */
  function avoid(
    area: Bounds | undefined,
    floats: readonly Bounds[],
  ): Bounds | undefined {
    if (!area || covered()) return undefined;
    if (canFloat() || !floatsOver(area, floats)) return area;
    return pageBounds(area, floats, false) ?? undefined;
  }

  function place(
    id: string,
    a: Area,
    rect: Bounds | undefined,
    now: number,
  ): void {
    const at = rect
      ? placeIn(
          rect,
          { w: window.innerWidth, h: window.innerHeight },
          1,
          a.radius(),
        )
      : null;
    if (a.placed !== undefined && samePlace(a.placed, at)) return;
    if (now < a.retryAt) return;
    a.placed = at;
    const done = at
      ? os.placePage(id, at).then(() => {
          if (wantFocus === id) focus(id);
        })
      : os.hidePage(id);
    done.catch(() => {
      // ページがまだ無い。少し待って、もう一度試す
      a.placed = undefined;
      a.retryAt = performance.now() + RETRY_MS;
    });
  }

  // Pane の四角が変わるのは、Window の大きさのほかに、入れ替え・Pane border・案内などもある。ページがある間は毎フレーム見て、
  // 変わったときだけ native 側に送る（Main Window の pageViews.ts と同じ）
  createEffect(() => {
    if (count() === 0) return;
    let raf = requestAnimationFrame(function tick(now) {
      raf = requestAnimationFrame(tick);
      setCovered(modalLingers(document.querySelector("dialog[open]") !== null));
      const floats = [
        ...document.querySelectorAll(OVERLAY_SELECTORS.float),
      ].map((e): Bounds => {
        const r = e.getBoundingClientRect();
        return { x: r.left, y: r.top, w: r.width, h: r.height };
      });
      let hit = false;
      const rects = [...areas].flatMap(([id, a]) => {
        const area = a.rect();
        const rect = avoid(area, floats);
        place(id, a, rect, now);
        if (rect && area && floatsOver(area, floats)) hit = true;
        return rect ?? [];
      });
      // 案内の間は、案内のほうで決める（消えたら、待たずにページを前に戻して、キーを返す）
      setOver(floatLingers(hit && !deps.floating()));
      const el = deps.ground();
      if (!el) return;
      if (document.documentElement.dataset.pageOverlay === undefined) {
        el.style.removeProperty("clip-path");
        return;
      }
      const radius = Math.max(0, ...[...areas.values()].map((a) => a.radius()));
      const r = el.getBoundingClientRect();
      const path = groundPath(
        { x: r.left, y: r.top, w: r.width, h: r.height },
        rects,
        radius,
        radius,
      );
      if (el.style.clipPath !== path) el.style.clipPath = path;
    });
    onCleanup(() => cancelAnimationFrame(raf));
  });

  /** 画面をどのページよりも前に出す。 */
  function toFront() {
    void os
      .layerPages(true)
      .then((ok) => {
        if (!ok) setCanFloat(false);
        // 頼んでいる間に、案内が消えた
        else if (uiInFront()) document.documentElement.dataset.pageOverlay = "";
      })
      .catch(() => {});
  }
  /** 画面を前に出している間に、案内が出たか。案内は、出すときにキーを Pane から取っている */
  let hinted = false;
  // 案内などを出したら、画面をページより前に出す。消えたら、ページを前に戻す。ページを持っていない間は何もしない
  createEffect((was: boolean) => {
    const on = uiInFront() && count() > 0;
    if (on && deps.floating()) hinted = true;
    if (on === was || !canFloat()) return on;
    if (on) toFront();
    else {
      const takeBack = hinted;
      hinted = false;
      void os
        .layerPages(false)
        .catch(() => {})
        .finally(() => {
          delete document.documentElement.dataset.pageOverlay;
          // 知らせやメニューが消えただけなら、画面の中で使っている所から、キーを取らない
          if (takeBack || nothingFocused()) deps.onBack();
        });
    }
    return on;
  }, false);

  const offs: (() => void)[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(() => {
    void os
      .onPageHeld(() => {
        // 問いは、ページを置くと、native 側が送り直す
        setAsks(new Map());
        // ページが移ってきた・作り直された（プロキシが替わった。#614）。隠れているので、場所が同じでも置き直す
        for (const a of areas.values()) {
          a.placed = undefined;
          a.retryAt = 0;
        }
        // 前に来た新しいページの上に、画面を出し直す。上に重なるものが無ければ、キーを、向けている Pane に向け直す
        // （隠れた・作り直されたページは、持っていたキーを失っている）
        if (uiInFront() && canFloat()) toFront();
        else deps.onBack();
      })
      .then((off) => (disposed ? off() : void offs.push(off)))
      .catch((e) => console.error("detached window: cannot listen", e));
    void os
      .onPageAsk((e) => {
        setAsk(e.tab, e.ask);
        if (e.ask && e.keys) askFocus.get(e.tab)?.();
      })
      .then((off) => (disposed ? off() : void offs.push(off)))
      .catch((e) => console.error("detached window: cannot listen", e));
    void os
      .onPageGround((id, color) =>
        setGrounds((was) =>
          was.get(id) === color ? was : new Map(was).set(id, color),
        ),
      )
      .then((off) => (disposed ? off() : void offs.push(off)))
      .catch((e) => console.error("detached window: cannot listen", e));
  });

  return {
    /** ページを 1 つ以上置いているか */
    any: () => count() > 0,
    canFloat,
    /** Dialog が出ていて、ページを隠しているか */
    covered,
    /** タブ id のページの地の色（まだ分からなければ undefined） */
    ground: (id: string) => grounds().get(id),
    /** タブ id のページが答えを待っている問い */
    ask: (id: string) => asks().get(id),
    /** タブ id の問いに答え、キーを、向けている Pane に戻す */
    answerAsk(id: string, answer: PageAnswer) {
      const ask = asks().get(id);
      if (!ask) return;
      setAsk(id, null);
      void os.answerPage(id, ask.id, answer).catch(() => {});
      deps.onBack();
    },
    /** 問いの帯が、キーを持ったまま無くなった */
    askGone: () => deps.onBack(),
    /** タブ id の問いの帯に、キーを向ける関数を渡す（帯が無くなったら undefined） */
    setAskFocus(id: string, focus: (() => void) | undefined) {
      if (focus) askFocus.set(id, focus);
      else askFocus.delete(id);
    },
    /** タブ id のページを、rect の四角に出し始める。返す関数で、やめる。 */
    add(id: string, rect: Area["rect"], radius: Area["radius"]): () => void {
      areas.set(id, { rect, radius, retryAt: 0 });
      setCount(areas.size);
      return () => {
        areas.delete(id);
        setCount(areas.size);
      };
    },
    focus,
    /** タブ id のページが、キーを向ける Pane でなくなった。出たらキーを向けるのをやめる */
    leave(id: string) {
      if (wantFocus === id) wantFocus = undefined;
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  const { OVERLAY_GAP, PAINT_FRAMES } = await import("../overlay.ts");

  class El {
    blur() {}
  }
  const body = new El();
  /** 画面の代わり。dialog は、Dialog が出ているか。floats は、浮かべるもの（data-overlay）の四角 */
  const page = {
    activeElement: body,
    dialog: false,
    floats: [] as {
      left: number;
      top: number;
      width: number;
      height: number;
    }[],
  };
  let dataset: Record<string, string> = {};
  let frames: ((now: number) => void)[] = [];
  const FAKES = {
    HTMLElement: El,
    window: { innerWidth: 800, innerHeight: 400 },
    document: {
      body,
      get activeElement() {
        return page.activeElement;
      },
      documentElement: {
        get dataset() {
          return dataset;
        },
      },
      querySelector: () => (page.dialog ? new El() : null),
      querySelectorAll: () =>
        page.floats.map((r) => ({ getBoundingClientRect: () => r })),
    },
    requestAnimationFrame: (f: (now: number) => void) => frames.push(f),
    cancelAnimationFrame: () => {},
  };

  beforeEach(() => {
    frames = [];
    dataset = {};
    Object.assign(page, { activeElement: body, dialog: false, floats: [] });
    Object.assign(globalThis, FAKES);
  });
  afterEach(() => {
    for (const k of Object.keys(FAKES))
      delete (globalThis as Record<string, unknown>)[k];
  });

  /** 左半分のページ b1 を出したところまで進める。native は、画面をページより前に出せる OS（macOS）か */
  async function setup({ native = true } = {}) {
    /** native 側に頼んだこと（ページの高さ・隠す・前に出す層） */
    const calls: (number | "hide" | "ui" | "pages")[] = [];
    const focused: string[] = [];
    let backs = 0;
    const [hint, setHint] = createSignal(false);
    const off = () => Promise.resolve(() => {});
    const os: DetachedPageOs = {
      placePage: async (_id, b) => void calls.push(b.h),
      hidePage: async () => void calls.push("hide"),
      layerPages: async (overlay) => {
        calls.push(overlay ? "ui" : "pages");
        return native;
      },
      focusPage: async (id) => void focused.push(id),
      answerPage: async () => {},
      onPageAsk: off,
      onPageHeld: off,
      onPageGround: off,
      onPageFocus: off,
      onPageKey: off,
    };
    const { pages, dispose } = createRoot((dispose) => ({
      dispose,
      pages: createDetachedPages({
        os,
        floating: hint,
        ground: () => undefined,
        onBack: () => backs++,
      }),
    }));
    const area: Bounds = { x: 0, y: 0, w: 400, h: 400 };
    pages.add(
      "b1",
      () => area,
      () => 0,
    );
    /** 見回りを 1 回進める。 */
    const tick = async () => {
      frames.splice(0).forEach((f) => f(performance.now()));
      await new Promise((r) => setTimeout(r));
    };
    /** 消えたものが描かれるまで待ち、その次の見回りまで進める。 */
    const painted = async () => {
      for (let i = 0; i <= PAINT_FRAMES; i++) await tick();
    };
    await tick();
    expect(calls.splice(0)).toStrictEqual([400]);
    return {
      pages,
      calls,
      focused,
      backs: () => backs,
      setHint,
      tick,
      painted,
      dispose,
    };
  }

  /** ページの下のほうに重なる、浮かべるもの */
  const onPage = { left: 300, top: 340, width: 200, height: 40 };

  describe("Detached Window のページの上に重なるもの", () => {
    it("どの Dialog でも、出ている間はページを隠し、消えた画面が描かれてから見せる", async () => {
      const s = await setup();
      page.dialog = true;
      await s.tick();
      expect(s.calls).toStrictEqual(["hide"]);
      expect(s.pages.covered()).toBe(true);
      page.dialog = false;
      for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
      expect(s.calls).toStrictEqual(["hide"]);
      await s.tick();
      expect(s.calls).toStrictEqual(["hide", 400]);
      expect(s.pages.covered()).toBe(false);
      s.dispose();
    });

    it("Dialog の間に頼まれたキーは、ページを見せてから向ける", async () => {
      const s = await setup();
      page.dialog = true;
      await s.tick();
      s.pages.focus("b1");
      await s.tick();
      expect(s.focused).toStrictEqual([]);
      page.dialog = false;
      await s.painted();
      expect(s.focused).toStrictEqual(["b1"]);
      s.dispose();
    });

    it("macOS では、浮かべるものがページに重なったら画面を前に出し、消えたらページを前に戻す", async () => {
      const s = await setup();
      page.floats = [onPage];
      await s.tick();
      expect(s.calls).toStrictEqual(["ui"]);
      expect(dataset.pageOverlay).toBe("");
      page.floats = [];
      for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
      expect(s.calls).toStrictEqual(["ui"]);
      await s.tick();
      expect(s.calls).toStrictEqual(["ui", "pages"]);
      expect(dataset.pageOverlay).toBeUndefined();
      s.dispose();
    });

    it("ページに重ならない浮かべるものでは、何もしない", async () => {
      const s = await setup();
      page.floats = [{ left: 450, top: 340, width: 200, height: 40 }];
      await s.painted();
      expect(s.calls).toStrictEqual([]);
      s.dispose();
    });

    it("ほかの OS では、浮かべるものの上まで、ページを縮める", async () => {
      const s = await setup({ native: false });
      page.floats = [onPage];
      await s.painted();
      expect(s.calls.at(-1)).toBe(onPage.top - OVERLAY_GAP);
      page.floats = [];
      await s.painted();
      expect(s.calls.at(-1)).toBe(400);
      expect(s.calls.includes("pages")).toBe(false);
      s.dispose();
    });

    it("浮かべるものが消えたとき、画面の中で使っている所から、キーを取らない", async () => {
      const s = await setup();
      page.floats = [onPage];
      await s.tick();
      page.activeElement = new El();
      page.floats = [];
      await s.painted();
      expect(s.calls.at(-1)).toBe("pages");
      expect(s.backs()).toBe(0);
      page.activeElement = body;
      page.floats = [onPage];
      await s.tick();
      page.floats = [];
      await s.painted();
      expect(s.backs()).toBe(1);
      s.dispose();
    });

    it("リーダーの案内が消えたら、待たずにページを前に戻し、キーを返す", async () => {
      const s = await setup();
      page.floats = [onPage];
      s.setHint(true);
      await s.tick();
      expect(s.calls).toStrictEqual(["ui"]);
      page.activeElement = new El();
      page.floats = [];
      s.setHint(false);
      await s.tick();
      expect(s.calls).toStrictEqual(["ui", "pages"]);
      expect(s.backs()).toBe(1);
      s.dispose();
    });
  });
}
