// 文章の上のポインタ。行と桁に直して shj に送る。何が起きるか（カーソルを動かす・語を選ぶ・ホバーを出す）は shj が決める。

import type { Place } from "../../../features/editor/wire.ts";
import type { EditorUi } from "./context.ts";
import type { TextSurface } from "./textSurface.ts";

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
  let restTimer = 0;
  let rested: Place | undefined;
  /** 最後にポインタがあった、画面の場所 */
  let seen = { x: NaN, y: NaN };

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
    clearTimeout(restTimer);
    restTimer = 0;
    rested = undefined;
    seen = { x: e.clientX, y: e.clientY };
    const start = placeOf(e);
    let last = surface.at(start.x, start.y);
    let point = start;
    let moved = false;
    send({ t: "press", key, ...last, clicks: Math.max(1, e.detail) });
    el.setPointerCapture(e.pointerId);
    const drag = () => {
      const at = surface.at(point.x, point.y);
      const outside = point.y < 0 || point.y >= point.height;
      if (same(last, at) && !outside) return;
      moved ||= !same(last, at);
      last = at;
      send({ t: "drag", key, ...at });
    };
    const again = window.setInterval(() => {
      if (point.y < 0 || point.y >= point.height) drag();
    }, DRAG_AGAIN_MS);
    const onMove = (ev: PointerEvent) => {
      point = placeOf(ev);
      drag();
    };
    const end = (ev: PointerEvent) => {
      clearInterval(again);
      el.removeEventListener("pointermove", onMove);
      el.removeEventListener("pointerup", end);
      el.removeEventListener("pointercancel", end);
      send({ t: "release", key, ...last });
      if (url && !moved && ev.type === "pointerup") ui.openUrl(url);
    };
    el.addEventListener("pointermove", onMove);
    el.addEventListener("pointerup", end);
    el.addEventListener("pointercancel", end);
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
    restTimer = window.setTimeout(() => {
      restTimer = 0;
      if (rested && !same(at, rested)) send({ t: "rest", key, ...rested });
    }, REST_MS);
  };

  const onLeave = (e: PointerEvent) => {
    clearTimeout(restTimer);
    restTimer = 0;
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
    clearTimeout(restTimer);
    el.removeEventListener("pointerdown", onDown);
    el.removeEventListener("pointermove", onRest);
    el.removeEventListener("pointerleave", onLeave);
  };
}
