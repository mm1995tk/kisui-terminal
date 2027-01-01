import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { afterEach, beforeEach, describe, it } from "node:test";

import type { BrowserTab } from "../features/tabs.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { AHEAD_MS, createPageViews } = await import("./pageViews.ts");
const { insidePane, PAINT_FRAMES } = await import("./overlay.ts");

class El {
  blur() {
    page.activeElement = body;
  }
}
const body = new El();
/** 画面の代わり。dialog は、Dialog が出ているか。hasFocus は、キーが（ページでなく）画面にあるか */
const page = {
  body,
  activeElement: body,
  dialog: false,
  hasFocus: true,
  /** 浮かべるもの（data-overlay）の四角と、これから重なるもの（data-overlay-hold）があるか */
  floats: [] as { left: number; top: number; width: number; height: number }[],
  hold: false,
  /** Floating Pane（data-overlay-pane）と、右の端のもの（data-overlay-right）の四角 */
  pane: [] as { left: number; top: number; width: number; height: number }[],
  right: [] as { left: number; top: number; width: number; height: number }[],
};
let dataset: Record<string, string> = {};
let frames: (() => void)[] = [];

beforeEach(() => {
  frames = [];
  page.dialog = false;
  page.floats = [];
  page.pane = [];
  page.right = [];
  page.hold = false;
  dataset = {};
  page.hasFocus = true;
  page.activeElement = body;
  Object.assign(globalThis, {
    HTMLElement: El,
    window: { innerWidth: 1000, innerHeight: 800 },
    document: {
      body,
      get activeElement() {
        return page.activeElement;
      },
      hasFocus: () => page.hasFocus,
      documentElement: { dataset },
      querySelector: () => (page.dialog ? new El() : null),
      querySelectorAll: (sel: string) => {
        const at = (rs: readonly object[]) =>
          rs.map((r) => ({ getBoundingClientRect: () => r }));
        switch (sel) {
          case "[data-overlay-hold]":
            return page.hold ? [new El()] : [];
          case "[data-overlay-pane]":
            return at(page.pane);
          case "[data-overlay-right]":
            return at(page.right);
          default:
            return at(page.floats);
        }
      },
    },
    requestAnimationFrame: (f: () => void) => frames.push(f),
    cancelAnimationFrame: () => {},
  });
});
afterEach(() => {
  for (const k of [
    "HTMLElement",
    "window",
    "document",
    "requestAnimationFrame",
    "cancelAnimationFrame",
  ])
    delete (globalThis as Record<string, unknown>)[k];
});

