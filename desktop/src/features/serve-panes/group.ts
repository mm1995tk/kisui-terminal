// 1 つのワークスペースのターミナルを並べて持つ（F4）。設計書 docs/design/gui-protocol.md の 6 章 F の表の F4。
//
// - ワークスペースには、ペインが 1 つ以上ある（ターミナルが 1 つも無く、画像や App のペインだけのこともある）。
//   何があるかは kisui serve の Workspace（terms・extras）が決め、GUI は update() で合わせる。
// - フォーカスしているワークスペースのターミナルを全部並べる。並べ方は分割の木（Workspace.layout。desktop/src/panes/tree.ts）で、
//   木は Main Window が持つ（layouts.ts。一覧の layout は、手元の木に差し替えて届く）。今使っているもの（active）に
//   キーを向ける。最初の active は、serve が覚えているフォーカス（無ければ最初のターミナル）。
// - Cmd+D・Cmd+Shift+D（Mac）か Ctrl+Shift+D・Ctrl+Shift+E で、今の欄を右か下に分けて増やす（add。term.create）。ターミナルのシェルが終わったら
//   （`exit`）、serve がその欄を閉じる（最後のペインなら、タブごと閉じる。#453。update() で合わせる）
//   （ターミナル 1 つの流量制御・取り直し・作り直しは App の側（PaneProgram。program.ts）がする）。
// - ターミナルでない欄（動画 #555・ブラウザ #556）も同じ木に入る。連携している shj が開かせたもので、
//   Workspace.extras が決める。キーを向けているのが欄かターミナルかを extraCurrent で持つ（欄を閉じるのは closeExtra）。
// - ターミナルの場所に出す App（ExtraPane.over。そのターミナルで `shj` と打ったとき）は、並びに入れない。並びの上ではそのターミナルの
//   ままで（id・場所・キーの行き先・割合）、画面がターミナルの代わりに App を描く（coverOf）。閉じる操作は、App を閉じる。
// - マシンの全ワークスペースの組は TermGroups が持つ。
//
// DOM を使わない。

