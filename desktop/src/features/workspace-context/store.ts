// Workspace context（#607）の持ち物。ワークスペースごとの項目（URL とパス）を読み、足す・直す・消す・開く・コピーと、
// 一覧の Dialog（リーダーの `r`）の開け閉め、今見ているものを入力せずに足す操作（リーダーの `R`。#610）を受け持つ。
// Pane の中のコマンドから足す（`kisui workspace context add`。人が毎回許したものだけ。contextCommands.ts）ときも、ここの addTo で足す。項目の決まりは items.ts。
// 覚えるのは native 側（Window のある PC のデータのフォルダ）。画面にも Tauri にも触らない：native 側への頼みは WorkspaceContextOs で受け取る。
// メモ（#612）を足す・書く・プレビューするのもここ。書く・プレビューするコマンド（argv）は native 側が作り、ここは手元のマシンの新しい
// Terminal tab で動かす（runLocal）。書くエディタのタブは、閉じたら消えて元のタブへ戻る。プレビューのコマンドが無く、$EDITOR が shj でもなければ、native 側が答えた中身を一覧の中に出す。
//
// Global context（#736。どのワークスペースにも属さず、どのワークスペースからも読む）も、id が GLOBAL の項目として、同じ所で持つ
// （native 側は、別のファイルに覚える）。一覧の Dialog からの操作は、どちらの項目かを scope で受け取る。
//
// ワークスペースを閉じても、その Workspace context は消さない（閉じる操作で、確認なしに登録したものを失わないため。
// 閉じたワークスペースの分はファイルに残るが、一覧には出ない）。
import { createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { ReportProblem } from "../problem.ts";
import {
  addItem,
  cannotDo,
  contextName,
  fixedFrom,
  fromLoaded,
  GLOBAL,
  itemFromSeen,
  itemText,
  memoFromEntry,
  memoOpenFrom,
  memoShownText,
  removeItem,
  replaceItem,
  retitled,
  sameItem,
  tidyFrom,
  untitled,
  type ContextAction,
  type ContextItem,
  type ContextMachine,
  type ContextOpen,
  type ContextScope,
  type Seen,
  type TidyReport,
  urlProblem,
} from "./items.ts";

/** native 側に頼むこと（本物は infrastructure/tauri/workspaceContext.ts）。 */
export interface WorkspaceContextOs {
  /**
   * 覚えた Workspace context（片付けたあとの一覧と、片付けた数。workspace_context.rs の Loaded）。形は fromLoaded が確かめる。
   * 覚えたファイルに、今の決まりに合わない値があれば、native 側が直し、直せないものは外して控えのファイルに書く
   */
  load(): Promise<unknown>;
  /**
   * ワークスペース workspace（Global context は GLOBAL）の項目を丸ごと置き換えて覚える（空なら、そのワークスペースの分を消す）。正しい形でないものがあれば断る
   * （native 側は、ここでは直さない）。答えは、覚える前に読んだファイルを片付けた数（形は tidyFrom が確かめる）
   */
  save(workspace: string, items: readonly ContextItem[]): Promise<unknown>;
  /**
   * 項目を正しい形に直す（URL を読んで書き戻した形にする・題の空白をそろえる。何も覚えない）。答えは、直した項目か、
   * 直せない理由（workspace_context.rs の Fixed。形は fixedFrom が確かめる）
   */
  fix(item: ContextItem): Promise<unknown>;
  /**
   * ワークスペース workspace（Global context は GLOBAL）のメモ id を書く（edit）・プレビューする（preview）のに、手元のマシンのペインで動かすもの（#612）。形は memoOpenFrom が確かめる。
   * id が覚えたものに無い・ファイルが確かめに通らなければ断る
   */
  memo(
    workspace: string,
    id: string,
    mode: "edit" | "preview",
  ): Promise<unknown>;
}

/**
 * メモを開いた結果（#612）。text は一覧の中に出す中身（整えたもの）、error は開けなかった理由、done はペインで開いた（か、開き始めた。
 * 答えを待つ間に Dialog が閉じたなどで、答えを捨てたときも）、busy は、ほかのメモを開く答えを待っているので何もしなかった。
 */
export type MemoShown =
  | { kind: "text"; item: ContextItem; text: string; truncated: boolean }
  | { kind: "error"; error: string }
  | { kind: "done" }
  | { kind: "busy" };

/** 一覧の Dialog で、パスのマシンに選べるもの。 */
export interface ContextMachineChoice {
  target: string;
  label: string;
}

/**
 * 今見ているもの（リーダーの `R` で登録するもの。#610）。出している Browser tab のページか、出している Terminal tab のキーを向けている
 * ペイン（作業ディレクトリは、そのマシンの kisui serve に聞くので、待てる形で受け取る）。どちらも出していなければ undefined。
 */
export type Looking =
  | Extract<Seen, { kind: "page" }>
  | { kind: "pane"; machine: string; cwd: () => Promise<string> };

/** 項目を足した結果（addTo）。had は、もう登録してあった（何も変えない。item は登録してある項目）。error は足せなかった理由。 */
export type AddResult = { status: "added" } | AddHad | { error: string };

/** もう登録してあった（AddResult）。 */
interface AddHad {
  status: "had";
  item: ContextItem;
}

/** 足した・直した結果（add・replace）。item は覚えた項目（native 側が直したあとの値）、error は覚えられなかった理由。 */
export type Saved = { item: ContextItem } | { error: string };

/** createWorkspaceContext が返す持ち物。 */
export type WorkspaceContext = ReturnType<typeof createWorkspaceContext>;

/** Dialog を出しているワークスペース id の一覧で、scope の項目を持つ id。 */
const keyOf = (id: string, scope: ContextScope): string =>
  scope === "global" ? GLOBAL : id;

/** 覚えられなかった理由（native 側が断った e）を、人に出す文にする。 */
export const saveError = (scope: ContextScope, e: unknown): string =>
  T("workspaceContext.err.save", {
    context: contextName(scope),
    error: text(e),
  });

const text = (e: unknown): string =>
  e instanceof Error ? e.message : String(e);

/** Workspace context の持ち物を作る。 */
export function createWorkspaceContext(deps: {
  os: WorkspaceContextOs;
  /** 今いるワークスペース（無ければ undefined）。name は画面に出す名前、machine は、パスのマシンに初めに選んでおくもの */
  current: () => { id: string; name: string; machine: string } | undefined;
  /** 今のマシンの一覧（パスのマシンに選べるもの。並びはマシンのダイアログと同じ） */
  machines: () => readonly ContextMachineChoice[];
  /** マシン target の今の状態（一覧に無ければ undefined） */
  machineOf: (target: string) => ContextMachine | undefined;
  /**
   * ワークスペース gid で URL を開く。external でなければ、そのワークスペースの新しい Browser tab（内蔵ブラウザが無効なら OS のブラウザ）。
   * external なら、いつも OS のブラウザ。開けなければ理由で断る
   */
  openUrl: (gid: string, url: string, external: boolean) => Promise<void>;
  /**
   * ワークスペース gid の新しい Browser tab で URL を開き、そのタブを Detached Window に出す（#617）。
   * 開いたあとの移し方は、タブを移す操作（features/workspaces/detach.ts）と同じ。開けなければ理由で断る
   */
  openUrlInWindow: (gid: string, url: string) => Promise<void>;
  /** URL を Detached Window に開けるか（内蔵ブラウザが有効で、Window に出せるとき。#617）。出せなければ、その操作は一覧に出さない */
  canOpenInWindow: () => boolean;
  /**
   * ワークスペース gid に、マシン target のフォルダ path でだけ始める新しい Terminal tab を足して出す
   * （フォルダでなければ、ほかのフォルダでは始めずに、理由を伝える。features/workspaces/tabs/controller.ts の newTerminalTabAt）
   */
  openDir: (gid: string, target: string, path: string) => Promise<unknown>;
  /**
   * 今出している Terminal tab（そのタブがある Workspace の id と、そのタブのマシン）。Browser tab・Database tab を出している・
   * タブが無いときは undefined。パスを今のタブのペインで開けるかを決める（#610）
   */
  shownTerminal: () => { gid: string; machine: string } | undefined;
  /**
   * 今出している Terminal tab のキーを向けているペインを分けて、マシン target のフォルダ path でだけ始めるペインを足す（#610）。
   * 出している Terminal tab がそのマシンのものでない・フォルダでない・分けられないときは、足さずに、理由で断る
   */
  openDirInPane: (target: string, path: string) => Promise<void>;
  /**
   * ワークスペース gid に、手元のマシンの新しい Terminal tab を足し、シェルの代わりに argv を動かして出す（メモを書く・プレビューする。#612）。
   * closeOnExit（メモを書く・プレビューするエディタ）なら、終わればタブを閉じて、足す前に出していたタブへ戻る
   * （`[gui.context] preview` のコマンドは出力を読めるように残す）。
   * 作れなければ、作る側が理由を伝える
   */
  runLocal: (
    gid: string,
    argv: string[],
    closeOnExit: boolean,
  ) => Promise<unknown>;
  /** 今見ているもの（リーダーの `R` で登録するもの。#610）。無ければ undefined */
  looking: () => Looking | undefined;
  /** 短い知らせを出す（登録したものを見せる） */
  showToast: (text: string) => void;
  /** OS のクリップボードに入れ、書けたときだけ「コピーしました」を出す */
  copyToClipboard: (text: string) => Promise<void>;
  setFocusError: ReportProblem;
  /** できないことを知らせる */
  cannot: (title: string, error: string) => void;
  focusTerminal: () => void;
}) {
  const { os, setFocusError, focusTerminal } = deps;

  /** 選んでいる項目に、操作 action が今できないなら、その理由（できるなら null）。 */
  const blocked = (
    item: ContextItem,
    action: ContextAction,
    shownTerminal?: string,
  ): string | null =>
    cannotDo(item, action, deps.machineOf, shownTerminal) ??
    (action === "window" && !deps.canOpenInWindow()
      ? T("workspaceContext.cant.windowOff")
      : null);
  /** 覚えている Workspace context（ワークスペースの id → 項目）。読み終えるまでは undefined */
  const [all, setAll] = createSignal<
    Record<string, ContextItem[]> | undefined
  >();
  /** 読めなかったか（1 度も読めていない間だけ true。読めないまま足すと、覚えていたものを消してしまうので、足させない） */
  const [failed, setFailed] = createSignal(false);
  /** 一覧の Dialog を出しているワークスペース（出していなければ null）。開いたあとにワークスペースを移っても、開いたときのものを出す */
  const [dialog, setDialog] = createSignal<{
    id: string;
    name: string;
    machine: string;
    /** 初めに選んでおく区画（リーダーの r はワークスペース、g は Global context） */
    start: ContextScope;
  } | null>(null);

  /** itemsNow のために読み始めたか（読めなかったときに、聞かれるたびに読み直さない） */
  let asked = false;

  /** 一覧の Dialog を開いた・閉じた回数。native 側の答えを待つ間に、開いていた Dialog が閉じた（開き直した）かを、openMemo が見分ける */
  let shown = 0;

  /** 書き換えた回数（change のたびに進む）。読んでいる間に書き換えたかを、read が見分ける */
  let edits = 0;

  /** 片付けがまだファイルに書けていないことを、もう知らせたか（読むたびに知らせない） */
  let toldPending = false;

  /**
   * native 側が覚えたファイルを片付けて、外したもの（項目ごと・題だけ）があれば、利用者に右下の知らせで伝える（外した数と、元の値を書いた控えのファイル）。
   * 外した値そのものは出さない（出してはいけない字を含むことがあるため）。直しただけ（何も外していない）なら知らせない。
   * 片付けは、native 側がファイルに書けたら 1 回で済む（次に読むときは、数が 0）。書けていない間（pending）は、読むたびに同じ数が
   * 返るので、1 回だけ知らせる。
   */
  function tell(t: TidyReport, pending: boolean) {
    if (t.dropped + t.untitled === 0) return;
    if (pending && toldPending) return;
    toldPending = pending;
    const counts = { dropped: t.dropped, untitled: t.untitled };
    setFocusError({
      title: T("workspaceContext.tidied.title"),
      error: pending
        ? T("workspaceContext.tidied.pending", counts)
        : T("workspaceContext.tidied.done", {
            ...counts,
            file: t.droppedFile ?? "",
          }),
    });
  }

  /**
   * 覚えているものを読む（一覧を開くたび。読めなければ前のまま）。
   * 読んでいる間に書き換えていたら（足した・消した）、読んだものは書き換える前のものなので捨て、今の一覧を返す
   * （あとから届いた古い一覧で、書き換えたものを画面から消し、次の書き換えでそれを覚えてしまわないように）。
   */
  function read(): Promise<Record<string, ContextItem[]>> {
    const at = edits;
    return os.load().then(
      (v) => {
        setFailed(false);
        const loaded = fromLoaded(v);
        tell(loaded.tidy, loaded.pending);
        const now = untrack(all);
        if (at !== edits && now) return now;
        setAll(loaded.workspaces);
        return loaded.workspaces;
      },
      (e: unknown) => {
        console.warn("workspace context:", e);
        if (untrack(all) === undefined) setFailed(true);
        throw e;
      },
    );
  }

  /**
   * 項目を、native 側に正しい形に直してもらう（URL は読んで書き戻した形に、題は空白をそろえる。パスは直さない）。直せなければ理由。
   * 足す・直す項目は、どれもここを通してから、人に見せて覚える（見せる値と覚える値を、同じ文字列にする）。
   */
  async function fix(
    item: ContextItem,
  ): Promise<{ item: ContextItem } | { error: string }> {
    try {
      return fixedFrom(await os.fix(item));
    } catch (e) {
      return { error: T("workspaceContext.err.fix", { error: text(e) }) };
    }
  }

  /**
   * 今見ているものから作った項目を直す。ページから取った題が直せなければ、題を外して登録する（題は無くてもよく、ページが決めた
   * 文なので、直せない題は覚えない）。URL かパスが直せなければ理由。
   */
  async function fixSeen(
    item: ContextItem,
  ): Promise<{ item: ContextItem } | { error: string }> {
    const made = await fix(item);
    if (!("error" in made) || item.title === "") return made;
    const bare = await fix(untitled(item));
    return "error" in bare ? made : bare;
  }

  /** 前の書き換え（足す・消す）が済むのを待つ列 */
  let queue: Promise<unknown> = Promise.resolve();

  /**
   * 書き換えを 1 つずつ順に行う（前のものが、覚え終えるか断られるまで待つ）。次に置き換える一覧も、その中で作る。
   * 重ねて行うと、あとの書き換えが、まだ覚えていない一覧から次の一覧を作り、前のものが断られても、その分まで覚えてしまう
   * （A を消すのが断られたのに、続けて B を消すと、A も消える）。
   */
  function inTurn<R>(f: () => Promise<R>): Promise<R> {
    const p = queue.then(f, f);
    queue = p.catch(() => {});
    return p;
  }

  /**
   * ワークスペース gid の項目を next に書き換えて覚える（inTurn の中で呼ぶ）。書けなければ前の一覧に戻して、理由で断る
   * （書けないものを一覧に残すと、画面とファイルが食い違うため）。
   */
  async function change(gid: string, next: ContextItem[]): Promise<void> {
    edits++;
    const prev = untrack(all) ?? {};
    const now = { ...prev };
    if (next.length > 0) now[gid] = next;
    else delete now[gid];
    setAll(now);
    try {
      const told = tidyFrom(await os.save(gid, next));
      // 覚えている間に読み直しが届いていても、覚えたものを出す
      setAll(now);
      // 覚える前に native 側が片付けたもの（読んだときに書けなかった分）があれば、知らせる
      tell(told, false);
    } catch (e) {
      setAll(prev);
      throw e;
    } finally {
      // 覚えている間に始まった読み取りは、書く前のファイルを読んだかもしれないので、捨てさせる
      edits++;
    }
  }

  /** 一覧の Dialog を閉じ、キーをターミナル（ブラウザのタブを出していればそのページ）に戻す。 */
  function closeDialog() {
    shown++;
    setDialog(null);
    focusTerminal();
  }

  /**
   * 一覧の Dialog を出しているワークスペースで、今出している Terminal tab のマシン（パスをペインで開く先）。
   * Terminal tab を出していない・出しているタブが別のワークスペースのものなら undefined。
   */
  const paneMachine = (): string | undefined => {
    const d = dialog();
    const t = deps.shownTerminal();
    return d && t && t.gid === d.id ? t.machine : undefined;
  };

  /** 一覧・知らせに出す、項目の中身（URL か、マシンの名前とパス）。 */
  const shownText = (item: ContextItem): string =>
    item.kind === "path"
      ? `${deps.machineOf(item.machine)?.label ?? item.machine}: ${item.path}`
      : itemText(item);

  /**
   * ワークスペース gid（Global context は GLOBAL）に、項目を足して覚える（一番下に）。もう登録してあれば、書き換えずに had と、登録してある項目を返す
   * （題も上書きしない。答える側が、覚えていない題を見せないように）。
   * 上限を超えるなら、足さずに理由。読めていなければ、先に読んでから足す（読めない・覚えられなければ投げる）。
   * リーダーの `R`（addCurrent）と `kisui workspace context add`（contextCommands.ts）が使う。item は、native 側に直してもらったもの（fix）。
   */
  function addTo(gid: string, item: ContextItem): Promise<AddResult> {
    return inTurn(async (): Promise<AddResult> => {
      const loaded = untrack(all) ?? (await read());
      const list = loaded[gid] ?? [];
      const had = list.find((x) => sameItem(x, item));
      if (had) return { status: "had", item: had };
      const next = addItem(list, item);
      if ("error" in next) return next;
      await change(gid, next.list);
      return { status: "added" };
    });
  }

  /**
   * 今見ているものを、今いるワークスペースに足して覚える（リーダーの `R`。#610）。入力はしない。
   * Browser tab を出していれば、そのページの URL と題。Terminal tab を出していれば、キーを向けているペインの作業ディレクトリ
   * （そのマシンの kisui serve に聞く）と、そのタブのマシン。どちらも外から来た値なので、入力欄から足すときと同じ検査に通し、
   * 通らなければ登録せずに理由を伝える（itemFromSeen）。シークレットのタブの URL は登録しない。
   * 登録したら、登録した URL か、マシンとパスを、そのまま短い知らせに出す。もう登録してあれば、書き換えずにそう伝える
   * （付けてある題を、ページの題や空の題で上書きしない）。
   */
  async function addCurrent(): Promise<void> {
    const title = T("cannot.workspaceContext.add.title");
    const g = deps.current();
    if (!g) {
      deps.cannot(title, T("cannot.workspaceContext.noWorkspace"));
      return;
    }
    const now = deps.looking();
    if (!now) {
      deps.cannot(title, T("cannot.workspaceContext.add.nothing"));
      return;
    }
    let seen: Seen;
    if (now.kind === "page") seen = now;
    else {
      try {
        seen = { kind: "pane", machine: now.machine, cwd: await now.cwd() };
      } catch (e) {
        deps.cannot(title, T("workspaceContext.err.cwd", { error: text(e) }));
        return;
      }
    }
    const raw = itemFromSeen(seen);
    if ("error" in raw) {
      deps.cannot(title, raw.error);
      return;
    }
    const made = await fixSeen(raw.item);
    if ("error" in made) {
      deps.cannot(title, made.error);
      return;
    }
    try {
      const done = await addTo(g.id, made.item);
      if ("error" in done) {
        deps.cannot(title, done.error);
        return;
      }
      deps.showToast(
        T(
          done.status === "added"
            ? "toast.workspaceContext.added"
            : "toast.workspaceContext.had",
          { what: shownText(made.item) },
        ),
      );
    } catch (e) {
      deps.cannot(title, saveError("workspace", e));
    }
  }

  /**
   * 出しているワークスペースに、項目を足して覚える（native 側に直してもらった値を覚える）。足せなければ、その理由を返す。
   * 足せたら、覚えた項目を返す。
   * 読めていなければ、先に読んでから足す（覚えていたものを消さないため。読めなければ足さない）。
   */
  async function add(
    item: ContextItem,
    scope: ContextScope = "workspace",
  ): Promise<Saved | undefined> {
    const d = untrack(dialog);
    if (!d) return undefined;
    const made = await fix(item);
    if ("error" in made) return made;
    try {
      return await inTurn(async () => {
        const loaded = untrack(all) ?? (await read());
        const key = keyOf(d.id, scope);
        const next = addItem(loaded[key] ?? [], made.item);
        if ("error" in next) return next;
        await change(key, next.list);
        return made;
      });
    } catch (e) {
      return { error: saveError(scope, e) };
    }
  }

  /**
   * 出しているワークスペースの項目 old を next に置き換えて覚える（一覧の `e`。場所は変えない。native 側に直してもらった値を覚える）。
   * 置き換えられなければ、その理由を返す（old がもう無い・next がほかの項目と同じものを指す・覚えられない）。
   * 置き換えたら、覚えた項目を返す。
   * 直すのは一覧の Dialog からだけ（人が自分で打ったもの）。`kisui workspace context add` には直す頼みを作らない。
   */
  async function replace(
    old: ContextItem,
    next: ContextItem,
    scope: ContextScope = "workspace",
  ): Promise<Saved | undefined> {
    const d = untrack(dialog);
    if (!d || !untrack(all)) return undefined;
    const made = await fix(next);
    if ("error" in made) return made;
    try {
      return await inTurn(async () => {
        const key = keyOf(d.id, scope);
        const r = replaceItem((untrack(all) ?? {})[key] ?? [], old, made.item);
        if ("error" in r) return r;
        await change(key, r.list);
        return made;
      });
    } catch (e) {
      return { error: saveError(scope, e) };
    }
  }

  /**
   * メモを書き始めた結果から、足す・直す入力欄に返す理由（書き始めたなら undefined）。ほかのメモを開く答えを待っていて
   * 何もしなかった（busy）ときも理由を返す（書き始めていないのに、入力欄を閉じないため）。
   */
  const memoStarted = (r: MemoShown): string | undefined =>
    r.kind === "error"
      ? r.error
      : r.kind === "busy"
        ? T("workspaceContext.err.memoBusy")
        : undefined;

  /** メモを開くのに、native 側の答えを待っているか */
  let memoOpening = false;

  /**
   * メモを書く（edit。一覧の e）・プレビューする（preview。一覧の Enter）（#612）。native 側に、手元のマシンのペインで動かすものを聞き、
   * argv なら一覧の Dialog を閉じて、出しているワークスペースに手元のマシンの新しい Terminal tab を足して動かす（done）。
   * プレビューのコマンドが無く、$EDITOR が shj でもなければ、native 側が答えた中身を、一覧の中に出す形に整えて返す（text）。
   * 開けなければ理由（error。一覧が出す）。
   * native 側の答えを待つ間（ログインシェルに $EDITOR を聞くので、プロファイルが重いと数秒かかる）に重ねて呼ばれたら、何もしない
   * （同じメモのタブを 2 つ作らないため）。
   * 答えを待つ間に一覧の Dialog が閉じたら（開き直したものも含む）、答えは捨てる（あとで開いた Dialog を閉じたり、
   * 前のワークスペースにタブを足したりしないため）。
   */
  async function openMemo(
    item: ContextItem,
    mode: "edit" | "preview",
    scope: ContextScope = "workspace",
  ): Promise<MemoShown> {
    const d = untrack(dialog);
    if (!d || item.kind !== "memo") return { kind: "done" };
    if (memoOpening) return { kind: "busy" };
    memoOpening = true;
    const at = shown;
    let r: unknown;
    try {
      r = await os.memo(keyOf(d.id, scope), item.id, mode);
    } catch (e) {
      return {
        kind: "error",
        error: T("workspaceContext.err.memo", { error: text(e) }),
      };
    } finally {
      memoOpening = false;
    }
    if (shown !== at) return { kind: "done" };
    const got = memoOpenFrom(r);
    if (!got)
      return {
        kind: "error",
        error: T("workspaceContext.err.memoAnswer"),
      };
    if (got.kind === "text")
      return { kind: "text", item, ...memoShownText(got.text) };
    closeDialog();
    // 作れなかった理由は、タブを作る側が伝える
    // エディタ（書く $EDITOR と、プレビューの shj --preview）は、閉じたら元の画面へ戻る。[gui.context] preview のコマンドは、
    // 出力だけ出して終わるものもあるので残す（どちらかは native 側が決める）
    void deps.runLocal(d.id, got.argv, got.closeOnExit);
    return { kind: "done" };
  }

  /** 出しているワークスペースの項目か、Global context の項目（読み終えるまでは undefined）。 */
  const itemsIn = (scope: ContextScope): ContextItem[] | undefined => {
    const d = dialog();
    const a = all();
    return d && a ? (a[keyOf(d.id, scope)] ?? []) : undefined;
  };

  return {
    /** 一覧の Dialog を出しているワークスペース（出していなければ null） */
    dialog,
    /** 出しているワークスペースの項目（足した順。読み終えるまでは undefined） */
    items: () => itemsIn("workspace"),
    /** Global context の項目（足した順。読み終えるまでは undefined） */
    globalItems: () => itemsIn("global"),
    /** 読めなかったか（「読めませんでした」と出す） */
    failed,
    /** パスのマシンに選べるもの */
    machines: deps.machines,
    machineOf: deps.machineOf,
    /** 選んでいる項目に、操作が今できないなら、その理由（できるなら null） */
    cannotDo: (item: ContextItem, action: ContextAction) =>
      blocked(item, action, paneMachine()),
    addCurrent,
    /** 一覧の Dialog を出す（リーダーの `r`・`g`）。今いるワークスペースのものと Global context を並べ、start の区画を選んでおく。開くたびに読み直す。ワークスペースが無ければ、できないことを伝える */
    openDialog(start: ContextScope = "workspace") {
      const g = deps.current();
      if (!g) {
        deps.cannot(
          T("cannot.workspaceContext.title"),
          T("cannot.workspaceContext.noWorkspace"),
        );
        return;
      }
      shown++;
      setDialog({ ...g, start });
      read().catch(() => {});
    },
    closeDialog,
    add,
    addTo,
    fix,
    /**
     * ワークスペース gid（Global context は GLOBAL）の、今覚えている項目。signal として読めて、足す・消すたびに替わる（App に渡す。
     * apps/context.ts）。まだ読んでいなければ、最初に聞かれたときに読み始める。読めない間は空
     */
    itemsNow(gid: string): readonly ContextItem[] {
      const now = all();
      if (!now && !asked) {
        asked = true;
        read().catch(() => {});
      }
      return now?.[gid] ?? [];
    },
    /**
     * ワークスペース gid（Global context は GLOBAL）の項目を、覚えているファイルから読み直して返す（`kisui workspace context`。contextCommands.ts）。
     * 書き換え（足す・消す）の途中なら、済むのを待ってから読む。読めなければ断る（前に読んだものでは答えない）。
     */
    itemsOf(gid: string): Promise<ContextItem[]> {
      return inTurn(read).then((a) => a[gid] ?? []);
    },
    /**
     * 出しているワークスペースに、題 title のメモを足して覚え（native 側が空のファイルを作る）、そのまま $EDITOR で書き始める（#612）。
     * 足せなければ、その理由を返す。足せたが書き始められなければ、その理由を返す（メモは一覧に残る）。
     */
    async addMemo(
      title: string,
      scope: ContextScope = "workspace",
    ): Promise<string | undefined> {
      const at = shown;
      const made = await add(memoFromEntry(title).item, scope);
      if (!made) return undefined;
      if ("error" in made) return made.error;
      // 覚える間に Dialog が閉じた（開き直した）なら、書き始めない（あとで開いたワークスペースで開かないため。メモは一覧に残る）
      if (shown !== at) return undefined;
      // ほかのメモを開く答えを待っていた（busy）ときは、足したメモは一覧に残るので、入力欄は閉じる（もう一度 Enter で足し直させない）
      const r = await openMemo(made.item, "edit", scope);
      return r.kind === "error" ? r.error : undefined;
    },
    openMemo,
    replace,
    /**
     * メモ item の題を title に直して（変えたときだけ覚える）、そのまま $EDITOR で書き始める（メモの `e`）。
     * 直せなければ、その理由を返す。直したが書き始められなければ、その理由を返す（題は直したまま）。
     */
    async editMemo(
      item: ContextItem,
      title: string,
      scope: ContextScope = "workspace",
    ): Promise<string | undefined> {
      if (item.kind !== "memo") return undefined;
      // 比べる前に、題を native 側に直してもらう（空白をそろえただけの題を、変えた題として覚え直さない）
      const at = shown;
      const made = await fix(retitled(item, title).item);
      if ("error" in made) return made.error;
      // native 側の答えを待つ間に Dialog が閉じた（開き直した）なら、覚えも書き始めもしない（あとで開いた Dialog のものとして扱わないため）
      if (shown !== at) return undefined;
      // 比べるのは、今覚えているメモの題（題を覚えたあとに書き始められず、もう一度 Enter を押したとき、
      // 入力欄を開いたときの題と比べると、元の題に戻した題を覚えずに書き始めてしまう）
      const d = untrack(dialog);
      const now =
        (d ? (untrack(all) ?? {})[keyOf(d.id, scope)] : undefined)?.find((x) =>
          sameItem(x, item),
        ) ?? item;
      if (made.item.title !== now.title) {
        const why = await replace(now, made.item, scope);
        if (why && "error" in why) return why.error;
      }
      // 覚える間に Dialog が閉じた（開き直した）なら、書き始めない（あとで開いた Dialog を閉じたり、
      // 前のワークスペースにタブを足したりしないため）
      if (shown !== at) return undefined;
      return memoStarted(await openMemo(made.item, "edit", scope));
    },
    /** 出しているワークスペースか Global context から、項目を消して覚える。消せなければ、その理由を返す。 */
    async remove(
      item: ContextItem,
      scope: ContextScope = "workspace",
    ): Promise<string | undefined> {
      const d = untrack(dialog);
      if (!d || !untrack(all)) return undefined;
      try {
        const key = keyOf(d.id, scope);
        await inTurn(() =>
          change(key, removeItem((untrack(all) ?? {})[key] ?? [], item)),
        );
        return undefined;
      } catch (e) {
        return saveError(scope, e);
      }
    },
    /**
     * 選んだ項目を開く（一覧の Enter）。URL は、そのワークスペースの新しい Browser tab（内蔵ブラウザが無効なら OS のブラウザ）、
     * パスは、そのマシンの、そのフォルダで始める新しい Terminal tab。how が external（一覧の o）なら、URL を OS のブラウザで開く。
     * how が pane（一覧の p。#610）なら、パスを、今出している Terminal tab のペインを分けて開く（そのタブのマシンのパスだけ）。
     * メモはプレビューする（openMemo。中身を一覧の中に出すときは、一覧が openMemo を呼ぶ。書くのは editMemo）。
     * できないとき（cannotDo）は何もしない（理由は、一覧が出す）。
     */
    open(
      item: ContextItem,
      how: ContextOpen = "open",
      scope: ContextScope = "workspace",
    ) {
      const d = untrack(dialog);
      if (!d || blocked(item, how, untrack(paneMachine))) return;
      if (item.kind === "memo") {
        void openMemo(item, "preview", scope).then((r) => {
          if (r.kind === "error")
            setFocusError({ title: T("err.memo.open"), error: r.error });
        });
        return;
      }
      closeDialog();
      if (item.kind === "path") {
        if (how === "pane") {
          deps
            .openDirInPane(item.machine, item.path)
            .catch((e: unknown) =>
              setFocusError({ title: T("err.pane.open"), error: text(e) }),
            );
          return;
        }
        // 作れなかった理由は、タブを作る側が伝える
        void deps.openDir(d.id, item.machine, item.path);
        return;
      }
      // 保存したファイルは手で書き換えられるので、開くときにも、登録のときと同じ検査（http・https の URL）に通す
      const bad = urlProblem(item.url);
      const inWindow = how === "window";
      if (bad !== undefined) {
        setFocusError({
          title: T(inWindow ? "err.url.openWindow" : "err.url.open"),
          error: bad,
        });
        return;
      }
      const done = inWindow
        ? deps.openUrlInWindow(d.id, item.url)
        : deps.openUrl(d.id, item.url, how === "external");
      done.then(
        // 新しいタブのページにキーを向ける
        () => focusTerminal(),
        (e: unknown) =>
          setFocusError({
            title: T(inWindow ? "err.url.openWindow" : "err.url.open"),
            error: text(e),
          }),
      );
    },
    /** 選んだ項目の URL かパスを、OS のクリップボードに入れる（一覧の y）。 */
    copy(item: ContextItem) {
      if (item.kind === "memo") return;
      closeDialog();
      void deps.copyToClipboard(itemText(item));
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;

  // Workspace context（#607）の持ち物（store.ts）の、読むのと書き換えるのが重なったときの動き。

  const GID = "g0123456789";
  const url = (u: string): ContextItem => ({ kind: "url", url: u, title: "" });
  const A = url("https://a.example/");
  const B = url("https://b.example/");
  const C = url("https://c.example/");

  /**
   * native 側が項目を直すことの偽物：題の前後の空白を削って間の空白を 1 つにし、http・https でない URL と、制御文字のある題・パスは断る
   * （本物の決まりは、native 側の context_rule.rs）。
   */
  const fakeFix = async (item: ContextItem): Promise<unknown> => {
    const control = /[\u0000-\u001f]/;
    const title = item.title.trim().replace(/ +/g, " ");
    if (control.test(title)) return { field: "title", problem: "chars" };
    if (item.kind === "url" && !/^https?:\/\//.test(item.url))
      return { field: "url", problem: "url" };
    if (item.kind === "path" && control.test(item.path))
      return { field: "path", problem: "chars" };
    return { item: { ...item, title } };
  };

  /** 覚える先の偽物。load は、呼んだときの中身を、release を呼ぶまで返さない（遅い読み取り）。 */
  function slowOs(initial: ContextItem[]) {
    const saved: Record<string, ContextItem[]> = { [GID]: initial };
    const waiting: (() => void)[] = [];
    let slow = false;
    const os: WorkspaceContextOs = {
      load: () => {
        const snapshot = structuredClone(saved);
        const loaded = { workspaces: snapshot };
        if (!slow) return Promise.resolve(loaded);
        return new Promise((resolve) => waiting.push(() => resolve(loaded)));
      },
      save: async (workspace, items) => {
        if (items.length > 0) saved[workspace] = [...items];
        else delete saved[workspace];
      },
      fix: fakeFix,
      memo: async () => ({ kind: "text", text: "" }),
    };
    return {
      os,
      saved,
      setSlow: (v: boolean) => (slow = v),
      release: () => waiting.splice(0).forEach((f) => f()),
    };
  }

  const settle = () => new Promise<void>((r) => setTimeout(r, 0));

  function start(
    os: WorkspaceContextOs,
    more: {
      looking?: () => Looking | undefined;
      said?: string[];
      ran?: [string, string[], boolean][];
      /** 別の Window で開く（#617）：できるか、開いた URL、知らせた問題 */
      /** problems は、右下の知らせ（開けなかった理由・native 側が覚えたファイルを片付けたこと） */
      window?: { can: boolean; opened: string[]; problems?: string[] };
    } = {},
  ) {
    return createWorkspaceContext({
      os,
      current: () => ({ id: GID, name: "w", machine: "@local" }),
      machines: () => [],
      machineOf: (t) =>
        t === "dev"
          ? {
              label: "Dev box",
              connected: true,
              canOpenDir: true,
              canOpenPane: true,
            }
          : undefined,
      openUrl: async (_gid, url) => void more.window?.opened.push(url),
      openUrlInWindow: async (_gid, url) => void more.window?.opened.push(url),
      canOpenInWindow: () => more.window?.can ?? true,
      openDir: async () => {},
      shownTerminal: () => undefined,
      openDirInPane: async () => {},
      runLocal: async (gid, argv, closeOnExit) =>
        void more.ran?.push([gid, argv, closeOnExit]),
      looking: more.looking ?? (() => undefined),
      showToast: (text) => void more.said?.push(`toast ${text}`),
      copyToClipboard: async () => {},
      setFocusError: (p) => void more.window?.problems?.push(p?.error ?? ""),
      cannot: (_title, error) => void more.said?.push(`cannot ${error}`),
      focusTerminal: () => {},
    });
  }

  describe("Workspace context の持ち物", () => {
    it("itemsNow：最初に聞かれたときに読み始め、読めなくても、聞かれるたびには読み直さない（App に渡す）", async () => {
      const ctx = start(slowOs([A]).os);
      expect(ctx.itemsNow(GID)).toStrictEqual([]);
      await settle();
      expect(ctx.itemsNow(GID)).toStrictEqual([A]);

      let loads = 0;
      const broken = start({
        ...slowOs([A]).os,
        load: () => {
          loads++;
          return Promise.reject(new Error("broken"));
        },
      });
      broken.itemsNow(GID);
      await settle();
      expect(broken.itemsNow(GID)).toStrictEqual([]);
      expect(loads).toBe(1);
    });

    it("w：URL を別の Window の Browser tab で開く。内蔵ブラウザが無効なら開かず、一覧にも出さない（#617）", async () => {
      const window = {
        can: true,
        opened: [] as string[],
        problems: [] as string[],
      };
      const ctx = start(slowOs([A]).os, { window });
      ctx.openDialog();
      await settle();
      expect(ctx.cannotDo(A, "window")).toBeNull();
      ctx.open(A, "window");
      await settle();
      expect(window.opened).toStrictEqual(["https://a.example/"]);

      window.can = false;
      expect(ctx.cannotDo(A, "window")).not.toBeNull();
      ctx.openDialog();
      ctx.open(A, "window");
      await settle();
      expect(window.opened.length).toBe(1);
    });

    it("手で書き換えた、http・https でない URL は、Enter・o・w のどれでも開かない（#617）", async () => {
      const bad: ContextItem = {
        kind: "url",
        url: "file:///etc/passwd",
        title: "",
      };
      const window = {
        can: true,
        opened: [] as string[],
        problems: [] as string[],
      };
      const ctx = start(slowOs([bad]).os, { window });
      ctx.openDialog();
      await settle();
      for (const how of ["open", "external", "window"] as const) {
        ctx.openDialog();
        ctx.open(bad, how);
        await settle();
      }
      expect(window.opened).toStrictEqual([]);
      expect(window.problems.length).toBe(3);
    });

    it("読んでいる間に消したものは、あとから届いた古い読み取りで戻らない", async () => {
      const fake = slowOs([A, B]);
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      expect(ctx.items()).toStrictEqual([A, B]);

      // 開き直すと、前の一覧を出したまま読み直す。その返事が届く前に A を消す
      ctx.closeDialog();
      fake.setSlow(true);
      ctx.openDialog();
      expect(await ctx.remove(A)).toBeUndefined();
      expect(ctx.items()).toStrictEqual([B]);
      fake.release();
      await settle();
      expect(ctx.items()).toStrictEqual([B]);

      // 続けて足しても、消した A は覚え直されない
      expect(await ctx.add(C)).toStrictEqual({ item: C });
      expect(fake.saved[GID]).toStrictEqual([B, C]);
    });

    it("書き換えていなければ、読み直したものを出す", async () => {
      const fake = slowOs([A]);
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      ctx.closeDialog();
      fake.saved[GID] = [A, B];
      ctx.openDialog();
      await settle();
      expect(ctx.items()).toStrictEqual([A, B]);
    });

    it("消すのが断られたものは、重ねて行った次の書き換えでも消えない", async () => {
      const saved: Record<string, ContextItem[]> = { [GID]: [A, B, C] };
      // 1 回目の save は、finish を呼ぶまで待ってから断る。2 回目からは覚える
      let failFirst: (() => void) | undefined;
      let calls = 0;
      const ctx = start({
        load: async () => ({ workspaces: structuredClone(saved) }),
        fix: fakeFix,
        memo: async () => ({ kind: "text", text: "" }),
        save: (workspace, items) => {
          if (calls++ === 0)
            return new Promise((_, reject) => {
              failFirst = () => reject(new Error("disk full"));
            });
          saved[workspace] = [...items];
          return Promise.resolve();
        },
      });
      ctx.openDialog();
      await settle();

      const first = ctx.remove(A);
      const second = ctx.remove(B);
      await settle();
      failFirst?.();
      expect((await first) ?? "").toMatch(/disk full/);
      expect(await second).toBeUndefined();
      expect(saved[GID]).toStrictEqual([A, C]);
      expect(ctx.items()).toStrictEqual([A, C]);
    });

    it("replace は、同じ場所で置き換えて覚える。ほかの項目と同じものになるなら、覚えずに理由を返す", async () => {
      const fake = slowOs([A, B, C]);
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      const B2 = { ...url("https://b2.example/"), title: "B2" };
      expect(await ctx.replace(B, B2)).toStrictEqual({ item: B2 });
      expect(fake.saved[GID]).toStrictEqual([A, B2, C]);
      expect(ctx.items()).toStrictEqual([A, B2, C]);
      expect("error" in ((await ctx.replace(A, C)) ?? {})).toBeTruthy();
      expect(fake.saved[GID]).toStrictEqual([A, B2, C]);
    });

    it("editMemo は、題を変えたときだけ覚え、覚える間に Dialog が閉じたら書き始めない", async () => {
      const M: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "てじゅん",
      };
      const saved: Record<string, ContextItem[]> = { [GID]: [A, M] };
      let saves = 0;
      let gate: (() => void) | undefined;
      const opened: string[] = [];
      const ctx = start({
        load: async () => ({ workspaces: structuredClone(saved) }),
        fix: fakeFix,
        save: async (gid, items) => {
          saves++;
          if (gate === undefined)
            await new Promise<void>((r) => {
              gate = r;
            });
          saved[gid] = [...items];
        },
        memo: async (_workspace, id) => {
          opened.push(id);
          return { kind: "run", argv: ["/bin/vi"], closeOnExit: true };
        },
      });
      ctx.openDialog();
      await settle();
      // 題を変えなければ、覚えずに書き始める
      expect(await ctx.editMemo(M, " てじゅん ")).toBeUndefined();
      expect(saves).toBe(0);
      expect(opened).toStrictEqual([M.id]);
      // 覚える間に Dialog を閉じて開き直すと、題は覚えるが、書き始めない
      ctx.openDialog();
      await settle();
      const p = ctx.editMemo(M, "手順");
      await settle();
      ctx.closeDialog();
      ctx.openDialog();
      gate?.();
      expect(await p).toBeUndefined();
      expect(saved[GID]).toStrictEqual([A, { ...M, title: "手順" }]);
      expect(opened).toStrictEqual([M.id]);

      // 入力欄を開いたときの題（てじゅん）に戻すと、今覚えている題（手順）と違うので、覚える
      await settle();
      expect(await ctx.editMemo(M, "てじゅん")).toBeUndefined();
      expect(saved[GID]).toStrictEqual([A, M]);
      expect(opened).toStrictEqual([M.id, M.id]);
    });

    it("editMemo は、native 側が題を直す答えを待つ間に Dialog が閉じたら、覚えも書き始めもしない", async () => {
      const M: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "てじゅん",
      };
      const saved: Record<string, ContextItem[]> = { [GID]: [A, M] };
      let saves = 0;
      let gate: (() => void) | undefined;
      const opened: string[] = [];
      const ctx = start({
        load: async () => ({ workspaces: structuredClone(saved) }),
        fix: async (item) => {
          await new Promise<void>((r) => {
            gate = r;
          });
          return fakeFix(item);
        },
        save: async (gid, items) => {
          saves++;
          saved[gid] = [...items];
        },
        memo: async (_workspace, id) => {
          opened.push(id);
          return { kind: "run", argv: ["/bin/vi"], closeOnExit: true };
        },
      });
      ctx.openDialog();
      await settle();
      // 題を変えていなくても、待つ間に開き直した Dialog を閉じて書き始めない
      const p = ctx.editMemo(M, "てじゅん");
      await settle();
      ctx.closeDialog();
      ctx.openDialog();
      gate?.();
      expect(await p).toBeUndefined();
      expect(opened).toStrictEqual([]);
      expect(ctx.dialog()).toBeTruthy();
      // 題を変えていても、覚えない
      await settle();
      const q = ctx.editMemo(M, "手順");
      await settle();
      ctx.closeDialog();
      ctx.openDialog();
      gate?.();
      expect(await q).toBeUndefined();
      expect(saves).toBe(0);
      expect(opened).toStrictEqual([]);
    });

    it("editMemo は、ほかのメモを開く答えを待つ間は、書き始めたことにしない", async () => {
      const M: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      const N: ContextItem = { ...M, id: "mfedcba9876543210" };
      let answer: ((v: unknown) => void) | undefined;
      const asked: string[] = [];
      const ctx = start({
        load: async () => ({ workspaces: { [GID]: [M, N] } }),
        fix: fakeFix,
        save: async () => {},
        memo: (_workspace, id, mode) => {
          asked.push(`${id} ${mode}`);
          return new Promise((r) => {
            answer = r;
          });
        },
      });
      ctx.openDialog();
      await settle();
      const preview = ctx.openMemo(M, "preview");
      await settle();
      const why = await ctx.editMemo(N, "");
      expect(typeof why).toBe("string");
      expect(asked).toStrictEqual([`${M.id} preview`]);
      answer?.({ kind: "text", text: "x" });
      expect((await preview).kind).toBe("text");
    });

    it("itemsOf は、Dialog を開いていなくても、ファイルから読み直したそのワークスペースの項目を返す", async () => {
      const fake = slowOs([A]);
      const ctx = start(fake.os);
      expect(await ctx.itemsOf(GID)).toStrictEqual([A]);
      expect(await ctx.itemsOf("gzzzzzzzzzz")).toStrictEqual([]);
      // ファイルが変わっていれば、前に読んだものではなく、今のものを返す
      fake.saved[GID] = [A, B];
      expect(await ctx.itemsOf(GID)).toStrictEqual([A, B]);
    });

    it("itemsOf は、書き換えの途中なら、済むのを待ってから読む", async () => {
      const saved: Record<string, ContextItem[]> = { [GID]: [A, B] };
      let finish: (() => void) | undefined;
      const ctx = start({
        load: async () => ({ workspaces: structuredClone(saved) }),
        fix: fakeFix,
        memo: async () => ({ kind: "text", text: "" }),
        save: (workspace, items) =>
          new Promise((resolve) => {
            finish = () => {
              saved[workspace] = [...items];
              resolve(undefined);
            };
          }),
      });
      ctx.openDialog();
      await settle();
      const removing = ctx.remove(A);
      const reading = ctx.itemsOf(GID);
      await settle();
      finish?.();
      expect(await removing).toBeUndefined();
      expect(await reading).toStrictEqual([B]);
    });

    it("itemsOf は、読めなければ断る（前に読んだものでは答えない）", async () => {
      let fail = false;
      const ctx = start({
        load: async () => {
          if (fail) throw new Error("disk");
          return { workspaces: { [GID]: [A] } };
        },
        fix: fakeFix,
        save: async () => {},
        memo: async () => ({ kind: "text", text: "" }),
      });
      expect(await ctx.itemsOf(GID)).toStrictEqual([A]);
      fail = true;
      await expect(ctx.itemsOf(GID)).rejects.toThrow(/disk/);
    });

    it("addTo（`kisui workspace context add`）は、Dialog を開いていなくても足し、もう登録してあるものは題も書き換えない", async () => {
      const fake = slowOs([{ ...A, title: "前の題" }]);
      const ctx = start(fake.os);
      expect(await ctx.addTo(GID, B)).toStrictEqual({ status: "added" });
      expect(await ctx.addTo(GID, { ...A, title: "新しい題" })).toStrictEqual({
        status: "had",
        item: { ...A, title: "前の題" },
      });
      expect(fake.saved[GID]).toStrictEqual([{ ...A, title: "前の題" }, B]);
      // 別のワークスペースにも足せる
      expect(await ctx.addTo("g9999999999", C)).toStrictEqual({
        status: "added",
      });
      expect(fake.saved["g9999999999"]).toStrictEqual([C]);
    });
  });

  describe("足す・直す項目は、native 側に正しい形に直してもらってから覚える", () => {
    it("add と replace は、直した項目を覚え、それを返す", async () => {
      const fake = slowOs([A]);
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      const fixed = { ...B, title: "a b" };
      expect(await ctx.add({ ...B, title: "  a  b " })).toStrictEqual({
        item: fixed,
      });
      expect(fake.saved[GID]).toStrictEqual([A, fixed]);
      const again = { ...B, title: "c" };
      expect(await ctx.replace(fixed, { ...B, title: " c " })).toStrictEqual({
        item: again,
      });
      expect(fake.saved[GID]).toStrictEqual([A, again]);
    });

    it("直せないもの・native 側が答えられないとき・形の違う答えは、覚えずに理由を返す", async () => {
      const fake = slowOs([A]);
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      const bad = await ctx.add(url("javascript:alert(1)"));
      expect(bad && "error" in bad).toBeTruthy();
      const control = await ctx.replace(A, { ...A, title: "a\u0007b" });
      expect(control && "error" in control).toBeTruthy();
      fake.os.fix = async () => {
        throw new Error("no shell");
      };
      const down = await ctx.add(B);
      assert(down && "error" in down);
      expect(down.error).toMatch(/no shell/);
      for (const answer of [null, {}, { item: { kind: "x" } }, { item: 1 }]) {
        fake.os.fix = async () => answer;
        const odd = await ctx.add(B);
        expect(odd && "error" in odd, JSON.stringify(answer)).toBeTruthy();
      }
      // native 側が直したと答えたものが、ここの決まりに合わなければ、覚えない
      fake.os.fix = async () => ({ item: url("https://b.example/a b") });
      const disagree = await ctx.add(B);
      expect(disagree && "error" in disagree).toBeTruthy();
      expect(fake.saved[GID]).toStrictEqual([A]);
    });

    it("今見ているページの題が直せなければ、題を外して足す", async () => {
      const fake = slowOs([]);
      const said: string[] = [];
      await start(fake.os, {
        looking: () => ({
          kind: "page",
          url: "https://docs.example/x",
          title: "a\u0007b",
          incognito: false,
        }),
        said,
      }).addCurrent();
      expect(fake.saved[GID]).toStrictEqual([url("https://docs.example/x")]);
      expect(said.length).toBe(1);
      expect(said[0]!).toMatch(/^toast /);
    });
  });

  describe("native 側が覚えたファイルを片付けたことを知らせる", () => {
    const tidied = (pending: boolean, more: object = {}) => ({
      workspaces: { [GID]: [A] },
      fixed: 1,
      dropped: 2,
      untitled: 1,
      pending,
      ...more,
    });
    const osOf = (load: () => unknown, save: () => unknown = () => undefined) =>
      ({
        load: async () => load(),
        save: async () => save(),
        fix: fakeFix,
        memo: async () => ({ kind: "text", text: "" }),
      }) satisfies WorkspaceContextOs;

    it("外したものがあれば、数と控えのファイルを知らせる。直しただけなら知らせない", async () => {
      let answer: unknown = { workspaces: { [GID]: [A] }, fixed: 3 };
      const window = { can: true, opened: [], problems: [] as string[] };
      const ctx = start(
        osOf(() => answer),
        { window },
      );
      ctx.openDialog();
      await settle();
      expect(window.problems).toStrictEqual([]);
      answer = tidied(false, { droppedFile: "/cfg/dropped.json" });
      ctx.closeDialog();
      ctx.openDialog();
      await settle();
      expect(window.problems.length).toBe(1);
      expect(window.problems[0]!).toMatch(/2/);
      expect(window.problems[0]!).toMatch(/\/cfg\/dropped\.json/);
      expect(ctx.items()).toStrictEqual([A]);
    });

    it("片付けたものをまだ書けていない間は、読むたびには知らせない（1 回だけ）", async () => {
      let answer: unknown = tidied(true);
      const window = { can: true, opened: [], problems: [] as string[] };
      const ctx = start(
        osOf(() => answer),
        { window },
      );
      for (let i = 0; i < 3; i++) {
        ctx.openDialog();
        await settle();
        ctx.closeDialog();
      }
      expect(window.problems.length).toBe(1);
      // 書けたら、控えのファイルと一緒に知らせる
      answer = tidied(false, { droppedFile: "/cfg/dropped.json" });
      ctx.openDialog();
      await settle();
      expect(window.problems.length).toBe(2);
      expect(window.problems[0]).not.toBe(window.problems[1]);
    });

    it("覚えるときに native 側が片付けたものも知らせる", async () => {
      const window = { can: true, opened: [], problems: [] as string[] };
      const ctx = start(
        osOf(
          () => ({ workspaces: { [GID]: [A] } }),
          () => ({ fixed: 0, dropped: 1, untitled: 0, droppedFile: "/d.json" }),
        ),
        { window },
      );
      ctx.openDialog();
      await settle();
      expect(await ctx.add(B)).toStrictEqual({ item: B });
      expect(window.problems.length).toBe(1);
    });
  });

  describe("今見ているものを、入力せずに足す（リーダーの R。#610）", () => {
    const page = (u: string, title: string, incognito = false): Looking => ({
      kind: "page",
      url: u,
      title,
      incognito,
    });

    it("Browser tab のページの URL と題を足し、登録した URL をそのまま知らせる", async () => {
      const fake = slowOs([A]);
      const said: string[] = [];
      const ctx = start(fake.os, {
        looking: () => page("https://docs.example/x", "Docs"),
        said,
      });
      await ctx.addCurrent();
      expect(fake.saved[GID]).toStrictEqual([
        A,
        {
          kind: "url",
          url: "https://docs.example/x",
          title: "Docs",
          titleFrom: "page",
        },
      ]);
      expect(said).toStrictEqual([
        "toast Added to the Workspace context: https://docs.example/x",
      ]);
    });

    it("ペインの作業ディレクトリを、そのタブのマシンと一緒に足し、マシンとパスを知らせる", async () => {
      const fake = slowOs([]);
      const said: string[] = [];
      const ctx = start(fake.os, {
        looking: () => ({
          kind: "pane",
          machine: "dev",
          cwd: async () => "/srv/app",
        }),
        said,
      });
      await ctx.addCurrent();
      expect(fake.saved[GID]).toStrictEqual([
        { kind: "path", machine: "dev", path: "/srv/app", title: "" },
      ]);
      expect(said).toStrictEqual([
        "toast Added to the Workspace context: Dev box: /srv/app",
      ]);
    });

    it("検査に通らない値（http・https でない URL・シークレットのタブ・絶対パスでない答え）は登録せず、理由を伝える", async () => {
      for (const looking of [
        () => page("file:///etc/passwd", "x"),
        () => page("https://secret.example/", "x", true),
        (): Looking => ({ kind: "pane", machine: "dev", cwd: async () => "~" }),
        (): Looking => ({
          kind: "pane",
          machine: "dev",
          cwd: async () => "/srv/\u001b[31m",
        }),
      ]) {
        const fake = slowOs([A]);
        const said: string[] = [];
        await start(fake.os, { looking, said }).addCurrent();
        expect(fake.saved[GID]).toStrictEqual([A]);
        expect(said.length).toBe(1);
        expect(said[0]!).toMatch(/^cannot /);
      }
    });

    it("作業ディレクトリを聞けなければ（古い kisui serve・つながっていない）、登録せずに理由を伝える", async () => {
      const fake = slowOs([A]);
      const said: string[] = [];
      await start(fake.os, {
        looking: () => ({
          kind: "pane",
          machine: "dev",
          cwd: () => Promise.reject(new Error("too old")),
        }),
        said,
      }).addCurrent();
      expect(fake.saved[GID]).toStrictEqual([A]);
      expect(said).toStrictEqual([
        "cannot Could not read the folder of the pane: too old",
      ]);
    });

    it("見ているものが無ければ（Database tab・タブが無い）、登録せずに伝える", async () => {
      const fake = slowOs([A]);
      const said: string[] = [];
      await start(fake.os, { said }).addCurrent();
      expect(fake.saved[GID]).toStrictEqual([A]);
      expect(said[0] ?? "").toMatch(/^cannot /);
    });

    it("もう登録してあるものは書き換えない（付けてある題を、ページの題で上書きしない）", async () => {
      const titled: ContextItem = {
        kind: "url",
        url: "https://a.example/",
        title: "My title",
      };
      const fake = slowOs([titled]);
      const said: string[] = [];
      await start(fake.os, {
        looking: () => page("https://a.example/", "Page title"),
        said,
      }).addCurrent();
      expect(fake.saved[GID]).toStrictEqual([titled]);
      expect(said).toStrictEqual([
        "toast Already in the Workspace context: https://a.example/",
      ]);
    });
  });

  describe("Workspace context のメモ（#612）", () => {
    it("メモを足すと覚え、手元のマシンのペインで $EDITOR を動かす（一覧は閉じる）", async () => {
      const fake = slowOs([A]);
      const asked: [string, string][] = [];
      fake.os.memo = async (_workspace, id, mode) => {
        asked.push([id, mode]);
        return {
          kind: "run",
          argv: ["/bin/sh", "-c", 'vi "$@"', "sh", "/m.md"],
          closeOnExit: true,
        };
      };
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      expect(await ctx.addMemo("  手順  ")).toBeUndefined();
      const memo = fake.saved[GID][1];
      expect(memo.kind).toBe("memo");
      expect(memo.kind === "memo" ? memo.id : "").toMatch(/^m[0-9a-f]{16}$/);
      expect(memo.title).toBe("手順");
      expect(asked).toStrictEqual([
        [memo.kind === "memo" ? memo.id : "", "edit"],
      ]);
      // 書くエディタのタブは、閉じたら消えて元のタブへ戻る
      expect(ran).toStrictEqual([
        [GID, ["/bin/sh", "-c", 'vi "$@"', "sh", "/m.md"], true],
      ]);
      expect(ctx.dialog()).toBeNull();
    });

    it("メモを覚える間に Dialog を閉じて開き直したら、書き始めない（メモは残る）", async () => {
      const fake = slowOs([A]);
      let saveDone: (() => void) | undefined;
      const save = fake.os.save;
      fake.os.save = (workspace, items) =>
        new Promise((resolve) => {
          saveDone = () => resolve(save(workspace, items));
        });
      let asked = 0;
      fake.os.memo = async () => {
        asked++;
        return { kind: "run", argv: ["/bin/sh"], closeOnExit: true };
      };
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      const adding = ctx.addMemo("手順");
      await settle();
      ctx.closeDialog();
      ctx.openDialog();
      await settle();
      saveDone?.();
      expect(await adding).toBeUndefined();
      expect(fake.saved[GID][1]?.title).toBe("手順");
      expect(asked).toBe(0);
      expect(ran).toStrictEqual([]);
      expect(ctx.dialog()).not.toBeNull();
    });

    it("プレビューのコマンドが無ければ、中身を整えて返し、一覧は閉じない", async () => {
      const memo: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      const fake = slowOs([memo]);
      fake.os.memo = async () => ({
        kind: "text",
        text: "# a\r\n\u001b[31mb<script>‮\n",
      });
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      expect(await ctx.openMemo(memo, "preview")).toStrictEqual({
        kind: "text",
        item: memo,
        text: "# a\n[31mb<script>\n",
        truncated: false,
      });
      expect(ran).toStrictEqual([]);
      expect(ctx.dialog()).not.toBeNull();
    });

    it("native 側が断ったとき・形の違う答えのときは、理由を返し、ペインを作らない", async () => {
      const memo: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      const fake = slowOs([memo]);
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      fake.os.memo = async () => {
        throw new Error("is a symbolic link");
      };
      const r = await ctx.openMemo(memo, "edit");
      expect(r.kind).toBe("error");
      expect(r.kind === "error" ? r.error : "").toMatch(/symbolic link/);
      for (const bad of [
        { kind: "run", argv: ["sh", "-c", "x"] },
        { kind: "run", argv: [] },
        { kind: "run", argv: ["/bin/sh", 1] },
        { kind: "other" },
        null,
      ]) {
        fake.os.memo = async () => bad;
        expect((await ctx.openMemo(memo, "edit")).kind).toBe("error");
      }
      expect(ran).toStrictEqual([]);
    });
  });

  describe("Workspace context のメモの二度押し（#612）", () => {
    it("native 側の答えを待つ間に重ねて開いても、タブは 1 つだけ", async () => {
      const memo: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      const fake = slowOs([memo]);
      let answer: (() => void) | undefined;
      let asked = 0;
      fake.os.memo = () => {
        asked++;
        return new Promise((resolve) => {
          answer = () =>
            resolve({ kind: "run", argv: ["/bin/sh"], closeOnExit: false });
        });
      };
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      const first = ctx.openMemo(memo, "preview");
      expect(await ctx.openMemo(memo, "edit")).toStrictEqual({ kind: "busy" });
      answer?.();
      await first;
      expect(asked).toBe(1);
      // プレビューのタブは、出力を読めるように残す
      expect(ran).toStrictEqual([[GID, ["/bin/sh"], false]]);
    });

    it("native 側が closeOnExit を付けたプレビュー（shj --preview）は、閉じたら元のタブへ戻る", async () => {
      const memo: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      const fake = slowOs([memo]);
      fake.os.memo = async () => ({
        kind: "run",
        argv: ["/bin/sh", "-c", "shj --preview"],
        closeOnExit: true,
      });
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      expect(await ctx.openMemo(memo, "preview")).toStrictEqual({
        kind: "done",
      });
      expect(ran).toStrictEqual([
        [GID, ["/bin/sh", "-c", "shj --preview"], true],
      ]);
    });

    it("native 側の答えを待つ間に Dialog を閉じて開き直したら、答えは捨てる", async () => {
      const memo: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      const fake = slowOs([memo]);
      let answer: (() => void) | undefined;
      fake.os.memo = () =>
        new Promise((resolve) => {
          answer = () =>
            resolve({ kind: "run", argv: ["/bin/sh"], closeOnExit: false });
        });
      const ran: [string, string[], boolean][] = [];
      const ctx = start(fake.os, { ran });
      ctx.openDialog();
      await settle();
      const first = ctx.openMemo(memo, "edit");
      ctx.closeDialog();
      ctx.openDialog();
      await settle();
      answer?.();
      expect(await first).toStrictEqual({ kind: "done" });
      expect(ran).toStrictEqual([]);
      expect(ctx.dialog()).not.toBeNull();
    });
  });

  describe("Global context（#736）", () => {
    it("足す・直す・消すは、ワークスペースの項目に触れずに、Global context だけを変える", async () => {
      const fake = slowOs([A]);
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      expect(ctx.globalItems()).toStrictEqual([]);
      // 同じ URL を、両方に登録できる
      expect(await ctx.add(A, "global")).toStrictEqual({ item: A });
      expect(await ctx.add(B, "global")).toStrictEqual({ item: B });
      expect(await ctx.replace(A, C, "global")).toStrictEqual({ item: C });
      expect(await ctx.remove(B, "global")).toBeUndefined();
      expect(ctx.items()).toStrictEqual([A]);
      expect(ctx.globalItems()).toStrictEqual([C]);
      expect(fake.saved).toStrictEqual({ [GID]: [A], [GLOBAL]: [C] });
    });

    it("メモは、Global context のメモとして native 側に頼む", async () => {
      const fake = slowOs([]);
      const asked: [string, string][] = [];
      fake.os.memo = async (workspace, _id, mode) => {
        asked.push([workspace, mode]);
        return mode === "edit"
          ? { kind: "run", argv: ["/bin/vi"], closeOnExit: true }
          : { kind: "text", text: "x" };
      };
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      await ctx.addMemo("手順", "global");
      const memo = fake.saved[GLOBAL]?.[0];
      expect(memo?.kind).toBe("memo");
      expect(fake.saved[GID]).toStrictEqual([]);
      // 書き始めると、一覧は閉じる
      ctx.openDialog();
      await settle();
      await ctx.openMemo(memo!, "preview", "global");
      expect(asked).toStrictEqual([
        [GLOBAL, "edit"],
        [GLOBAL, "preview"],
      ]);
    });

    it("覚えられなければ、Global context と分かる理由を返す", async () => {
      const fake = slowOs([]);
      fake.os.save = async () => {
        throw new Error("disk");
      };
      const ctx = start(fake.os);
      ctx.openDialog();
      await settle();
      const r = await ctx.add(A, "global");
      expect(r && "error" in r ? r.error : "").toMatch(/Global context.*disk/);
    });
  });
}
