// Detached Window に出している Tab の並びの中継（detachedTab.ts）と、その画面の側（detachedTabScreen.ts）を、偽の殻でつないで確かめる（#753）。
import assert from "node:assert/strict";
import { NO_CONTEXT, type AppContext } from "../apps/context.ts";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { DetachedTabState, FromDetachedTab } from "./detachedTab.ts";
import type { PaneMachine } from "../sessions/paneMachine.ts";
import type { GwsState, PageRef, TabRef } from "./model.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createTabRelay } = await import("./detachedTab.ts");
const { createDetachedTab } = await import("./detachedTabScreen.ts");
const { paneKey, setMixedTree } = await import("./mixed.ts");
const { browserKey, dbKey, refKey } = await import("./model.ts");

const TERM: TabRef = { kind: "term", target: "vm", ws: "1", title: "t" };
const PAGE: TabRef = { kind: "browser", id: "b1" };
const DB: TabRef = { kind: "db", id: "d1", target: "vm", connection: "c" };
const OTHER: TabRef = { kind: "browser", id: "b2" };
const P = paneKey("vm", "1", "p1");
const TREE = {
  dir: "right" as const,
  ratio: 0.5,
  a: { pane: P },
  b: { pane: browserKey("b1") },
};

async function settle(): Promise<void> {
  for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
}

/** Main Window の画面の側と、Window d1 の画面の側を、偽の殻でつなぐ。held は、Window d1 が持つ中身。machines は、帯に出すマシン。 */
async function pair(
  held: TabRef[],
  mixed: boolean,
  machines: Record<string, PaneMachine> = {},
  selected?: TabRef,
) {
  const [gws, setGws] = createSignal<GwsState>({
    list: [
      {
        id: "g1",
        name: "",
        num: 1,
        tabs: [TERM, PAGE, DB, OTHER],
        ...(mixed ? { mixed: [{ id: "m1", tree: TREE }] } : {}),
      },
    ],
  });
  const [inD1, setInD1] = createSignal(held);
  const [chosen, setChosen] = createSignal(selected);
  const [context, setContext] = createSignal<AppContext>(NO_CONTEXT);
  let toMain!: (e: { label: string; message: FromDetachedTab }) => void;
  let toD1!: (s: DetachedTabState) => void;
  const delivered: { label: string; state: DetachedTabState }[] = [];
  const closed: PageRef[] = [];
  const { screen, relay, dispose } = createRoot((dispose) => {
    const relay = createTabRelay({
      os: {
        deliver: async (label, state) => {
          delivered.push({ label, state });
          toD1(structuredClone(state));
        },
        onFromDetached: async (h) => {
          toMain = h;
          return () => {};
        },
      },
      gws,
      holder: (t) =>
        inD1().some((x) => refKey(x) === refKey(t)) ? "d1" : undefined,
      selected: () => {
        const r = chosen();
        return r && refKey(r);
      },
      titleOf: (id) => `title of ${id}`,
      machineOf: (target) => machines[target],
      contextOf: () => context(),
      setTree: (id, tree) => setGws((s) => setMixedTree(s, id, tree)),
      closePage: (r) => void closed.push(r),
    });
    return {
      dispose,
      relay,
      screen: createDetachedTab({
        client: "c1",
        os: {
          send: async (message) => toMain({ label: "d1", message }),
          onState: async (h) => {
            toD1 = h;
            return () => {};
          },
          onClosePane: async () => () => {},
        },
      }),
    };
  });
  await settle();
  return {
    gws,
    setGws,
    setInD1,
    setChosen,
    setContext,
    screen,
    relay,
    delivered,
    closed,
    dispose,
    send: (m: FromDetachedTab) => toMain({ label: "d1", message: m }),
  };
}

