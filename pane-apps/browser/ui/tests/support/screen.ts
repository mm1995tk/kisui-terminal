// 画面（DOM）の代わり。ページ（子の webview）を置く側（views/page_views.ts・views/detached/pages.ts）のテストが使う。
import { afterEach, beforeEach } from "vitest";

/** 画面の要素（キーを持てるもの）。 */
class El {
  blur() {
    fake.activeElement = body;
  }
}
const body = new El();

/** 四角（getBoundingClientRect の答え）。 */
export interface Rect {
  left: number;
  top: number;
  width: number;
  height: number;
}
const at = (rect: Rect) => ({ getBoundingClientRect: () => rect });

const initial = () => ({
  /** キーを持っている要素。初めは、どこにも無い（body） */
  activeElement: body,
  /** キーが（ページでなく）画面にあるか */
  hasFocus: true,
  /** Dialog が出ているか */
  dialog: false,
  /** 浮かべるもの（data-overlay）の四角 */
  floats: [] as Rect[],
  /** これから重なるもの（data-overlay-hold）があるか */
  hold: false,
  /** Floating Pane（data-overlay-pane）の四角 */
  pane: [] as Rect[],
  /** <html> に付いた印（data-page-overlay など） */
  dataset: {} as Record<string, string>,
});

const fake = {
  ...initial(),
  body,
  /** 新しい要素（ターミナルの入力欄など）にキーを向ける */
  focusSomething() {
    fake.activeElement = new El();
    return fake.activeElement;
  },
  /** フレームを 1 つ進める。 */
  async tick() {
    frames.splice(0).forEach((f) => f(performance.now()));
    await new Promise((r) => setTimeout(r));
  },
  /** フレームを n 回進める。 */
  async ticks(n: number) {
    for (let i = 0; i < n; i++) await fake.tick();
  },
};
let frames: ((now: number) => void)[] = [];

const GLOBALS = {
  HTMLElement: El,
  window: { innerWidth: 1000, innerHeight: 800 },
  document: {
    body,
    get activeElement() {
      return fake.activeElement;
    },
    get documentElement() {
      return { dataset: fake.dataset };
    },
    hasFocus: () => fake.hasFocus,
    querySelector: () => (fake.dialog ? new El() : null),
    querySelectorAll: (selector: string) => {
      switch (selector) {
        case "[data-overlay-hold]":
          return fake.hold ? [new El()] : [];
        case "[data-overlay-pane]":
          return fake.pane.map(at);
        case "[data-overlay-right]":
          return [];
        default:
          return fake.floats.map(at);
      }
    },
  },
  requestAnimationFrame: (f: (now: number) => void) => frames.push(f),
  cancelAnimationFrame: () => {},
};

/**
 * 各テストの間、画面を偽物にする。返すものの中身を書き換えて、画面の様子を決める。
 * paintFrames は、消えたものが描かれるまでのフレームの数（views/overlay.ts の PAINT_FRAMES）。
 */
export function fakeScreen(paintFrames: number) {
  beforeEach(() => {
    frames = [];
    Object.assign(fake, initial());
    Object.assign(globalThis, GLOBALS);
  });
  afterEach(() => {
    for (const k of Object.keys(GLOBALS)) Reflect.deleteProperty(globalThis, k);
  });
  return Object.assign(fake, {
    /** 消えたものが描かれるまで待ち、その次のフレームまで進める。 */
    painted: () => fake.ticks(paintFrames + 1),
  });
}

/** 四角 rect の要素。bars は、その中の、ページの上の端を下げるもの。floating は、Floating Pane の中にあるか。 */
export const fakeArea = (
  rect: Rect,
  { bars = [] as Rect[], floating = false } = {},
) =>
  ({
    ...at(rect),
    closest: () => (floating ? {} : null),
    querySelectorAll: () => bars.map(at),
  }) as unknown as HTMLElement;
