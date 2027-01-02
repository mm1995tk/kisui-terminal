// App に渡す、ワークスペースのコンテキスト（docs/design/panes.md の「ワークスペースのコンテキスト」）。
// App は読むだけ。足すのは、人の操作（リーダーの `R`・`r`）と、人が毎回許す `kisui workspace context add` だけ。
import type { Accessor } from "solid-js";

import type { Sessions } from "../sessions/controller.ts";
import {
  cliNameOf,
  contextInfos,
  type ContextInfo,
} from "../workspace-context/info.ts";
import { GLOBAL, type ContextItem } from "../workspace-context/items.ts";
import { gwsOfTab, type GwsState } from "../workspaces/model.ts";
import { displayName } from "../workspaces/names.ts";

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
  /** 覚えている項目（workspace-context/saved.ts の itemsNow） */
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

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;
  const { addPage } = await import("../workspaces/membership.ts");
  const { addEmptyWorkspace, dbKey, EMPTY_GWS } =
    await import("../workspaces/model.ts");

  const URL_ITEM: ContextItem = {
    kind: "url",
    url: "https://example.com/spec",
    title: "Spec",
  };
  const PATH_ITEM: ContextItem = {
    kind: "path",
    machine: "dev",
    path: "/work",
    title: "",
  };
  const MEMO: ContextItem = { kind: "memo", id: "m1", title: "secret memo" };
  const OTHER: ContextItem = {
    kind: "url",
    url: "https://example.com/other",
    title: "",
  };

  function gws(): GwsState {
    let s = addEmptyWorkspace(EMPTY_GWS, "main", "g1");
    s = addEmptyWorkspace(s, "side", "g2");
    return addPage(s, "g1", {
      kind: "db",
      id: "d1",
      target: "dev",
      connection: "shop",
    });
  }

  test("App は、自分のいるワークスペースのコンテキストと Global context を読める。メモと、ほかのワークスペースのものは入らない", () => {
    const items: Record<string, ContextItem[]> = {
      g1: [URL_ITEM, MEMO, PATH_ITEM],
      g2: [OTHER],
      [GLOBAL]: [OTHER],
    };
    const contextOf = createAppContexts({
      sessions: { machines: () => [{ target: "dev", label: "Dev VM" }] },
      gws,
      itemsNow: (gid) => items[gid] ?? [],
    });
    const c = contextOf(dbKey("d1"));
    expect(c.workspace).toBe("main");
    expect(
      c.items.map((i) => (i.kind === "url" ? i.url : i.path)),
    ).toStrictEqual(["https://example.com/spec", "/work"]);
    expect(c.global.map((i) => i.kind === "url" && i.url)).toStrictEqual([
      "https://example.com/other",
    ]);
  });

  test("どのワークスペースにも無い中身には、何も渡さない", () => {
    const contextOf = createAppContexts({
      sessions: { machines: () => [] },
      gws,
      itemsNow: () => [URL_ITEM],
    });
    expect(contextOf(dbKey("gone"))).toBe(NO_CONTEXT);
  });
}
