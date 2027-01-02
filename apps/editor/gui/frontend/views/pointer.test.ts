import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import type { ToEditor } from "../../schema/wire.ts";
import type { EditorUi } from "./context.ts";
import { trackPointer } from "./pointer.ts";
import type { TextSurface } from "./textSurface.ts";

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
  const surface: Pick<TextSurface, "key" | "at" | "onRightHalf" | "reportNow"> =
    {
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
