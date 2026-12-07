// Workspace context（#607）を覚える、Tauri の殻（src-tauri/src/workspace_context.rs）の命令。

import { invoke } from "@tauri-apps/api/core";

import type { WorkspaceContextOs } from "../../features/workspace-context/store.ts";

/** WorkspaceContextOs（features/workspace-context/store.ts）の本物。 */
export const tauriWorkspaceContext: WorkspaceContextOs = {
  load: () => invoke("workspace_context_load"),
  save: (workspace, items) =>
    invoke("workspace_context_save", { workspace, items }),
};
