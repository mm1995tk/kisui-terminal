// ペインの並び（分割の木。app/desktop/src/panes/tree.ts）の持ち主（#747）。設計は docs/design/gui-protocol.md の「ペインの配置」。
//
// - 木は Main Window の画面が、マシンと Terminal tab（kisui serve のワークスペース）ごとに持ち、手元の PC の記録（KeyValueStore）に
//   残す。kisui serve が決めるのは、どのペインがあるか（Workspace.terms・extras）だけ。
// - 記録の無いタブに初めてつないだときは、kisui serve が渡す木（Workspace.layout。前の版の kisui serve が持っていたもの）を引き取る。
// - 画面のほかの部分は、これまでどおり Workspace.layout を読み、layout.resize・layout.swap を頼む。MachineLayouts が、
//   ワークスペースの一覧の layout を手元の木に差し替え、並びへの頼みをここで済ませる（kisui serve には送らない）。Detached Window の
//   画面からの頼みも、中継（detached_relay.ts）がここに渡すので、木を変えるのは Main Window の画面だけになる。
// - ペインを足す・分けられるかを確かめるのは kisui serve のまま。足したペインの場所は、頼まれたとおりに
//   Workspace.places で届く。
// - 違う種類の Pane と 1 つの Tab に並んでいるタブ（workspaces/mixed.ts）の木は、その Tab の木の一部。木の持ち主はワークスペースの
//   記録で、MachineLayouts は、増えた・消えたペインをその木に合わせ（SharedTrees）、Workspace.layout にはこのタブのペインだけの木を入れる。
//
// DOM を使わない。

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type {
  PaneLayout,
  Requests,
  TermId,
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { TermMethod } from "./program.ts";
import { layoutBars, limitedRatio, withRatio } from "../../panes/border.ts";
import { fitLayout } from "./layout_fit.ts";
import type { LayoutRecords } from "./layout_records.ts";
import {
  graftPane,
  keepPanes,
  layoutPanes,
  readLayout,
  swapPanes,
} from "../../panes/tree.ts";

/** Pane border を続けて動かす間に、記録と画面に反映する間隔（ミリ秒）。動かしている割合は、画面（TermGroup）が先に重ねて描く。 */
const RESIZE_MS = 50;

/**
 * 違う種類の Pane と並んでいるタブの木（workspaces/mixed.ts）。このタブのペインの葉は、マシンの中の id、ほかの葉は、Window の中で
 * 重ならないキーのまま渡す（ペインの id は、キーの形（JSON の配列）にならない）。
 */
export interface SharedTrees {
  /** マシン target のタブ id の入った Tab の木。並んでいなければ undefined */
  get(target: string, id: WorkspaceId): PaneLayout | undefined;
  /** その Tab の木を書き換える */
  set(target: string, id: WorkspaceId, tree: PaneLayout): void;
  /** 葉 leaf が、ほかの中身のものか（このタブのペインでない） */
  foreign(leaf: string): boolean;
}

/** MachineLayouts が包む、マシンへの口（term_port.ts）。 */
export interface LayoutPort<State> {
  request<M extends TermMethod | "media.read">(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]>;
  ackTerm(termId: TermId, seq: number): void;
  readonly state: State;
}

const refuse = (code: number, message: string): RpcError =>
  new RpcError({ code, message });

/** 1 台のマシンの、ペインの並び。接続と同じ口（request・ackTerm・state）を持ち、並びへの頼みだけを自分で済ませる。 */
export class MachineLayouts<State = unknown> implements LayoutPort<State> {
  private readonly target: string;
  private readonly port: LayoutPort<State>;
  private readonly records: LayoutRecords;
  private readonly changed: (list: Workspace[]) => void;
  private readonly shared: SharedTrees | undefined;
  /** kisui serve から届いた一覧。まだ届いていなければ undefined */
  private served?: readonly Workspace[];
  /** 今の木（一覧にあるタブの分） */
  private trees = new Map<WorkspaceId, PaneLayout>();
  /** 前に届いた一覧の、kisui serve の木（layout_fit.ts が使う） */
  private servedTrees = new Map<WorkspaceId, PaneLayout | undefined>();
  /** 返した一覧の項目（届いた項目も木も変わらなければ、同じものを返す） */
  private made = new Map<WorkspaceId, { from: Workspace; to: Workspace }>();
  /** ターミナルの大きさ（term.resize で頼んだもの） */
  private readonly sizes = new Map<TermId, { cols: number; rows: number }>();
  /** Pane border の割合の反映を待っている（下の resize） */
  private settling?: Promise<void>;
  private disposed = false;

  constructor(deps: {
    target: string;
    port: LayoutPort<State>;
    records: LayoutRecords;
    /** 手元で並びを変えた。list は、木を差し替えた一覧 */
    changed: (list: Workspace[]) => void;
    /** 違う種類の Pane と並んでいるタブの木。渡さなければ、並べない（Detached Window の画面・テスト） */
    shared?: SharedTrees;
  }) {
    this.target = deps.target;
    this.port = deps.port;
    this.records = deps.records;
    this.changed = deps.changed;
    this.shared = deps.shared;
  }

  get state(): State {
    return this.port.state;
  }

  /** 接続を外した。待っている反映があっても、もう画面に知らせない。 */
  dispose(): void {
    this.disposed = true;
  }

  ackTerm(termId: TermId, seq: number): void {
    this.port.ackTerm(termId, seq);
  }

  /** kisui serve から届いた一覧の、layout を手元の木に差し替える。一覧に無くなったタブの木は忘れる。 */
  list(served: readonly Workspace[]): Workspace[] {
    this.served = served;
    const trees = new Map<WorkspaceId, PaneLayout>();
    const made = new Map<WorkspaceId, { from: Workspace; to: Workspace }>();
    for (const w of served) {
      const tree = this.arrange(w);
      if (tree) trees.set(w.id, tree);
      const old = this.made.get(w.id);
      made.set(
        w.id,
        old && old.from === w && old.to.layout === tree
          ? old
          : { from: w, to: { ...w, layout: tree } },
      );
    }
    this.trees = trees;
    this.made = made;
    this.servedTrees = new Map(
      served.map((w) => [w.id, readLayout(w.layout)] as const),
    );
    const live = new Set(served.flatMap((w) => w.terms));
    for (const id of this.sizes.keys())
      if (!live.has(id)) this.sizes.delete(id);
    this.records.replace(this.target, trees);
    return [...made.values()].map((x) => x.to);
  }

  /** タブ w のペインだけの木。いまあるペインに合わせる。 */
  private arrange(w: Workspace): PaneLayout | undefined {
    // ターミナルの場所に出すもの（ExtraPane.over）は、自分の場所を持たない
    const ids = [
      ...w.terms,
      ...(w.extras ?? []).flatMap((x) => (x.over === undefined ? x.id : [])),
    ];
    const whole = this.shared?.get(this.target, w.id);
    if (!whole || !this.shared || ids.length === 0) return this.own(w, ids);
    const { foreign } = this.shared;
    let tree = whole;
    // このタブのペインが 1 つも無い（作ったばかりで場所だけ取ってある・kisui serve が別の id で作り直した）なら、その場所に入れる
    if (!layoutPanes(tree).some((id) => ids.includes(id))) {
      const at = layoutPanes(tree).find((id) => !foreign(id));
      const own = this.own(w, ids);
      if (at === undefined || !own) return own;
      tree = graftPane(tree, at, own);
    }
    const others = layoutPanes(tree).filter(foreign);
    const next = this.fit(tree, w, [...ids, ...others]);
    if (!next) return undefined;
    if (next !== whole) this.shared.set(this.target, w.id, next);
    const mine = keepPanes(next, (id) => !foreign(id));
    // 変わっていなければ、前と同じものを返す（一覧の項目を作り直さない）
    const old = this.trees.get(w.id);
    return JSON.stringify(old) === JSON.stringify(mine) ? old : mine;
  }

  /** 並べていないタブ w の木（ids は、いまあるペイン）。 */
  private own(w: Workspace, ids: readonly string[]): PaneLayout | undefined {
    const now = readLayout(w.layout);
    let tree = this.trees.get(w.id) ?? this.records.get(this.target, w.id);
    // 記録が無い（前の版の並び）・記録のペインが 1 つも無い（kisui serve が別の id で作り直した）なら、kisui serve の木を引き取る
    if (!tree || !layoutPanes(tree).some((id) => ids.includes(id))) tree = now;
    // どちらも無い（別の PC で作られたタブなど）なら、最初のペインから順に、頼まれた場所へ足していく
    if (!tree) {
      if (ids.length === 0) return undefined;
      tree = { pane: ids[0]! };
    }
    return this.fit(tree, w, ids);
  }

  private fit(
    tree: PaneLayout,
    w: Workspace,
    ids: readonly string[],
  ): PaneLayout | undefined {
    return fitLayout(tree, ids, {
      places: w.places ?? {},
      now: readLayout(w.layout),
      before: this.servedTrees.get(w.id),
      sizeOf: (id) => this.sizes.get(id),
    });
  }

  /** 木を手元で変えたあと（並べた Tab の木が変わったときは、外から呼ぶ）、記録と画面に反映する。 */
  publish(): void {
    if (this.served && !this.disposed) this.changed(this.list(this.served));
  }

  /**
   * 接続への頼み。並びへの頼み（layout.resize・layout.swap）は手元で済ませ、ほかは kisui serve に送る。
   * term.resize は、Pane border を動かせる範囲を決めるのに使うので、大きさを覚えてから送る。
   */
  async request<M extends TermMethod | "media.read">(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]> {
    type R = Requests[M]["result"];
    switch (method) {
      case "layout.resize":
        return (await this.resize(
          params as Requests["layout.resize"]["params"],
        )) as R;
      case "layout.swap":
        return this.swap(params as Requests["layout.swap"]["params"]) as R;
      case "term.resize": {
        const p = params as Requests["term.resize"]["params"];
        this.sizes.set(p.termId, { cols: p.cols, rows: p.rows });
        break;
      }
    }
    return this.port.request(method, params);
  }

  private treeOf(id: WorkspaceId): PaneLayout {
    const tree = this.trees.get(id);
    if (!tree) throw refuse(ErrorCode.NotFound, `no such workspace: ${id}`);
    return tree;
  }

  private async resize(
    p: Requests["layout.resize"]["params"],
  ): Promise<Requests["layout.resize"]["result"]> {
    const whole = this.shared?.get(this.target, p.workspaceId);
    const tree = whole ?? this.treeOf(p.workspaceId);
    if (!(p.ratio > 0 && p.ratio < 1))
      throw refuse(ErrorCode.InvalidParams, `invalid ratio: ${p.ratio}`);
    if (!layoutBars(tree).some((b) => b.key === p.pane))
      throw refuse(ErrorCode.NotFound, `no such border: ${p.pane}`);
    const ratio = limitedRatio(tree, p.pane, p.ratio, (id) =>
      this.sizes.get(id),
    );
    if (ratio === undefined)
      throw refuse(
        ErrorCode.Busy,
        "the panes are too small to move the border",
      );
    const next = withRatio(tree, p.pane, ratio) ?? tree;
    if (whole) this.shared?.set(this.target, p.workspaceId, next);
    else this.trees.set(p.workspaceId, next);
    // ドラッグの間は続けて届くので、記録と画面への反映は、少し待ってまとめる
    this.settling ??= new Promise((done) =>
      setTimeout(() => {
        this.settling = undefined;
        this.publish();
        done();
      }, RESIZE_MS),
    );
    await this.settling;
    return { ratio };
  }

  private swap(
    p: Requests["layout.swap"]["params"],
  ): Requests["layout.swap"]["result"] {
    const whole = this.shared?.get(this.target, p.workspaceId);
    const next = swapPanes(
      whole ?? this.treeOf(p.workspaceId),
      p.pane,
      p.other,
    );
    if (!next)
      throw refuse(ErrorCode.NotFound, `cannot swap ${p.pane} and ${p.other}`);
    if (whole) this.shared?.set(this.target, p.workspaceId, next);
    else this.trees.set(p.workspaceId, next);
    this.publish();
    return {};
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { LayoutRecords } = await import("./layout_records.ts");
  const { down, right } = await import("../../../tests/support/layout_tree.ts");
  const { memoryStore } =
    await import("../../../tests/support/memory_store.ts");
  const { appPane, fakeTermPort, videoPane } =
    await import("../../../tests/support/term_port.ts");

  /** タブ w1。terms は、空白で区切ったターミナルの id、layout は kisui serve の木。 */
  const w1 = (
    terms: string,
    layout?: PaneLayout,
    more: Partial<Workspace> = {},
  ): Workspace => ({
    id: "w1",
    folder: "/w",
    kind: "cwd",
    name: "w1",
    terms: terms.split(" "),
    layout,
    ...more,
  });

  /** マシン local の並びの持ち主。 */
  function setup(
    opts: {
      records?: InstanceType<typeof LayoutRecords>;
      shared?: SharedTrees;
    } = {},
  ) {
    const f = fakeTermPort();
    /** 手元で変えたあとに、画面に知らせた木 */
    const shown: unknown[] = [];
    const m = new MachineLayouts({
      target: "local",
      port: { ...f.port, state: "connected" } as LayoutPort<string>,
      records: opts.records ?? new LayoutRecords(undefined),
      changed: (list) => shown.push(list[0]!.layout),
      shared: opts.shared,
    });
    return {
      m,
      shown,
      calls: f.calls,
      /** 一覧が届いたときの、タブ w1 の木 */
      tree: (w: Workspace) => m.list([w])[0]!.layout,
      swap: (pane: string, other: string) =>
        m.request("layout.swap", { workspaceId: "w1", pane, other }),
      resize: (pane: string, ratio: number) =>
        m.request("layout.resize", { workspaceId: "w1", pane, ratio }),
    };
  }

  describe("木の決まり方", () => {
    it("記録の無いタブは、kisui serve の木を引き取って記録する。次からは記録を使い、kisui serve の木は見ない", () => {
      const old = right("t1", down("t2", "t3", 0.3), 0.7);
      const store = memoryStore();
      const start = () => setup({ records: new LayoutRecords(store) });
      expect(start().tree(w1("t1 t2 t3", old))).toStrictEqual(old);
      for (const served of [undefined, right("t3", right("t2", "t1"))])
        expect(start().tree(w1("t1 t2 t3", served))).toStrictEqual(old);
    });

    it("記録のペインが 1 つも残っていなければ（別の id で作り直された）、kisui serve の木を引き取り直す", () => {
      const { tree } = setup();
      tree(w1("t1 t2", right("t1", "t2", 0.2)));
      const now = down("t8", "t9", 0.6);
      expect(tree(w1("t8 t9", now))).toStrictEqual(now);
    });

    it("どちらも無ければ、頼まれた場所（places）か自動の場所に並べる。ターミナルの場所に出す App（over）は、並びに足さない", () => {
      const places = { t3: { target: "t1", dir: "left" as const } };
      expect(setup().tree(w1("t1 t2 t3", undefined, { places }))).toStrictEqual(
        right(right("t3", "t1"), "t2"),
      );
      const extras = [appPane("x1", "t2"), videoPane("x2")];
      expect(setup().tree(w1("t1 t2", undefined, { extras }))).toStrictEqual(
        right("t1", down("t2", "x2")),
      );
    });

    it("前の版の kisui serve が足したペインは、前に届いた木と比べて、分けた相手の同じ向きに入れる", async () => {
      const { tree, swap } = setup();
      tree(w1("t1 t2", right("t1", "t2", 0.3)));
      await swap("t1", "t2");
      expect(
        tree(w1("t1 t2 t3", right(down("t1", "t3"), "t2", 0.3))),
      ).toStrictEqual(right("t2", down("t1", "t3"), 0.3));
    });

    it("知っている大きさから、自動の場所を選ぶ", async () => {
      const { m, tree } = setup();
      tree(w1("t1 t2"));
      for (const [termId, cols, rows] of [
        ["t1", 100, 40],
        ["t2", 30, 9],
      ] as const)
        await m.request("term.resize", { termId, cols, rows });
      expect(tree(w1("t1 t2 t3"))).toStrictEqual(
        right(right("t1", "t3"), "t2"),
      );
    });

    it("届いた項目も木も変わらないタブは、同じ物のまま返す", () => {
      const { m } = setup();
      const w = w1("t1");
      expect(m.list([w])[0]).toBe(m.list([w])[0]);
    });
  });

  describe("並びへの頼み（kisui serve には送らず、手元の木を変えて知らせる）", () => {
    it("layout.swap は入れ替える。無いペイン・同じペインとは入れ替えられない", async () => {
      const { tree, swap, calls, shown } = setup();
      tree(w1("t1 t2", right("t1", "t2", 0.3)));
      await swap("t1", "t2");
      expect(shown).toStrictEqual([right("t2", "t1", 0.3)]);
      expect(calls).toStrictEqual([]);
      for (const other of ["t9", "t1"])
        await expect(swap("t1", other)).rejects.toMatchObject({
          code: ErrorCode.NotFound,
        });
    });

    it("layout.resize は、最小の大きさに収めて入れる。続けて動かした分は、まとめて知らせる", async () => {
      const { m, tree, resize, calls, shown } = setup();
      tree(w1("t1 t2", right("t1", "t2")));
      for (const termId of ["t1", "t2"])
        await m.request("term.resize", { termId, cols: 50, rows: 24 });
      const got = await Promise.all(
        [0.4, 0.6, 0.01].map((r) => resize("t2", r)),
      );
      expect(got.map((x) => x.ratio)).toStrictEqual([0.4, 0.6, 0.2]);
      expect(shown).toStrictEqual([right("t1", "t2", 0.2)]);
      expect(calls.map((c) => c.method)).toStrictEqual([
        "term.resize",
        "term.resize",
      ]);
      await expect(resize("t1", 0.5)).rejects.toThrow(/no such border/);
      await expect(resize("t2", 1)).rejects.toThrow(/invalid ratio/);
      await m.request("term.resize", { termId: "t1", cols: 10, rows: 24 });
      await m.request("term.resize", { termId: "t2", cols: 10, rows: 24 });
      await expect(resize("t2", 0.5)).rejects.toMatchObject({
        code: ErrorCode.Busy,
      });
    });

    it("接続を外したら、待っていた割合を画面に知らせない", async () => {
      const { m, tree, resize, shown } = setup();
      tree(w1("t1 t2", right("t1", "t2")));
      const done = resize("t2", 0.3);
      m.dispose();
      await done;
      expect(shown).toStrictEqual([]);
    });
  });

  describe("違う種類の Pane と並んでいるタブ（木の持ち主は、その Tab）", () => {
    const PAGE = '["b","b1"]';
    /** タブ w1 の入った Tab の木を whole で始める。 */
    function mixed(whole: PaneLayout | undefined) {
      const state = { whole };
      const shared: SharedTrees = {
        get: () => state.whole,
        set: (_, __, t) => (state.whole = t),
        foreign: (l) => l.startsWith("["),
      };
      return { state, ...setup({ shared }) };
    }

    it("一覧の layout には、このタブのペインだけの木を入れる。変わらなければ、Tab の木も一覧の項目も同じ物のまま", () => {
      const whole = right("t1", down(PAGE, "t2"));
      const { m, state, tree } = mixed(whole);
      const w = w1("t1 t2");
      expect(tree(w)).toStrictEqual(right("t1", "t2"));
      expect(state.whole).toBe(whole);
      expect(m.list([w])[0]).toBe(m.list([w])[0]);
    });

    it("足したペインは頼まれた場所に入り、消えたペインの場所は隣が埋める。ページは残る", () => {
      const { state, tree } = mixed(right("t1", PAGE));
      const places = { t2: { target: "t1", dir: "down" as const } };
      tree(w1("t1 t2", undefined, { places }));
      expect(state.whole).toStrictEqual(right(down("t1", "t2"), PAGE));
      tree(w1("t2"));
      expect(state.whole).toStrictEqual(right("t2", PAGE));
    });

    it("作ったばかりで場所だけ取ってある所・全部のペインの id が替わった所に、今のペインを入れる", () => {
      const { state, tree } = mixed(right(PAGE, "new", 0.3));
      tree(w1("t1"));
      expect(state.whole).toStrictEqual(right(PAGE, "t1", 0.3));
      tree(w1("t8 t9", down("t8", "t9")));
      expect(state.whole).toStrictEqual(right(PAGE, down("t8", "t9"), 0.3));
    });

    it("入れ替えと Pane border は、Tab の木を変える。並べるのをやめたら、そのときのペインの並びを引き継ぐ", async () => {
      const { state, calls, tree, swap, resize } = mixed(
        right("t1", down(PAGE, "t2"), 0.4),
      );
      tree(w1("t1 t2"));
      await swap("t1", "t2");
      await resize("t1", 0.7);
      expect(state.whole).toStrictEqual(
        right("t2", down(PAGE, "t1", 0.7), 0.4),
      );
      expect(calls).toStrictEqual([]);
      state.whole = undefined;
      expect(tree(w1("t1 t2"))).toStrictEqual(right("t2", "t1", 0.4));
    });
  });
}
