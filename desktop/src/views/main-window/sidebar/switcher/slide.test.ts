import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { afterEach, beforeEach, describe, it } from "node:test";

import type { Switcher } from "./createSwitcher.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createEffect, createMemo, createRoot, createSignal } =
  await import("solid-js");
const { createSwitcherSlide } = await import("./slide.ts");

let frames: (() => void)[] = [];
let dataset: Record<string, string> = {};
/** 動いている transition を終わらせる */
let finish: (() => void)[] = [];

beforeEach(() => {
  frames = [];
  finish = [];
  dataset = {};
  Object.assign(globalThis, {
    document: { documentElement: { dataset } },
    requestAnimationFrame: (f: () => void) => frames.push(f),
    cancelAnimationFrame: () => (frames = []),
  });
});
afterEach(() => {
  for (const k of ["document", "requestAnimationFrame", "cancelAnimationFrame"])
    delete (globalThis as Record<string, unknown>)[k];
});

const tick = () => frames.splice(0).forEach((f) => f());
const settle = () => new Promise((r) => setTimeout(r));
const opened = () => ({}) as unknown as Switcher;

function setup() {
  const [switcher, setSwitcher] = createSignal<Switcher>();
  /** 描くもの（<Show keyed> が見る値）の移り変わり */
  const shown: (Switcher | undefined)[] = [];
  const { slide, dispose } = createRoot((dispose) => {
    const slide = createSwitcherSlide({
      switcher,
      tabs: () =>
        ({
          getBoundingClientRect: () => ({}),
          getAnimations: () => [
            { finished: new Promise<void>((r) => finish.push(r)) },
          ],
        }) as unknown as HTMLElement,
    });
    const drawn = createMemo(() => slide.shown());
    createEffect(() => shown.push(drawn()));
    return { slide, dispose };
  });
  return {
    slide,
    shown,
    dispose,
    set: (p: Switcher | undefined) => setSwitcher(() => p),
  };
}

describe("サイドバーをずらす段階", () => {
  it("閉じても、戻り終わるまでは同じものを出したままにする（間に、何も出さない時を作らない）", async () => {
    const s = setup();
    const p = opened();
    s.set(p);
    tick();
    assert.equal(s.slide.phase(), "open");
    s.set(undefined);
    assert.equal(s.slide.phase(), "leaving");
    finish.forEach((f) => f());
    await settle();
    assert.equal(s.slide.phase(), undefined);
    assert.deepEqual(s.shown, [undefined, p, undefined]);
    s.dispose();
  });

  it("戻る途中に開き直したら、前のものの戻り終わりで、新しいものを消さない", async () => {
    const s = setup();
    s.set(opened());
    tick();
    s.set(undefined);
    const next = opened();
    s.set(next);
    finish.forEach((f) => f());
    await settle();
    assert.equal(s.slide.shown(), next);
    assert.notEqual(s.slide.phase(), "leaving");
    s.dispose();
  });

  it("内蔵ブラウザのページが前にある間は、後ろに回るまでずらさない", () => {
    const s = setup();
    dataset.pagesFront = "";
    s.set(opened());
    tick();
    tick();
    assert.equal(s.slide.phase(), "start");
    delete dataset.pagesFront;
    tick();
    assert.equal(s.slide.phase(), "open");
    s.dispose();
  });

  it("ページが後ろに回らなくても、待ち続けずにずらす", () => {
    const s = setup();
    dataset.pagesFront = "";
    s.set(opened());
    for (let i = 0; i < 11; i++) tick();
    assert.equal(s.slide.phase(), "open");
    s.dispose();
  });

  it("ずれ始める前に選び終えたら、戻る動きを待たずに、すぐ消す", () => {
    const s = setup();
    s.set(opened());
    s.set(undefined);
    assert.equal(s.slide.phase(), undefined);
    s.dispose();
  });
});
