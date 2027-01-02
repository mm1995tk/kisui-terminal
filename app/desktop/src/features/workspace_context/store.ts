// Workspace context（#607）の一覧の Dialog（リーダーの `r`）の持ち物：開け閉めと、足す・直す・消す・開く・コピーと、メモ（#612）。
// 覚えているもの（読む・書き換える）は saved.ts、今見ているものを入力せずに足す操作（リーダーの `R`）は seen.ts、項目の決まりは items.ts。
// 画面にも Tauri にも触らない：native 側への頼みは WorkspaceContextOs で受け取る。
// メモを書く・プレビューするコマンド（argv）は native 側が作り、ここは手元のマシンの新しい
// Terminal tab で動かす（runLocal）。書くエディタのタブは、閉じたら消えて元のタブへ戻る。プレビューのコマンドが無く、$EDITOR が shj でもなければ、native 側が答えた中身を一覧の中に出す。
//
// Dialog からの操作は、ワークスペースの項目か Global context（#736）の項目かを、scope で受け取る。
import { createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { ReportProblem } from "../problem.ts";
import {
  cannotDo,
  type ContextAction,
  type ContextMachine,
  type ContextOpen,
} from "./actions.ts";
import {
  GLOBAL,
  itemText,
  retitled,
  sameItem,
  type ContextItem,
  type ContextScope,
} from "./items.ts";
import { memoFromEntry, memoOpenFrom, memoShownText } from "./memo.ts";
import {
  createSavedContext,
  errorText,
  saveError,
  type Saved,
  type SavedContextOs,
} from "./saved.ts";
import { createAddCurrent, type Looking } from "./seen.ts";
import { urlProblem } from "./shape.ts";

/** native 側に頼むこと（本物は infrastructure/tauri/workspace_context.ts）。 */
export interface WorkspaceContextOs extends SavedContextOs {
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

/** createWorkspaceContext が返す持ち物。 */
export type WorkspaceContext = ReturnType<typeof createWorkspaceContext>;

/** Dialog を出しているワークスペース id の一覧で、scope の項目を持つ id。 */
const keyOf = (id: string, scope: ContextScope): string =>
  scope === "global" ? GLOBAL : id;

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
  const saved = createSavedContext(deps);
  const { all, read, fix } = saved;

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
  /** 一覧の Dialog を出しているワークスペース（出していなければ null）。開いたあとにワークスペースを移っても、開いたときのものを出す */
  const [dialog, setDialog] = createSignal<{
    id: string;
    name: string;
    machine: string;
    /** 初めに選んでおく区画（リーダーの r はワークスペース、g は Global context） */
    start: ContextScope;
  } | null>(null);

  /** 一覧の Dialog を開いた・閉じた回数。native 側の答えを待つ間に、開いていた Dialog が閉じた（開き直した）かを、openMemo が見分ける */
  let shown = 0;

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
    try {
      return await saved.put(keyOf(d.id, scope), item);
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
    try {
      return await saved.replace(keyOf(d.id, scope), old, next);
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
        error: T("workspaceContext.err.memo", { error: errorText(e) }),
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
    failed: saved.failed,
    /** パスのマシンに選べるもの */
    machines: deps.machines,
    machineOf: deps.machineOf,
    /** 選んでいる項目に、操作が今できないなら、その理由（できるなら null） */
    cannotDo: (item: ContextItem, action: ContextAction) =>
      blocked(item, action, paneMachine()),
    addCurrent: createAddCurrent({ ...deps, saved }),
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
    addTo: saved.addTo,
    fix,
    itemsNow: saved.itemsNow,
    itemsOf: saved.itemsOf,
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
        await saved.remove(keyOf(d.id, scope), item);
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
              setFocusError({ title: T("err.pane.open"), error: errorText(e) }),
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
            error: errorText(e),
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
  const { fakeContextOs, held, memo, settle, url } =
    await import("../../../tests/support/context_os.ts");

  const GID = "g0123456789";
  const A = url("https://a.example/");
  const VI = { kind: "run", argv: ["/bin/vi"], closeOnExit: true };

  /** list を覚えているワークスペースで、一覧の Dialog を出した所から始める。log は、外に頼んだことと、伝えた問題 */
  async function setup(list: ContextItem[], canOpenInWindow = true) {
    const { os, saved: file } = fakeContextOs({ [GID]: list });
    const log: string[] = [];
    const ctx = createWorkspaceContext({
      os,
      current: () => ({ id: GID, name: "w", machine: "@local" }),
      machines: () => [],
      machineOf: () => undefined,
      openUrl: async (_, url, external) =>
        void log.push(`${external ? "OS" : "tab"} ${url}`),
      openUrlInWindow: async (_, url) => void log.push(`window ${url}`),
      canOpenInWindow: () => canOpenInWindow,
      openDir: async () => {},
      shownTerminal: () => undefined,
      openDirInPane: async () => {},
      runLocal: async (_, argv, closeOnExit) =>
        void log.push(`run ${argv.join(" ")}${closeOnExit ? "" : " (keep)"}`),
      looking: () => undefined,
      showToast: () => {},
      copyToClipboard: async () => {},
      setFocusError: () => void log.push("problem"),
      cannot: () => {},
      focusTerminal: () => {},
    });
    /** native 側に、メモを開く頼みが来たら answer で答える。asked は来た頼み */
    const asked: string[] = [];
    const answerMemo = (answer: unknown) =>
      (os.memo = async (workspace, id, mode) => {
        asked.push(`${workspace} ${id} ${mode}`);
        return answer;
      });
    answerMemo(VI);
    /** Dialog を閉じて、開き直す */
    const reopen = async () => {
      ctx.closeDialog();
      ctx.openDialog();
      await settle();
    };
    ctx.openDialog();
    await settle();
    return { ctx, os, file, log, asked, answerMemo, reopen };
  }

  it("開くたびに読み直し、足す・直す・消すのは、選んだ区画（ワークスペースか Global context。#736）の項目", async () => {
    const s = await setup([A]);
    const B = url("https://b.example/");
    expect(s.ctx.items()).toStrictEqual([A]);
    expect(await s.ctx.add(A, "global")).toStrictEqual({ item: A });
    expect(await s.ctx.replace(A, B, "global")).toStrictEqual({ item: B });
    expect(await s.ctx.remove(A)).toBeUndefined();
    expect([s.ctx.items(), s.ctx.globalItems()]).toStrictEqual([[], [B]]);
    s.file[GID] = [B];
    await s.reopen();
    expect(s.ctx.items()).toStrictEqual([B]);
  });

  it("覚えられなければ、どちらの区画かと分かる理由を返す", async () => {
    const s = await setup([A]);
    s.os.save = async () => {
      throw new Error("disk");
    };
    expect(await s.ctx.add(A, "global")).toStrictEqual({
      error: expect.stringMatching(/Global context.*disk/),
    });
    expect(await s.ctx.replace(A, { ...A, title: "x" })).toStrictEqual({
      error: expect.stringMatching(/Workspace context.*disk/),
    });
    expect(await s.ctx.remove(A)).toMatch(/Workspace context.*disk/);
  });

  describe("URL を開く（#617）", () => {
    const open = async (
      s: Awaited<ReturnType<typeof setup>>,
      item: ContextItem,
    ) => {
      for (const how of ["open", "external", "window"] as const) {
        s.ctx.openDialog();
        s.ctx.open(item, how);
        await settle();
      }
      return s.log;
    };

    it("Enter は Browser tab、o は OS のブラウザ、w は別の Window で開く", async () => {
      expect(await open(await setup([A]), A)).toStrictEqual([
        "tab https://a.example/",
        "OS https://a.example/",
        "window https://a.example/",
      ]);
    });

    it("別の Window に出せなければ、w は一覧に出さず、開きもしない", async () => {
      const s = await setup([A], false);
      expect(s.ctx.cannotDo(A, "window")).not.toBeNull();
      expect((await open(s, A)).length).toBe(2);
    });

    it("手で書き換えた、http・https でない URL は、どれでも開かずに、理由を伝える", async () => {
      const bad = url("file:///etc/passwd");
      expect(await open(await setup([bad]), bad)).toStrictEqual(
        Array(3).fill("problem"),
      );
    });
  });

  describe("メモ（#612）", () => {
    const M = memo("てじゅん");

    it.each(["workspace", "global"] as const)(
      "足すと覚え（%s）、一覧を閉じて、手元のマシンのペインで書き始める",
      async (scope) => {
        const s = await setup([]);
        expect(await s.ctx.addMemo("  手順  ", scope)).toBeUndefined();
        const key = scope === "global" ? GLOBAL : GID;
        const added = s.file[key]!.at(-1)!;
        expect(added).toMatchObject({ kind: "memo", title: "手順" });
        expect(s.asked).toStrictEqual([
          `${key} ${added.kind === "memo" && added.id} edit`,
        ]);
        expect(s.log).toStrictEqual(["run /bin/vi"]);
        expect(s.ctx.dialog()).toBeNull();
      },
    );

    it("プレビューは、native 側の答えどおりに、ペインで動かすか（出力を読めるように残すかも、答えのとおり）、中身を整えて一覧の中に出す", async () => {
      const s = await setup([M]);
      s.answerMemo({ kind: "run", argv: ["/bin/cat"], closeOnExit: false });
      expect(await s.ctx.openMemo(M, "preview")).toStrictEqual({
        kind: "done",
      });
      expect(s.log).toStrictEqual(["run /bin/cat (keep)"]);
      await s.reopen();
      s.answerMemo({ kind: "text", text: "# a\r\n\u001b[31mb<script>\n" });
      expect(await s.ctx.openMemo(M, "preview")).toStrictEqual({
        kind: "text",
        item: M,
        text: "# a\n[31mb<script>\n",
        truncated: false,
      });
      expect(s.ctx.dialog()).not.toBeNull();
    });

    it("native 側が断った・形の違う答えなら、理由を返し、ペインを作らない", async () => {
      const s = await setup([M]);
      s.answerMemo({ kind: "run", argv: ["sh"] });
      expect(await s.ctx.openMemo(M, "edit")).toMatchObject({ kind: "error" });
      s.os.memo = async () => {
        throw new Error("is a symbolic link");
      };
      expect(await s.ctx.openMemo(M, "edit")).toStrictEqual({
        kind: "error",
        error: expect.stringMatching(/symbolic link/),
      });
      expect(s.log).toStrictEqual([]);
    });

    it("native 側の答えを待つ間に重ねて開いても、タブは 1 つだけ。直して書き始めたことにもしない", async () => {
      const s = await setup([M]);
      const slow = held(s.os.memo);
      s.os.memo = slow.call;
      const first = s.ctx.openMemo(M, "preview");
      expect(await s.ctx.openMemo(M, "edit")).toStrictEqual({ kind: "busy" });
      expect(await s.ctx.editMemo(M, M.title)).toMatch(/./);
      slow.release();
      await first;
      expect(s.asked.length).toBe(1);
      expect(s.log).toStrictEqual(["run /bin/vi"]);
    });

    it("題は、今覚えている題から変えたときだけ覚えてから、書き始める", async () => {
      const s = await setup([A, M]);
      let saves = 0;
      const { save } = s.os;
      s.os.save = (...args) => {
        saves++;
        return save(...args);
      };
      expect(await s.ctx.editMemo(M, " てじゅん ")).toBeUndefined();
      expect(saves).toBe(0);
      await s.reopen();
      expect(await s.ctx.editMemo(M, "手順")).toBeUndefined();
      expect(s.file[GID]).toStrictEqual([A, { ...M, title: "手順" }]);
      // 入力欄を開いたときの題（てじゅん）に戻すと、今覚えている題（手順）と違うので、覚える
      await s.reopen();
      expect(await s.ctx.editMemo(M, "てじゅん")).toBeUndefined();
      expect(s.file[GID]).toStrictEqual([A, M]);
      expect(s.log.length).toBe(3);
    });

    // あとで開いた Dialog を閉じたり、前のワークスペースにタブを足したりしないため
    it.each<{
      at: "fix" | "save" | "memo";
      how: "addMemo" | "editMemo" | "openMemo";
      kept: string;
    }>([
      { at: "save", how: "addMemo", kept: "新しい題" },
      { at: "fix", how: "editMemo", kept: "てじゅん" },
      { at: "save", how: "editMemo", kept: "新しい題" },
      { at: "memo", how: "openMemo", kept: "てじゅん" },
    ])(
      "$how の途中（$at を待つ間）に Dialog を閉じて開き直したら、書き始めない",
      async ({ at, how, kept }) => {
        const s = await setup([M]);
        const slow = held<never[], unknown>(s.os[at] as never);
        s.os[at] = slow.call as never;
        const going =
          how === "addMemo"
            ? s.ctx.addMemo("新しい題")
            : how === "editMemo"
              ? s.ctx.editMemo(M, "新しい題")
              : s.ctx.openMemo(M, "edit");
        await settle();
        await s.reopen();
        slow.release();
        expect(await going).toStrictEqual(
          how === "openMemo" ? { kind: "done" } : undefined,
        );
        expect(s.file[GID]!.at(-1)?.title).toBe(kept);
        expect(s.log).toStrictEqual([]);
        expect(s.ctx.dialog()).not.toBeNull();
      },
    );
  });
}
