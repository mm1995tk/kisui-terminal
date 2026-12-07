// Workspace context（#607）の持ち物。ワークスペースごとの項目（URL とパス）を読み、足す・消す・開く・コピーと、
// 一覧の Dialog（リーダーの `r`）の開け閉めを受け持つ。項目の決まりは items.ts。
// 覚えるのは殻（Window のある PC のデータのフォルダ）。画面にも Tauri にも触らない：殻への頼みは WorkspaceContextOs で受け取る。
//
// ワークスペースを閉じても、その Workspace context は消さない（閉じる操作で、確認なしに登録したものを失わないため。
// 閉じたワークスペースの分はファイルに残るが、一覧には出ない）。
import { createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { ReportProblem } from "../problem.ts";
import {
  addItem,
  cannotDo,
  fromLoaded,
  itemText,
  removeItem,
  type ContextAction,
  type ContextItem,
  type ContextMachine,
} from "./items.ts";

/** 殻に頼むこと（本物は infrastructure/tauri/workspaceContext.ts）。 */
export interface WorkspaceContextOs {
  /** 覚えた Workspace context（ワークスペースの id → 項目）。形は fromLoaded が確かめる */
  load(): Promise<unknown>;
  /** ワークスペース workspace の項目を丸ごと置き換えて覚える（空なら、そのワークスペースの分を消す）。登録できないものがあれば断る */
  save(workspace: string, items: readonly ContextItem[]): Promise<void>;
}

/** 一覧の Dialog で、パスのマシンに選べるもの。 */
export interface ContextMachineChoice {
  target: string;
  label: string;
}

/** createWorkspaceContext が返す持ち物。 */
export type WorkspaceContext = ReturnType<typeof createWorkspaceContext>;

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
   * ワークスペース gid に、マシン target のフォルダ path でだけ始める新しい Terminal tab を足して出す
   * （フォルダでなければ、ほかのフォルダでは始めずに、理由を伝える。features/workspaces/tabs/controller.ts の newTerminalTabAt）
   */
  openDir: (gid: string, target: string, path: string) => Promise<unknown>;
  /** OS のクリップボードに入れ、書けたときだけ「コピーしました」を出す */
  copyToClipboard: (text: string) => Promise<void>;
  setFocusError: ReportProblem;
  /** できないことを知らせる */
  cannot: (title: string, error: string) => void;
  focusTerminal: () => void;
}) {
  const { os, setFocusError, focusTerminal } = deps;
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
  } | null>(null);

  /** 書き換えた回数（change のたびに進む）。読んでいる間に書き換えたかを、read が見分ける */
  let edits = 0;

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
        const now = untrack(all);
        if (at !== edits && now) return now;
        const loaded = fromLoaded(v);
        setAll(loaded);
        return loaded;
      },
      (e: unknown) => {
        console.warn("workspace context:", e);
        if (untrack(all) === undefined) setFailed(true);
        throw e;
      },
    );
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
      await os.save(gid, next);
      // 覚えている間に読み直しが届いていても、覚えたものを出す
      setAll(now);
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
    setDialog(null);
    focusTerminal();
  }

  /** 出しているワークスペースの項目（読み終えるまでは undefined）。 */
  const items = (): ContextItem[] | undefined => {
    const d = dialog();
    const a = all();
    return d && a ? (a[d.id] ?? []) : undefined;
  };

  return {
    /** 一覧の Dialog を出しているワークスペース（出していなければ null） */
    dialog,
    /** 出しているワークスペースの項目（足した順。読み終えるまでは undefined） */
    items,
    /** 読めなかったか（「読めませんでした」と出す） */
    failed,
    /** パスのマシンに選べるもの */
    machines: deps.machines,
    machineOf: deps.machineOf,
    /** 選んでいる項目に、操作が今できないなら、その理由（できるなら null） */
    cannotDo: (item: ContextItem, action: ContextAction) =>
      cannotDo(item, action, deps.machineOf),
    /** 一覧の Dialog を出す（リーダーの `r`）。今いるワークスペースのものを出し、開くたびに読み直す。ワークスペースが無ければ、できないことを伝える */
    openDialog() {
      const g = deps.current();
      if (!g) {
        deps.cannot(
          T("cannot.workspaceContext.title"),
          T("cannot.workspaceContext.noWorkspace"),
        );
        return;
      }
      setDialog(g);
      read().catch(() => {});
    },
    closeDialog,
    /**
     * ワークスペース gid の項目を、覚えているファイルから読み直して返す（`kisui workspace context`。contextCommands.ts）。
     * 書き換え（足す・消す）の途中なら、済むのを待ってから読む。読めなければ断る（前に読んだものでは答えない）。
     */
    itemsOf(gid: string): Promise<ContextItem[]> {
      return inTurn(read).then((a) => a[gid] ?? []);
    },
    /**
     * 出しているワークスペースに、項目を足して覚える。足せなければ、その理由を返す（足せたら undefined）。
     * 読めていなければ、先に読んでから足す（覚えていたものを消さないため。読めなければ足さない）。
     */
    async add(item: ContextItem): Promise<string | undefined> {
      const d = untrack(dialog);
      if (!d) return undefined;
      try {
        return await inTurn(async () => {
          const loaded = untrack(all) ?? (await read());
          const next = addItem(loaded[d.id] ?? [], item);
          if ("error" in next) return next.error;
          await change(d.id, next.list);
          return undefined;
        });
      } catch (e) {
        return T("workspaceContext.err.save", { error: text(e) });
      }
    },
    /** 出しているワークスペースから、項目を消して覚える。消せなければ、その理由を返す。 */
    async remove(item: ContextItem): Promise<string | undefined> {
      const d = untrack(dialog);
      if (!d || !untrack(all)) return undefined;
      try {
        await inTurn(() =>
          change(d.id, removeItem((untrack(all) ?? {})[d.id] ?? [], item)),
        );
        return undefined;
      } catch (e) {
        return T("workspaceContext.err.save", { error: text(e) });
      }
    },
    /**
     * 選んだ項目を開く（一覧の Enter）。URL は、そのワークスペースの新しい Browser tab（内蔵ブラウザが無効なら OS のブラウザ）、
     * パスは、そのマシンの、そのフォルダで始める新しい Terminal tab。external（一覧の o）なら、URL を OS のブラウザで開く。
     * できないとき（cannotDo）は何もしない（理由は、一覧が出す）。
     */
    open(item: ContextItem, external = false) {
      const d = untrack(dialog);
      if (!d || cannotDo(item, external ? "external" : "open", deps.machineOf))
        return;
      closeDialog();
      if (item.kind === "path") {
        // 作れなかった理由は、タブを作る側が伝える
        void deps.openDir(d.id, item.machine, item.path);
        return;
      }
      deps.openUrl(d.id, item.url, external).then(
        // 新しいタブのページにキーを向ける
        () => focusTerminal(),
        (e: unknown) =>
          setFocusError({ title: T("err.url.open"), error: text(e) }),
      );
    },
    /** 選んだ項目の URL かパスを、OS のクリップボードに入れる（一覧の y）。 */
    copy(item: ContextItem) {
      closeDialog();
      void deps.copyToClipboard(itemText(item));
    },
  };
}
