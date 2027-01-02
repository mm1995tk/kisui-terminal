// 浮かせた Pane をつかんで動かす・大きさを変える仕組み（PaneGrid が使う）。
import { fitFloat, sizeFloat } from "./float.ts";
import type { Rect } from "./tree.ts";

/** 押してからこれだけ動いたら、動かし始める（px）。帯を押しただけでは動かさない */
const START = 3;

/** ボタンを離した後の動きが先に届いたとき、離したことが届くのを待つ時間（ms） */
export const RELEASE_MS = 100;

/** window で受けるときの付け方。途中の要素が止めても受ける */
const CAPTURE = { capture: true };

/** 押したら自分の動きをするもの。そこからは、つかんで動かさない */
const PRESSABLE =
  "button, a, input, select, textarea, summary, [role=button], [role=tab], [contenteditable]";

/** createFloatDrag が返す持ち物。 */
export interface FloatDrag {
  /** 帯を押した（pointerdown）。帯の中のボタンや入力欄を押したときは、何もしない */
  move: (e: PointerEvent) => void;
  /** 角のつまみを押した（pointerdown） */
  size: (e: PointerEvent) => void;
}

/** つかんで動かす持ち物を作る。grid は並びの要素、rect は今の場所、onRect は場所を変える操作。 */
export function createFloatDrag(deps: {
  grid: () => HTMLElement;
  rect: () => Rect | undefined;
  onRect: (rect: Rect) => void;
}): FloatDrag {
  function track(
    e: PointerEvent,
    slack: number,
    next: (from: Rect, x: number, y: number) => Rect,
  ) {
    const from = deps.rect();
    if (e.button !== 0 || !from) return;
    const el = e.currentTarget as HTMLElement;
    const grid = deps.grid();
    const [w, h] = [grid.clientWidth || 1, grid.clientHeight || 1];
    let started = slack === 0;
    if (started) el.setPointerCapture(e.pointerId);
    /** ポインタのある所 ev まで動かす */
    const follow = (ev: PointerEvent) => {
      const [x, y] = [ev.clientX - e.clientX, ev.clientY - e.clientY];
      if (!started) {
        if (Math.hypot(x, y) < slack) return;
        started = true;
        el.setPointerCapture(e.pointerId);
      }
      deps.onRect(next(from, x / w, y / h));
    };
    let released: ReturnType<typeof setTimeout> | undefined;
    const move = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId || released !== undefined) return;
      // もう離している。離してすぐなら、離したこと（pointerup）が続けて届く（動きながら離すと、最後の動きが先に届くことがある）。
      // 届かなければ、Window の外で離したなどなので、動かさずに終わる
      if (ev.buttons === 0) released = setTimeout(end, RELEASE_MS);
      else follow(ev);
    };
    const up = (ev: PointerEvent) => {
      if (ev.pointerId !== e.pointerId) return;
      // 最後の動きは、離したことにまとめられて pointermove が来ないことがあるので、離した所まで動かす
      if (ev.type === "pointerup") follow(ev);
      end();
    };
    const end = () => {
      clearTimeout(released);
      window.removeEventListener("pointerdown", end, CAPTURE);
      window.removeEventListener("pointermove", move, CAPTURE);
      window.removeEventListener("pointerup", up, CAPTURE);
      window.removeEventListener("pointercancel", up, CAPTURE);
    };
    // 帯ではなく window で受ける。速く引くと、最初の動きでもうポインタが帯の外にあり、帯には届かないため
    window.addEventListener("pointermove", move, CAPTURE);
    // 次に押したら、前のものは終わっている
    window.addEventListener("pointerdown", end, CAPTURE);
    window.addEventListener("pointerup", up, CAPTURE);
    window.addEventListener("pointercancel", up, CAPTURE);
  }
  return {
    move(e) {
      if ((e.target as Element).closest(PRESSABLE)) return;
      track(e, START, (r, x, y) => fitFloat({ ...r, x: r.x + x, y: r.y + y }));
    },
    size(e) {
      e.preventDefault();
      track(e, 0, sizeFloat);
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  const RECT: Rect = { x: 0.2, y: 0.2, w: 0.4, h: 0.4 };

  /** 1000x1000 の並びの、浮かせた Pane の帯を押したところ（座標は 300, 210）。 */
  function press(on: { pressable?: boolean } = {}) {
    let rect = RECT;
    const captured: number[] = [];
    const drag = createFloatDrag({
      grid: () => ({ clientWidth: 1000, clientHeight: 1000 }) as HTMLElement,
      rect: () => rect,
      onRect: (r) => (rect = r),
    });
    drag.move({
      button: 0,
      pointerId: 1,
      clientX: 300,
      clientY: 210,
      target: { closest: () => (on.pressable ? {} : null) },
      currentTarget: { setPointerCapture: (id: number) => captured.push(id) },
    } as unknown as PointerEvent);
    return { rect: () => rect, captured };
  }

  /** window に届いたポインタの知らせ（帯の外にあるときも、window には届く）。 */
  function fire(type: string, x: number, y: number, more: object = {}) {
    const e = Object.assign(new Event(type), {
      pointerId: 1,
      buttons: 1,
      clientX: x,
      clientY: y,
      ...more,
    });
    window.dispatchEvent(e);
  }

  describe("createFloatDrag", () => {
    const was = globalThis.window;
    beforeEach(() => {
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
      globalThis.window = new EventTarget() as Window & typeof globalThis;
    });
    afterEach(() => {
      vi.useRealTimers();
      globalThis.window = was;
    });

    it("最初の動きでポインタが帯の外へ出ても、動く", () => {
      const { rect, captured } = press();
      fire("pointermove", 300, 310);
      expect(Math.abs(rect().y - 0.3) < 1e-9).toBeTruthy();
      expect(captured).toStrictEqual([1]);
    });

    it("少ししか動いていなければ動かさず、離したら終わる", () => {
      const { rect, captured } = press();
      fire("pointermove", 301, 211);
      expect(rect()).toStrictEqual(RECT);
      fire("pointerup", 301, 211, { buttons: 0 });
      fire("pointermove", 400, 400);
      expect(rect()).toStrictEqual(RECT);
      expect(captured).toStrictEqual([]);
    });

    it("最後に動いた所で離したら、そこまで動く。取り消されたときは、離した所へ動かさない", () => {
      const up = press();
      fire("pointermove", 390, 210);
      fire("pointerup", 400, 210, { buttons: 0 });
      expect(Math.abs(up.rect().x - 0.3) < 1e-9).toBeTruthy();
      const cancelled = press();
      fire("pointermove", 390, 210);
      fire("pointercancel", 0, 0, { buttons: 0 });
      expect(Math.abs(cancelled.rect().x - 0.29) < 1e-9).toBeTruthy();
    });

    it("離した後の動きが先に届いても、離した所まで動く。離したことが届かなければ、動かさずに終わる", () => {
      const up = press();
      fire("pointermove", 390, 210);
      fire("pointermove", 400, 210, { buttons: 0 });
      fire("pointerup", 400, 210, { buttons: 0 });
      expect(Math.abs(up.rect().x - 0.3) < 1e-9).toBeTruthy();
      const lost = press();
      fire("pointermove", 390, 210);
      fire("pointermove", 500, 210, { buttons: 0 });
      vi.advanceTimersByTime(RELEASE_MS);
      fire("pointerup", 500, 210, { buttons: 0 });
      expect(Math.abs(lost.rect().x - 0.29) < 1e-9).toBeTruthy();
    });

    it("離したことが届かなくても、ボタンを押さずに動いたら終わる。ほかのポインタでは動かない", () => {
      const { rect } = press();
      fire("pointermove", 400, 400, { pointerId: 2 });
      fire("pointermove", 400, 400, { buttons: 0 });
      fire("pointermove", 400, 400);
      expect(rect()).toStrictEqual(RECT);
    });

    it("帯の中のボタンや入力欄からは、つかまない", () => {
      const { rect } = press({ pressable: true });
      fire("pointermove", 400, 400);
      expect(rect()).toStrictEqual(RECT);
    });
  });
}