import type {
  ExtraPane,
  PaneLayout,
  PanePlace,
  SplitDir,
  TermId,
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { CloseAnswer } from "../apps/port.ts";
import { closeRefusal } from "../sessions/closing.ts";
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type { TermEvent } from "../sessions/session.ts";
import {
  borderToward,
  layoutBars,
  limitedRatio,
  SPLIT_KEY_STEP,
  withRatio,
  type Bar,
} from "../../panes/border.ts";
import {
  layoutRects,
  neighbor,
  reconcileLayout,
  type Direction,
} from "../../panes/tree.ts";
import {
  DEFAULT_SIZE,
  type NewProgram,
  type PaneProgram,
  type TermPort,
} from "./program.ts";

/** ワークスペースのうち、ターミナルの並びを決める部分。 */
export type TermLayout = Pick<Workspace, "id" | "terms"> &
  Partial<
    Pick<Workspace, "extras" | "layout" | "titles" | "places" | "focused">
  >;

function sameExtra(a: ExtraPane, b: ExtraPane): boolean {
  return (
    a.id === b.id &&
    a.kind === b.kind &&
    a.app === b.app &&
    a.path === b.path &&
    a.over === b.over
  );
}

/**
 * 欄を閉じる操作の結果。false：その欄が無い。true：閉じた。"asked"：App の欄を、閉じてよいか確かめている。保存していないものがあれば、
 * App が自分の欄の中で人に確かめるか、（まだ App と話せないときは）kisui serve が断って onKept で伝える。呼んだ側は、その欄と
 * 知らせが見えるように、開いている Dialog を閉じて、その欄にキーを向ける
 */
export type PaneClosed = boolean | "asked";

/** 欄を閉じられなかった（まだある）理由。unsaved：保存していないものがあるので、kisui serve が断った。failed：頼みが届かなかった（接続が切れているなど） */
export type KeptReason = "unsaved" | "failed";

/** プログラムが動いているので、閉じる前に人に確かめるターミナルの欄。close は、終わらせて閉じる（人が閉じると決めたとき） */
export interface RunningPane {
  /** 欄の名前（付いていれば） */
  title?: string;
  close: () => void;
}

/** 1 つのワークスペースのターミナルの並びと、今使っている 1 つ（active）を持つ。並びか active が変わったら onChange を呼ぶ。 */
export class TermGroup {
  private readonly port: TermPort;
  private readonly newProgram: NewProgram;
  private readonly wsId: WorkspaceId;
  private readonly onChange: () => void;
  private readonly onError: (message: string) => void;
  private readonly onKept: (why: KeptReason) => void;
  private readonly onRunning: (pane: RunningPane) => void;
  private links: PaneProgram[] = [];
  private current?: PaneProgram;
  /** こちらから term.close を送ったターミナル。serve の一覧から消えるまで、並べ直さない */
  private readonly closing = new Set<TermId>();
  /** term.close の返事を待っているターミナル（プログラムが動いていると断られることがあるので、返事が来るまで欄を外さない） */
  private readonly closeAsked = new Set<TermId>();
  /** 届いた欄の配置（Workspace.layout。layouts.ts の木） */
  private givenLayout?: PaneLayout;
  private layoutKey = "";
  /** 欄の名前（Workspace.titles） */
  private titleMap: Readonly<Record<string, string>> = {};
  private titleKey = "";
  /** 足したペインの場所（Workspace.places） */
  private placeMap: Readonly<Record<string, PanePlace>> = {};
  private cache?: {
    ids: string;
    src?: PaneLayout;
    rev: number;
    tree?: PaneLayout;
  };
  private ratioRev = 0;
  /** 動かしている Pane border の、木（layouts.ts）にまだ反映されていない割合（key は Pane border の B 側の左上の欄 id。desktop/src/panes/tree.ts）。描くときは木に重ねる */
  private readonly ratios = new Map<string, number>();
  /** layout.resize を送っている Pane border、送る順番を待っている最新の割合 */
  private readonly resizing = new Set<string>();
  private readonly resizeQueued = new Map<string, number>();
  /** ターミナルでない欄（動画。#555）。並べるのはターミナルの後ろ */
  private extraList: ExtraPane[] = [];
  /** ターミナルの場所に出している App（ターミナルの id -> App の欄） */
  private coverMap: ReadonlyMap<TermId, ExtraPane> = new Map();
  /** キーを向けているターミナルでない欄の id。ターミナルを使っているときは undefined */
  private extraCurrent?: string;
  /** こちらから extra.close を送った欄。shj の一覧から消えるまで、並べ直さない */
  private readonly closingExtras = new Set<string>();
  /** extra.close の返事を待っている App が出ていたターミナル（ターミナルの id -> App の欄の id）。返事が来るまで、App が残るかが分からないので、このターミナルは閉じない */
  private readonly uncovering = new Map<TermId, string>();
  /** 閉じる頼みを先に受ける関数（setCloser） */
  private readonly closers = new Map<string, () => CloseAnswer>();
  /**
   * serve に知らせた（か、serve が覚えていると分かっている）、キーを向けているペインの id（pane.focus。#550）。
   * serve は、File tree の根などのフォルダを、このペインのシェルの cwd から求める
   */
  private told?: string;
  /** pane.focus の返事を待っている（送るのは 1 つずつ。待つ間に移った分は、返事のあとに最新の 1 つだけ送る） */
  private telling = false;
  /**
   * このタブを、別の画面（Detached Window の画面。#609）が描いているか。描いている間、キーを向けているペインを決めるのは
   * その画面で、こちらは serve に知らせず（pane.focus を送らず）、serve が覚えているフォーカス（Workspace.focused）に合わせる。
   * 両方の画面が知らせると、互いの知らせを「食い違い」と見て送り直し続ける
   */
  private readonly remote: () => boolean;

  constructor(
    port: TermPort,
    newProgram: NewProgram,
    layout: TermLayout,
    onChange: () => void,
    onError: (message: string) => void = () => {},
    /** このタブを、別の画面（Detached Window の画面）が描いているか。下の「別の画面が描いている間」 */
    remote: () => boolean = () => false,
    /** ターミナルでない欄を閉じられなかった（欄は元に戻した）。人に伝える */
    onKept: (why: KeptReason) => void = () => {},
    /** 閉じようとしたターミナルで、プログラムが動いている（まだ閉じていない）。人に確かめる。渡さなければ、確かめずに閉じる */
    onRunning: (pane: RunningPane) => void = (p) => p.close(),
  ) {
    this.port = port;
    this.newProgram = newProgram;
    this.wsId = layout.id;
    this.remote = remote;
    this.onKept = onKept;
    this.onRunning = onRunning;
    this.onChange = onChange;
    this.onError = onError;
    this.update(layout, false);
    // serve が覚えているフォーカス（別の Window・前の起動で知らせたもの）があれば、そのペインから始める
    if (layout.focused !== undefined) {
      const l = this.links.find((x) => x.id === layout.focused);
      if (l) this.current = l;
      else if (this.extraList.some((x) => x.id === layout.focused))
        this.extraCurrent = layout.focused;
    }
    this.settle();
    this.told = layout.focused;
    this.tellFocus();
  }

  /** ターミナルが 1 つも無ければ、ターミナルでない欄の最初のものにキーを向ける（どれかに向けていれば、そのまま）。 */
  private settle(): void {
    if (this.current === undefined) this.extraCurrent ??= this.extraList[0]?.id;
  }

  /**
   * キーを向けているペインを、serve に pane.focus で知らせる（知らせたものと違うときだけ）。断られても（閉じたばかりのペインなど）
   * 送り直さない。次にペインを移ったとき・serve の一覧（Workspace.focused）が食い違っていると分かったときに、また送る。
   */
  private tellFocus(): void {
    const id = this.activeId;
    if (this.remote()) return;
    if (id === undefined || id === this.told || this.telling) return;
    this.told = id;
    this.telling = true;
    this.port
      .request("pane.focus", { workspaceId: this.wsId, pane: id })
      .catch(() => {})
      .finally(() => {
        this.telling = false;
        this.tellFocus();
      });
  }

  /** 並びか active が変わったことを知らせる。 */
  private changed(): void {
    this.tellFocus();
    this.onChange();
  }

  /** 並べるターミナル（並べる順。serve が作った順）。変えるたびに新しい配列にする。 */
  get list(): readonly PaneProgram[] {
    return this.links;
  }

  /** ターミナルでない欄（並べる順。ターミナルの後ろに並ぶ）。変えるたびに新しい配列にする。 */
  get extras(): readonly ExtraPane[] {
    return this.extraList;
  }

  /** キーを向けているターミナルでない欄。ターミナルを使っているときは undefined。 */
  get activeExtra(): ExtraPane | undefined {
    return this.extraList.find((x) => x.id === this.extraCurrent);
  }

  /** ターミナル id の場所に出している App。出していなければ undefined。 */
  coverOf(id: string): ExtraPane | undefined {
    return this.coverMap.get(id);
  }

  /** 欄の id（ターミナル、ターミナルでない欄の順）。 */
  get paneIds(): string[] {
    return [...this.links.map((l) => l.id), ...this.extraList.map((x) => x.id)];
  }

  /** 欄の名前（kisui pane title。欄の id -> 名前）。名前のある欄だけ入る。 */
  get titles(): Readonly<Record<string, string>> {
    return this.titleMap;
  }

  /** 足したペイン id の場所（どのペインを、どの向きに分けたか）。分からなければ undefined */
  placeOf(id: string): PanePlace | undefined {
    return this.placeMap[id];
  }

  /** 欄の配置（分割の木）。届いた木を、いまある欄に合わせたもの。 */
  get layout(): PaneLayout | undefined {
    const ids = this.paneIds;
    const key = ids.join(",");
    if (
      !this.cache ||
      this.cache.ids !== key ||
      this.cache.src !== this.givenLayout ||
      this.cache.rev !== this.ratioRev
    ) {
      // 動かしている Pane border の割合を重ねる
      let tree = reconcileLayout(this.givenLayout, ids);
      for (const [k, r] of this.ratios) tree = withRatio(tree, k, r);
      this.cache = {
        ids: key,
        src: this.givenLayout,
        rev: this.ratioRev,
        tree,
      };
    }
    return this.cache.tree;
  }

  /** キーを向けている欄の id（ターミナルでも、ターミナルでない欄でも）。 */
  get activeId(): string | undefined {
    return this.extraCurrent ?? this.current?.id;
  }

  /** 今使っているターミナル（キーを向けるもの）。 */
  get active(): PaneProgram | undefined {
    return this.current;
  }

  /**
   * shj の一覧に合わせる（workspace.list・workspace.changed のあと）。残るものはそのまま、増えたものは足し、
   * 消えたものは外す。active が消えたら隣へ移す。
   */
  update(layout: TermLayout, notify = true): void {
    this.apply(layout, notify);
    if (this.remote()) this.follow(layout.focused, notify);
  }

  /** 別の画面が描いている間：serve が覚えているフォーカス（その画面が知らせたもの）に、キーを向けているペインを合わせる。 */
  private follow(focused: string | undefined, notify: boolean): void {
    if (focused === undefined || focused === this.activeId) return;
    const l = this.links.find((x) => x.id === focused);
    if (l) {
      this.current = l;
      this.extraCurrent = undefined;
    } else if (this.extraList.some((x) => x.id === focused))
      this.extraCurrent = focused;
    else return;
    if (notify) this.changed();
  }

  private apply(layout: TermLayout, notify: boolean): void {
    const want = layout.terms;
    for (const id of this.closing)
      if (!want.includes(id)) this.closing.delete(id);
    const next: PaneProgram[] = [];
    for (const id of want) {
      if (this.closing.has(id)) continue;
      const old = this.links.find((l) => l.id === id);
      next.push(old ?? this.newLink(id));
    }
    const lk = JSON.stringify(layout.layout ?? null);
    const layoutChanged = lk !== this.layoutKey;
    if (layoutChanged) {
      this.layoutKey = lk;
      this.givenLayout = layout.layout;
    }
    const tk = JSON.stringify(layout.titles ?? null);
    const titlesChanged = tk !== this.titleKey;
    if (titlesChanged) {
      this.titleKey = tk;
      this.titleMap = layout.titles ?? {};
    }
    this.placeMap = layout.places ?? {};
    const wantX = layout.extras ?? [];
    for (const id of this.closingExtras)
      if (!wantX.some((x) => x.id === id)) this.closingExtras.delete(id);
    // 変わっていない欄は同じ物のまま残す（動画の欄を作り直して、取り直さないため）
    const old = [...this.extraList, ...this.coverMap.values()];
    const kept = wantX
      .filter((x) => !this.closingExtras.has(x.id))
      .map((x) => old.find((o) => sameExtra(o, x)) ?? x);
    const nextX = kept.filter((x) => x.over === undefined);
    // 場所のターミナルがもう無いもの（serve が閉じるまでの間）は出さない
    const nextC = new Map(
      kept.flatMap((x) =>
        x.over !== undefined && next.some((l) => l.id === x.over)
          ? [[x.over, x] as const]
          : [],
      ),
    );
    const sameC =
      nextC.size === this.coverMap.size &&
      [...nextC].every(([id, x]) => this.coverMap.get(id) === x);
    this.coverMap = nextC;
    const sameX =
      sameC &&
      nextX.length === this.extraList.length &&
      nextX.every((x, i) => x === this.extraList[i]);
    const same =
      next.length === this.links.length &&
      next.every((l, i) => l === this.links[i]);
    // serve が覚えているフォーカスが、こちらと食い違っている（serve を起動し直した・そのペインが serve の側で消えた）なら、
    // 知らせ直す（返事を待っている間の一覧は、まだ古いことがあるので見ない）
    if (!this.telling && notify) this.told = layout.focused;
    if (same && sameX) {
      if ((layoutChanged || titlesChanged) && notify) this.changed();
      else if (notify) this.tellFocus();
      return;
    }
    const was = this.current ? this.links.indexOf(this.current) : -1;
    this.links = next;
    if (!this.current || !next.includes(this.current)) {
      this.current = next[Math.min(Math.max(was, 0), next.length - 1)];
    }
    this.extraList = nextX;
    if (!nextX.some((x) => x.id === this.extraCurrent))
      this.extraCurrent = undefined;
    this.settle();
    if (notify) this.changed();
  }

  /** shj からの通知。termId が合うものが受ける。 */
  handle(e: TermEvent): void {
    for (const l of this.links) l.handle(e);
  }

  /** つなぎ直した。それぞれ続きから取り直す。 */
  reconnected(): void {
    for (const l of this.links) l.reconnected();
  }

  /**
   * 欄 target（省くと今使っている欄）を dir（右・下・左・上）に分けて、新しいターミナルを足して active にする（Cmd+D・Cmd+Shift+D
   * ・Ctrl+Shift+D・Ctrl+Shift+E、ターミナルのタブの Dialog の s）。フォルダは kisui serve が決める（分けるペイン target のシェルの cwd。分からなければ start_dir）。
   * 小さすぎて分けられなければ、断られた理由を onError に出して false。足したら true。
   * proxy なら、そのターミナルの通信をプロキシに通す（term.create の proxy。受けない kisui serve かは、呼ぶ側が先に確かめる）。
   */
  async add(
    dir: SplitDir = "right",
    target: string | undefined = this.activeId,
    {
      proxy = false,
      env,
    }: { proxy?: boolean; env?: Readonly<Record<string, string>> } = {},
  ): Promise<boolean> {
    try {
      await this.create(dir, target, undefined, proxy, env);
      return true;
    } catch (e) {
      this.onError(`term.create: ${e instanceof Error ? e.message : e}`);
      return false;
    }
  }

  /**
   * add と同じに分けて足すが、分けるペインの cwd ではなく、フォルダ startDir でだけ始める（Workspace context のパスを、今のタブの
   * ペインで開く。#610）。startDir は絶対パスか ~・~/…（kisui serve がそのマシンのホームに直して確かめる）。
   * フォルダでない・小さすぎて分けられない・古い kisui serve のときは、ほかのフォルダでは始めずに、理由を付けて投げる
   * （人が選んだフォルダなので、開けなかった理由を呼んだ側が画面に出す）。
   */
  async addIn(
    startDir: string,
    dir: SplitDir = "right",
    target: string | undefined = this.activeId,
  ): Promise<void> {
    await this.create(dir, target, startDir);
  }

  /** term.create を送り、足したターミナルを並びに入れて active にする（add・addIn）。断られたら投げる。 */
  private async create(
    dir: SplitDir,
    target: string | undefined,
    startDir?: string,
    proxy = false,
    env?: Readonly<Record<string, string>>,
  ): Promise<void> {
    const r = await this.port.request("term.create", {
      workspaceId: this.wsId,
      cols: DEFAULT_SIZE.cols,
      rows: DEFAULT_SIZE.rows,
      ...(target ? { split: { target, dir } } : {}),
      ...(startDir === undefined ? {} : { dir: startDir }),
      ...(proxy ? { proxy } : {}),
      ...(env ? { env } : {}),
    });
    // workspace.changed が先に届いていれば、もう並んでいる
    let l = this.links.find((x) => x.id === r.termId);
    if (!l) {
      l = this.newLink(r.termId);
      this.links = [...this.links, l];
    }
    this.current = l;
    this.extraCurrent = undefined;
    this.changed();
  }

  /** i 番目を active にする（押した欄）。 */
  setActive(i: number): void {
    const l = this.links[i];
    if (!l || (l === this.current && this.extraCurrent === undefined)) return;
    this.current = l;
    this.extraCurrent = undefined;
    this.changed();
  }

  /** id の、ターミナルでない欄にキーを向ける（shj が欄を出した・欄を押した。#555）。無ければ false。 */
  activateExtra(id: string): boolean {
    if (!this.extraList.some((x) => x.id === id)) return false;
    if (this.extraCurrent !== id) {
      this.extraCurrent = id;
      this.changed();
    }
    return true;
  }

  /**
   * ターミナルでない欄 id を閉じる頼みを、先に受ける関数を決める（App が、保存していないものを確かめるため）。"asked" を返したら、
   * こちらでは閉じない（App が終わると、serve が欄を閉じる）。undefined を渡すと外す。
   */
  setCloser(id: string, close: (() => CloseAnswer) | undefined): void {
    if (close) this.closers.set(id, close);
    else this.closers.delete(id);
  }

  /** ターミナルでない欄を閉じる（欄の閉じるボタン・Cmd+W）。shj には extra.close を送る。 */
  closeExtra(id: string): PaneClosed {
    const cover = [...this.coverMap].find(([, x]) => x.id === id);
    const x = cover?.[1] ?? this.extraList.find((x) => x.id === id);
    if (!x) return false;
    const answer = this.closers.get(id)?.();
    if (answer === "asked") return answer;
    const active = this.extraCurrent === id;
    // 最後の欄を閉じると、serve がタブごと閉じる。タブが一覧から消えるまで、欄はそのまま出しておく（dropTerm と同じ）
    if (cover || this.paneIds.length > 1) {
      this.extraList = this.extraList.filter((x) => x.id !== id);
      this.coverMap = new Map(
        [...this.coverMap].filter(([, x]) => x.id !== id),
      );
      this.closingExtras.add(id);
      if (cover) this.uncovering.set(cover[0], id);
      if (active) this.extraCurrent = undefined;
      this.settle();
    }
    /** 代わりにキーを向ける欄 */
    const next = this.activeId;
    this.port
      // App に頼んでも返事が無いときだけ、保存していないものがあっても閉じる。App にまだ聞けないときは、serve が確かめる
      .request("extra.close", {
        workspaceId: this.wsId,
        id,
        ...(answer === "silent" ? { force: true } : {}),
      })
      .catch((e: unknown) => {
        if (e instanceof RpcError && e.code === ErrorCode.NotFound) return; // 欄はもう無い
        // 閉じられなかった（保存していないものがあると断られた・接続が切れていた）ら、欄を戻す
        this.closingExtras.delete(id);
        if (cover) this.coverMap = new Map([...this.coverMap, cover]);
        else if (!this.extraList.some((x) => x.id === id))
          this.extraList = [...this.extraList, x];
        // キーも戻す。その間に人がほかの欄へ移っていれば、そのまま
        if (active && this.activeId === next) this.extraCurrent = id;
        this.changed();
        this.onKept(
          closeRefusal(e, false) === "unsaved" ? "unsaved" : "failed",
        );
      })
      .finally(() => cover && this.uncovering.delete(cover[0]));
    this.changed();
    return x.kind === "app" && answer !== "silent" ? "asked" : true;
  }

  /** termId の欄を active にする（shj が欄を出した。#553）。無ければ false。 */
  activate(termId: TermId): boolean {
    const i = this.links.findIndex((l) => l.id === termId);
    if (i < 0) return false;
    this.setActive(i);
    return true;
  }

  /** id の欄（ターミナルでも、ターミナルでない欄でも）を active にする（ターミナルのタブの Dialog の Enter）。無ければ false。 */
  activatePane(id: string): boolean {
    return this.activate(id) || this.activateExtra(id);
  }

  /**
   * 欄 from（省くと active の欄）と、dir の向きの隣の欄（移る・入れ替える・ターミナルのタブの Dialog で選ぶときの「隣」の決め方はここだけ）。
   * 隣が無ければ undefined。
   */
  neighborOf(
    dir: Direction,
    from: string | undefined = this.activeId,
  ): { from: string; to: string } | undefined {
    if (!from) return undefined;
    const to = neighbor(layoutRects(this.layout), from, dir);
    return to ? { from, to } : undefined;
  }

  /** active を dir の向きの隣へ移す（リーダーの h j k l）。動いたら true。 */
  move(dir: Direction): boolean {
    const n = this.neighborOf(dir);
    if (!n) return false;
    const to = n.to;
    const l = this.links.find((x) => x.id === to);
    if (l) {
      this.current = l;
      this.extraCurrent = undefined;
    } else this.extraCurrent = to;
    this.changed();
    return true;
  }

  /**
   * 欄 pane（省くと active の欄）と、dir の向きの隣の欄の場所を入れ替える（ターミナルのタブの Dialog の H J K L、設定の Shortcut の pane.swap）。入れ替えるのは場所だけで、
   * フォーカスは今の欄についていく（キーを向けている欄の id は変わらない）。隣が無ければ何もせず false。
   * 隣は move と同じ規則で決め、layout.swap を頼む（木を持つ layouts.ts が入れ替え、入れ替えた一覧が届く）。
   */
  swap(dir: Direction, pane: string | undefined = this.activeId): boolean {
    const n = this.neighborOf(dir, pane);
    return n ? this.swapWith(n.from, n.to) : false;
  }

  /** 欄 pane と欄 other の場所を入れ替える（layout.swap を頼む）。 */
  swapWith(pane: string, other: string): true {
    this.port
      .request("layout.swap", { workspaceId: this.wsId, pane, other })
      .catch((e) =>
        this.onError(`layout.swap: ${e instanceof Error ? e.message : e}`),
      );
    return true;
  }

  /** 動かせる欄どうしの Pane border（#18）。 */
  get bars(): Bar[] {
    return layoutBars(this.layout);
  }

  /**
   * key の Pane border（desktop/src/panes/border.ts。B 側の左上の欄 id）を割合 ratio に動かす（ドラッグ・リサイズモードのキー）。
   * 両側が最小の大きさを下回らないように収め、すぐ画面に出して、layout.resize を頼む
   * （送るのは 1 Pane border につき 1 つずつで、待つ間に動かした分は最新の 1 つだけ送る）。木（layouts.ts）が追いつくまでの間は、
   * 動かした割合を木に重ねて描く。動かせなければ（Pane border が無い・すでに小さすぎる）false。
   */
  setBorder(key: string, ratio: number): boolean {
    const r = limitedRatio(this.layout, key, ratio, (id) => this.sizeOf(id));
    if (r === undefined) return false;
    const cur = this.bars.find((b) => b.key === key)?.ratio;
    if (cur === r) return true;
    this.ratios.set(key, r);
    this.ratioRev++;
    this.changed();
    this.resizeQueued.set(key, r);
    this.sendBorder(key);
    return true;
  }

  /**
   * 欄 pane の dir の向きに面した境界を、その向きへ steps 回分動かす（`kisui pane resize`。1 回分はリサイズモードのキーと同じ SPLIT_KEY_STEP）。
   * 面した境界が無ければ反対側の境界を動かす（borderToward）。動かせなければ（境界が無い・すでに小さすぎる）false。
   */
  resizeToward(pane: string, dir: Direction, steps: number): boolean {
    const b = borderToward(this.layout, pane, dir);
    const cur = b && this.bars.find((x) => x.key === b.key)?.ratio;
    if (!b || cur === undefined) return false;
    const next = limitedRatio(
      this.layout,
      b.key,
      cur + b.sign * steps * SPLIT_KEY_STEP,
      (id) => this.sizeOf(id),
    );
    if (next === undefined || next === cur) return false;
    return this.setBorder(b.key, next);
  }

  private sizeOf(id: string): { cols: number; rows: number } | undefined {
    return this.links.find((l) => l.id === id)?.size;
  }

  private sendBorder(key: string): void {
    const r = this.resizeQueued.get(key);
    if (r === undefined || this.resizing.has(key)) return;
    this.resizeQueued.delete(key);
    this.resizing.add(key);
    this.port
      .request("layout.resize", { workspaceId: this.wsId, pane: key, ratio: r })
      .catch((e) =>
        this.onError(`layout.resize: ${e instanceof Error ? e.message : e}`),
      )
      .finally(() => {
        this.resizing.delete(key);
        if (this.resizeQueued.has(key)) {
          this.sendBorder(key);
          return;
        }
        // 返事の前に、変わった木が届いている。重ねていた割合を外す
        this.ratios.delete(key);
        this.ratioRev++;
        this.changed();
      });
  }

  /** 今使っている欄（ターミナルでも、ターミナルでない欄でも）を閉じる（Cmd+W）。 */
  closeActive(): PaneClosed {
    const id = this.activeId;
    return id !== undefined && this.closePane(id);
  }

  /**
   * id の欄（ターミナルでも、ターミナルでない欄でも）を閉じる（ターミナルのタブの Dialog の x）。どの欄も閉じられる。
   * 最後の欄を閉じると、serve がタブ（ワークスペース）ごと閉じる。
   * App を出しているターミナルの欄なら、App だけを閉じて、ターミナルに戻る。
   */
  closePane(id: string): PaneClosed {
    const cover = this.coverMap.get(id);
    if (cover) return this.closeExtra(cover.id);
    if (this.extraList.some((x) => x.id === id)) return this.closeExtra(id);
    const l = this.links.find((x) => x.id === id);
    if (!l) return false;
    const leaving = this.uncovering.get(l.id);
    if (leaving !== undefined && this.closingExtras.has(leaving))
      return "asked";
    this.closeTerm(l);
    return true;
  }

  private newLink(id: TermId): PaneProgram {
    return this.newProgram(this.port, id, this.onError);
  }

  /**
   * ターミナルの欄を閉じる（term.close）。プログラムが動いていれば、閉じずに、人に確かめてもらう（onRunning）。
   * force は、確かめたあと（動いていても閉じる）。返事が来たら欄を外して並び直す。待たずに外すと、断られたときに、
   * 欄が消えてまた出て、動いているプログラムの画面の大きさも変わってしまう。
   */
  private closeTerm(l: PaneProgram, force = false): void {
    if (!this.links.includes(l) || this.closeAsked.has(l.id)) return;
    this.closeAsked.add(l.id);
    this.port
      .request("term.close", {
        termId: l.id,
        ...(force ? {} : { keepRunning: true }),
      })
      .then(
        () => this.dropTerm(l),
        (e: unknown) => {
          this.closeAsked.delete(l.id); // onRunning の中から、すぐ閉じ直せるように
          if (closeRefusal(e, force && "running") === "running")
            this.onRunning({
              title: this.titles[l.id],
              close: () => this.closeTerm(l, true),
            });
          else if (e instanceof RpcError && e.code === ErrorCode.NotFound)
            this.dropTerm(l); // もう無い
          else this.onKept("failed");
        },
      )
      .finally(() => this.closeAsked.delete(l.id));
  }

  /** 閉じたターミナルの欄を外して並び直す（serve の一覧から消えるのを待たない）。 */
  private dropTerm(l: PaneProgram): void {
    if (!this.links.includes(l)) return;
    // 最後のターミナルを閉じると、ほかの欄が無ければ（古い serve では、あっても）、serve がタブ（ワークスペース）ごと閉じる。
    // どちらになるかが一覧で届くまで、欄はそのまま出しておく（何も無いタブを、一瞬でも出さない）
    if (this.links.length === 1) return;
    const i = this.links.indexOf(l);
    this.links = this.links.filter((x) => x !== l);
    this.closing.add(l.id);
    if (this.current === l)
      this.current = this.links[Math.min(i, this.links.length - 1)];
    this.changed();
  }
}

/** 1 つのマシンの、ワークスペースごとの TermGroup。 */
export class TermGroups {
  private readonly port: TermPort;
  private readonly newProgram: NewProgram;
  private readonly onChange: () => void;
  private readonly onError: (message: string) => void;
  private readonly remote: (id: WorkspaceId) => boolean;
  private readonly onKept: (why: KeptReason) => void;
  private readonly onRunning?: (pane: RunningPane) => void;
  private readonly groups = new Map<WorkspaceId, TermGroup>();

  constructor(
    port: TermPort,
    newProgram: NewProgram,
    onChange: () => void,
    onError: (message: string) => void = () => {},
    /** ワークスペース（Terminal tab）を、別の画面（Detached Window の画面）が描いているか（TermGroup の remote） */
    remote: (id: WorkspaceId) => boolean = () => false,
    /** ターミナルでない欄を閉じられなかった（TermGroup の onKept） */
    onKept: (why: KeptReason) => void = () => {},
    /** 閉じようとしたターミナルで、プログラムが動いている（TermGroup の onRunning） */
    onRunning?: (pane: RunningPane) => void,
  ) {
    this.port = port;
    this.newProgram = newProgram;
    this.onKept = onKept;
    this.onRunning = onRunning;
    this.onChange = onChange;
    this.onError = onError;
    this.remote = remote;
  }

  /** そのワークスペースのターミナル。一覧に無ければ undefined。 */
  get(id: WorkspaceId): TermGroup | undefined {
    return this.groups.get(id);
  }

  /** ワークスペースの一覧に合わせる。増えたものは作り、消えたものは忘れる（シェルは shj が終わらせる）。 */
  sync(workspaces: readonly TermLayout[]): void {
    const ids = new Set(workspaces.map((w) => w.id));
    let changed = false;
    for (const id of [...this.groups.keys()]) {
      if (!ids.has(id)) {
        this.groups.delete(id);
        changed = true;
      }
    }
    for (const w of workspaces) {
      const g = this.groups.get(w.id);
      if (g) g.update(w);
      else {
        this.groups.set(
          w.id,
          new TermGroup(
            this.port,
            this.newProgram,
            w,
            this.onChange,
            this.onError,
            () => this.remote(w.id),
            this.onKept,
            this.onRunning,
          ),
        );
        changed = true;
      }
    }
    if (changed) this.onChange();
  }

  /** shj からの通知を、ターミナルを持つグループに渡す。 */
  handle(e: TermEvent): void {
    for (const g of this.groups.values()) g.handle(e);
  }

  /** つなぎ直した。 */
  reconnected(): void {
    for (const g of this.groups.values()) g.reconnected();
  }
}
