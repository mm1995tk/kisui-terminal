// Workspace context を覚える native 側（workspace_context.rs）の代わり。
import type { ContextItem } from "#desktop/features/workspace_context/items.ts";
import type { WorkspaceContextOs } from "#desktop/features/workspace_context/store.ts";

/**
 * saved は、ファイルに覚えたもの（ワークスペースの id → 項目）。足す・消すたびに書き換わる。
 * 項目は、題の空白だけをそろえ、制御文字のある題を断る（本物の決まりは context_rule.rs。ほかは、画面の側の確かめに任せる）。
 */
export function fakeContextOs(saved: Record<string, ContextItem[]> = {}) {
  const os: WorkspaceContextOs = {
    load: async () => ({ workspaces: structuredClone(saved) }),
    save: async (workspace, items) => {
      if (items.length > 0) saved[workspace] = [...items];
      else delete saved[workspace];
    },
    fix: async (item) => {
      const title = item.title.trim().replace(/ +/g, " ");
      return /\p{Cc}/u.test(title)
        ? { field: "title", problem: "chars" }
        : { item: { ...item, title } };
    },
    memo: async () => ({ kind: "text", text: "" }),
  };
  return { os, saved };
}

/** f を、release を呼ぶまで始めない（遅い native 側） */
export function held<A extends unknown[], R>(f: (...args: A) => Promise<R>) {
  const waiting: (() => void)[] = [];
  return {
    call: (...args: A): Promise<R> =>
      new Promise((resolve, reject) =>
        waiting.push(() => void f(...args).then(resolve, reject)),
      ),
    release: () => waiting.splice(0).forEach((go) => go()),
  };
}

/** 待っている処理（native 側への頼みと返事）が進むまで待つ */
export const settle = () => new Promise<void>((r) => setTimeout(r, 0));

export const url = (url: string, title = ""): ContextItem => ({
  kind: "url",
  url,
  title,
});
export const dir = (
  machine: string,
  path: string,
  title = "",
): ContextItem => ({ kind: "path", machine, path, title });
export const memo = (
  title = "",
  id = "m0123456789abcdef",
): Extract<ContextItem, { kind: "memo" }> => ({ kind: "memo", id, title });
