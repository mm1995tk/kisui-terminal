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
