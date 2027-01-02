// Workspace switcher で、サイドバーの中身（.sidebar-tabs）を右へずらす・元の所へ戻す動きの段階。見た目と速さは switcher.css。
// - start：選び始めて、ずれ始める前（まだその場にある）。
// - open：右隣（グリッドの上）へずれて、空いた所にワークスペースの一覧が出ている。
// - leaving：選び終えて、元の所へ戻る間。
// 開く動きは閉じる動きの逆回し：どちらも、同じ要素の同じ transition で動く。
import {
  createEffect,
  createMemo,
  createSignal,
  on,
  onCleanup,
  untrack,
} from "solid-js";

import { screenBox } from "../../css_zoom.ts";
import type { Switcher } from "./create_switcher.ts";

/** 内蔵ブラウザのページが画面の後ろに回るのを待つ、フレームの数の上限（過ぎたら、待たずに動かす） */
const MAX_WAIT_FRAMES = 10;

/** 内蔵ブラウザのページ（子の webview）が、画面より前にあるか（pane-apps/browser/ui/views/page_layers.ts が付ける印） */
const pagesInFront = () =>
  document.documentElement.dataset.pagesFront !== undefined;

/** 今出しているもの。 */
interface Held {
  p: Switcher;
  /** 選び終えて、元の所へ戻る途中か */
  leaving: boolean;
}

