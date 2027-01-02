// ペインの並び（分割の木。desktop/src/panes/tree.ts）の持ち主（#747）。設計は docs/design/gui-protocol.md の「ペインの配置」。
//
// - 木は Main Window の画面が、マシンと Terminal tab（kisui serve のワークスペース）ごとに持ち、手元の PC の記録（KeyValueStore）に
//   残す。kisui serve が決めるのは、どのペインがあるか（Workspace.terms・extras）だけ。
// - 記録の無いタブに初めてつないだときは、kisui serve が渡す木（Workspace.layout。前の版の kisui serve が持っていたもの）を引き取る。
// - 画面のほかの部分は、これまでどおり Workspace.layout を読み、layout.resize・layout.swap を頼む。MachineLayouts が、
//   ワークスペースの一覧の layout を手元の木に差し替え、並びへの頼みをここで済ませる（kisui serve には送らない）。Detached Window の
//   画面からの頼みも、中継（detachedRelay.ts）がここに渡すので、木を変えるのは Main Window の画面だけになる。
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
import type { KeyValueStore } from "../keyValueStore.ts";
import type { TermMethod } from "./program.ts";
import { layoutBars, limitedRatio, withRatio } from "../../panes/border.ts";
import {
  besidePanes,
  graftPane,
  keepPanes,
  layoutPanes,
  readLayout,
  reconcileLayout,
  replacePane,
  splitPanes,
  swapPanes,
} from "../../panes/tree.ts";
import type { ExtraPane } from "../../infrastructure/rpc/protocol.ts";

/** 記録のキー。値は、マシンのつなぎ先 → kisui serve のワークスペースの id → 木 の JSON オブジェクト。 */
export const LAYOUTS_KEY = "kisui-terminal.paneLayouts";

/** Pane border を続けて動かす間に、記録と画面に反映する間隔（ミリ秒）。動かしている割合は、画面（TermGroup）が先に重ねて描く。 */
const RESIZE_MS = 50;

function readRecord(
  store: KeyValueStore | undefined,
): Map<string, Map<WorkspaceId, PaneLayout>> {
  const out = new Map<string, Map<WorkspaceId, PaneLayout>>();
  try {
    const v: unknown = JSON.parse(store?.getItem(LAYOUTS_KEY) ?? "{}");
    if (typeof v !== "object" || v === null) return out;
    for (const [target, tabs] of Object.entries(v)) {
      if (typeof tabs !== "object" || tabs === null) continue;
      const trees = new Map<WorkspaceId, PaneLayout>();
      for (const [id, tree] of Object.entries(tabs as object)) {
        const n = readLayout(tree);
        if (n) trees.set(id, n);
      }
      if (trees.size > 0) out.set(target, trees);
    }
  } catch {
    // 壊れた記録は無いものとする（並びは、kisui serve の渡す木か、自動で作り直す）
  }
  return out;
}

/** 全部のマシンの木の記録。 */
export class LayoutRecords {
  private readonly store: KeyValueStore | undefined;
  private readonly trees: Map<string, Map<WorkspaceId, PaneLayout>>;

  constructor(store: KeyValueStore | undefined) {
    this.store = store;
    this.trees = readRecord(store);
  }

  /** マシン target のタブ id の木。記録が無ければ undefined */
  get(target: string, id: WorkspaceId): PaneLayout | undefined {
    return this.trees.get(target)?.get(id);
  }

  /** マシン target の木を、trees（今あるタブの全部）に置き換えて、記録に書く。変わっていなければ何もしない。 */
  replace(target: string, trees: ReadonlyMap<WorkspaceId, PaneLayout>): void {
    const was = this.trees.get(target);
    if (
      (was?.size ?? 0) === trees.size &&
      [...trees].every(([id, n]) => was?.get(id) === n)
    )
      return;
    if (trees.size > 0) this.trees.set(target, new Map(trees));
    else this.trees.delete(target);
    try {
      this.store?.setItem(
        LAYOUTS_KEY,
        JSON.stringify(
          Object.fromEntries(
            [...this.trees].map(([t, m]) => [t, Object.fromEntries(m)]),
          ),
        ),
      );
    } catch {
      // 書けない環境では、この Window が開いている間だけ覚える
    }
  }
}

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

