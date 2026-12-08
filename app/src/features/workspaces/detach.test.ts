import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { createRoot } from "solid-js";

import { createDetach, windowToRaise, type DetachOs } from "./detach.ts";
import { refKey, type TabRef } from "./model.ts";

const BROWSER: TabRef = { kind: "browser", id: "b1" };
const TERM: TabRef = { kind: "term", target: "@local", ws: "1", title: "t" };

function setup(
  held: Record<string, string>,
  connected = true,
  pageReady: () => Promise<boolean> = async () => true,
) {
  const calls: string[] = [];
  const cannot: string[] = [];
  const os: DetachOs = {
    detach: async (t) => void calls.push(`detach ${t.kind}`),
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
      pageReady,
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

  it("ページができたという知らせを待ってから移す", async () => {
    let ready!: (ok: boolean) => void;
    const { d, calls } = setup({}, true, () => new Promise((r) => (ready = r)));
    const done = d.detachNew(NEW_TAB);
    await Promise.resolve();
    assert.deepEqual(calls, []);
    ready(true);
    await done;
    assert.deepEqual(calls, ["detach browser"]);
  });

  it("ページができなかった・待つ間にタブが閉じられたら、移さずに黙ってやめる", async () => {
    const { d, calls } = setup({}, true, async () => false);
    await d.detachNew(NEW_TAB);
    assert.deepEqual(calls, []);
  });
});

describe("次の起動で開き直したタブの Window は、前に出さない（#616）", () => {
  const key = refKey(BROWSER);
  const shown = (label = "") => `${key}\n${label}`;

  it("出しているタブを開き直しで移しても、その Window を前に出さない（印は 1 回で外す）", () => {
    const quiet = new Set([key]);
    assert.equal(windowToRaise(shown("detached-1"), shown(), quiet), undefined);
    assert.equal(quiet.size, 0);
  });

  it("d で移したとき（開き直しでない）は、今までどおり前に出す", () => {
    assert.equal(
      windowToRaise(shown("detached-1"), shown(), new Set()),
      "detached-1",
    );
  });

  it("開き直したタブを、利用者があとで選んだときは前に出す", () => {
    const quiet = new Set([key]);
    assert.equal(
      windowToRaise(shown("detached-1"), `${refKey(TERM)}\n`, quiet),
      "detached-1",
    );
    assert.equal(quiet.size, 0);
  });

  it("開き直しは、殻の「移す」を呼ぶ", async () => {
    const { d, calls } = setup({});
    await d.restore(BROWSER);
    assert.deepEqual(calls, ["detach browser"]);
  });
});
