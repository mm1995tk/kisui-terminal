// ペインの並びの持ち主（layouts.ts。#747）を確かめる。
import { describe, expect, it } from "vitest";

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type {
  ExtraPane,
  PaneLayout,
  Workspace,
} from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import {
  LayoutRecords,
  LAYOUTS_KEY,
  MachineLayouts,
  type LayoutPort,
} from "./layouts.ts";

const leaf = (pane: string): PaneLayout => ({ pane });
const right = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
  dir: "right",
  ratio,
  a,
  b,
});
const down = (a: PaneLayout, b: PaneLayout, ratio = 0.5): PaneLayout => ({
  dir: "down",
  ratio,
  a,
  b,
});

function ws(
  id: string,
  terms: string[],
  layout?: PaneLayout,
  extras?: string[],
): Workspace {
  return {
    id,
    folder: "/w",
    kind: "cwd",
    name: id,
    terms,
    ...(layout ? { layout } : {}),
    ...(extras
      ? {
          extras: extras.map((x): ExtraPane => ({
            id: x,
            kind: "image",
            path: `/w/${x}`,
            mime: "image/png",
            size: 1,
          })),
        }
      : {}),
  };
}

function memory(init: Record<string, string> = {}) {
  const m = new Map(Object.entries(init));
  const store: KeyValueStore = {
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => void m.set(k, v),
  };
  return {
    store,
    saved: () => JSON.parse(m.get(LAYOUTS_KEY) ?? "{}") as unknown,
  };
}

/** 偽の接続。頼まれたものを calls に覚える。 */
function setup(store?: KeyValueStore) {
  const calls: { method: string; params: unknown }[] = [];
  const port: LayoutPort<string> = {
    state: "connected",
    ackTerm() {},
    request(method, params) {
      calls.push({ method, params });
      return Promise.resolve({} as never);
    },
  };
  const shown: Workspace[][] = [];
  const m = new MachineLayouts({
    target: "local",
    port,
    records: new LayoutRecords(store),
    changed: (l) => shown.push(l),
  });
  return { m, calls, shown };
}

const sent = (calls: { method: string }[]) => calls.map((c) => c.method);
const layoutOf = (l: Workspace[] | undefined, id = "w1") =>
  l?.find((w) => w.id === id)?.layout;

