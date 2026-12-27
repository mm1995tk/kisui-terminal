// Detached Window に置いた、内蔵ブラウザのタブのページ（#608）の置き場所の世話。ページは、殻がこの Window に移した子の webview で、
// 画面（DOM）の上に重なる。Pane の四角を測って殻に渡し、隠す間（1 つの Pane だけを出している間・Dialog の間）は隠す。
// 案内（リーダーとリサイズモードの案内）は、macOS ではページを縮めずに、画面をページより前に出して重ねる。重ねられない OS では、置く側（page.tsx）が
// 案内の分だけ Pane を縮める。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  type Accessor,
} from "solid-js";

import type { DetachedPageOs } from "#apps/browser/features/detachedPage.ts";
import type { Placement } from "#apps/browser/features/os.ts";
import type { PageAnswer, PageAsk } from "#apps/browser/features/pageAsk.ts";
import { samePlace } from "#apps/browser/features/placement.ts";
import { groundPath, placeIn, type Bounds } from "#apps/browser/ui/overlay.ts";
import { releaseScreenKeys } from "#apps/browser/ui/pageKeys.ts";

/** 置けなかったページ（まだこの Window に移っていない）を、置き直してみるまでの時間（ミリ秒）。 */
const RETRY_MS = 200;

/** createDetachedPages が返す持ち物。 */
export type DetachedPages = ReturnType<typeof createDetachedPages>;

/** ページを置く場所 1 つ。 */
interface Area {
  /** 今、ページを出す四角（出さない間は undefined） */
  rect: () => Bounds | undefined;
  /** ページの角の丸み（CSS ピクセル） */
  radius: () => number;
  /** 殻に渡した場所。隠していれば null、まだ何も渡していなければ undefined */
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
      // 殻は、ページを置き直すたびに同じ問いを送り直す（番号が同じなら、入れかけの字を残す）
      if (was.get(id)?.id === ask?.id) return was;
      const now = new Map(was);
      if (ask) now.set(id, ask);
      else now.delete(id);
      return now;
    });
  }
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

  function place(id: string, a: Area, now: number): Bounds | undefined {
    const rect = a.rect();
    const at = rect
      ? placeIn(
          rect,
          { w: window.innerWidth, h: window.innerHeight },
          1,
          a.radius(),
        )
      : null;
    if (a.placed !== undefined && samePlace(a.placed, at)) return rect;
    if (now < a.retryAt) return rect;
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
    return rect;
  }

  // Pane の四角が変わるのは、Window の大きさのほかに、入れ替え・Pane border・案内などもある。ページがある間は毎フレーム見て、
  // 変わったときだけ殻に送る（Main Window の pageViews.ts と同じ）
  createEffect(() => {
    if (count() === 0) return;
    let raf = requestAnimationFrame(function tick(now) {
      raf = requestAnimationFrame(tick);
      const rects = [...areas].flatMap(([id, a]) => place(id, a, now) ?? []);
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
        else if (deps.floating())
          document.documentElement.dataset.pageOverlay = "";
      })
      .catch(() => {});
  }
  // 案内を出したら、画面をページより前に出す。消えたら、ページを前に戻す。ページを持っていない間は何もしない
  createEffect((was: boolean) => {
    const on = deps.floating() && count() > 0;
    if (on === was || !canFloat()) return on;
    if (on) toFront();
    else
      void os
        .layerPages(false)
        .catch(() => {})
        .finally(() => {
          delete document.documentElement.dataset.pageOverlay;
          deps.onBack();
        });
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
        // 問いは、ページを置くと、殻が送り直す
        setAsks(new Map());
        // ページが移ってきた・作り直された（プロキシが替わった。#614）。隠れているので、場所が同じでも置き直す
        for (const a of areas.values()) {
          a.placed = undefined;
          a.retryAt = 0;
        }
        // 前に来た新しいページの上に、画面を出し直す。案内が出ていなければ、キーを、向けている Pane に向け直す
        // （隠れた・作り直されたページは、持っていたキーを失っている）
        if (deps.floating() && canFloat()) toFront();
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
