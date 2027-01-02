import { describe, expect, it } from "vitest";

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
    expect(calls).toStrictEqual(["detach browser", "attach term"]);
  });

  it("つながっていないマシンのターミナルのタブは、移さずに理由を伝える", () => {
    const { d, calls, cannot } = setup({}, false);
    d.toggle(TERM);
    expect(calls).toStrictEqual([]);
    expect(cannot.length).toBe(1);
  });

  it("Detached Window にあるタブは、選ぶとその Window を前に出す。Main Window にあれば何もしない", () => {
    const { d, calls } = setup({ term: "detached-1" });
    expect(d.reveal(TERM)).toBe(true);
    expect(d.reveal(BROWSER)).toBe(false);
    expect(calls).toStrictEqual(["focus detached-1"]);
    expect(d.isDetached(TERM)).toBe(true);
    expect(d.isDetached(BROWSER)).toBe(false);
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
    expect(calls).toStrictEqual([
      "detach browser",
      "detach term into detached-9",
      "detach db into detached-9",
    ]);
  });

  it("途中で移せなければ、移した分を戻す", async () => {
    const { d, calls } = setup({}, true, undefined, together, "db");
    d.toggle(TERM);
    await settle();
    expect(calls).toStrictEqual([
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
    expect(calls).toStrictEqual(["attach term", "attach db", "attach browser"]);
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
    expect(d.isDetached(TERM)).toBe(true);
    expect(d.reveal(TERM)).toBe(true);
    d.toggle(TERM);
    await new Promise((r) => setTimeout(r, 0));
    expect(calls).toStrictEqual(["focus detached-1", "attach browser"]);
  });
});

describe("作ったばかりの Browser tab を Detached Window へ移す（#617）", () => {
  const NEW_TAB = { kind: "browser", id: "b2" } as const;

  it("ページができたという知らせを待ってから移す", async () => {
    let ready!: (ok: boolean) => void;
    const { d, calls } = setup({}, true, () => new Promise((r) => (ready = r)));
    const done = d.detachNew(NEW_TAB);
    await Promise.resolve();
    expect(calls).toStrictEqual([]);
    ready(true);
    await done;
    expect(calls).toStrictEqual(["detach browser"]);
  });

  it("ページができなかった・待つ間にタブが閉じられたら、移さずに黙ってやめる", async () => {
    const { d, calls } = setup({}, true, async () => false);
    await d.detachNew(NEW_TAB);
    expect(calls).toStrictEqual([]);
  });
});

describe("次の起動で開き直したタブの Window を、前に出すか（#616）", () => {
  const key = refKey(BROWSER);
  const shown = (label = "") => `${key}\n${label}`;

  it("前に出さないと決めたタブは、出しているタブでも、その Window を前に出さない（答えるだけで、印は変えない）", () => {
    const quiet = new Set([key]);
    expect(windowToRaise(shown("detached-1"), shown(), quiet)).toBeUndefined();
    expect(quiet.size).toBe(1);
  });

  it("d で移したとき（開き直しでない）は、今までどおり前に出す", () => {
    expect(windowToRaise(shown("detached-1"), shown(), new Set())).toBe(
      "detached-1",
    );
  });

  it("開き直したタブを、利用者があとで選んだときは前に出す", () => {
    const quiet = new Set([key]);
    expect(windowToRaise(shown("detached-1"), `${refKey(TERM)}\n`, quiet)).toBe(
      "detached-1",
    );
  });

  it("開き直しは、native 側の「移す」を呼ぶ", async () => {
    const { d, calls } = setup({});
    await d.restore(BROWSER);
    expect(calls).toStrictEqual(["detach browser"]);
  });
});