describe("MachineLayouts：前の版の並びの引き取り", () => {
  it("記録の無いタブは、kisui serve の木を引き取って記録する。次からは記録を使い、kisui serve の木は見ない", () => {
    const old = right(leaf("t1"), down(leaf("t2"), leaf("t3"), 0.3), 0.7);
    const mem = memory();
    const a = setup(mem.store);
    expect(
      layoutOf(a.m.list([ws("w1", ["t1", "t2", "t3"], old)])),
    ).toStrictEqual(old);
    expect(mem.saved()).toStrictEqual({ local: { w1: old } });

    // Window を起動し直した。kisui serve は、木を渡さない版に替わった
    const b = setup(mem.store);
    expect(layoutOf(b.m.list([ws("w1", ["t1", "t2", "t3"])]))).toStrictEqual(
      old,
    );
    // 木を渡す古い版のままでも、手元の記録が勝つ
    const c = setup(mem.store);
    const other = right(leaf("t3"), right(leaf("t2"), leaf("t1")));
    expect(
      layoutOf(c.m.list([ws("w1", ["t1", "t2", "t3"], other)])),
    ).toStrictEqual(old);
  });

  it("ターミナルの場所に出す App（over）は、並びに足さない", () => {
    const { m } = setup();
    const w = ws("w1", ["t1", "t2"], undefined, ["x1", "x2"]);
    w.extras![0]!.over = "t2";
    expect(layoutOf(m.list([w]))).toStrictEqual(
      layoutOf(setup().m.list([ws("w1", ["t1", "t2"], undefined, ["x2"])])),
    );
  });

  it("記録も木も無ければ、自動の場所に並べる", () => {
    const { m } = setup();
    expect(layoutOf(m.list([ws("w1", ["t1", "t2", "t3"])]))).toStrictEqual(
      right(leaf("t1"), down(leaf("t2"), leaf("t3"))),
    );
  });

  it("記録も木も無くても、足した場所（places）が届いていれば、そのとおりに並べる", () => {
    const { m } = setup();
    const w = {
      ...ws("w1", ["t1", "t2", "t3"]),
      places: { t3: { target: "t1", dir: "left" as const } },
    };
    expect(layoutOf(m.list([w]))).toStrictEqual(
      right(right(leaf("t3"), leaf("t1")), leaf("t2")),
    );
  });

  it("記録のペインが 1 つも残っていなければ（別の id で作り直された）、kisui serve の木を引き取り直す", () => {
    const mem = memory({
      [LAYOUTS_KEY]: JSON.stringify({
        local: { w1: right(leaf("t1"), leaf("t2"), 0.2) },
      }),
    });
    const { m } = setup(mem.store);
    const now = down(leaf("t8"), leaf("t9"), 0.6);
    expect(layoutOf(m.list([ws("w1", ["t8", "t9"], now)]))).toStrictEqual(now);
  });

  it("壊れた記録・形の違う木は、無いものとする", () => {
    for (const bad of [
      "{",
      "[]",
      "null",
      JSON.stringify({ local: { w1: { dir: "right", ratio: 2 } } }),
      JSON.stringify({ local: { w1: { dir: "left", ratio: 0.5 } } }),
      JSON.stringify({ local: 1 }),
    ]) {
      const { m } = setup(memory({ [LAYOUTS_KEY]: bad }).store);
      const old = down(leaf("t1"), leaf("t2"), 0.4);
      expect(layoutOf(m.list([ws("w1", ["t1", "t2"], old)]))).toStrictEqual(
        old,
      );
    }
  });

  it("閉じたタブの記録は忘れる。ほかのマシンの記録には触らない", () => {
    const mem = memory({
      [LAYOUTS_KEY]: JSON.stringify({
        local: { w1: leaf("t1"), w2: leaf("t2") },
        remote: { w9: leaf("t1") },
      }),
    });
    const { m } = setup(mem.store);
    m.list([ws("w2", ["t2"])]);
    expect(mem.saved()).toStrictEqual({
      local: { w2: leaf("t2") },
      remote: { w9: leaf("t1") },
    });
  });

  it("届いた項目も木も変わらないタブは、同じ物のまま返す", () => {
    const { m } = setup();
    const w = ws("w1", ["t1"]);
    expect(m.list([w])[0]).toBe(m.list([w])[0]);
  });
});

describe("MachineLayouts：並びへの頼み", () => {
  it("layout.swap は手元の木を入れ替えて、知らせる。kisui serve には送らない", async () => {
    const mem = memory();
    const { m, calls, shown } = setup(mem.store);
    m.list([ws("w1", ["t1", "t2"], right(leaf("t1"), leaf("t2"), 0.3))]);
    await m.request("layout.swap", {
      workspaceId: "w1",
      pane: "t1",
      other: "t2",
    });
    const next = right(leaf("t2"), leaf("t1"), 0.3);
    expect(layoutOf(shown.at(-1))).toStrictEqual(next);
    expect(mem.saved()).toStrictEqual({ local: { w1: next } });
    expect(sent(calls)).toStrictEqual([]);
    for (const other of ["t9", "t1"])
      await expect(
        m.request("layout.swap", { workspaceId: "w1", pane: "t1", other }),
      ).rejects.toSatisfy(
        (e) => e instanceof RpcError && e.code === ErrorCode.NotFound,
      );
  });

  it("layout.resize は、最小の大きさに収めて手元の木に入れる。続けて動かした分は、まとめて知らせる", async () => {
    const { m, calls, shown } = setup();
    m.list([ws("w1", ["t1", "t2"], right(leaf("t1"), leaf("t2")))]);
    for (const termId of ["t1", "t2"])
      await m.request("term.resize", { termId, cols: 50, rows: 24 });
    const resize = (ratio: number, pane = "t2") =>
      m.request("layout.resize", { workspaceId: "w1", pane, ratio });
    const got = await Promise.all([resize(0.4), resize(0.6), resize(0.01)]);
    expect(got.map((x) => x.ratio)).toStrictEqual([0.4, 0.6, 0.2]);
    expect(shown.length).toBe(1);
    expect(layoutOf(shown[0])).toStrictEqual(
      right(leaf("t1"), leaf("t2"), 0.2),
    );
    expect(sent(calls)).toStrictEqual(["term.resize", "term.resize"]);
    await expect(resize(0.5, "t1")).rejects.toThrow(/no such border/);
    await expect(resize(1)).rejects.toThrow(/invalid ratio/);
  });
});

