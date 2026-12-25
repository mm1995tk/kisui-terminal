// 開き直し（restore）と、出しているタブの Window が替わったら前に出す createEffect の、つなぎ目を確かめる（detach.ts。#616）。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { DetachedAskEvent, DetachOs } from "./detach.ts";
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
  let request: ((e: DetachedAskEvent) => void) | undefined;
  /** 記録にあるタブ */
  const [record, setRecord] = createSignal<readonly TabRef[]>([]);
  const os: DetachOs = {
    detach: async () => {
      // 殻の知らせは、頼んだあとで届く
      await Promise.resolve();
      const label = `detached-${++next}`;
      setHolder(label);
      return label;
    },
    attach: async (t) => {
      if (t.kind === "term") calls.push(`attach ${t.ws}`);
      setHolder(undefined);
    },
    closePage: async (t) => void calls.push(`page ${t.id}`),
    focusWindow: async (l) => void calls.push(`focus ${l}`),
    onRequest: async (h) => {
      request = h;
      return () => {};
    },
  };
  const [shown, setShown] = createSignal<TabRef>(BROWSER);
  const { d, dispose } = createRoot((dispose) => ({
    d: createDetach({
      os,
      holder: (t) => (t === BROWSER ? holder() : undefined),
      members: (t) => [t],
      tabs: record,
      closeTabs: (refs) =>
        void calls.push(`close ${refs.map((t) => t.kind).join(" ")}`),
      tabOf: () => BROWSER,
      shown,
      pageReady: async () => true,
      connected: () => true,
      activate: () => {},
      openSwitcher: () => {},
      newTab: () => {},
      report: () => {},
      cannot: () => {},
    }),
    dispose,
  }));
  const ask = (e: DetachedAskEvent) => request?.(e);
  return { d, calls, dispose, ask, setRecord, setShown };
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

describe("開き直しの途中で、そのタブが出た（起動したときに選んでいたタブに戻った。lastTab.ts）", () => {
  it("その Window を前に出さない。あとで選び直したときは、前に出す", async () => {
    const OTHER: TabRef = { kind: "db", id: "d", target: "x", connection: "c" };
    const { d, calls, dispose, setShown } = setup();
    setShown(OTHER);
    const done = d.restore(BROWSER);
    setShown(BROWSER);
    await done;
    assert.deepEqual(calls, []);
    setShown(OTHER);
    setShown(BROWSER);
    assert.deepEqual(calls, ["focus detached-1"]);
    dispose();
  });
});

describe("種類の違う Pane を並べた Detached Window を閉じる（#753）", () => {
  const term = (ws: string): TabRef => ({
    kind: "term",
    target: "dev",
    ws,
    title: "",
  });
  const close: DetachedAskEvent = {
    label: "detached-1",
    op: "close",
    tabs: [
      { kind: "term", machine: "dev", workspace: "1" },
      { kind: "term", machine: "dev", workspace: "2" },
      { kind: "browser", id: "b1" },
    ],
  };
  const settle = () => new Promise((r) => setTimeout(r, 0));

  it("殻の並びのタブを全部閉じ、記録から無くなったターミナルを Window から外す", async () => {
    const { calls, dispose, ask, setRecord } = setup();
    await settle();
    setRecord([term("1"), term("2"), BROWSER]);
    ask(close);
    assert.deepEqual(calls, ["close term term browser"]);
    // 確認の Dialog で答えるまで、残るものがある
    setRecord([term("2"), BROWSER]);
    assert.deepEqual(calls.slice(1), ["attach 1"]);
    setRecord([]);
    assert.deepEqual(calls.slice(1), ["attach 1", "attach 2", "page b1"]);
    dispose();
  });

  it("もう記録に無いタブは、Window から外し、ページは殻に閉じさせる（接続が切れている間に閉じた・画面を読み込み直した）", async () => {
    const { calls, dispose, ask } = setup();
    await settle();
    ask(close);
    assert.deepEqual(calls, ["attach 1", "attach 2", "page b1"]);
    dispose();
  });
});
