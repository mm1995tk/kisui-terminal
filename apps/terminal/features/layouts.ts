// ペインの並び（分割の木。ui/gui/src/panes/tree.ts）の持ち主（#747）。設計は docs/design/gui-protocol.md の「ペインの配置」。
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
// DOM を使わないので node --test で確かめられる。

import { ErrorCode, RpcError } from "#gui/infrastructure/rpc/message.ts";
import type {
  PaneLayout,
  Requests,
  TermId,
  Workspace,
  WorkspaceId,
} from "#gui/infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "#gui/features/keyValueStore.ts";
import type { TermMethod } from "#gui/features/sessions/session.ts";
import {
  besidePanes,
  graftPane,
  keepPanes,
  layoutBars,
  layoutPanes,
  limitedRatio,
  readLayout,
  reconcileLayout,
  replacePane,
  splitPanes,
  swapPanes,
  withRatio,
} from "#gui/panes/tree.ts";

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

/** MachineLayouts が包む、マシンの接続（Session）の部分。 */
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

  /** 木に無いペイン id を足す。頼まれた場所が分からない・その相手がもう木に無いなら、自動の場所に足す（ui/gui/src/panes/tree.ts の reconcileLayout）。 */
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
