// 1 つのワークスペースのターミナルを並べて持つ（F4）。設計書 docs/design/gui-protocol.md の 6 章 F の表の F4。
//
// - ワークスペースには、ペインが 1 つ以上ある（ターミナルが 1 つも無く、画像や App のペインだけのこともある）。
//   何があるかは kisui serve の Workspace（terms・extras）が決め、GUI は update() で合わせる。
// - フォーカスしているワークスペースのターミナルを全部並べる。並べ方は分割の木（Workspace.layout。app/desktop/src/panes/tree.ts）で、
//   木は Main Window が持つ（layouts.ts。一覧の layout は、手元の木に差し替えて届く）。今使っているもの（active）に
//   キーを向ける。最初の active は、serve が覚えているフォーカス（無ければ最初のターミナル）。
// - Cmd+D・Cmd+Shift+D（Mac）か Ctrl+Shift+D・Ctrl+Shift+E で、今の欄を右か下に分けて増やす（add。term.create）。ターミナルのシェルが終わったら
//   （`exit`）、serve がその欄を閉じる（最後のペインなら、タブごと閉じる。#453。update() で合わせる）
//   （ターミナル 1 つの流量制御・取り直し・作り直しは App の側（PaneProgram。program.ts）がする）。
// - ターミナルでない欄（動画 #555・ブラウザ #556）も同じ木に入る。連携している shj が開かせたもので、
//   Workspace.extras が決める。キーを向けているのが欄かターミナルかを extraCurrent で持つ（欄を閉じるのは closeExtra）。
// - ターミナルの場所に出す App（ExtraPane.over。そのターミナルで `shj` と打ったとき）は、並びに入れない。並びの上ではそのターミナルの
//   ままで（id・場所・キーの行き先・割合）、画面がターミナルの代わりに App を描く（coverOf）。閉じる操作は、App を閉じる。
// - マシンの全ワークスペースの組は TermGroups（term_groups.ts）が持つ。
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
import { BorderDrag } from "./border_drag.ts";
import { FocusReport } from "./focus_report.ts";
import { closeRefusal } from "../sessions/closing.ts";
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type { TermEvent } from "../sessions/session.ts";
import {
  borderToward,
  layoutBars,
  limitedRatio,
  SPLIT_KEY_STEP,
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
  /** 動かしている Pane border */
  private readonly drag: BorderDrag;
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
  private readonly focus: FocusReport;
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
    this.focus = new FocusReport(port, layout.id, () => this.activeId, remote);
    this.drag = new BorderDrag(port, layout.id, () => this.changed(), onError);
    this.update(layout, false);
    // serve が覚えているフォーカス（別の Window・前の起動で知らせたもの）があれば、そのペインから始める
    if (layout.focused !== undefined) {
      const l = this.links.find((x) => x.id === layout.focused);
      if (l) this.current = l;
      else if (this.extraList.some((x) => x.id === layout.focused))
        this.extraCurrent = layout.focused;
    }
    this.settle();
    this.focus.known(layout.focused);
    this.focus.tell();
  }

  /** ターミナルが 1 つも無ければ、ターミナルでない欄の最初のものにキーを向ける（どれかに向けていれば、そのまま）。 */
  private settle(): void {
    if (this.current === undefined) this.extraCurrent ??= this.extraList[0]?.id;
  }

  /** 並びか active が変わったことを知らせる。 */
  private changed(): void {
    this.focus.tell();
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
      this.cache.rev !== this.drag.rev
    ) {
      const tree = this.drag.over(reconcileLayout(this.givenLayout, ids));
      this.cache = {
        ids: key,
        src: this.givenLayout,
        rev: this.drag.rev,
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
    // serve が覚えているフォーカスが、こちらと食い違っている（serve を起動し直した・そのペインが serve の側で消えた）なら、知らせ直す
    if (notify) this.focus.known(layout.focused);
    if (same && sameX) {
      if ((layoutChanged || titlesChanged) && notify) this.changed();
      else if (notify) this.focus.tell();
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
   * key の Pane border（app/desktop/src/panes/border.ts。B 側の左上の欄 id）を割合 ratio に動かす（ドラッグ・リサイズモードのキー）。
   * 両側が最小の大きさを下回らないように収めて動かす（border_drag.ts）。動かせなければ（Pane border が無い・すでに小さすぎる）false。
   */
  setBorder(key: string, ratio: number): boolean {
    const r = limitedRatio(this.layout, key, ratio, (id) => this.sizeOf(id));
    if (r === undefined) return false;
    const cur = this.bars.find((b) => b.key === key)?.ratio;
    if (cur === r) return true;
    this.drag.move(key, r);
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { appPane, fakeProgram, fakeTermPort, settle, videoPane } =
    await import("../../../tests/support/term_port.ts");
  type FakeProgram = import("../../../tests/support/term_port.ts").FakeProgram;

  /** タブ w1 の並び。terms は、空白で区切ったターミナルの id。 */
  const tab = (terms: string, over: Partial<TermLayout> = {}): TermLayout => ({
    id: "w1",
    terms: terms.split(" ").filter((t) => t !== ""),
    ...over,
  });
  const split = (
    a: PaneLayout,
    b: PaneLayout,
    dir: "right" | "down" = "right",
  ): PaneLayout => ({ dir, ratio: 0.5, a, b });
  const pane = (pane: string): PaneLayout => ({ pane });

  /** 並び at から始まるタブ。起きたことを覚える。 */
  function setup(
    at: TermLayout,
    handlers: Parameters<typeof fakeTermPort>[0] = {},
  ) {
    const f = fakeTermPort(handlers);
    const seen = { changes: 0, remote: false };
    const errors: string[] = [];
    const kept: KeptReason[] = [];
    const asked: RunningPane[] = [];
    const g = new TermGroup(
      f.port,
      fakeProgram,
      at,
      () => seen.changes++,
      (m) => errors.push(m),
      () => seen.remote,
      (why) => kept.push(why),
      (p) => asked.push(p),
    );
    return { f, g, seen, errors, kept, asked };
  }
  const refuse = (reason: "running" | "unsaved") => () =>
    new RpcError({ code: ErrorCode.Busy, message: "busy", data: { reason } });
  const gone = () =>
    new RpcError({ code: ErrorCode.NotFound, message: "gone" });

  describe("並び", () => {
    it("serve の並びのとおりに並べ、最初のターミナルにキーを向ける。作るのは serve で、ここでは何も送らない", () => {
      const { f, g } = setup(tab("t1 t2 t3", { extras: [videoPane()] }));
      expect(g.paneIds).toStrictEqual(["t1", "t2", "t3", "x1"]);
      expect(g.active?.id).toBe("t1");
      expect(f.calls).toStrictEqual([]);
    });

    it("一覧が変わったら合わせる。残るペインは同じ物のまま、変わらなければ知らせない", () => {
      const { g, seen } = setup(tab("t1 t2", { extras: [videoPane()] }));
      const [t1, t2] = g.list;
      const video = g.extras[0];
      g.update(tab("t1 t2", { extras: [videoPane()] }));
      expect(seen.changes).toBe(0);
      g.update(tab("t2 t3", { extras: [videoPane()] }));
      expect(seen.changes).toBe(1);
      expect(g.paneIds).toStrictEqual(["t2", "t3", "x1"]);
      expect(g.list).not.toContain(t1);
      expect(g.list[0]).toBe(t2);
      expect(g.extras[0]).toBe(video);
    });

    it("キーを向けているペインが消えたら、同じ場所のペインに向ける。端なら 1 つ前", () => {
      const { g } = setup(tab("t1 t2 t3 t4"));
      g.activate("t2");
      g.update(tab("t1 t3 t4"));
      expect(g.activeId).toBe("t3");
      g.activate("t4");
      g.update(tab("t1 t3"));
      expect(g.activeId).toBe("t3");
    });

    it("ターミナルでないペインには、ターミナルの後でキーを向けられる。消えたら、前のターミナルに戻る", () => {
      const { g } = setup(tab("t1 t2", { extras: [videoPane()] }));
      expect(g.activatePane("x1")).toBe(true);
      expect(g.activeExtra?.id).toBe("x1");
      g.setActive(0); // 今のターミナルを押し直しても戻る
      expect(g.activeExtra).toBeUndefined();
      for (let i = 0; i < 2; i++) g.activatePane("x1");
      g.update(tab("t1 t2"));
      expect(g.activeId).toBe("t1");
      expect(g.activatePane("x1")).toBe(false);
      expect(g.activate("t9")).toBe(false);
      expect(g.activeId).toBe("t1");
    });

    it("ターミナルが 1 つも無ければ、残ったペインにキーを向ける", () => {
      const extras = [videoPane("x1"), videoPane("x2")];
      const { g } = setup(tab("t1", { extras }));
      g.update(tab("", { extras }));
      expect(g.activeId).toBe("x1");
      expect(g.active).toBeUndefined();
    });

    it("名前が変わったら知らせる", () => {
      const { g, seen } = setup(tab("t1"));
      const titles = { t1: "build" };
      g.update(tab("t1", { titles }));
      g.update(tab("t1", { titles: { ...titles } }));
      expect(g.titles).toStrictEqual(titles);
      expect(seen.changes).toBe(1);
      g.update(tab("t1"));
      expect(g.titles).toStrictEqual({});
    });

    it("知らせは、並んでいるプログラムに渡すだけで、終わっても閉じない（閉じるのは serve）", async () => {
      const { f, g } = setup(tab("t1 t2"));
      const exit = {
        method: "term.exit",
        params: { termId: "t2", code: 0 },
      } as const;
      g.handle(exit);
      await settle();
      expect((g.list[1] as FakeProgram).events).toStrictEqual([exit]);
      expect(g.paneIds).toStrictEqual(["t1", "t2"]);
      expect(f.calls).toStrictEqual([]);
    });
  });

  describe("serve が覚えているフォーカス（#550）", () => {
    const extras = [videoPane()];
    it.each([
      ["無ければ、最初のターミナルから始めて知らせる", undefined, "t1", ["t1"]],
      ["あれば、そのペインから始める", "t2", "t2", []],
      ["ターミナルでないペインからも始める", "x1", "x1", []],
      ["もう無いペインなら、知らせ直す", "t9", "t1", ["t1"]],
    ])("%s", (_, focused, active, told) => {
      const { f, g } = setup(tab("t1 t2", { extras, focused }));
      expect(g.activeId).toBe(active);
      expect(f.focus).toStrictEqual(told);
    });

    it("移ったら知らせ、一覧が食い違っていたら知らせ直す", async () => {
      const { f, g } = setup(tab("t1 t2"));
      await settle();
      g.activate("t2");
      await settle();
      g.update(tab("t1 t2", { focused: "t2" }));
      expect(f.focus).toStrictEqual(["t1", "t2"]);
      g.update(tab("t1 t2")); // serve を起動し直して、忘れた
      expect(f.focus).toStrictEqual(["t1", "t2", "t2"]);
    });

    it("この画面が描いている間は、移ったあとに届いた古い一覧で、キーを戻さない", () => {
      const { g } = setup(tab("t1 t2", { focused: "t1" }));
      g.activate("t2");
      g.update(tab("t1 t2", { focused: "t1" }));
      expect(g.activeId).toBe("t2");
    });

    it("別の画面（Detached Window の画面）が描いている間は、知らせずに、serve のフォーカスに合わせる", async () => {
      const { f, g, seen } = setup(tab("t1 t2", { extras, focused: "t1" }));
      seen.remote = true;
      for (const focused of ["t2", "x1"]) {
        seen.changes = 0;
        g.update(tab("t1 t2", { extras, focused }));
        expect(g.activeId).toBe(focused);
        expect(seen.changes).toBeGreaterThan(0);
      }
      g.activate("t2");
      expect(f.focus).toStrictEqual([]);
      seen.remote = false;
      g.activate("t1");
      expect(f.focus).toStrictEqual(["t1"]);
    });
  });

  describe("分けて足す", () => {
    it("今のペインを分けて term.create で作り、キーを向ける。足すたびに、足したペインを分ける", async () => {
      const { f, g } = setup(tab("t1"));
      for (const dir of ["down", "left"] as const)
        expect(await g.add(dir)).toBe(true);
      const at = { workspaceId: "w1", cols: 80, rows: 24 };
      expect(f.params("term.create")).toStrictEqual([
        { ...at, split: { target: "t1", dir: "down" } },
        { ...at, split: { target: "t10", dir: "left" } },
      ]);
      expect(g.paneIds).toStrictEqual(["t1", "t10", "t11"]);
      expect(g.activeId).toBe("t11");
    });

    it("workspace.changed が返事の前に届いても後に届いても、重ねて並べない", async () => {
      const { f, g } = setup(tab("t1"));
      f.handlers["term.create"] = () => {
        g.update(tab("t1 t10"));
        return { termId: "t10", pid: 1, cwd: "/w" };
      };
      await g.add();
      expect(g.paneIds).toStrictEqual(["t1", "t10"]);
      g.update(tab("t1 t10"));
      expect(g.paneIds).toStrictEqual(["t1", "t10"]);
      expect(g.activeId).toBe("t10");
    });

    it("プロキシ・環境変数・始めるフォルダを渡す", async () => {
      const { f, g } = setup(tab("t1"));
      const env = { A: "1" };
      await g.add("right", "t1", { proxy: true, env });
      await g.addIn("/src");
      expect(f.params("term.create")).toMatchObject([
        { proxy: true, env },
        { dir: "/src" },
      ]);
    });

    it("断られたら、add は理由を伝えて false、addIn は投げる", async () => {
      const { g, errors } = setup(tab("t1"), {
        "term.create": () => new Error("full"),
      });
      expect(await g.add()).toBe(false);
      expect(errors).toStrictEqual(["term.create: full"]);
      await expect(g.addIn("/src")).rejects.toThrow("full");
      expect(g.paneIds).toStrictEqual(["t1"]);
    });
  });

  describe("隣", () => {
    // t1 の右に、t2 と動画が上下に並ぶ
    const at = tab("t1 t2", {
      extras: [videoPane()],
      layout: split(pane("t1"), split(pane("t2"), pane("x1"), "down")),
    });

    it("ターミナルでないペインにも移る。端では動かない", () => {
      const { g } = setup(at);
      for (const [dir, moved, active] of [
        ["right", true, "t2"],
        ["right", false, "t2"],
        ["down", true, "x1"],
        ["down", false, "x1"],
        ["up", true, "t2"],
        ["left", true, "t1"],
      ] as const) {
        expect(g.move(dir), dir).toBe(moved);
        expect(g.activeId).toBe(active);
      }
    });

    it("場所の入れ替えは、隣を決めて layout.swap を頼み、キーは今のペインのまま。ほかのペインも指せる。隣が無ければ送らない", () => {
      const { f, g } = setup(at);
      expect(g.swap("right")).toBe(true);
      expect(g.swap("up", "x1")).toBe(true);
      expect(g.swap("left")).toBe(false);
      expect(f.params("layout.swap")).toStrictEqual([
        { workspaceId: "w1", pane: "t1", other: "t2" },
        { workspaceId: "w1", pane: "x1", other: "t2" },
      ]);
      const layout = split(pane("t2"), pane("t1"));
      g.update({ ...at, layout });
      expect(g.activeId).toBe("t1");
      expect(g.neighborOf("left")).toStrictEqual({ from: "t1", to: "t2" });
    });

    it("入れ替えを断られたら、理由を伝える", async () => {
      const { g, errors } = setup(at, {
        "layout.swap": () => new Error("gone"),
      });
      g.swap("right");
      await settle();
      expect(errors).toStrictEqual(["layout.swap: gone"]);
    });
  });

  describe("Pane border（#18）", () => {
    // 80 列のペインが 2 つ並ぶ
    const at = tab("t1 t2", { layout: split(pane("t1"), pane("t2")) });
    const ratio = (g: TermGroup) => g.bars[0]?.ratio;

    it("最小の大きさを下回らないように収めて、すぐ出し、layout.resize を頼む。Pane border が無ければ false", () => {
      const { f, g } = setup(at);
      expect(g.setBorder("t2", 0.01)).toBe(true);
      expect(ratio(g)).toBe(0.125); // 20 / 160
      expect(g.setBorder("t2", 0.125)).toBe(true); // 変わらなければ送らない
      expect(g.setBorder("t9", 0.5)).toBe(false);
      expect(f.params("layout.resize")).toStrictEqual([
        { workspaceId: "w1", pane: "t2", ratio: 0.125 },
      ]);
    });

    it.each([
      ["面した境界を、1 回 2% ずつ動かす", "t1", "right", 5, 0.6],
      ["面した境界を、逆へ動かす", "t1", "left", 2, 0.46],
      ["端のペインは、反対側の境界を動かす", "t2", "right", 5, 0.6],
      ["その軸の境界が無い", "t1", "down", 1, undefined],
    ] as const)("resizeToward：%s", (_, id, dir, steps, want) => {
      const { g } = setup(at);
      expect(g.resizeToward(id, dir, steps)).toBe(want !== undefined);
      expect(ratio(g)).toBeCloseTo(want ?? 0.5);
    });

    it("すでに最小の大きさなら、動かさず false", () => {
      const { g } = setup(at);
      g.setBorder("t2", 0.01);
      expect(g.resizeToward("t1", "left", 3)).toBe(false);
    });
  });

  describe("ターミナルを閉じる", () => {
    const close = { termId: "t1", keepRunning: true };

    it("term.close の返事が来たら外し、隣にキーを向ける。返事を待つ間は、もう一度は送らない。古い一覧が届いても、並べ直さない", async () => {
      const { f, g } = setup(tab("t1 t2 t3"));
      expect(g.closeActive()).toBe(true);
      g.closeActive();
      expect(g.paneIds).toStrictEqual(["t1", "t2", "t3"]);
      await settle();
      expect(g.paneIds).toStrictEqual(["t2", "t3"]);
      expect(g.activeId).toBe("t2");
      g.update(tab("t1 t2 t3"));
      expect(g.paneIds).toStrictEqual(["t2", "t3"]);
      g.update(tab("t2 t3"));
      g.update(tab("t1 t2 t3")); // 一覧から消えたあとは、同じ id でも並ぶ
      expect(g.paneIds).toStrictEqual(["t1", "t2", "t3"]);
      expect(f.params("term.close")).toStrictEqual([close]);
    });

    it("使っていないペインを閉じても、キーの行き先は変わらない。無いペインは false", async () => {
      const { g } = setup(tab("t1 t2"));
      expect(g.closePane("t2")).toBe(true);
      await settle();
      expect(g.paneIds).toStrictEqual(["t1"]);
      expect(g.activeId).toBe("t1");
      expect(g.closePane("t2")).toBe(false);
    });

    it("最後のペインは、serve がタブごと閉じて一覧から消えるまで出しておく", async () => {
      const { f, g } = setup(tab("t1"));
      g.closeActive();
      await settle();
      expect(f.params("term.close")).toStrictEqual([close]);
      expect(g.paneIds).toStrictEqual(["t1"]);
      const video = setup(tab("", { extras: [videoPane()] }));
      expect(video.g.closeActive()).toBe(true);
      expect(video.g.paneIds).toStrictEqual(["x1"]);
    });

    it("プログラムが動いていると断られたら、残して人に確かめ、閉じると決めたら終わらせて閉じる", async () => {
      const { f, g, asked, kept } = setup(
        tab("t1 t2", { titles: { t1: "build" } }),
        { "term.close": (p) => (p.keepRunning ? refuse("running")() : {}) },
      );
      g.closeActive();
      await settle();
      expect(g.paneIds).toStrictEqual(["t1", "t2"]);
      expect(asked.map((p) => p.title)).toStrictEqual(["build"]);
      asked[0]!.close();
      await settle();
      expect(g.paneIds).toStrictEqual(["t2"]);
      expect(f.params("term.close")).toStrictEqual([close, { termId: "t1" }]);
      expect(kept).toStrictEqual([]);
    });

    it("確かめる関数を渡していなければ、動いていても閉じる", async () => {
      const f = fakeTermPort({
        "term.close": (p) => (p.keepRunning ? refuse("running")() : {}),
      });
      const g = new TermGroup(f.port, fakeProgram, tab("t1 t2"), () => {});
      g.closeActive();
      await settle();
      expect(g.paneIds).toStrictEqual(["t2"]);
    });

    it("頼みが届かなかったら、残して伝える。もう無いターミナルなら外す", async () => {
      for (const [error, ids, told] of [
        [() => new Error("not connected"), ["t1", "t2"], ["failed"]],
        [gone, ["t2"], []],
      ] as const) {
        const { g, kept } = setup(tab("t1 t2"), { "term.close": error });
        g.closeActive();
        await settle();
        expect(g.paneIds).toStrictEqual(ids);
        expect(kept).toStrictEqual(told);
      }
    });
  });

  describe("ターミナルでないペインを閉じる", () => {
    const close = { workspaceId: "w1", id: "x1" };

    it("extra.close を送ってすぐ外す。古い一覧が届いても、並べ直さない", () => {
      const at = tab("t1", { extras: [videoPane()] });
      const { f, g } = setup(at);
      g.activatePane("x1");
      expect(g.closeActive()).toBe(true);
      expect(f.params("extra.close")).toStrictEqual([close]);
      g.update(at);
      expect(g.paneIds).toStrictEqual(["t1"]);
      g.update(tab("t1"));
      g.update(at); // 一覧から消えたあとは、同じ id でも並ぶ
      expect(g.paneIds).toStrictEqual(["t1", "x1"]);
    });

    it("App が閉じる頼みを受けたら、こちらでは閉じない。返事が無ければ、確かめずに閉じる", () => {
      const { f, g } = setup(tab("t1", { extras: [appPane()] }));
      g.setCloser("x1", () => "asked");
      expect(g.closePane("x1")).toBe("asked");
      expect(g.paneIds).toStrictEqual(["t1", "x1"]);
      expect(f.calls).toStrictEqual([]);
      g.setCloser("x1", () => "silent");
      expect(g.closePane("x1")).toBe(true);
      expect(g.paneIds).toStrictEqual(["t1"]);
      expect(f.params("extra.close")).toStrictEqual([
        { ...close, force: true },
      ]);
    });

    // App がまだ閉じる関数を渡していないときも、App につながる途中で聞けないときも、serve が確かめる
    it.each([
      ["関数が無い", undefined],
      ["聞けない", () => "unready" as const],
    ])(
      "serve が断ったら（%s）、戻して伝える。返事を待つ間にほかへ移っていなければ、キーも戻す",
      async (_, closer) => {
        for (const [from, to, after] of [
          ["x1", undefined, "x1"],
          ["x1", "t2", "t2"],
          ["t1", undefined, "t1"],
        ] as const) {
          const { f, g, kept } = setup(tab("t1 t2", { extras: [appPane()] }), {
            "extra.close": refuse("unsaved"),
          });
          g.activatePane(from);
          g.setCloser("x1", closer);
          expect(g.closePane("x1")).toBe("asked");
          expect([g.paneIds, g.activeId]).toStrictEqual([["t1", "t2"], "t1"]);
          if (to) g.activatePane(to);
          await settle();
          expect(g.paneIds).toStrictEqual(["t1", "t2", "x1"]);
          expect(g.activeId).toBe(after);
          expect(f.params("extra.close")).toStrictEqual([close]);
          expect(kept).toStrictEqual(["unsaved"]);
        }
      },
    );

    it("頼みが届かなかったら、戻して伝える。もう無いペインなら、外したままにする", async () => {
      for (const [error, ids, told] of [
        [() => new Error("not connected"), ["t1", "x1"], ["failed"]],
        [gone, ["t1"], []],
      ] as const) {
        const at = tab("t1", { extras: [appPane()] });
        const { g, kept } = setup(at, { "extra.close": error });
        g.closePane("x1");
        await settle();
        g.update(at); // つなぎ直した
        expect(g.paneIds).toStrictEqual(ids);
        expect(kept).toStrictEqual(told);
      }
    });
  });

  describe("ターミナルの場所に出す App（ExtraPane.over）", () => {
    const at = tab("t1 t2", { extras: [appPane("x1", "t2")], focused: "t2" });

    it("並びもキーの行き先も変えず、知らせるだけ。場所のターミナルが無ければ出さない", () => {
      const { g, seen } = setup(tab("t1 t2", { focused: "t2" }));
      const before = g.layout;
      g.update(at);
      g.update({ ...at, extras: [appPane("x1", "t2")] });
      expect(seen.changes).toBe(1);
      expect(g.paneIds).toStrictEqual(["t1", "t2"]);
      expect(g.layout).toStrictEqual(before);
      expect(g.activeId).toBe("t2");
      expect([g.coverOf("t1"), g.coverOf("t2")?.id]).toStrictEqual([
        undefined,
        "x1",
      ]);
      g.update({ ...at, terms: ["t1"] });
      expect(g.coverOf("t2")).toBeUndefined();
    });

    it("閉じる操作は App だけを閉じ、次に閉じるとターミナルを閉じる", async () => {
      const { f, g } = setup(at);
      g.setCloser("x1", () => "silent");
      expect(g.closeActive()).toBe(true);
      expect(g.coverOf("t2")).toBeUndefined();
      g.update(at); // 返事の前に届いた古い一覧
      expect(g.coverOf("t2")).toBeUndefined();
      await settle();
      g.update(tab("t1 t2"));
      g.closeActive();
      await settle();
      expect(g.paneIds).toStrictEqual(["t1"]);
      expect(f.calls.map((c) => c.method)).toStrictEqual([
        "extra.close",
        "term.close",
      ]);
    });

    it("返事が来るまでは、続けて閉じてもターミナルを閉じない。断られたら、また同じ場所に出す", async () => {
      const { f, g, kept } = setup(at, { "extra.close": refuse("unsaved") });
      expect(g.closeActive()).toBe("asked");
      expect(g.coverOf("t2")).toBeUndefined();
      expect(g.closeActive()).toBe("asked");
      await settle();
      expect(g.coverOf("t2")?.id).toBe("x1");
      expect(g.paneIds).toStrictEqual(["t1", "t2"]);
      expect(f.calls.map((c) => c.method)).toStrictEqual(["extra.close"]);
      expect(kept).toStrictEqual(["unsaved"]);
    });

    it("App が一覧から消えたあとなら、閉じる返事が来ていなくても、次に閉じるとターミナルを閉じる", async () => {
      const { f, g } = setup(at, {
        "extra.close": () => new Promise(() => {}),
      });
      expect(g.closeActive()).toBe("asked");
      g.update(tab("t1 t2", { focused: "t2" }));
      expect(g.closeActive()).toBe(true);
      await settle();
      expect(f.params("term.close")).toHaveLength(1);
    });
  });
}