describe("MachineLayouts：接続を外したあと", () => {
  it("待っていた Pane border の割合を、画面に知らせない", async () => {
    const { m, shown } = setup();
    m.list([ws("w1", ["t1", "t2"], right(leaf("t1"), leaf("t2")))]);
    const done = m.request("layout.resize", {
      workspaceId: "w1",
      pane: "t2",
      ratio: 0.3,
    });
    m.dispose();
    await done;
    expect(shown).toStrictEqual([]);
  });
});

describe("MachineLayouts：ペインを足す", () => {
  const before = right(leaf("t1"), leaf("t2"), 0.3);

  it("足したペインは、Workspace.places の相手と向きに入る。続けて足した分も同じ。並びの順には左右されない", () => {
    const { m } = setup();
    m.list([ws("w1", ["t1", "t2"], before)]);
    void m.request("layout.swap", {
      workspaceId: "w1",
      pane: "t1",
      other: "t2",
    });
    const w = {
      ...ws("w1", ["t1", "t2", "t3", "t4", "t5"]),
      places: {
        t3: { target: "t1", dir: "up" as const },
        t4: { target: "t3", dir: "right" as const },
      },
    };
    // t5 は場所が決まっていないので、最後のペインを分けて入れる
    expect(layoutOf(m.list([w]))).toStrictEqual(
      right(
        leaf("t2"),
        down(right(leaf("t3"), leaf("t4")), right(leaf("t1"), leaf("t5"))),
        0.3,
      ),
    );
  });

  it("動画などのペインを分けて足したターミナルは、相手を先に置いてから、その隣に入る", () => {
    const { m } = setup();
    m.list([ws("w1", ["t1"])]);
    const w = {
      ...ws("w1", ["t1", "t2"], undefined, ["x1"]),
      places: { t2: { target: "x1", dir: "up" as const } },
    };
    expect(layoutOf(m.list([w]))).toStrictEqual(
      right(leaf("t1"), down(leaf("t2"), leaf("x1"))),
    );
  });

  it("前の版が残した木に同じ id があっても、場所の決まっていないペインは自動の場所に入る", () => {
    const { m } = setup();
    const old = right(leaf("t1"), leaf("x1"));
    m.list([ws("w1", ["t1", "t2"], old)]);
    expect(
      layoutOf(m.list([ws("w1", ["t1", "t2"], old, ["x1"])])),
    ).toStrictEqual(right(leaf("t1"), down(leaf("t2"), leaf("x1"))));
  });

  it("自動の場所が小さすぎれば、分けられるペインのうち一番大きいものを分ける。どれも分けられなければ、最後のペイン", async () => {
    for (const [sizes, want] of [
      [
        { t1: [100, 40], t2: [30, 9] },
        right(right(leaf("t1"), leaf("t3")), leaf("t2")),
      ],
      [
        { t1: [30, 24], t2: [30, 9] },
        right(down(leaf("t1"), leaf("t3")), leaf("t2")),
      ],
      [
        { t1: [30, 9], t2: [30, 9] },
        right(leaf("t1"), down(leaf("t2"), leaf("t3"))),
      ],
    ] as const) {
      const { m } = setup();
      m.list([ws("w1", ["t1", "t2"])]);
      for (const [termId, [cols, rows]] of Object.entries(sizes))
        await m.request("term.resize", { termId, cols, rows });
      expect(layoutOf(m.list([ws("w1", ["t1", "t2", "t3"])]))).toStrictEqual(
        want,
      );
    }
  });

  it("places の replaces は、同じ場所で入れ替える。相手がもう木に無ければ、自動の場所に入れる", () => {
    const { m } = setup();
    m.list([ws("w1", ["t1"], right(leaf("x1"), leaf("t1"), 0.3), ["x1"])]);
    const next = (id: string, replaces: string) => ({
      ...ws("w1", ["t1"], undefined, [id]),
      places: { [id]: { replaces } },
    });
    expect(layoutOf(m.list([next("x2", "x1")]))).toStrictEqual(
      right(leaf("x2"), leaf("t1"), 0.3),
    );
    expect(layoutOf(m.list([next("x4", "x3")]))).toStrictEqual(
      right(leaf("t1"), leaf("x4")),
    );
  });

  it("前の版の kisui serve（places を送らない）が、左・上に分けて足したペインは、左・上に入る", () => {
    for (const [tree, want] of [
      [
        right(leaf("t1"), right(leaf("t3"), leaf("t2")), 0.3),
        right(leaf("t1"), right(leaf("t3"), leaf("t2")), 0.3),
      ],
      [
        right(leaf("t1"), down(leaf("t3"), leaf("t2")), 0.3),
        right(leaf("t1"), down(leaf("t3"), leaf("t2")), 0.3),
      ],
    ]) {
      const { m } = setup();
      m.list([ws("w1", ["t1", "t2"], before)]);
      expect(
        layoutOf(m.list([ws("w1", ["t1", "t2", "t3"], tree)])),
      ).toStrictEqual(want);
    }
  });

  it("前の版の kisui serve が足したペインは、手元の木でも、分けた相手の同じ向きに入る", () => {
    const { m } = setup();
    m.list([ws("w1", ["t1", "t2"], before)]);
    // 手元では入れ替えてあるので、kisui serve の木とは並びが違う
    void m.request("layout.swap", {
      workspaceId: "w1",
      pane: "t1",
      other: "t2",
    });
    const served = right(down(leaf("t1"), leaf("t3")), leaf("t2"), 0.3);
    expect(
      layoutOf(m.list([ws("w1", ["t1", "t2", "t3"], served)])),
    ).toStrictEqual(right(leaf("t2"), down(leaf("t1"), leaf("t3")), 0.3));
  });

  it("前の版の kisui serve で、2 つ以上まとめて増えていても、それぞれ分けた相手の隣に入る", () => {
    const [t1, t2, t3, t4, x1] = ["t1", "t2", "t3", "t4", "x1"].map(leaf);
    for (const served of [
      right(down(t1!, right(t3!, t4!)), t2!, 0.3), // t1 を分けて t3、t3 を分けて t4
      right(down(right(t1!, t4!), t3!), t2!, 0.3), // t1 を分けて t3、もう一度 t1 を分けて t4
      right(right(down(t1!, t3!), x1!), down(t4!, t2!), 0.3), // x1 が先で、t3・t4 があと
    ]) {
      const { m } = setup();
      m.list([ws("w1", ["t1", "t2"], before)]);
      const extras = JSON.stringify(served).includes("x1") ? ["x1"] : [];
      expect(
        layoutOf(m.list([ws("w1", ["t1", "t2", "t3", "t4"], served, extras)])),
      ).toStrictEqual(served);
    }
  });

  it("前の版の kisui serve で、まとめて閉じて、さらに増えていても、分けた相手の隣に入る", () => {
    const { m } = setup();
    const [t0, t1, t2, t3, t4, t5] = ["t0", "t1", "t2", "t3", "t4", "t5"].map(
      leaf,
    );
    const was = right(right(right(t4!, t2!), down(t0!, t3!)), t1!);
    m.list([ws("w1", ["t0", "t1", "t2", "t3", "t4"], was)]);
    const now = right(right(t4!, t3!), t5!);
    expect(layoutOf(m.list([ws("w1", ["t3", "t4", "t5"], now)]))).toStrictEqual(
      now,
    );
  });

  it("前の版の kisui serve が、動画などのペインを同じ場所で開き直したら（id が替わる）、手元でも同じ場所で入れ替える", () => {
    const { m } = setup();
    const at = (x: string) => right(leaf(x), leaf("t1"), 0.3);
    m.list([ws("w1", ["t1"], at("x1"), ["x1"])]);
    expect(
      layoutOf(m.list([ws("w1", ["t1"], at("x2"), ["x2"])])),
    ).toStrictEqual(at("x2"));
  });

  it("閉じたペインは外れ、隣が場所を埋める", () => {
    const { m } = setup();
    m.list([
      ws(
        "w1",
        ["t1", "t2", "t3"],
        right(leaf("t1"), down(leaf("t2"), leaf("t3")), 0.3),
      ),
    ]);
    expect(layoutOf(m.list([ws("w1", ["t1", "t3"])]))).toStrictEqual(
      right(leaf("t1"), leaf("t3"), 0.3),
    );
  });
});

