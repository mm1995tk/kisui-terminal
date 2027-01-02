// Detached Window に出している Tab（#753）：Main Window が並びを渡す（detached_tab.ts）→ Window の画面が描く（detached_tab_screen.ts）→
// Window での操作が Main Window の記録に戻る。間の native 側だけを偽物にする。
import { createRoot, createSignal } from "solid-js";
import { describe, expect, it, onTestFinished } from "vitest";

import { NO_CONTEXT, type AppContext } from "../src/features/apps/context.ts";
import type { PaneMachine } from "../src/features/sessions/pane_machine.ts";
import {
  createTabRelay,
  type DetachedTabState,
  type FromDetachedTab,
} from "../src/features/workspaces/detached_tab.ts";
import { createDetachedTab } from "../src/features/workspaces/detached_tab_screen.ts";
import { paneKey, setMixedTree } from "../src/features/workspaces/mixed.ts";
import {
  browserKey,
  dbKey,
  type GwsState,
  type PageRef,
  refKey,
  type TabRef,
} from "../src/features/workspaces/model.ts";
import { settle } from "./support/features.ts";

const TERM: TabRef = { kind: "term", target: "vm", ws: "1", title: "t" };
const PAGE: TabRef = { kind: "browser", id: "b1" };
const DB: TabRef = { kind: "db", id: "d1", target: "vm", connection: "c" };
const OTHER: TabRef = { kind: "browser", id: "b2" };
const TREE = {
  dir: "right" as const,
  ratio: 0.5,
  a: { pane: paneKey("vm", "1", "p1") },
  b: { pane: browserKey("b1") },
};

/** Main Window の画面の側と、Window d1 の画面の側を、偽の native 側でつなぐ。held は、Window d1 が持つ中身 */
async function pair(
  held: TabRef[],
  {
    mixed = false,
    machines = {},
    selected,
  }: {
    /** TERM と PAGE を 1 つの Tab に並べている */
    mixed?: boolean;
    /** 帯に出すマシン */
    machines?: Record<string, PaneMachine>;
    /** Main Window で選んでいる中身 */
    selected?: TabRef;
  } = {},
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
  onTestFinished(dispose);
  await settle();
  return {
    /** Main Window の記録の、並びの木 */
    tree: () => gws().list[0]!.mixed?.[0]?.tree,
    /** Window の画面の、並びの木 */
    shownTree: () => screen.workspaces.currentGws()?.mixed?.[0]?.tree,
    /** Window の画面で、キーを向けているページ（ターミナルなら undefined） */
    view: () => screen.shownPages.views().here,
    setInD1: async (refs: TabRef[]) => {
      setInD1(refs);
      await settle();
    },
    setChosen,
    setContext,
    screen,
    relay,
    delivered,
    closed,
    send: (m: FromDetachedTab) => toMain({ label: "d1", message: m }),
  };
}

describe("並びを Window に渡し、操作を受ける", () => {
  it("その Window が持つ中身と、その組だけを渡す（ほかのタブは渡さない）", async () => {
    const p = await pair([TERM, PAGE], { mixed: true });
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
    expect(p.shownTree()).toStrictEqual(TREE);
  });

  it.each([
    ["ページ", PAGE, browserKey("b1"), "b1"],
    ["ターミナル", TERM, refKey(TERM), undefined],
    // その Window に無い中身は渡さない
    ["ほかのタブ", OTHER, undefined, undefined],
  ])(
    "Main Window で選んでいた中身（%s）に、キーを向ける",
    async (_, selected, active, view) => {
      const p = await pair([TERM, PAGE], { mixed: true, selected });
      expect(p.delivered[0]!.state.active).toBe(active);
      expect(p.view()).toBe(view);
    },
  );

  it("選んでいた中身が後から移ってきたら、それに向ける。移したあとに Main Window で選び直しても、渡さない", async () => {
    const p = await pair([PAGE], { mixed: true, selected: TERM });
    expect(p.view()).toBe("b1");
    expect(p.screen.arrived()).toBe(0);
    await p.setInD1([PAGE, TERM]);
    expect(p.view()).toBeUndefined();
    expect(p.screen.arrived()).toBe(1);

    const n = p.delivered.length;
    p.setChosen(PAGE);
    await settle();
    expect(p.delivered.length).toBe(n);
    // ほかの中身が増えて並びが届いても、この画面で向けている Pane のまま
    await p.setInD1([PAGE, TERM, DB]);
    expect(p.view()).toBeUndefined();
    expect(p.screen.arrived()).toBe(1);
  });

  it("中身のマシンの名前と色を渡す（ページのマシンと、その Window に無いマシンは渡さない）", async () => {
    const vm = { label: "VM", color: "#fff000" };
    const p = await pair([PAGE], { machines: { vm } });
    expect(p.delivered.at(-1)?.state.machines).toStrictEqual({});
    expect(p.screen.machineOf("vm")).toBeUndefined();
    await p.setInD1([PAGE, DB]);
    expect(p.delivered.at(-1)?.state.machines).toStrictEqual({ vm });
    expect(p.screen.machineOf("vm")).toStrictEqual(vm);
  });

  it("ワークスペースのコンテキストを渡し、替わるたびに渡し直す", async () => {
    const p = await pair([DB]);
    expect(p.screen.context()).toStrictEqual(NO_CONTEXT);
    const next: AppContext = {
      workspace: "main",
      items: [{ kind: "url", title: "Spec", url: "https://example.com/spec" }],
      global: [],
    };
    p.setContext(next);
    await settle();
    expect(p.screen.context()).toStrictEqual(next);
  });

  it("Window の画面で動かした Pane border は、Main Window の記録に書かれる", async () => {
    const p = await pair([TERM, PAGE], { mixed: true });
    const tree = { ...TREE, ratio: 0.3 };
    p.screen.workspaces.setGws((s) => setMixedTree(s, "m1", tree));
    await settle();
    expect(p.tree()).toStrictEqual(tree);
    // 受けたことが seq で返り、画面の並びもそのまま
    expect(p.delivered.at(-1)?.state.seq).toBe(1);
    expect(p.shownTree()).toStrictEqual(tree);
  });

  it("並んでいる Pane が違う木・ほかの組の木は、書かない。画面は Main Window の並びに戻る", async () => {
    const p = await pair([TERM, PAGE], { mixed: true });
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
    expect(p.tree()).toStrictEqual(TREE);
  });

  it("閉じられるのは、その Window が持つページだけ", async () => {
    const p = await pair([TERM, PAGE], { mixed: true });
    p.screen.closePage(PAGE);
    p.send({ kind: "close", client: "c1", pane: browserKey("b2") });
    p.send({ kind: "close", client: "c1", pane: refKey(TERM) });
    p.send({ kind: "close", client: "c1", pane: dbKey("d1") });
    await settle();
    expect(p.closed).toStrictEqual([PAGE]);
  });

  it("Window の画面で、キーを向けている中身が分かる。その Window が持たない中身・前の画面の知らせは、使わない", async () => {
    const p = await pair([TERM, PAGE], { mixed: true, selected: PAGE });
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
  });
});
