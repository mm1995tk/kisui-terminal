// GUI のワークスペースの名前を変える操作（サイドバーの帯の入力欄と、Workspace switcher の入力欄）。名前は GUI の記録にある。
// 中のタブの名前は tabs/renaming.ts。
// 画面にも Tauri にも触らない。
import { createSignal, untrack } from "solid-js";

import { rename as renameGws, type GwsState } from "./model.ts";
import { autoName, gwsNameErrorText } from "./names.ts";

/** ワークスペースの名前を変える操作を作る。 */
export function createWorkspaceRenaming(deps: {
  gws: () => GwsState;
  setGws: (next: (g: GwsState) => GwsState) => void;
  focusTerminal: () => void;
  /** 閉じているサイドバーを開ける（帯の中の入力欄を出す前） */
  revealSidebar: () => void;
}) {
  const { gws, setGws, focusTerminal } = deps;

  // 名前をその場で変えている帯の GUI のワークスペース（current はつけている名前、auto は空にしたときの名前）、変えられなかった理由
  const [renamingWs, setRenamingWs] = createSignal<{
    gws: string;
    current: string;
    auto: string;
  } | null>(null);
  const [wsRenameError, setWsRenameError] = createSignal<string | undefined>();

  /** 帯の名前をその場で変える入力欄を開く（帯の鉛筆・メニュー、リーダーの w の Workspace switcher の r は行の中で変える。workspace.rename）。gid は GUI のワークスペースの id。 */
  function openWorkspaceRename(gid: string) {
    const g = gws().list.find((x) => x.id === gid);
    if (!g) return;
    // 閉じているサイドバーの中には入力欄が見えず、フォーカスも取れないので、先に開ける
    deps.revealSidebar();
    setWsRenameError(undefined);
    setRenamingWs({ gws: g.id, current: g.name, auto: autoName(g.num) });
  }

  /** ワークスペースの名前を決める（空なら、つけた名前を外して番号の名前に戻る）。名前の決まりに合わなければ、断る理由を返す（サイドバーの帯と Workspace switcher の共通の部分）。 */
  function renameWorkspace(gid: string, name: string): string | undefined {
    const bad = gwsNameErrorText(name);
    if (bad) return bad;
    setGws((g) => renameGws(g, gid, name));
    return undefined;
  }

  /** 入力欄の Enter。断られたら入力欄の下に理由を出し、入力欄は開けておく。 */
  function submitWorkspaceRename(name: string) {
    const r = renamingWs();
    if (!r) return;
    const bad = renameWorkspace(r.gws, name);
    if (bad) {
      setWsRenameError(bad);
      return;
    }
    setRenamingWs(null);
    focusTerminal();
  }

  /** 入力欄の Esc（byKey）・フォーカスが外れたとき。Esc のときだけ、キーをターミナルに戻す。 */
  function cancelWorkspaceRename(byKey?: boolean) {
    if (!renamingWs()) return;
    setRenamingWs(null);
    if (byKey) focusTerminal();
  }

  return {
    /** 名前をその場で変えている帯のワークスペース（無ければ null） */
    renamingWs,
    wsRenameError,
    openWorkspaceRename,
    renameWorkspace,
    /** Workspace switcher の行で名前を変え始めるときの、今の名前と、空にしたときの名前 */
    renameInit(gid: string) {
      const g = untrack(gws).list.find((x) => x.id === gid);
      return g ? { current: g.name, auto: autoName(g.num) } : undefined;
    },
    submitWorkspaceRename,
    cancelWorkspaceRename,
  };
}
