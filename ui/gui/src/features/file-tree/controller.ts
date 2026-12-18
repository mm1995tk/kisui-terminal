// サイドバーのファイルツリー（D2）の持ち物と操作。
// マシンごとのツリー（WorkspaceTrees。作るのは features/sessions/controller.ts）のうち、フォーカスしているワークスペースのものだけを動かす（監視と取り直し）。
// 行を押してファイルを開く、右クリックのメニュー（コピー・cd・新規・名前の変更・削除）を受け持つ。
// 画面にも Tauri にも触らない。スクロールの位置を戻す・コピーするのは、受け取った関数に頼む。
import { T } from "../../i18n/index.ts";
import {
  createEffect,
  createMemo,
  createSignal,
  untrack,
  type Accessor,
} from "solid-js";

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type {
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { ReportProblem } from "../problem.ts";
import type { Session } from "../sessions/session.ts";
import type { AskPrimaryShj } from "../workspaces/primaryShj.ts";
import type { WorkspaceFocus } from "../workspaces/rows.ts";
import {
  absolutePath,
  newEntryPath,
  ancestorDirs,
  parentPath,
  renamedPath,
  type TreeMenuAction,
} from "./menu.ts";
import {
  openErrorText,
  relativeIn,
  rows as treeRows,
  type TreeRow,
} from "./model.ts";
import type { WorkspaceTrees } from "./trees.ts";

/** ツリーの中のその場の入力欄。path は、新規なら入れるフォルダ、名前の変更なら変えるもの（ルートからの相対パス。ルートは ""） */
export interface TreeEdit {
  kind: "new-file" | "new-dir" | "rename";
  target: string;
  id: WorkspaceId;
  path: string;
}

/** createFileTree が返す持ち物。 */
export type FileTree = ReturnType<typeof createFileTree>;

/** ファイルツリーの持ち物を作る。フォーカスしているワークスペースのツリーだけを動かし、行を開く・メニューの操作（コピー・cd・新規・名前の変更・削除）を受け持つ。 */
export function createFileTree(deps: {
  sessions: Accessor<Record<string, Session>>;
  workspaces: Accessor<Record<string, Workspace[]>>;
  /** マシンごとのツリー（つないだときに features/sessions/controller.ts が入れる） */
  trees: Map<string, WorkspaceTrees>;
  focus: Accessor<WorkspaceFocus | null>;
  /** ワークスペースのフォルダ。フォルダ未定なら null、ワークスペースが分からなければ undefined */
  folderOf: (target: string, id: WorkspaceId) => string | null | undefined;
  /** ワークスペースのフォルダ（未定・分からなければ undefined） */
  rootOf: (target: string, id: WorkspaceId) => string | undefined;
  /** workspace.step で続けて移っている間か（この間はツリーを出さない） */
  walking: Accessor<boolean>;
  askPrimaryShj: AskPrimaryShj;
  /** OS のクリップボードに入れる */
  copyToClipboard: (text: string) => Promise<void>;
  /** ツリーの描き直しのあとで、スクロールの位置を top に戻す */
  restoreScroll: (top: number) => void;
  setFocusError: ReportProblem;
}) {
  const {
    sessions,
    workspaces,
    trees,
    focus,
    folderOf,
    rootOf,
    walking,
    askPrimaryShj,
    copyToClipboard,
    setFocusError,
  } = deps;
  // ツリーの中身は WorkspaceTrees が持ち、変わったら treeVersion を進めて描き直す
  const [treeVersion, setTreeVersion] = createSignal(0);

  // フォーカスしているワークスペースのツリーだけを動かし（監視と取り直し）、
  // 前にそのワークスペースで覚えたスクロールの位置に戻す（D2）
  // フォルダ未定のワークスペースにはツリーが無いので、監視も取り直しもしない
  const treeFocus = createMemo(
    () => {
      const f = focus();
      return f && folderOf(f.target, f.id) !== null ? f : null;
    },
    null,
    { equals: (a, b) => a?.target === b?.target && a?.id === b?.id },
  );
  createEffect(() => {
    const f = treeFocus();
    Object.keys(sessions()); // つないだマシンが増えたら、その WorkspaceTrees にも伝える
    untrack(() => {
      let restore: number | undefined;
      for (const [t, tr] of trees) {
        const id = f?.target === t ? f.id : null;
        if (id !== null && id !== tr.activeId) restore = tr.get(id)?.scrollTop;
        tr.activate(id);
      }
      // 描き直し（ツリーの入れ替え）のあとで戻す。初めてのワークスペースは今の位置のまま
      if (restore !== undefined) deps.restoreScroll(restore);
    });
  });

  function treeOf(target: string, id: WorkspaceId) {
    if (walking()) return undefined;
    treeVersion();
    const s = trees.get(target)?.get(id);
    return s && s.listings[""] ? treeRows(s) : undefined;
  }

  /** ツリーのファイルの行を押した（shj.open）。 */
  const openFile = (target: string, id: WorkspaceId, path: string) =>
    askPrimaryShj(
      "shj.open",
      target,
      id,
      path,
      (shj) => !!shj,
      T("err.file.open"),
      openErrorText,
    );

  // ツリーの右クリックのメニューから開いた削除の確認の Dialog
  const [treeDialog, setTreeDialog] = createSignal<{
    kind: "delete";
    target: string;
    id: WorkspaceId;
    /** 消すもの（ルートからの相対パス） */
    path: string;
    dir: boolean;
  } | null>(null);
  // ツリーの中のその場の入力欄（新しいファイル・新しいフォルダ・名前の変更）と、断られた理由・送っている最中か
  const [treeEdit, setTreeEdit] = createSignal<TreeEdit | null>(null);
  const [treeEditError, setTreeEditError] = createSignal<string>();
  const [treeEditBusy, setTreeEditBusy] = createSignal(false);

  /** ツリーの行のメニューで項目を選んだ。コピーと cd はすぐ、新規・名前の変更はツリーの中のその場の入力欄、削除は確認の Dialog を出す。 */
  function treeAction(
    target: string,
    id: WorkspaceId,
    row: TreeRow,
    action: TreeMenuAction,
  ) {
    const root = rootOf(target, id);
    if (root === undefined) return;
    switch (action) {
      case "copy-name":
        void copyToClipboard(row.name);
        break;
      case "copy-relative":
        void copyToClipboard(row.path);
        break;
      case "copy-absolute":
        void copyToClipboard(absolutePath(root, row.path));
        break;
      case "cd":
        void sendCd(target, id, absolutePath(root, row.path));
        break;
      case "new-file":
      case "new-dir":
        // メニューはフォルダの行にだけ出す。キー（a・A）はファイルの行でも使え、そのファイルのフォルダに作る（shj のツリーと同じ）
        openTreeEdit({
          kind: action,
          target,
          id,
          path: row.dir ? row.path : parentPath(row.path),
        });
        break;
      case "rename":
        openTreeEdit({ kind: action, target, id, path: row.path });
        break;
      case "delete":
        setTreeDialog({
          kind: action,
          target,
          id,
          path: row.path,
          dir: row.dir,
        });
        break;
    }
  }

  /**
   * ワークスペースの、フォーカスしているターミナルのペインに cd を送る（どのペインかは、workspaceId から serve が決める）。
   * フォルダ（ツリーの根）はそのシェルの cwd から求まるので、シェルが cd すればツリーも切り替わる。
   */
  async function sendCd(target: string, id: WorkspaceId, path: string) {
    const s = sessions()[target];
    if (!s) return;
    setFocusError(null);
    try {
      await s.request("term.cd", { path, workspaceId: id });
    } catch (e) {
      const running =
        e instanceof RpcError &&
        e.code === ErrorCode.Busy &&
        (e.data as { reason?: string } | undefined)?.reason === "running";
      setFocusError({
        title: T("err.cd.send"),
        error: running
          ? T("err.cd.running")
          : e instanceof Error
            ? e.message
            : String(e),
      });
    }
  }

  /** その場の入力欄を開く。新しいものを閉じているフォルダに作るなら、先に開けて、入力欄の行が見えるようにする。 */
  function openTreeEdit(e: TreeEdit) {
    if (e.kind !== "rename" && e.path !== "") {
      const ws = trees.get(e.target)?.get(e.id);
      if (ws && !ws.expanded[e.path]) trees.get(e.target)?.toggle(e.id, e.path);
    }
    setTreeEditError(undefined);
    setTreeEditBusy(false);
    setTreeEdit(e);
  }

  /** その場の入力欄で Enter を押した。断られたら、入力欄の下に理由を出し、入力欄は開けておく。 */
  async function submitTreeEdit(value: string) {
    const d = treeEdit();
    if (!d || treeEditBusy()) return;
    setTreeEditBusy(true);
    setTreeEditError(undefined);
    try {
      await applyTreeEdit(d, value);
      // 待っている間に別の入力欄を開いていたら、そちらは閉じない
      if (treeEdit() === d) setTreeEdit(null);
    } catch (e) {
      if (treeEdit() === d)
        setTreeEditError(e instanceof Error ? e.message : String(e));
    } finally {
      if (treeEdit() === d || treeEdit() === null) setTreeEditBusy(false);
    }
  }

  /** 入力欄の中身で、作る・名前を変える。断られたら例外を投げる。 */
  async function applyTreeEdit(d: TreeEdit, value: string) {
    const s = sessions()[d.target];
    if (!s) return;
    if (d.kind === "rename") {
      const to = renamedPath(d.path, value);
      if (to !== null) {
        await s.request("tree.rename", {
          workspaceId: d.id,
          from: d.path,
          to,
        });
      }
    } else {
      const path = newEntryPath(value, d.kind === "new-file" ? "file" : "dir");
      if (path !== null) {
        const kind = d.kind === "new-file" ? "file" : "dir";
        await s.request("tree.create", { workspaceId: d.id, path, kind });
        // 閉じているフォルダに作ったら開いて、できたものが見えるようにする
        const t = trees.get(d.target);
        const ws = t?.get(d.id);
        const parent = parentPath(path);
        if (parent !== "" && ws && !ws.expanded[parent])
          t?.toggle(d.id, parent);
        // TUI のツリーの a と同じく、作ったファイルはそのまま開く
        if (kind === "file") openFile(d.target, d.id, path);
      }
    }
  }

  /** 削除の確認で「削除する」を押した。断られたら例外を投げる。 */
  async function submitTreeDelete() {
    const d = treeDialog();
    const s = d && sessions()[d.target];
    if (!d || !s) return;
    await s.request("tree.delete", { workspaceId: d.id, path: d.path });
    setTreeDialog(null);
  }

  /** サイドバーが相手にする shj が出しているファイル（ツリーで強調する行）。 */
  function currentOf(target: string, id: WorkspaceId) {
    const f = focus();
    if (f?.target !== target || f.id !== id) return undefined;
    const w = workspaces()[target]?.find((x) => x.id === id);
    return relativeIn(w?.primaryShj?.file, rootOf(target, id));
  }

  /**
   * shj の Space e：shj が出しているファイルの行が見えるように、その上のフォルダを開く。
   * ツリーはその行を選んでいる（aria-selected）ので、キーはそこへ向く。
   */
  function revealCurrent(target: string, id: WorkspaceId) {
    const file = currentOf(target, id);
    const t = trees.get(target);
    if (!file || !t) return;
    for (const dir of ancestorDirs(file))
      if (!t.get(id)?.expanded[dir]) t.toggle(id, dir);
  }

  return {
    /** ツリーの中身が変わった（描き直す） */
    changed: () => setTreeVersion((v) => v + 1),
    /** ツリーの中身が変わるたびに進む数（描き直しを待つ側が読む） */
    treeVersion,
    treeOf,
    /** フォルダの行を開く・閉じる */
    toggle: (target: string, id: WorkspaceId, path: string) =>
      trees.get(target)?.toggle(id, path),
    openFile,
    /** ツリーの右クリックのメニューから開いた削除の確認の Dialog。無ければ null */
    treeDialog,
    closeTreeDialog: () => setTreeDialog(null),
    treeAction,
    /** ツリーの中のその場の入力欄（target・id のツリーのものだけ）。無ければ undefined */
    treeEditOf(target: string, id: WorkspaceId) {
      const e = treeEdit();
      if (!e || e.target !== target || e.id !== id) return undefined;
      return { ...e, error: treeEditError() };
    },
    submitTreeEdit,
    /** その場の入力欄で Esc を押した・フォーカスが外れた（送っている最中はやめない） */
    cancelTreeEdit() {
      if (treeEditBusy()) return;
      setTreeEdit(null);
      setTreeEditError(undefined);
    },
    submitTreeDelete,
    currentOf,
    revealCurrent,
    /** フォーカスしているワークスペースのツリーで覚えているスクロールの位置（覚えていなければ undefined） */
    scrollTop() {
      const f = untrack(focus);
      return f ? trees.get(f.target)?.get(f.id)?.scrollTop : undefined;
    },
    /** フォーカスしているワークスペースのツリーのスクロールの位置を覚える */
    rememberScroll(top: number) {
      const f = focus();
      if (f) trees.get(f.target)?.setScroll(f.id, top);
    },
  };
}
