// タブの行の先頭に出すアイコンと丸を、行（TabItem）から決める。画面の仕組み（Solid）には依存しない。描くのは TabRow.tsx の TabIcon。
import type { Health, TabItem, TabItemKind } from "./rows.ts";

type Machine = NonNullable<TabItem["machine"]>;

/** タブの行の先頭に出すもの。Pane がいくつあっても、アイコンは 1 つ、丸は多くて 1 つ（タブの名前の場所を取らない）。 */
export interface TabMark {
  /** split は、2 つ以上の Pane を並べた Tab */
  icon: TabItemKind | "split";
  /** ページの favicon（あれば icon の代わり） */
  favicon?: string;
  /** アイコンの色（マシンの色）。マシンが無い・違うマシンが混ざるなら undefined（ふつうの灰色） */
  color?: string;
  /** つながっていないマシンがあるときの丸。1 つでも切れていれば down、つなぎ直している途中だけなら pending */
  lost?: { health: Exclude<Health, "up">; machines: Machine[] };
}

/** 行の先頭に出すアイコンと丸。 */
export function tabMark(t: TabItem): TabMark {
  const machines = machinesOf(t);
  const [first] = machines;
  const color = machines.every((m) => m.color === first?.color)
    ? first?.color
    : undefined;
  const lost = machines.filter((m) => m.health !== "up");
  return {
    icon: t.split ? "split" : t.kind,
    ...(!t.split && t.favicon ? { favicon: t.favicon } : {}),
    ...(color ? { color } : {}),
    ...(lost.length > 0
      ? {
          lost: {
            health: lost.some((m) => m.health === "down") ? "down" : "pending",
            machines: lost,
          },
        }
      : {}),
  };
}

/** 行の中身のマシン（同じマシンは 1 つにまとめる。並びの順）。マシンの無い中身（ブラウザのページ）は数えない。 */
function machinesOf(t: TabItem): Machine[] {
  const byName = new Map<string, Machine>();
  for (const { machine: m } of t.members ?? [t])
    if (m && !byName.has(m.name)) byName.set(m.name, m);
  return [...byName.values()];
}
