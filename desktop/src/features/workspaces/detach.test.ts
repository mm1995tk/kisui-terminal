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
  members: (t: TabRef) => TabRef[] = (t) => [t],
  fails?: TabRef["kind"],
) {
  const calls: string[] = [];
  const cannot: string[] = [];
  const os: DetachOs = {
    detach: async (t, into) => {
      calls.push(`detach ${t.kind}${into ? ` into ${into}` : ""}`);
      if (t.kind === fails) throw new Error("no page");
      return into ?? "detached-9";
    },
    attach: async (t) => void calls.push(`attach ${t.kind}`),
    closePage: async (t) => void calls.push(`page ${t.id}`),
    focusWindow: async (l) => void calls.push(`focus ${l}`),
    focusMain: async () => {},
    onRequest: async () => () => {},
  };
  const d = createRoot(() =>
    createDetach({
      os,
      holder: (t) => held[t.kind],
      members,
      tabs: () => [],
      closeTabs: () => {},
      tabOf: () => undefined,
      activeIn: () => undefined,
      shown: () => undefined,
      connected: () => connected,
      activate: () => {},
      openSwitcher: () => {},
      newTab: () => {},
      keyInPane: () => true,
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

describe("種類の違う Pane を並べた Tab を移す・戻す（#753）", () => {
  const DB: TabRef = {
    kind: "db",
    id: "d1",
    target: "@local",
    connection: "c",
  };
  const together = () => [TERM, DB, BROWSER];
  const settle = () => new Promise((r) => setTimeout(r, 0));

  it("最初の中身で作った Window に、残りも入れる。移せないことのあるブラウザのページから移す", async () => {
    const { d, calls } = setup({}, true, undefined, together);
    d.toggle(TERM);
    await settle();
    assert.deepEqual(calls, [
      "detach browser",
      "detach term into detached-9",
      "detach db into detached-9",
    ]);
  });

  it("途中で移せなければ、移した分を戻す", async () => {
    const { d, calls } = setup({}, true, undefined, together, "db");
    d.toggle(TERM);
    await settle();
    assert.deepEqual(calls, [
      "detach browser",
      "detach term into detached-9",
      "detach db into detached-9",
      "attach browser",
      "attach term",
    ]);
  });

  it("どれを選んでいても、全部を戻す", async () => {
    const all = { term: "detached-1", db: "detached-1", browser: "detached-1" };
    const { d, calls } = setup(all, true, undefined, together);
    d.toggle(DB);
    await settle();
    assert.deepEqual(calls, ["attach term", "attach db", "attach browser"]);
  });
});

describe("中身の一部だけが Detached Window にある Tab（マシンの接続を外した。#753）", () => {
  const together = () => [TERM, BROWSER];

  it("持たれていない中身を選んでいても、残りを戻す・Window を前に出す", async () => {
    const { d, calls } = setup(
      { browser: "detached-1" },
      true,
      undefined,
      together,
    );
    assert.equal(d.isDetached(TERM), true);
    assert.equal(d.reveal(TERM), true);
    d.toggle(TERM);
    await new Promise((r) => setTimeout(r, 0));
    assert.deepEqual(calls, ["focus detached-1", "attach browser"]);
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

describe("次の起動で開き直したタブの Window を、前に出すか（#616）", () => {
  const key = refKey(BROWSER);
  const shown = (label = "") => `${key}\n${label}`;

  it("前に出さないと決めたタブは、出しているタブでも、その Window を前に出さない（答えるだけで、印は変えない）", () => {
    const quiet = new Set([key]);
    assert.equal(windowToRaise(shown("detached-1"), shown(), quiet), undefined);
    assert.equal(quiet.size, 1);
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
  });

  it("開き直しは、native 側の「移す」を呼ぶ", async () => {
    const { d, calls } = setup({});
    await d.restore(BROWSER);
    assert.deepEqual(calls, ["detach browser"]);
  });
});