/** サイドバーの、ずらす動きの状態を作る。 */
export function createSwitcherSlide(deps: {
  switcher: () => Switcher | undefined;
  /** ずらす要素（.sidebar-tabs） */
  tabs: () => HTMLElement;
}) {
  /** 右へずらしたか。ワークスペースの一覧を描き終えた次のフレームで true にする（描く処理と重なると、動きの初めのコマが飛ぶ） */
  const [slid, setSlid] = createSignal(false);
  /** 元の所へ戻り終わったもの（戻る途中の held の値そのもの） */
  const [returned, setReturned] = createSignal<Held>();
  /**
   * 今出しているもの。選び終えても、戻り終わるまでは、出していたものを出したままにする
   * （1 つの値にまとめて、間に「何も出していない」時を作らない。作ると、一覧が作り直されて、薄くなる動きをせずに消える）
   */
  const held = createMemo<Held | undefined>((prev) => {
    const p = deps.switcher();
    const done = returned();
    if (p) return { p, leaving: false };
    if (prev?.leaving) return prev === done ? undefined : prev;
    return prev && untrack(slid) ? { p: prev.p, leaving: true } : undefined;
  });
  let frame = 0;
  onCleanup(() => cancelAnimationFrame(frame));

  createEffect(
    on(
      () => deps.switcher() !== undefined,
      (open) => {
        cancelAnimationFrame(frame);
        if (!open) {
          setSlid(false);
          return;
        }
        let waited = 0;
        const start = () => {
          // ページが前にある間に動かすと、ずれてくるサイドバーがページの後ろに隠れる
          if (pagesInFront() && waited++ < MAX_WAIT_FRAMES) {
            frame = requestAnimationFrame(start);
            return;
          }
          // 閉じているサイドバー（display: none）から始めるときも動くよう、ずらす前の形を一度決めさせる
          // （zoom-outside: 測った値は使わない）
          screenBox(deps.tabs());
          setSlid(true);
        };
        frame = requestAnimationFrame(start);
      },
    ),
  );
  // 戻り終わるのを待つ。動いていなければ（動きを減らす設定・ずれる前にやめた）、すぐ終わる
  createEffect(() => {
    const h = held();
    if (!h?.leaving) return;
    const running = deps
      .tabs()
      .getAnimations()
      .map((a) => a.finished);
    void Promise.allSettled(running).then(() => setReturned(h));
  });

  return {
    /** 今の段階（.sidebar-column の data-switching）。選んでいなければ undefined */
    phase: (): "start" | "open" | "leaving" | undefined => {
      const h = held();
      if (!h) return undefined;
      if (h.leaving) return "leaving";
      return slid() ? "open" : "start";
    },
    /** ワークスペースの一覧と Key footer を出すための持ち物（戻る間は、選び終えたもの） */
    shown: () => held()?.p,
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  let frames: (() => void)[] = [];
  let dataset: Record<string, string> = {};
  /** 動いている transition を終わらせる */
  let finish: (() => void)[] = [];

  beforeEach(() => {
    frames = [];
    finish = [];
    dataset = {};
    Object.assign(globalThis, {
      document: { documentElement: { dataset } },
      requestAnimationFrame: (f: () => void) => frames.push(f),
      cancelAnimationFrame: () => (frames = []),
    });
  });
  afterEach(() => {
    for (const k of [
      "document",
      "requestAnimationFrame",
      "cancelAnimationFrame",
    ])
      delete (globalThis as Record<string, unknown>)[k];
  });

  const tick = () => frames.splice(0).forEach((f) => f());
  const settle = () => new Promise((r) => setTimeout(r));
  const opened = () => ({}) as unknown as Switcher;

  function setup() {
    const [switcher, setSwitcher] = createSignal<Switcher>();
    /** 描くもの（<Show keyed> が見る値）の移り変わり */
    const shown: (Switcher | undefined)[] = [];
    const { slide, dispose } = createRoot((dispose) => {
      const slide = createSwitcherSlide({
        switcher,
        tabs: () =>
          ({
            getBoundingClientRect: () => ({}),
            getAnimations: () => [
              { finished: new Promise<void>((r) => finish.push(r)) },
            ],
          }) as unknown as HTMLElement,
      });
      const drawn = createMemo(() => slide.shown());
      createEffect(() => shown.push(drawn()));
      return { slide, dispose };
    });
    return {
      slide,
      shown,
      dispose,
      set: (p: Switcher | undefined) => setSwitcher(() => p),
    };
  }

  describe("サイドバーをずらす段階", () => {
    it("閉じても、戻り終わるまでは同じものを出したままにする（間に、何も出さない時を作らない）", async () => {
      const s = setup();
      const p = opened();
      s.set(p);
      tick();
      expect(s.slide.phase()).toBe("open");
      s.set(undefined);
      expect(s.slide.phase()).toBe("leaving");
      finish.forEach((f) => f());
      await settle();
      expect(s.slide.phase()).toBeUndefined();
      expect(s.shown).toStrictEqual([undefined, p, undefined]);
      s.dispose();
    });

    it("戻る途中に開き直したら、前のものの戻り終わりで、新しいものを消さない", async () => {
      const s = setup();
      s.set(opened());
      tick();
      s.set(undefined);
      const next = opened();
      s.set(next);
      finish.forEach((f) => f());
      await settle();
      expect(s.slide.shown()).toBe(next);
      expect(s.slide.phase()).not.toBe("leaving");
      s.dispose();
    });

    it("内蔵ブラウザのページが前にある間は、後ろに回るまでずらさない", () => {
      const s = setup();
      dataset.pagesFront = "";
      s.set(opened());
      tick();
      tick();
      expect(s.slide.phase()).toBe("start");
      delete dataset.pagesFront;
      tick();
      expect(s.slide.phase()).toBe("open");
      s.dispose();
    });

    it("ページが後ろに回らなくても、待ち続けずにずらす", () => {
      const s = setup();
      dataset.pagesFront = "";
      s.set(opened());
      for (let i = 0; i < 11; i++) tick();
      expect(s.slide.phase()).toBe("open");
      s.dispose();
    });

    it("ずれ始める前に選び終えたら、戻る動きを待たずに、すぐ消す", () => {
      const s = setup();
      s.set(opened());
      s.set(undefined);
      expect(s.slide.phase()).toBeUndefined();
      s.dispose();
    });
  });
}
