// `kisui db propose`（#382）の、画面に依存しない決まり：書く先のタブの選び方・聞かずに書いてよいか。
// DOM には触らない（node --test で確かめられる）。頼みを受けて書く流れは proposeController.ts。
import type { DbRef, TabRef } from "#desktop/features/workspaces/model.ts";

/**
 * tabs（ワークスペース 1 つのタブ）の中の、マシン target・接続・変種が同じ DB のタブ。2 つ以上あれば、今出しているタブ
 * （shown がその id）、それも無ければ並びの最初のもの。無ければ undefined。
 */
export function proposeTab(
  tabs: readonly TabRef[],
  shown: string | undefined,
  target: string,
  connection: string,
  variant?: string,
): DbRef | undefined {
  const same = tabs.filter(
    (r): r is DbRef =>
      r.kind === "db" &&
      r.target === target &&
      r.connection === connection &&
      (r.variant ?? "") === (variant ?? ""),
  );
  return same.find((r) => r.id === shown) ?? same[0];
}

/** 入力欄の SQL を、聞かずに sql に替えてよいか：空（空白だけ）か、もう同じ SQL のとき。 */
export function replaceable(current: string, sql: string): boolean {
  return current.trim() === "" || current === sql;
}
