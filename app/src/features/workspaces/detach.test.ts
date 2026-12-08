import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { createRoot } from "solid-js";

import { createDetach, type DetachOs } from "./detach.ts";
import type { TabRef } from "./model.ts";

const BROWSER: TabRef = { kind: "browser", id: "b1" };
const TERM: TabRef = { kind: "term", target: "@local", ws: "1", title: "t" };

function setup(
  held: Record<string, string>,
  connected = true,
  failDetach: (n: number) => Error | undefined = () => undefined,
  alive?: () => boolean,
) {
  const calls: string[] = [];
  const cannot: string[] = [];
  const os: DetachOs = {
    detach: async (t) => {
      calls.push(`detach ${t.kind}`);
      const e = failDetach(calls.filter((c) => c.startsWith("detach")).length);
      if (e) throw e;
    },
    attach: async (t) => void calls.push(`attach ${t.kind}`),
    focusWindow: async (l) => void calls.push(`focus ${l}`),
    onRequest: async () => () => {},
  };
  const d = createRoot(() =>
    createDetach({
      os,
      holder: (t) => held[t.kind],
      tabOf: () => undefined,
      shown: () => undefined,
      connected: () => connected,
      activate: () => {},
      openSwitcher: () => {},
      report: () => {},
      cannot: (title) => void cannot.push(title),
      ...(alive ? { alive } : {}),
    }),
  );
  return { d, calls, cannot };
}

describe("タブを Detached Window へ移す・戻す（#614）", () => {
  it("Main Window にあるタブは移し、Detached Window にあるタブは戻す", () => {
    const { d, calls } = setup({ term: "detached-1" });
    d.toggle(BROWSER);
    d.toggle(TERM);
    assert.deepEqual(calls, ["detach browser", "attach term"]);
  });

  it("つながっていないマシンのターミナルのタブは、移さずに理由を伝える", () => {
    const { d, calls, cannot } = setup({}, false);
    d.toggle(TERM);
    assert.deepEqual(calls, []);
    assert.equal(cannot.length, 1);
  });

  it("Detached Window にあるタブは、選ぶとその Window を前に出す。Main Window にあれば何もしない", () => {
    const { d, calls } = setup({ term: "detached-1" });
    assert.equal(d.reveal(TERM), true);
    assert.equal(d.reveal(BROWSER), false);
    assert.deepEqual(calls, ["focus detached-1"]);
    assert.equal(d.isDetached(TERM), true);
    assert.equal(d.isDetached(BROWSER), false);
  });
});

describe("作ったばかりの Browser tab を Detached Window へ移す（#617）", () => {
  const NEW_TAB = { kind: "browser", id: "b2" } as const;

  it("ページができるまで、殻が「そのタブが無い」と断る間は、試し直す", async () => {
    const { d, calls } = setup({}, true, (n) =>
      n < 3 ? new Error("no such browser tab") : undefined,
    );
    await d.detachNew(NEW_TAB);
    assert.deepEqual(calls, [
      "detach browser",
      "detach browser",
      "detach browser",
    ]);
  });

  it("ほかの理由で断られたら、試し直さずにそのまま断る", async () => {
    const { d, calls } = setup(
      {},
      true,
      () => new Error("no detached windows"),
    );
    await assert.rejects(d.detachNew(NEW_TAB), /no detached windows/);
    assert.deepEqual(calls, ["detach browser"]);
  });

  it("待つ間にタブが閉じられたら、黙ってやめる", async () => {
    const { d, calls } = setup(
      {},
      true,
      () => new Error("no such browser tab"),
      () => false,
    );
    await d.detachNew(NEW_TAB);
    assert.deepEqual(calls, ["detach browser"]);
  });
});
