import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { afterEach, beforeEach, describe, it } from "node:test";

import type { DetachedPageOs } from "../../features/detachedPage.ts";
import type { Bounds } from "../overlay.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createDetachedPages } = await import("./pages.ts");
const { OVERLAY_GAP, PAINT_FRAMES } = await import("../overlay.ts");

class El {
  blur() {}
}
const body = new El();
/** 画面の代わり。dialog は、Dialog が出ているか。floats は、浮かべるもの（data-overlay）の四角 */
const page = {
  activeElement: body,
  dialog: false,
  floats: [] as { left: number; top: number; width: number; height: number }[],
};
let dataset: Record<string, string> = {};
let frames: ((now: number) => void)[] = [];
const FAKES = {
  HTMLElement: El,
  window: { innerWidth: 800, innerHeight: 400 },
  document: {
    body,
    get activeElement() {
      return page.activeElement;
    },
    documentElement: {
      get dataset() {
        return dataset;
      },
    },
    querySelector: () => (page.dialog ? new El() : null),
    querySelectorAll: () =>
      page.floats.map((r) => ({ getBoundingClientRect: () => r })),
  },
  requestAnimationFrame: (f: (now: number) => void) => frames.push(f),
  cancelAnimationFrame: () => {},
};

beforeEach(() => {
  frames = [];
  dataset = {};
  Object.assign(page, { activeElement: body, dialog: false, floats: [] });
  Object.assign(globalThis, FAKES);
});
afterEach(() => {
  for (const k of Object.keys(FAKES))
    delete (globalThis as Record<string, unknown>)[k];
});

/** 左半分のページ b1 を出したところまで進める。native は、画面をページより前に出せる OS（macOS）か */
async function setup({ native = true } = {}) {
  /** native 側に頼んだこと（ページの高さ・隠す・前に出す層） */
  const calls: (number | "hide" | "ui" | "pages")[] = [];
  const focused: string[] = [];
  let backs = 0;
  const [hint, setHint] = createSignal(false);
  const off = () => Promise.resolve(() => {});
  const os: DetachedPageOs = {
    placePage: async (_id, b) => void calls.push(b.h),
    hidePage: async () => void calls.push("hide"),
    layerPages: async (overlay) => {
      calls.push(overlay ? "ui" : "pages");
      return native;
    },
    focusPage: async (id) => void focused.push(id),
    answerPage: async () => {},
    onPageAsk: off,
    onPageHeld: off,
    onPageGround: off,
    onPageFocus: off,
    onPageKey: off,
  };
  const { pages, dispose } = createRoot((dispose) => ({
    dispose,
    pages: createDetachedPages({
      os,
      floating: hint,
      ground: () => undefined,
      onBack: () => backs++,
    }),
  }));
  const area: Bounds = { x: 0, y: 0, w: 400, h: 400 };
  pages.add(
    "b1",
    () => area,
    () => 0,
  );
  /** 見回りを 1 回進める。 */
  const tick = async () => {
    frames.splice(0).forEach((f) => f(performance.now()));
    await new Promise((r) => setTimeout(r));
  };
  /** 消えたものが描かれるまで待ち、その次の見回りまで進める。 */
  const painted = async () => {
    for (let i = 0; i <= PAINT_FRAMES; i++) await tick();
  };
  await tick();
  assert.deepEqual(calls.splice(0), [400]);
  return {
    pages,
    calls,
    focused,
    backs: () => backs,
    setHint,
    tick,
    painted,
    dispose,
  };
}

/** ページの下のほうに重なる、浮かべるもの */
const onPage = { left: 300, top: 340, width: 200, height: 40 };

describe("Detached Window のページの上に重なるもの", () => {
  it("どの Dialog でも、出ている間はページを隠し、消えた画面が描かれてから見せる", async () => {
    const s = await setup();
    page.dialog = true;
    await s.tick();
    assert.deepEqual(s.calls, ["hide"]);
    assert.equal(s.pages.covered(), true);
    page.dialog = false;
    for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
    assert.deepEqual(s.calls, ["hide"]);
    await s.tick();
    assert.deepEqual(s.calls, ["hide", 400]);
    assert.equal(s.pages.covered(), false);
    s.dispose();
  });

  it("Dialog の間に頼まれたキーは、ページを見せてから向ける", async () => {
    const s = await setup();
    page.dialog = true;
    await s.tick();
    s.pages.focus("b1");
    await s.tick();
    assert.deepEqual(s.focused, []);
    page.dialog = false;
    await s.painted();
    assert.deepEqual(s.focused, ["b1"]);
    s.dispose();
  });

  it("macOS では、浮かべるものがページに重なったら画面を前に出し、消えたらページを前に戻す", async () => {
    const s = await setup();
    page.floats = [onPage];
    await s.tick();
    assert.deepEqual(s.calls, ["ui"]);
    assert.equal(dataset.pageOverlay, "");
    page.floats = [];
    for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
    assert.deepEqual(s.calls, ["ui"]);
    await s.tick();
    assert.deepEqual(s.calls, ["ui", "pages"]);
    assert.equal(dataset.pageOverlay, undefined);
    s.dispose();
  });

  it("ページに重ならない浮かべるものでは、何もしない", async () => {
    const s = await setup();
    page.floats = [{ left: 450, top: 340, width: 200, height: 40 }];
    await s.painted();
    assert.deepEqual(s.calls, []);
    s.dispose();
  });

  it("ほかの OS では、浮かべるものの上まで、ページを縮める", async () => {
    const s = await setup({ native: false });
    page.floats = [onPage];
    await s.painted();
    assert.equal(s.calls.at(-1), onPage.top - OVERLAY_GAP);
    page.floats = [];
    await s.painted();
    assert.equal(s.calls.at(-1), 400);
    assert.equal(s.calls.includes("pages"), false);
    s.dispose();
  });

  it("浮かべるものが消えたとき、画面の中で使っている所から、キーを取らない", async () => {
    const s = await setup();
    page.floats = [onPage];
    await s.tick();
    page.activeElement = new El();
    page.floats = [];
    await s.painted();
    assert.equal(s.calls.at(-1), "pages");
    assert.equal(s.backs(), 0);
    page.activeElement = body;
    page.floats = [onPage];
    await s.tick();
    page.floats = [];
    await s.painted();
    assert.equal(s.backs(), 1);
    s.dispose();
  });

  it("リーダーの案内が消えたら、待たずにページを前に戻し、キーを返す", async () => {
    const s = await setup();
    page.floats = [onPage];
    s.setHint(true);
    await s.tick();
    assert.deepEqual(s.calls, ["ui"]);
    page.activeElement = new El();
    page.floats = [];
    s.setHint(false);
    await s.tick();
    assert.deepEqual(s.calls, ["ui", "pages"]);
    assert.equal(s.backs(), 1);
    s.dispose();
  });
});