/** ページ b1 を出し、開き終えるまで進める。native は、画面をページより前に出せる OS（macOS）か */
async function setup({ native = false, b2Url = "http://example.com/" } = {}) {
  /** native 側に頼んだ層の切り替え（ui は画面を、pages はページを前に） */
  const layers: string[] = [];
  /** native 側に頼んだ、ページの見せる・隠す */
  const shows: boolean[] = [];
  const focused: string[] = [];
  /** 画面に伝わった、押したページ */
  const pressed: string[] = [];
  /** native 側に頼んだ、ページの左の端 */
  const moves: number[] = [];
  /** native 側が、ページを動かし終えるまで待たせるもの */
  const slow = { wait: Promise.resolve() };
  /** ページの枠の左の端と幅 */
  const area = { left: 0, width: 400 };
  /** ページの枠の上の端に置いたもの（URL バー・ページの問いの帯）の四角 */
  const bars: { left: number; top: number; width: number; height: number }[] =
    [];
  /** native 側に頼んだ、ページの上の端 */
  const tops: number[] = [];
  /** b1 のページが、問いの答えを待っているか */
  const [asking, setAsking] = createSignal(false);
  /** native 側から、ページ id にキーが来たと知らせる */
  let tell: (id: string) => void = () => {};
  /** native 側から、ページの地の色を知らせる */
  let tellGround: (e: { tab: string; color: string }) => void = () => {};
  const [active, setActive] = createSignal<string | undefined>("b1");
  const [shown, setShown] = createSignal<readonly string[]>(["b1"]);
  const tab: BrowserTab = {
    id: "b1",
    target: "local",
    workspace: "w1" as BrowserTab["workspace"],
    url: "http://example.com/",
    title: "",
  };
  const tabs = [tab, { ...tab, id: "b2", url: b2Url }];
  const ask: BrowserTab["ask"] = {
    id: 1,
    kind: "confirm",
    origin: "http://example.com",
    message: "消しますか？",
    text: "",
    again: false,
  };
  const done = () => Promise.resolve();
  const { views, dispose } = createRoot((dispose) => ({
    dispose,
    views: createPageViews({
      os: {
        closeTabView: done,
        discardTabView: done,
        enableOverlay: () => Promise.resolve(native),
        focusTab: (id) => {
          focused.push(id);
          return done();
        },
        layerTab: (_id, overlay) => {
          layers.push(overlay ? "ui" : "pages");
          return done();
        },
        moveTab: (_id, b) => {
          moves.push(b.x);
          tops.push(b.y);
          return slow.wait;
        },
        openTab: done,
        showTabView: (_id, visible) => {
          shows.push(visible);
          return done();
        },
        onTabFocus: (h) => {
          tell = (tab) => h({ tab });
          return Promise.resolve(() => {});
        },
        onTabGround: (h) => {
          tellGround = h;
          return Promise.resolve(() => {});
        },
        zoomTab: done,
      },
      tabs: () => tabs,
      shown: () =>
        tabs
          .filter((t) => shown().includes(t.id))
          .map((t) => (t.id === "b1" && asking() ? { ...t, ask } : t)),
      active,
      onPageFocus: (id) => pressed.push(id),
      zoom: () => 1,
      keys: () => [],
      resolve: (_t, url) => Promise.resolve(url),
      onError: () => {},
      onOpened: () => {},
      onFailed: () => {},
      leaderOpen: () => false,
      prepare: () => [],
      ground: () => undefined,
    }),
  }));
  views.setArea("b1", {
    getBoundingClientRect: () => ({ ...area, top: 0, height: 400 }),
    closest: () => null,
    querySelectorAll: () =>
      bars.map((el) => ({ getBoundingClientRect: () => el })),
  } as unknown as HTMLElement);
  /** 見回りを 1 回進める。 */
  const tick = async () => {
    frames.splice(0).forEach((f) => f());
    await new Promise((r) => setTimeout(r));
  };
  /** 消えたものが描かれるまで待ち、その次の見回りまで進める。 */
  const painted = async () => {
    for (let i = 0; i <= PAINT_FRAMES; i++) await tick();
  };
  await tick();
  await tick();
  focused.length = 0;
  layers.length = 0;
  shows.length = 0;
  moves.length = 0;
  tops.length = 0;
  return {
    views,
    moves,
    slow,
    area,
    bars,
    tops,
    setAsking,
    layers,
    focused,
    pressed,
    tell: (id: string) => tell(id),
    tellGround: (tab: string, color: string) => tellGround({ tab, color }),
    setActive,
    setShown,
    tick,
    painted,
    shows,
    dispose,
  };
}

describe("ページの地の色", () => {
  it("ページを見せている間だけ伝える。Dialog で隠している間は伝えない（案内の文の後ろは、いつもの地）", async () => {
    const s = await setup();
    assert.equal(s.views.statusOf("b1").ground, undefined);
    s.tellGround("b1", "#ffffff");
    assert.equal(s.views.statusOf("b1").ground, "#ffffff");
    page.dialog = true;
    await s.tick();
    assert.equal(s.views.statusOf("b1").ground, undefined);
    page.dialog = false;
    await s.painted();
    assert.equal(s.views.statusOf("b1").ground, "#ffffff");
    s.dispose();
  });

  it("まだ作っていないページの色は伝えない", async () => {
    const s = await setup();
    s.tellGround("b2", "#112233");
    assert.equal(s.views.statusOf("b2").ground, undefined);
    s.dispose();
  });
});

describe("ページにキーを向ける", () => {
  it("Dialog の間に頼まれたら、閉じてページが出たときに向ける", async () => {
    const s = await setup();
    page.dialog = true;
    await s.tick();
    s.views.focusPage("b1");
    assert.deepEqual(s.focused, []);
    page.dialog = false;
    await s.painted();
    assert.deepEqual(s.focused, ["b1"]);
    s.dispose();
  });

  it("待つ間に、キーを向ける Pane がほかへ移ったら、出ても向けない", async () => {
    const s = await setup();
    page.dialog = true;
    await s.tick();
    s.views.focusPage("b1");
    s.setActive(undefined);
    page.dialog = false;
    await s.tick();
    await s.tick();
    assert.deepEqual(s.focused, []);
    s.dispose();
  });
});

describe("ページを押した知らせ", () => {
  it("キーを画面の要素から外す（残すと、同じターミナルを押し直しても focusin が来ず、枠がページに残る）", async () => {
    const s = await setup();
    page.activeElement = new El(); // ターミナルの入力欄
    page.hasFocus = false;
    s.tell("b1");
    assert.deepEqual(s.pressed, ["b1"]);
    assert.equal(page.activeElement, body);
    s.dispose();
  });

  it("ページが問いの答えを待っていれば、キーを向け直す（native 側が、問いのほうへ移す）", async () => {
    const s = await setup();
    page.hasFocus = false;
    s.tell("b1");
    assert.deepEqual(s.focused, []);
    s.setAsking(true);
    s.tell("b1");
    assert.deepEqual(s.focused, ["b1"]);
    s.dispose();
  });

  it("届くまでの間に、キーが画面に戻っていたら捨てる", async () => {
    const s = await setup();
    const terminal = new El();
    page.activeElement = terminal;
    s.tell("b1");
    assert.deepEqual(s.pressed, []);
    assert.equal(page.activeElement, terminal);
    s.dispose();
  });

  it("出していないページの知らせでは、キーを外さない", async () => {
    const s = await setup();
    const terminal = new El();
    page.activeElement = terminal;
    page.hasFocus = false;
    s.tell("b2");
    assert.deepEqual(s.pressed, []);
    assert.equal(page.activeElement, terminal);
    s.dispose();
  });
});

