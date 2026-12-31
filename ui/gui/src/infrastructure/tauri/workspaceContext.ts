// Workspace context（#607）と Global context（#736）を覚える、Tauri の native 側（native/src/workspace_context.rs）の命令。
// 足す・直す項目を、覚える前に正しい形に直してもらう命令（workspace_context_fix）もここ。
// メモ（#612）を書く・プレビューするのに、手元のマシンのペインで動かすものを聞く命令もここ。

import { invoke } from "@tauri-apps/api/core";

import type { WorkspaceContextOs } from "../../features/workspace-context/store.ts";

/** WorkspaceContextOs（features/workspace-context/store.ts）の本物。 */
export const tauriWorkspaceContext: WorkspaceContextOs = {
  load: () => invoke("workspace_context_load"),
  save: (workspace, items) =>
    invoke("workspace_context_save", { workspace, items }),
  fix: (item) => invoke("workspace_context_fix", { item }),
  memo: (workspace, id, mode) =>
    invoke("workspace_context_memo", { workspace, id, mode }),
};