describe("MachineLayouts：違う種類の Pane と並んでいるタブ", () => {
  const PAGE = '["b","b1"]';
  /** タブ w1 の入った Tab の木を tree で始める。 */
  function mixed(tree: PaneLayout) {
    let whole: PaneLayout | undefined = tree;
    const calls: string[] = [];
    const m = new MachineLayouts({
      target: "local",
      port: {
        state: "connected",
        ackTerm() {},
        request(method) {
          calls.push(method);
          return Promise.resolve({} as never);
        },
      },
      records: new LayoutRecords(undefined),
      changed: () => {},
      shared: {
        get: (_, id) => (id === "w1" ? whole : undefined),
        set: (_, __, t) => (whole = t),
        foreign: (l) => l.startsWith("["),
      },
    });
    return { m, calls, whole: () => whole, leave: () => (whole = undefined) };
  }

  it("一覧の layout には、このタブのペインだけの木を入れる", () => {
    const tree = right(leaf("t1"), down(leaf(PAGE), leaf("t2")));
    const x = mixed(tree);
    const list = x.m.list([ws("w1", ["t1", "t2"])]);
    expect(layoutOf(list)).toStrictEqual(right(leaf("t1"), leaf("t2")));
    expect(x.whole()).toBe(tree);
    // 変わらなければ、同じ項目を返す
    const again = ws("w1", ["t1", "t2"]);
    expect(x.m.list([again])[0]).toBe(x.m.list([again])[0]);
  });

  it("足したペインは、頼まれた場所に入る。消えたペインの場所は、隣が埋める。ページは残る", () => {
    const x = mixed(right(leaf("t1"), leaf(PAGE)));
    x.m.list([
      {
        ...ws("w1", ["t1", "t2"]),
        places: { t2: { target: "t1", dir: "down" } },
      },
    ]);
    expect(x.whole()).toStrictEqual(
      right(down(leaf("t1"), leaf("t2")), leaf(PAGE)),
    );
    x.m.list([ws("w1", ["t2"])]);
    expect(x.whole()).toStrictEqual(right(leaf("t2"), leaf(PAGE)));
  });

  it("作ったばかりで場所だけ取ってある所・全部のペインの id が替わった所に、今のペインを入れる", () => {
    const x = mixed(right(leaf(PAGE), leaf("new"), 0.3));
    x.m.list([ws("w1", ["t1"])]);
    expect(x.whole()).toStrictEqual(right(leaf(PAGE), leaf("t1"), 0.3));
    x.m.list([ws("w1", ["t8", "t9"], down(leaf("t8"), leaf("t9")))]);
    expect(x.whole()).toStrictEqual(
      right(leaf(PAGE), down(leaf("t8"), leaf("t9")), 0.3),
    );
  });

  it("入れ替えと Pane border は、並んだ Tab の木を変える", async () => {
    const x = mixed(right(leaf("t1"), down(leaf(PAGE), leaf("t2"))));
    x.m.list([ws("w1", ["t1", "t2"])]);
    await x.m.request("layout.swap", {
      workspaceId: "w1",
      pane: "t1",
      other: "t2",
    });
    expect(x.whole()).toStrictEqual(
      right(leaf("t2"), down(leaf(PAGE), leaf("t1"))),
    );
    await x.m.request("layout.resize", {
      workspaceId: "w1",
      pane: "t1",
      ratio: 0.7,
    });
    expect(x.whole()).toStrictEqual(
      right(leaf("t2"), down(leaf(PAGE), leaf("t1"), 0.7)),
    );
    expect(x.calls).toStrictEqual([]);
  });

  it("並べるのをやめたら、そのときのペインの並びを引き継ぐ", () => {
    const x = mixed(right(leaf("t1"), down(leaf(PAGE), leaf("t2")), 0.4));
    x.m.list([ws("w1", ["t1", "t2"])]);
    x.leave();
    expect(layoutOf(x.m.list([ws("w1", ["t1", "t2"])]))).toStrictEqual(
      right(leaf("t1"), leaf("t2"), 0.4),
    );
  });
});
