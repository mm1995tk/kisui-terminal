// 文章の上のポインタ。行と桁に直して shj に送る。何が起きるか（カーソルを動かす・語を選ぶ・ホバーを出す）は shj が決める。

import type { Place } from "../../schema/wire.ts";
import type { EditorUi } from "./context.ts";
import type { TextSurface } from "./textSurface.ts";
import type { ToEditor } from "../../schema/wire.ts";

/** 文章の外を指したまま引いている間、同じ drag を送り直す間隔（ms）。shj が、その向きへスクロールさせる。 */
const DRAG_AGAIN_MS = 50;
/** ポインタが動いたことを知らせる間隔（ms）。 */
const REST_MS = 60;

const same = (a: Place | undefined, b: Place) =>
  a?.row === b.row && a.col === b.col;

/** el の上のポインタを追い、shj に送り始める。返す関数でやめる。 */
export function trackPointer(
  el: HTMLElement,
  surface: TextSurface,
  ui: EditorUi,
): () => void {
  const { key } = surface;
  const { send } = ui;
  let restTimer: ReturnType<typeof setTimeout> | undefined;
  let rested: Place | undefined;
  /** 最後にポインタがあった、画面の場所 */
  let seen = { x: NaN, y: NaN };
  /** 引いている途中なら、それを終わらせる */
  let stopDrag: (() => void) | undefined;

  const placeOf = (e: PointerEvent) => {
    const r = el.getBoundingClientRect();
    return { x: e.clientX - r.left, y: e.clientY - r.top, height: r.height };
  };

  const onDown = (e: PointerEvent) => {
    if (e.button !== 0) return;
    const target = e.target as HTMLElement;
    const act = target.closest<HTMLElement>("[data-do]")?.dataset.do;
    if (act) return send({ t: "do", do: act });
    const url = target.closest<HTMLElement>("[data-url]")?.dataset.url;
    stopDrag?.();
    clearTimeout(restTimer);
    restTimer = undefined;
    rested = undefined;
    seen = { x: e.clientX, y: e.clientY };
    const start = placeOf(e);
    let last = surface.at(start.x, start.y);
    let point = start;
    let moved = false;
    send({
      t: "press",
      key,
      ...last,
      right: surface.onRightHalf(start.x),
      clicks: Math.max(1, e.detail),
    });
    el.setPointerCapture(e.pointerId);
    const drag = () => {
      const at = surface.at(point.x, point.y);
      const outside = point.y < 0 || point.y >= point.height;
      if (same(last, at) && !outside) return;
      moved ||= !same(last, at);
      last = at;
      // shj は、引いた所を、見えていると思っている範囲で切る
      surface.reportNow();
      send({ t: "drag", key, ...at });
    };
    const again = setInterval(() => {
      if (point.y < 0 || point.y >= point.height) drag();
    }, DRAG_AGAIN_MS);
    const onMove = (ev: PointerEvent) => {
      point = placeOf(ev);
      drag();
    };
    const stop = () => {
      stopDrag = undefined;
      clearInterval(again);
      el.removeEventListener("pointermove", onMove);
      el.removeEventListener("pointerup", onUp);
      el.removeEventListener("pointercancel", stop);
      send({ t: "release", key, ...last });
    };
    const onUp = () => {
      stop();
      if (url && !moved) ui.openUrl(url);
    };
    el.addEventListener("pointermove", onMove);
    el.addEventListener("pointerup", onUp);
    el.addEventListener("pointercancel", stop);
    stopDrag = stop;
  };

  const onRest = (e: PointerEvent) => {
    if (e.buttons !== 0) return;
    // 文章がスクロールすると、ポインタが動かなくても pointermove が来る
    if (e.clientX === seen.x && e.clientY === seen.y) return;
    seen = { x: e.clientX, y: e.clientY };
    const p = placeOf(e);
    const at = surface.at(p.x, p.y);
    if (restTimer) {
      rested = at;
      return;
    }
    if (same(rested, at)) return;
    rested = at;
    send({ t: "rest", key, ...at });
    restTimer = setTimeout(() => {
      restTimer = undefined;
      if (rested && !same(at, rested)) send({ t: "rest", key, ...rested });
    }, REST_MS);
  };

  const onLeave = (e: PointerEvent) => {
    clearTimeout(restTimer);
    restTimer = undefined;
    rested = undefined;
    if (e.buttons !== 0) return;
    // ポップアップの上に移った間は、まだ文章の上とみなす（ポインタで出したホバーを読めるように）
    const to = e.relatedTarget;
    if (to instanceof Element && to.closest(".ed-popup")) return;
    send({ t: "leave" });
  };

  el.addEventListener("pointerdown", onDown);
  el.addEventListener("pointermove", onRest);
  el.addEventListener("pointerleave", onLeave);
  return () => {
    // 引いている途中に外れると、pointerup も pointercancel も来ない
    stopDrag?.();
    clearTimeout(restTimer);
    el.removeEventListener("pointerdown", onDown);
    el.removeEventListener("pointermove", onRest);
    el.removeEventListener("pointerleave", onLeave);
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  /** 高さ 100px の文章。1 行 10px、1 桁 10px。 */
  function text(link?: string) {
    const el = Object.assign(new EventTarget(), {
      getBoundingClientRect: () => ({ left: 0, top: 0, height: 100 }),
      setPointerCapture: () => {},
      closest: (q: string) =>
        link && q === "[data-url]" ? { dataset: { url: link } } : null,
    });
    /** まだ知らせていない位置 */
    let unsaid: number | undefined;
    const sent: string[] = [];
    const opened: string[] = [];
    const surface: Pick<
      TextSurface,
      "key" | "at" | "onRightHalf" | "reportNow"
    > = {
      key: "0.text",
      at: (x, y) => ({ row: Math.floor(y / 10), col: Math.floor(x / 10) }),
      onRightHalf: (x) => x % 10 >= 5,
      reportNow: () => {
        if (unsaid !== undefined) sent.push(`view ${unsaid}`);
        unsaid = undefined;
      },
    };
    const off = trackPointer(
      el as unknown as HTMLElement,
      surface as TextSurface,
      {
        send: (m: ToEditor) =>
          sent.push(
            "col" in m
              ? `${m.t} ${m.row}:${m.col}${"right" in m && m.right ? " right" : ""}`
              : m.t,
          ),
        openUrl: (url: string) => opened.push(url),
      } as unknown as EditorUi,
    );
    return {
      sent,
      opened,
      off,
      scrolled: (top: number) => (unsaid = top),
      on: (type: string, x: number, y: number) =>
        el.dispatchEvent(
          Object.assign(new Event(type), {
            button: 0,
            buttons: 1,
            detail: 1,
            pointerId: 1,
            clientX: x,
            clientY: y,
          }),
        ),
    };
  }

  describe("trackPointer", () => {
    beforeEach(() =>
      vi.useFakeTimers({
        toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval"],
      }),
    );
    afterEach(() => vi.useRealTimers());

    it("押す・引く・離すを、行と桁で送る。文章の外では、同じ drag を送り直す", () => {
      const t = text();
      t.on("pointerdown", 10, 10);
      t.on("pointermove", 12, 12);
      t.on("pointermove", 20, 30);
      t.on("pointermove", 20, 120);
      vi.advanceTimersByTime(100);
      t.on("pointerup", 20, 120);
      vi.advanceTimersByTime(1000);
      expect(t.sent).toStrictEqual([
        "press 1:1",
        "drag 3:2",
        "drag 12:2",
        "drag 12:2",
        "drag 12:2",
        "release 12:2",
      ]);
    });

    it("桁の右半分を押したら、そう送る", () => {
      const t = text();
      t.on("pointerdown", 14, 10);
      t.on("pointerup", 14, 10);
      t.on("pointerdown", 15, 10);
      t.on("pointerup", 15, 10);
      expect(t.sent).toStrictEqual([
        "press 1:1",
        "release 1:1",
        "press 1:1 right",
        "release 1:1",
      ]);
    });

    it("まだ知らせていない位置があれば、drag の前に知らせる", () => {
      const t = text();
      t.scrolled(100);
      t.on("pointerdown", 10, 10);
      t.on("pointermove", 20, 30);
      t.on("pointermove", 20, 40);
      t.scrolled(103);
      t.on("pointermove", 20, 50);
      expect(t.sent).toStrictEqual([
        "press 1:1",
        "view 100",
        "drag 3:2",
        "drag 4:2",
        "view 103",
        "drag 5:2",
      ]);
    });

    it("引いている途中に外れたら、離したことにして、送り直すのをやめる", () => {
      const t = text("https://example.com/");
      t.on("pointerdown", 10, 10);
      t.on("pointermove", 20, 120);
      t.off();
      t.on("pointerup", 20, 120);
      vi.advanceTimersByTime(1000);
      expect(t.sent).toStrictEqual(["press 1:1", "drag 12:2", "release 12:2"]);
      expect(t.opened).toStrictEqual([]);
    });

    it("リンクは、引かずに離したときだけ開く", () => {
      const t = text("https://example.com/");
      t.on("pointerdown", 10, 10);
      t.on("pointerup", 10, 10);
      t.on("pointerdown", 10, 10);
      t.on("pointermove", 40, 10);
      t.on("pointerup", 40, 10);
      t.on("pointerdown", 10, 10);
      t.on("pointercancel", 10, 10);
      expect(t.opened).toStrictEqual(["https://example.com/"]);
    });
  });
}
