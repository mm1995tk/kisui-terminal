// 内蔵ブラウザのページ（子の webview）と画面（メインの webview）の、どちらを前に出すか（macOS。native 側の browser_layer）。
// 浮かべるものがページに重なっている間は、画面を前に出し、ページの場所を透かして、すりガラス越しに見せる。それ以外は、ページが前。
// どれか 1 つのページに重なれば、出しているページのどれもが、画面の後ろに回る（画面は 1 枚なので）。
// 重ねられない OS では、何もしない（ページを縮めて避ける。page_views.ts）。
// 画面に付ける印（<html> の data-page-overlay・data-pages-front）は、browser.css と、ページの上へ動かすものが見る。
import { onCleanup, onMount } from "solid-js";

import type { BrowserOs } from "../features/os.ts";
import {
  createLinger,
  groundPath,
  pageRadius,
  rectOf,
  type Bounds,
} from "./overlay.ts";

/** 前に出す層の持ち物を作る。Solid の所有者の中で呼ぶ。見回り（フレームごと）に、linger と apply か release を呼ぶ。 */
export function createPageLayers(deps: {
  os: Pick<BrowserOs, "enableOverlay" | "layerTab">;
  /** Window の地の要素。画面を前に出す間、ページの所だけ穴を空ける */
  ground: () => HTMLElement | undefined;
  /** ページ ids の四角（地に空ける穴） */
  placesOf: (ids: readonly string[]) => Bounds[];
  /** ページを前に戻した */
  onPagesFront: () => void;
}) {
  /** ページの上に浮かべるものを、縮めずに重ねられるか（macOS。native 側が答える）。分かるまでは false（縮めて避ける） */
  let native = false;
  /** 今、前に出している層。native 側に頼んでいない・ページを出していなければ null */
  let front: "ui" | "pages" | null = null;
  /** 画面より前に出してあるページ */
  const inFront = new Set<string>();
  /** 浮かべるものがページに重なっているか（見回りが最後に見たもの） */
  let floatingNow = false;
  let layerBusy = false;
  // 消えた画面が描かれるまで、浮かべるものを、まだ出ているものとして扱う（overlay.ts の PAINT_FRAMES）
  const floatLingers = createLinger();
  /** release のたびに増やす（頼んでいる間に放した古い答えを捨てる） */
  let layerGen = 0;

  /** 画面を前に出している間だけ、ページの場所を透かして、すりガラスの色をかぶせる（browser.css） */
  function setFrost(on: boolean) {
    const root = document.documentElement;
    if (on) root.dataset.pageOverlay = "";
    else {
      delete root.dataset.pageOverlay;
      // 地に空けた穴を、ふさぐ
      deps.ground()?.style.removeProperty("clip-path");
    }
  }

  /**
   * ページが画面より前にある間、印を付ける。ページの上へ動かすものは、これが消えてから動かし始める
   * （Workspace switcher。views/main_window/sidebar/switcher/slide.ts）
   */
  function setPagesFront(on: boolean) {
    const root = document.documentElement;
    if (on) root.dataset.pagesFront = "";
    else delete root.dataset.pagesFront;
  }

  const frosted = () =>
    document.documentElement.dataset.pageOverlay !== undefined;

  /** 透かしている間、ページのまわりの地に、ページ ids の所だけ穴を空ける */
  function cutGround(ids: readonly string[]) {
    const el = deps.ground();
    if (!el || !frosted()) return;
    const path = groundPath(rectOf(el), deps.placesOf(ids), pageRadius());
    if (el.style.clipPath !== path) el.style.clipPath = path;
  }

  /**
   * 前に出す層を、floating に合わせる。ids は、今見せているページ（1 つ以上）。画面が前にある間は、
   * いつも透かしておく（透かしていない画面が前にあると、その間、ページの場所が空いて見える）。画面を前に出すときは、透かして
   * から次のフレームで native 側に頼み、ページを前に戻すときは、native 側の切り替えが済んでから透かしをやめる。
   */
  function setLayer(ids: readonly string[], floating: boolean) {
    if (!native || layerBusy) return;
    // 画面を前に出すのは 1 回でよい（どのページよりも前に出る）。ページは 1 つずつ前に出す
    const todo = floating
      ? front === "ui"
        ? []
        : ids.slice(0, 1)
      : ids.filter((id) => !inFront.has(id));
    if (todo.length === 0) {
      // 透かしただけで、画面を前に出す前に、重なるものが無くなった
      if (!floating) setFrost(false);
      return;
    }
    if (floating && !frosted()) {
      setFrost(true);
      cutGround(ids);
      return;
    }
    layerBusy = true;
    const gen = layerGen;
    // 前に戻すと頼んだら、済む前から印を付ける（済むまでの間に動かし始めると、途中でページが上に出る）
    if (!floating) setPagesFront(true);
    Promise.all(todo.map((id) => deps.os.layerTab(id, floating)))
      .then(() => {
        if (gen !== layerGen) return;
        if (floating) {
          front = "ui";
          inFront.clear();
        } else {
          front = "pages";
          for (const id of todo) inFront.add(id);
        }
        setFrost(floating);
        if (floating) setPagesFront(false);
        cutGround(ids);
        if (!floating) deps.onPagesFront();
      })
      .catch(() => {})
      .finally(() => (layerBusy = false));
  }

  onMount(() => {
    let disposed = false;
    // 重ねられない OS では、ページを縮めて避けるまま
    void deps.os
      .enableOverlay()
      .then((ok) => (native = ok && !disposed))
      .catch(() => {});
    onCleanup(() => {
      disposed = true;
      native = false;
      setFrost(false);
      setPagesFront(false);
    });
  });

  return {
    /** 浮かべるものを、ページを縮めずに重ねられるか。答えが来るまでは false */
    native: () => native,
    /** 画面を、ページより前に出しているか */
    uiInFront: () => front === "ui",
    /** 浮かべるものがページに重なっているか（重なっている間は、ページにキーを向けない） */
    floating: () => floatingNow,
    /**
     * 見回りで見た、浮かべるものがページに重なっているか（floating）を受けて、重なっているものとして扱うかを返す。
     * 画面を前に出していた（uiInFront）なら、重なるものが消えても、消えた画面が描かれるまでは、まだ重なっているものとする
     */
    linger(floating: boolean, uiInFront: boolean): boolean {
      const lingering = floatLingers(floating);
      floatingNow = uiInFront ? lingering : floating;
      return floatingNow;
    },
    /** 見せているページ ids（1 つ以上）と画面の、どちらを前に出すかを、floating に合わせる */
    apply(ids: readonly string[], floating: boolean) {
      cutGround(ids);
      setLayer(ids, floating);
    },
    /** ページを 1 つも出さない間（ターミナルだけの Tab・新しいタブのページ・隠している間）は、透かしをやめる。次に出すとき、層を決め直す */
    release() {
      if (!native) return;
      front = null;
      inFront.clear();
      floatingNow = false;
      layerGen++;
      setFrost(false);
      setPagesFront(false);
    },
    /** 出しているページが、画面より前に来た（作った・Detached Window から戻った）。画面を前に出していたなら、出し直させる */
    raised() {
      if (front === "ui") front = null;
    },
    /** ページ id を隠した・外した。次に出すとき、前に出し直す */
    forget(id: string) {
      inFront.delete(id);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");
  const { fakeScreen } = await import("../tests/support/screen.ts");
  const { PAINT_FRAMES } = await import("./overlay.ts");

  const screen = fakeScreen(PAINT_FRAMES);

  /** ページ b1 を前に出したところから。calls は、native 側に頼んだ層（ui は画面、pages はページを前に）と、ページを前に戻した知らせ。 */
  async function setup() {
    const calls: string[] = [];
    const clip = { clipPath: "", removeProperty: () => (clip.clipPath = "") };
    const { layers, dispose } = createRoot((dispose) => ({
      dispose,
      layers: createPageLayers({
        os: {
          enableOverlay: async () => true,
          layerTab: async (_id, overlay) =>
            void calls.push(overlay ? "ui" : "pages"),
        },
        ground: () =>
          ({
            style: clip,
            getBoundingClientRect: () => ({
              left: 0,
              top: 0,
              width: 50,
              height: 50,
            }),
          }) as unknown as HTMLElement,
        placesOf: (ids) => ids.map(() => ({ x: 10, y: 10, w: 20, h: 20 })),
        onPagesFront: () => calls.push("back"),
      }),
    }));
    await Promise.resolve();
    /** 見回りを 1 回進める。floating は、浮かべるものがページに重なっているか */
    const tick = async (floating: boolean) => {
      layers.apply(["b1"], layers.linger(floating, layers.uiInFront()));
      await screen.tick();
    };
    await tick(false);
    expect(calls.splice(0)).toStrictEqual(["pages", "back"]);
    return { layers, calls, clip, tick, dispose };
  }
  /** 画面に付けた印：ページが画面より前にある、透かしている */
  const marks = () => Object.keys(screen.dataset).sort();

  describe("createPageLayers", () => {
    it("重なったら、先に透かし（地に穴を空け）、次のフレームで画面を前に出す。消えたら、ページを前に戻してから、透かしをやめる", async () => {
      const s = await setup();
      expect(marks()).toStrictEqual(["pagesFront"]);
      await s.tick(true);
      // 透かしていない画面が前に出ると、ページの場所が空いて見える
      expect(s.calls).toStrictEqual([]);
      expect(marks()).toStrictEqual(["pageOverlay", "pagesFront"]);
      expect(s.clip.clipPath).not.toBe("");
      await s.tick(true);
      expect(s.calls).toStrictEqual(["ui"]);
      expect(marks()).toStrictEqual(["pageOverlay"]);
      // 消えた画面が描かれるまでは、前に戻さない
      for (let i = 0; i < PAINT_FRAMES; i++) await s.tick(false);
      expect(s.calls).toStrictEqual(["ui"]);
      expect(marks()).toStrictEqual(["pageOverlay"]);
      await s.tick(false);
      expect(s.calls).toStrictEqual(["ui", "pages", "back"]);
      expect(marks()).toStrictEqual(["pagesFront"]);
      expect(s.clip.clipPath).toBe("");
      s.dispose();
      expect(marks()).toStrictEqual([]);
    });

    it("描かれるのを待つ間に、また重なるものが出たら、画面を前に出したままにする", async () => {
      const s = await setup();
      for (const on of [true, true, false, true, true, true]) await s.tick(on);
      expect(s.calls).toStrictEqual(["ui"]);
      s.dispose();
    });

    it("透かしただけで重なるものが無くなったら、画面を前に出さずに透かしをやめる", async () => {
      const s = await setup();
      await s.tick(true);
      await s.tick(false);
      expect(s.calls).toStrictEqual([]);
      expect(marks()).toStrictEqual(["pagesFront"]);
      s.dispose();
    });

    it("ページを出さない間は、印を外す。また出したら、ページを前に出し直す", async () => {
      const s = await setup();
      await s.tick(true);
      await s.tick(true);
      s.layers.release();
      expect(marks()).toStrictEqual([]);
      expect(s.layers.floating()).toBe(false);
      await s.tick(false);
      await s.tick(false);
      expect(s.calls).toStrictEqual(["ui", "pages", "back"]);
      s.dispose();
    });
  });
}
