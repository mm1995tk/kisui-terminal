// 開き直し（restore）と、出しているタブの Window が替わったら前に出す createEffect の、つなぎ目を確かめる（detach.ts。#616）。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { DetachOs } from "./detach.ts";
import type { TabRef } from "./model.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createDetach } = await import("./detach.ts");

const BROWSER: TabRef = { kind: "browser", id: "b1" };

/** BROWSER を出したまま、殻の「移す」・「戻す」で、それを持つ Window が替わる。 */
function setup() {
  const calls: string[] = [];
  const [holder, setHolder] = createSignal<string | undefined>();
  let next = 0;
  const os: DetachOs = {
    detach: async () => void setHolder(`detached-${++next}`),
    attach: async () => void setHolder(undefined),
    focusWindow: async (l) => void calls.push(`focus ${l}`),
    onRequest: async () => () => {},
  };
  const { d, dispose } = createRoot((dispose) => ({
    d: createDetach({
      os,
      holder: () => holder(),
      tabOf: () => undefined,
      shown: () => BROWSER,
      pageReady: async () => true,
      connected: () => true,
      activate: () => {},
      openSwitcher: () => {},
      report: () => {},
      cannot: () => {},
    }),
    dispose,
  }));
  return { d, calls, dispose };
}

describe("開き直したタブの Window を前に出さない（つなぎ目。#616）", () => {
  it("出しているタブを開き直しで移しても、その Window を前に出さない", async () => {
    const { d, calls, dispose } = setup();
    await d.restore(BROWSER);
    assert.deepEqual(calls, []);
    dispose();
  });

  it("出しているタブを d で移したときは、その Window を前に出す", async () => {
    const { d, calls, dispose } = setup();
    d.detach(BROWSER);
    await new Promise((r) => setTimeout(r, 0));
    assert.deepEqual(calls, ["focus detached-1"]);
    dispose();
  });

  it("開き直したあと、戻してまた d で移したときは、前に出す（印は残らない）", async () => {
    const { d, calls, dispose } = setup();
    await d.restore(BROWSER);
    d.attach(BROWSER);
    await new Promise((r) => setTimeout(r, 0));
    d.detach(BROWSER);
    await new Promise((r) => setTimeout(r, 0));
    assert.deepEqual(calls, ["focus detached-2"]);
    dispose();
  });
});
