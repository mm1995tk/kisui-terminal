import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { createFloatDrag, RELEASE_MS } from "./createFloatDrag.ts";
import type { Rect } from "./tree.ts";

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
