// Detached Window に出している Tab の並びの中継（detachedTab.ts）と、その画面の側（detachedTabScreen.ts）を、偽の native 側でつないで確かめる（#753）。
import { describe, expect, it } from "vitest";
import { NO_CONTEXT, type AppContext } from "../apps/context.ts";

import type { DetachedTabState, FromDetachedTab } from "./detachedTab.ts";
import type { PaneMachine } from "../sessions/paneMachine.ts";
import type { GwsState, PageRef, TabRef } from "./model.ts";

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

/** Main Window の画面の側と、Window d1 の画面の側を、偽の native 側でつなぐ。held は、Window d1 が持つ中身。machines は、帯に出すマシン。 */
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
    expect(p.delivered).toStrictEqual([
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
    expect(p.screen.refs()).toStrictEqual([TERM, PAGE]);
    expect(p.screen.workspaces.currentGws()?.mixed?.[0].tree).toStrictEqual(
      TREE,
    );
    p.dispose();
  });

  it("Main Window で選んでいた中身に、キーを向ける（その Window に無い中身は渡さない）", async () => {
    const page = await pair([TERM, PAGE], true, {}, PAGE);
    expect(page.delivered[0].state.active).toBe(browserKey("b1"));
    expect(page.screen.shownPages.views()["here"]).toBe("b1");
    page.dispose();

    const term = await pair([TERM, PAGE], true, {}, TERM);
    expect(term.delivered[0].state.active).toBe(refKey(TERM));
    expect(term.screen.shownPages.views()["here"]).toBeUndefined();
    term.dispose();

    const other = await pair([TERM, PAGE], true, {}, OTHER);
    expect(other.delivered[0].state.active).toBeUndefined();
    expect(other.screen.shownPages.views()["here"]).toBeUndefined();
    other.dispose();
  });

  it("選んでいた中身が後から移ってきたら、それに向ける。移したあとに Main Window で選び直しても、渡さない", async () => {
    const p = await pair([PAGE], true, {}, TERM);
    expect(p.screen.shownPages.views()["here"]).toBe("b1");
    expect(p.screen.arrived()).toBe(0);
    p.setInD1([PAGE, TERM]);
    await settle();
    expect(p.screen.shownPages.views()["here"]).toBeUndefined();
    expect(p.screen.arrived()).toBe(1);

    const n = p.delivered.length;
    p.setChosen(PAGE);
    await settle();
    expect(p.delivered.length).toBe(n);
    // ほかの中身が増えて並びが届いても、この画面で向けている Pane のまま
    p.setInD1([PAGE, TERM, DB]);
    await settle();
    expect(p.screen.shownPages.views()["here"]).toBeUndefined();
    expect(p.screen.arrived()).toBe(1);
    p.dispose();
  });

  it("中身のマシンの名前と色を渡す（ページのマシンと、その Window に無いマシンは渡さない）", async () => {
    const vm = { label: "VM", color: "#fff000" };
    const p = await pair([PAGE], false, { vm });
    expect(p.delivered.at(-1)?.state.machines).toStrictEqual({});
    expect(p.screen.machineOf("vm")).toBeUndefined();
    p.setInD1([PAGE, DB]);
    await settle();
    expect(p.delivered.at(-1)?.state.machines).toStrictEqual({ vm });
    expect(p.screen.machineOf("vm")).toStrictEqual(vm);
    p.dispose();
  });

  it("ワークスペースのコンテキストを渡し、替わるたびに渡し直す", async () => {
    const p = await pair([DB], false);
    expect(p.screen.context()).toStrictEqual(NO_CONTEXT);
    const next: AppContext = {
      workspace: "main",
      items: [{ kind: "url", title: "Spec", url: "https://example.com/spec" }],
      global: [],
    };
    p.setContext(next);
    await settle();
    expect(p.screen.context()).toStrictEqual(next);
    p.dispose();
  });

  it("Window の画面で動かした Pane border は、Main Window の記録に書かれる", async () => {
    const p = await pair([TERM, PAGE], true);
    const tree = { ...TREE, ratio: 0.3 };
    p.screen.workspaces.setGws((s) => setMixedTree(s, "m1", tree));
    await settle();
    expect(p.gws().list[0].mixed?.[0].tree).toStrictEqual(tree);
    // 受けたことが seq で返り、画面の並びもそのまま
    expect(p.delivered.at(-1)?.state.seq).toBe(1);
    expect(p.screen.workspaces.currentGws()?.mixed?.[0].tree).toStrictEqual(
      tree,
    );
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
    expect(p.gws().list[0].mixed?.[0].tree).toStrictEqual(TREE);
    p.dispose();
  });

  it("閉じられるのは、その Window が持つページだけ", async () => {
    const p = await pair([TERM, PAGE], true);
    p.screen.closePage(PAGE);
    p.send({ kind: "close", client: "c1", pane: browserKey("b2") });
    p.send({ kind: "close", client: "c1", pane: refKey(TERM) });
    p.send({ kind: "close", client: "c1", pane: dbKey("d1") });
    await settle();
    expect(p.closed).toStrictEqual([PAGE]);
    p.dispose();
  });

  it("ページだけの Window では、そのページにキーを向ける。中身が増えても、キーを向けている所は変えない", async () => {
    const p = await pair([PAGE], false);
    const view = () => p.screen.shownPages.views().here;
    expect(view()).toBe("b1");
    p.setInD1([TERM, PAGE]);
    await settle();
    expect(view()).toBe("b1");
    // 出していたページが無くなったら、ターミナル
    p.setInD1([TERM]);
    await settle();
    expect(view()).toBeUndefined();
    expect(p.screen.workspaces.currentGws()?.term).toStrictEqual({
      target: "vm",
      ws: "1",
    });
    p.dispose();
  });

  it("Window の画面で、キーを向けている中身が分かる。その Window が持たない中身・前の画面の知らせは、使わない", async () => {
    const p = await pair([TERM, PAGE], true, {}, PAGE);
    expect(p.relay.activeIn("d1")).toStrictEqual(PAGE);
    expect(p.relay.activeIn("d2")).toBeUndefined();

    // ターミナルの Pane を押した
    p.screen.shownPages.show("here", null);
    await settle();
    expect(p.relay.activeIn("d1")).toStrictEqual(TERM);

    p.send({ kind: "active", client: "old", pane: browserKey("b1") });
    expect(p.relay.activeIn("d1")).toStrictEqual(TERM);
    p.send({ kind: "active", client: "c1", pane: browserKey("b2") });
    expect(p.relay.activeIn("d1")).toBeUndefined();
    p.dispose();
  });
});