/** MachineLayouts が包む、マシンへの口（termPort.ts）。 */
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
  /** 前に届いた一覧の、kisui serve の木（oldPlace が使う） */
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

  /** 木を、いまあるペイン ids に合わせる（消えたペインを外し、増えたペインを、頼まれた場所に足す）。合っていれば同じ木。 */
  private fit(
    from: PaneLayout,
    w: Workspace,
    ids: readonly string[],
  ): PaneLayout | undefined {
    const now = readLayout(w.layout);
    let tree = from;
    // 分ける相手も増えたペインなら、相手を先に置く
    let rest = ids.filter((id) => !layoutPanes(tree).includes(id));
    while (rest.length > 0) {
      const id =
        rest.find((x) => !rest.includes(w.places?.[x]?.target ?? "")) ??
        rest[0]!;
      tree = this.place(tree, id, w, ids, now);
      rest = rest.filter((x) => x !== id);
    }
    return reconcileLayout(tree, ids);
  }

  /** 木に無いペイン id を足す。頼まれた場所が分からない・その相手がもう木に無いなら、自動の場所に足す（desktop/src/panes/tree.ts の reconcileLayout）。 */
  private place(
    tree: PaneLayout,
    id: string,
    w: Workspace,
    ids: readonly string[],
    now: PaneLayout | undefined,
  ): PaneLayout {
    const p = w.places?.[id];
    let next: PaneLayout;
    if (!p) next = this.oldPlace(tree, id, w.id, ids, now);
    else if (p.replaces !== undefined) next = replacePane(tree, p.replaces, id);
    else if (p.target !== undefined && p.dir !== undefined)
      next = splitPanes(tree, [p.target], id, p.dir);
    else next = tree;
    const placed = layoutPanes(next);
    if (placed.includes(id)) return next;
    const live = placed.filter((x) => ids.includes(x));
    return (
      reconcileLayout(next, [...live, id], (x) => this.sizes.get(x)) ?? next
    );
  }

  /**
   * 並びを kisui serve が持っている版（#747 より前。Workspace.places を送らない）が置いた場所に、足したペイン id を入れる。
   * 場所が分からなければ同じ木を返す。now は、kisui serve の今の木（手元の木とは、入れ替えた・割合を変えた分が違う）。
   */
  private oldPlace(
    tree: PaneLayout,
    id: string,
    ws: WorkspaceId,
    ids: readonly string[],
    now: PaneLayout | undefined,
  ): PaneLayout {
    // 同じ場所で開き直して、id だけが替わった（動画のペインなど）
    const before = this.servedTrees.get(ws);
    // 木が前と変わらないなら、kisui serve は木を持っていない（前の版が残した木を渡し続けているだけ）
    if (before && JSON.stringify(before) === JSON.stringify(now)) return tree;
    const gone =
      before &&
      layoutPanes(tree).find(
        (x) =>
          !ids.includes(x) &&
          JSON.stringify(replacePane(before, x, id)) === JSON.stringify(now),
      );
    if (gone !== undefined) return replacePane(tree, gone, id);
    // 分けて足した：木でのきょうだいが、分けた相手。一度に 2 つ以上増えていることがあるので、
    // まだ手元の木に無いほかのペインは、無いものとして見る
    const known = layoutPanes(tree).filter((x) => ids.includes(x));
    const kept = reconcileLayout(tree, known) ?? tree;
    const at = besidePanes(
      reconcileLayout(
        now,
        layoutPanes(now).filter((x) => x === id || known.includes(x)),
      ),
      id,
    );
    return at ? splitPanes(kept, at.panes, id, at.dir) : tree;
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

  // ペインの並びの持ち主（layouts.ts。#747）を確かめる。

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
      expect(layoutOf(m.list([ws("w1", ["t8", "t9"], now)]))).toStrictEqual(
        now,
      );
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
          layoutOf(
            m.list([ws("w1", ["t1", "t2", "t3", "t4"], served, extras)]),
          ),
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
      expect(
        layoutOf(m.list([ws("w1", ["t3", "t4", "t5"], now)])),
      ).toStrictEqual(now);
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
}