describe("ページの上の端", () => {
  it("上の端に置いたもの（URL バーと、その下のページの問いの帯）の、いちばん下まで下げる", async () => {
    const s = await setup();
    s.bars.push({ left: 0, top: 0, width: 400, height: 30 });
    await s.tick();
    s.bars.push({ left: 0, top: 30, width: 400, height: 90 });
    await s.tick();
    s.bars.pop();
    await s.tick();
    assert.deepEqual(s.tops, [30, 120, 30]);
    s.dispose();
  });
});

describe("画面の並びが変わる前に、ページを先に動かす", () => {
  /** サイドバーが出て、枠が 300 右へ寄る */
  const opening = (area: { left: number; width: number }) => {
    const set = (left: number) =>
      Object.assign(area, { left, width: 400 - left });
    return { preview: () => (set(300), () => set(0)), change: () => set(300) };
  };

  it("native 側が動かし終えてから、並びを変える。その間、見回りはページを戻さない", async () => {
    const s = await setup();
    const inset = insidePane({ x: 0, y: 0, w: 400, h: 400 }).x;
    let moved = () => {};
    s.slow.wait = new Promise((r) => (moved = r));
    const { preview, change } = opening(s.area);
    const all = s.views.moveAhead(preview, change);
    assert.deepEqual(s.moves, [300 + inset]);
    assert.equal(s.area.left, 0);
    await s.tick();
    assert.deepEqual(s.moves, [300 + inset]);
    moved();
    await all;
    assert.equal(s.area.left, 300);
    await s.tick();
    assert.deepEqual(s.moves, [300 + inset]);
    s.dispose();
  });

  it("native 側が答えなくても、並びは変える", async () => {
    const s = await setup();
    s.slow.wait = new Promise(() => {});
    const { preview, change } = opening(s.area);
    const from = performance.now();
    await s.views.moveAhead(preview, change);
    assert.ok(performance.now() - from >= AHEAD_MS - 5);
    assert.equal(s.area.left, 300);
    s.dispose();
  });

  it("ページを出していなければ、すぐに変える", async () => {
    const s = await setup();
    s.setShown([]);
    await s.tick();
    const { preview, change } = opening(s.area);
    void s.views.moveAhead(preview, change);
    assert.equal(s.area.left, 300);
    assert.deepEqual(s.moves, []);
    s.dispose();
  });
});