describe("Detached Window に出している Tab の並びの中継（#753）", () => {
  it("その Window が持つ中身と、その組だけを渡す（ほかのタブは渡さない）", async () => {
    const p = await pair([TERM, PAGE], true);
    assert.deepEqual(p.delivered, [
      {
        label: "d1",
        state: {
          client: "c1",
          seq: 0,
          tabs: [TERM, PAGE],
          mixed: { id: "m1", tree: TREE },
          titles: { b1: "title of b1" },
          machines: {},
          context: NO_CONTEXT,
        },
      },
    ]);
    assert.deepEqual(p.screen.refs(), [TERM, PAGE]);
    assert.deepEqual(p.screen.workspaces.currentGws()?.mixed?.[0].tree, TREE);
    p.dispose();
  });

  it("Main Window で選んでいた中身に、キーを向ける（その Window に無い中身は渡さない）", async () => {
    const page = await pair([TERM, PAGE], true, {}, PAGE);
    assert.equal(page.delivered[0].state.active, browserKey("b1"));
    assert.equal(page.screen.browserTabs.tabs().views["here"], "b1");
    page.dispose();

    const term = await pair([TERM, PAGE], true, {}, TERM);
    assert.equal(term.delivered[0].state.active, refKey(TERM));
    assert.equal(term.screen.browserTabs.tabs().views["here"], undefined);
    term.dispose();

    const other = await pair([TERM, PAGE], true, {}, OTHER);
    assert.equal(other.delivered[0].state.active, undefined);
    assert.equal(other.screen.browserTabs.tabs().views["here"], undefined);
    other.dispose();
  });

  it("選んでいた中身が後から移ってきたら、それに向ける。移したあとに Main Window で選び直しても、渡さない", async () => {
    const p = await pair([PAGE], true, {}, TERM);
    assert.equal(p.screen.browserTabs.tabs().views["here"], "b1");
    assert.equal(p.screen.arrived(), 0);
    p.setInD1([PAGE, TERM]);
    await settle();
    assert.equal(p.screen.browserTabs.tabs().views["here"], undefined);
    assert.equal(p.screen.arrived(), 1);

    const n = p.delivered.length;
    p.setChosen(PAGE);
    await settle();
    assert.equal(p.delivered.length, n);
    // ほかの中身が増えて並びが届いても、この画面で向けている Pane のまま
    p.setInD1([PAGE, TERM, DB]);
    await settle();
    assert.equal(p.screen.browserTabs.tabs().views["here"], undefined);
    assert.equal(p.screen.arrived(), 1);
    p.dispose();
  });

  it("中身のマシンの名前と色を渡す（ページのマシンと、その Window に無いマシンは渡さない）", async () => {
    const vm = { label: "VM", color: "#fff000" };
    const p = await pair([PAGE], false, { vm });
    assert.deepEqual(p.delivered.at(-1)?.state.machines, {});
    assert.equal(p.screen.machineOf("vm"), undefined);
    p.setInD1([PAGE, DB]);
    await settle();
    assert.deepEqual(p.delivered.at(-1)?.state.machines, { vm });
    assert.deepEqual(p.screen.machineOf("vm"), vm);
    p.dispose();
  });

  it("ワークスペースのコンテキストを渡し、替わるたびに渡し直す", async () => {
    const p = await pair([DB], false);
    assert.deepEqual(p.screen.context(), NO_CONTEXT);
    const next: AppContext = {
      workspace: "main",
      items: [{ kind: "url", title: "Spec", url: "https://example.com/spec" }],
      global: [],
    };
    p.setContext(next);
    await settle();
    assert.deepEqual(p.screen.context(), next);
    p.dispose();
  });

  it("Window の画面で動かした Pane border は、Main Window の記録に書かれる", async () => {
    const p = await pair([TERM, PAGE], true);
    const tree = { ...TREE, ratio: 0.3 };
    p.screen.workspaces.setGws((s) => setMixedTree(s, "m1", tree));
    await settle();
    assert.deepEqual(p.gws().list[0].mixed?.[0].tree, tree);
    // 受けたことが seq で返り、画面の並びもそのまま
    assert.equal(p.delivered.at(-1)?.state.seq, 1);
    assert.deepEqual(p.screen.workspaces.currentGws()?.mixed?.[0].tree, tree);
    p.dispose();
  });

  it("並んでいる Pane が違う木・ほかの組の木は、書かない。画面は Main Window の並びに戻る", async () => {
    const p = await pair([TERM, PAGE], true);
    const bad = { ...TREE, b: { pane: browserKey("b2") } };
    p.send({ kind: "tree", client: "c1", seq: 0, id: "m1", tree: bad });
    p.send({ kind: "tree", client: "c1", seq: 0, id: "m2", tree: TREE });
    p.send({
      kind: "tree",
      client: "old",
      seq: 0,
      id: "m1",
      tree: { ...TREE, ratio: 0.2 },
    });
    await settle();
    assert.deepEqual(p.gws().list[0].mixed?.[0].tree, TREE);
    p.dispose();
  });

  it("閉じられるのは、その Window が持つページだけ", async () => {
    const p = await pair([TERM, PAGE], true);
    p.screen.closePage(PAGE);
    p.send({ kind: "close", client: "c1", pane: browserKey("b2") });
    p.send({ kind: "close", client: "c1", pane: refKey(TERM) });
    p.send({ kind: "close", client: "c1", pane: dbKey("d1") });
    await settle();
    assert.deepEqual(p.closed, [PAGE]);
    p.dispose();
  });

  it("ページだけの Window では、そのページにキーを向ける。中身が増えても、キーを向けている所は変えない", async () => {
    const p = await pair([PAGE], false);
    const view = () => p.screen.browserTabs.tabs().views.here;
    assert.equal(view(), "b1");
    p.setInD1([TERM, PAGE]);
    await settle();
    assert.equal(view(), "b1");
    // 出していたページが無くなったら、ターミナル
    p.setInD1([TERM]);
    await settle();
    assert.equal(view(), undefined);
    assert.deepEqual(p.screen.workspaces.currentGws()?.term, {
      target: "vm",
      ws: "1",
    });
    p.dispose();
  });

  it("Window の画面で、キーを向けている中身が分かる。その Window が持たない中身・前の画面の知らせは、使わない", async () => {
    const p = await pair([TERM, PAGE], true, {}, PAGE);
    assert.deepEqual(p.relay.activeIn("d1"), PAGE);
    assert.equal(p.relay.activeIn("d2"), undefined);

    // ターミナルの Pane を押した
    p.screen.browserTabs.setTabs((s) => ({ ...s, views: {} }));
    await settle();
    assert.deepEqual(p.relay.activeIn("d1"), TERM);

    p.send({ kind: "active", client: "old", pane: browserKey("b1") });
    assert.deepEqual(p.relay.activeIn("d1"), TERM);
    p.send({ kind: "active", client: "c1", pane: browserKey("b2") });
    assert.equal(p.relay.activeIn("d1"), undefined);
    p.dispose();
  });
});
