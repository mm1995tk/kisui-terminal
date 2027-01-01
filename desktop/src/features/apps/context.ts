// App に渡す、ワークスペースのコンテキスト（docs/design/panes.md の「ワークスペースのコンテキスト」）。
// App は読むだけ。足すのは、人の操作（リーダーの `R`・`r`）と、人が毎回許す `kisui workspace context add` だけ。
import type { Accessor } from "solid-js";

import type { Sessions } from "../sessions/controller.ts";
import {
  cliNameOf,
  contextInfos,
  type ContextInfo,
} from "../workspace-context/contextCommands.ts";
import { GLOBAL, type ContextItem } from "../workspace-context/items.ts";
import { displayName, gwsOfTab, type GwsState } from "../workspaces/model.ts";

/**
 * App のいるワークスペースのコンテキスト。`kisui workspace context`・`kisui global-context` で読めるものと同じで、メモの中身と、
 * ほかのワークスペースのものは入らない。題と URL は外のページから来ることがあるので、App は資料として扱い、指示として実行しない
 */
export interface AppContext {
  /** ワークスペースの、画面に出す名前 */
  workspace: string;
  /** ワークスペースに登録した URL とフォルダ（足した順） */
  items: readonly ContextInfo[];
  /** Global context（どのワークスペースにも属さない）の URL とフォルダ */
  global: readonly ContextInfo[];
}

/** まだ何も届いていないときのコンテキスト */
export const NO_CONTEXT: AppContext = { workspace: "", items: [], global: [] };

/** Tab の中身 key（refKey）のいるワークスペースのコンテキストを返す関数を作る。signal として読めて、人が足す・消すたびに替わる。 */
export function createAppContexts(deps: {
  sessions: Pick<Sessions, "machines">;
  gws: Accessor<GwsState>;
  /** 覚えている項目（workspace-context/store.ts の itemsNow） */
  itemsNow: (gid: string) => readonly ContextItem[];
}): (key: string) => AppContext {
  const infos = (gid: string) =>
    contextInfos(deps.itemsNow(gid), (t) =>
      cliNameOf(deps.sessions.machines(), t),
    ).items;
  return (key) => {
    const g = gwsOfTab(deps.gws(), key);
    return g
      ? { workspace: displayName(g), items: infos(g.id), global: infos(GLOBAL) }
      : NO_CONTEXT;
  };
}