describe("ページの上に重ねる（画面をページより前に出す OS）", () => {
  const menu = { left: 100, top: 300, width: 200, height: 80 };

  it("これから重なるものがあれば、重なる前から画面を前に出し、無くなったらページを前に戻す", async () => {
    const s = await setup({ native: true });
    assert.equal(dataset.pagesFront, "");
    page.hold = true;
    // 先に透かす（透かしていない画面が前に出ると、ページの場所が空いて見える）
    await s.tick();
    assert.deepEqual(s.layers, []);
    assert.equal(dataset.pageOverlay, "");
    assert.equal(dataset.pagesFront, "");
    await s.tick();
    assert.deepEqual(s.layers, ["ui"]);
    assert.equal(dataset.pagesFront, undefined);
    assert.equal(dataset.pageOverlay, "");
    page.hold = false;
    await s.painted();
    assert.deepEqual(s.layers, ["ui", "pages"]);
    assert.equal(dataset.pagesFront, "");
    assert.equal(dataset.pageOverlay, undefined);
    s.dispose();
  });

  it("透かしただけで重なるものが無くなったら、画面を前に出さずに透かしをやめる", async () => {
    const s = await setup({ native: true });
    page.floats = [menu];
    await s.tick();
    page.floats = [];
    await s.tick();
    assert.deepEqual(s.layers, []);
    assert.equal(dataset.pageOverlay, undefined);
    s.dispose();
  });

  it("リーダーの案内が消えるのと同時に、これから重なるものが出たら、間でページを前に出さない", async () => {
    const s = await setup({ native: true });
    page.floats = [menu];
    await s.tick();
    await s.tick();
    page.floats = [];
    page.hold = true;
    await s.tick();
    await s.tick();
    assert.deepEqual(s.layers, ["ui"]);
    s.dispose();
  });

  it("ほかの OS では、まだ重なっていないものでページを動かさない", async () => {
    const s = await setup();
    page.hold = true;
    await s.tick();
    assert.deepEqual(s.layers, []);
    assert.equal(s.views.statusOf("b1").hiddenBy, undefined);
    s.dispose();
  });

  it("隠している理由を伝える：Dialog の間は covered", async () => {
    const s = await setup();
    page.dialog = true;
    await s.tick();
    assert.equal(s.views.statusOf("b1").hiddenBy, "covered");
    s.dispose();
  });

  it("重なるものが消えても、消えた画面が描かれるまでは、ページを前に戻さない", async () => {
    const s = await setup({ native: true });
    page.floats = [menu];
    await s.tick();
    await s.tick();
    assert.deepEqual(s.layers, ["ui"]);
    page.floats = [];
    for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
    assert.deepEqual(s.layers, ["ui"]);
    assert.equal(dataset.pageOverlay, "");
    await s.tick();
    assert.deepEqual(s.layers, ["ui", "pages"]);
    s.dispose();
  });

  it("描かれるのを待つ間に、また重なるものが出たら、画面を前に出したままにする", async () => {
    const s = await setup({ native: true });
    page.floats = [menu];
    await s.tick();
    await s.tick();
    page.floats = [];
    await s.tick();
    page.floats = [menu];
    await s.painted();
    assert.deepEqual(s.layers, ["ui"]);
    s.dispose();
  });

  it("Dialog を閉じても、消えた画面が描かれるまでは、ページを見せない。隠している理由も出さない", async () => {
    const s = await setup({ native: true });
    page.dialog = true;
    await s.tick();
    assert.deepEqual(s.shows, [false]);
    page.dialog = false;
    for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
    assert.deepEqual(s.shows, [false]);
    assert.equal(s.views.statusOf("b1").hiddenBy, undefined);
    await s.tick();
    assert.deepEqual(s.shows, [false, true]);
    s.dispose();
  });

  it("重なるものが消えるのと同時に、隠れていたページを見せ直しても、描かれるまでは前に出さない", async () => {
    const s = await setup({ native: true });
    page.floats = [menu];
    await s.tick();
    await s.tick();
    // 隠れたページを、画面を前に出したまま、すぐに見せ直す
    s.views.setArea("b2", {
      getBoundingClientRect: () => ({
        left: 0,
        top: 0,
        width: 400,
        height: 400,
      }),
      closest: () => null,
      querySelectorAll: () => [],
    } as unknown as HTMLElement);
    s.setShown(["b1", "b2"]);
    await s.tick();
    await s.tick();
    s.setShown(["b1"]);
    await s.tick();
    s.layers.length = 0;
    page.floats = [];
    s.setShown(["b2"]);
    for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
    assert.equal(s.layers.includes("pages"), false);
    await s.painted();
    assert.equal(s.layers.at(-1), "pages");
    s.dispose();
  });
});

describe("Floating Pane と重なるページ（#1013）", () => {
  const pane = { left: 200, top: 100, width: 300, height: 200 };

  it("ターミナルなどが浮いていれば、画面を前に出して重ねる。ページは隠さない", async () => {
    const s = await setup({ native: true });
    page.pane = [pane];
    await s.tick();
    await s.tick();
    assert.deepEqual(s.layers, ["ui"]);
    assert.deepEqual(s.shows, []);
    s.dispose();
  });

  it("浮いているのが新しいタブのページ（画面が描く）なら、下に重なるページを隠さない", async () => {
    const s = await setup({ native: true, b2Url: "" });
    s.views.setArea("b2", {
      getBoundingClientRect: () => pane,
      closest: () => ({}),
      querySelectorAll: () => [],
    } as unknown as HTMLElement);
    s.setShown(["b1", "b2"]);
    page.pane = [pane];
    await s.painted();
    assert.equal(s.views.statusOf("b1").hiddenBy, undefined);
    assert.equal(s.layers.at(-1), "ui");
    s.dispose();
  });

  it("浮いているのがページなら、下に重なるページを隠し、浮いているページは操作できるままにする", async () => {
    const s = await setup({ native: true });
    s.views.setArea("b2", {
      getBoundingClientRect: () => pane,
      closest: () => ({}),
      querySelectorAll: () => [],
    } as unknown as HTMLElement);
    s.setShown(["b1", "b2"]);
    page.pane = [pane];
    await s.painted();
    await s.painted();
    assert.equal(s.views.statusOf("b1").hiddenBy, "under");
    assert.equal(s.views.statusOf("b2").hiddenBy, undefined);
    assert.equal(s.layers.includes("ui"), false);
    s.dispose();
  });
});
