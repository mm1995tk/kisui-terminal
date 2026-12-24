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
const { createPageViews } = await import("./pageViews.ts");

class El {
  blur() {}
}
const body = new El();
/** 画面の代わり。dialog は、Dialog が出ているか */
const page = { body, activeElement: body, dialog: false };
let frames: (() => void)[] = [];

beforeEach(() => {
  frames = [];
  page.dialog = false;
  Object.assign(globalThis, {
    HTMLElement: El,
    window: { innerWidth: 1000, innerHeight: 800 },
    document: {
      body,
      get activeElement() {
        return page.activeElement;
      },
      documentElement: { dataset: {} },
      querySelector: () => (page.dialog ? new El() : null),
      querySelectorAll: () => [],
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

/** ページ b1 を出し、開き終えるまで進める。 */
async function setup() {
  const focused: string[] = [];
  const [active, setActive] = createSignal<string | undefined>("b1");
  const tab: BrowserTab = {
    id: "b1",
    target: "local",
    workspace: "w1" as BrowserTab["workspace"],
    url: "http://example.com/",
    title: "",
  };
  const done = () => Promise.resolve();
  const { views, dispose } = createRoot((dispose) => ({
    dispose,
    views: createPageViews({
      os: {
        closeTabView: done,
        discardTabView: done,
        enableOverlay: () => Promise.resolve(false),
        focusTab: (id) => {
          focused.push(id);
          return done();
        },
        layerTab: done,
        moveTab: done,
        openTab: done,
        showTabView: done,
        onTabFocus: () => Promise.resolve(() => {}),
        zoomTab: done,
      },
      tabs: () => [tab],
      shown: () => [tab],
      active,
      onPageFocus: () => {},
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
    getBoundingClientRect: () => ({ left: 0, top: 0, width: 400, height: 400 }),
    querySelector: () => null,
  } as unknown as HTMLElement);
  /** 見回りを 1 回進める。 */
  const tick = async () => {
    frames.splice(0).forEach((f) => f());
    await new Promise((r) => setTimeout(r));
  };
  await tick();
  await tick();
  focused.length = 0;
  return { views, focused, setActive, tick, dispose };
}

describe("ページにキーを向ける", () => {
  it("Dialog の間に頼まれたら、閉じてページが出たときに向ける", async () => {
    const s = await setup();
    page.dialog = true;
    await s.tick();
    s.views.focusPage("b1");
    assert.deepEqual(s.focused, []);
    page.dialog = false;
    await s.tick();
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
