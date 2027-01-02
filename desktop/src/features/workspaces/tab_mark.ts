// タブの行の先頭に出すアイコンと丸を、行（TabItem）から決める。画面の仕組み（Solid）には依存しない。描くのは tab_row.tsx の TabIcon。
import type { TabItem, TabItemKind } from "./rows.ts";
import type { Health } from "./machine_bands.ts";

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
  // 色は 8 つしか無く、マシンが多いと違うマシンが同じ色になるので、色でなくマシンの数で決める
  const color = machines.length === 1 ? machines[0]!.color : undefined;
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const machine = (name: string, color: string, health: Health = "up") => ({
    name,
    color,
    health,
  });
  const LOCAL = machine("Local", "#58a6ff");
  const DEVBOX = machine("devbox", "#d2a8ff");

  const item = (more: Partial<TabItem> = {}): TabItem => ({
    key: "k",
    kind: "term",
    title: "t",
    path: "",
    tip: "",
    incognito: false,
    closable: true,
    ...more,
  });
  const page = item({ kind: "browser", favicon: "data:image/png;base64,AA" });
  const split = (...members: TabItem[]) =>
    item({ kind: members[0]!.kind, split: true, members });

  describe("tabMark", () => {
    it("Pane が 1 つのタブは、種類のアイコン（ページは favicon）と、マシンの色", () => {
      expect(tabMark(item({ machine: LOCAL }))).toStrictEqual({
        icon: "term",
        color: LOCAL.color,
      });
      expect(tabMark(page)).toStrictEqual({
        icon: "browser",
        favicon: page.favicon,
      });
    });

    it("2 つ以上の Pane を並べた Tab は、中身の種類と数によらず、分割のアイコン 1 つ", () => {
      const term = item({ machine: LOCAL });
      // 1 台のマシンのターミナルだけを分けた Tab（中身は 1 つ）
      expect(tabMark(item({ machine: LOCAL, split: true })).icon).toBe("split");
      // 先頭がページでも、favicon は出さない
      expect(tabMark(split(page, term))).toStrictEqual({
        icon: "split",
        color: LOCAL.color,
      });
      expect(tabMark(split(term, page, term, term)).icon).toBe("split");
    });

    it("色は、中身のマシンが全部同じならその色。違うマシンが混ざる・マシンが無いなら付けない", () => {
      const a = item({ machine: LOCAL });
      const b = item({ machine: DEVBOX });
      expect(tabMark(split(a, page, a)).color).toBe(LOCAL.color);
      expect(tabMark(split(a, page, b)).color).toBeUndefined();
      expect(tabMark(split(page, page)).color).toBeUndefined();
      // 色の候補より多いマシンがあると、違うマシンが同じ色になる
      const c = item({ machine: machine("build", LOCAL.color) });
      expect(tabMark(split(a, c)).color).toBeUndefined();
    });

    it("つながっていないマシンがいくつあっても、丸は 1 つ。1 つでも切れていれば down、つなぎ直している途中だけなら pending", () => {
      const up = item({ machine: LOCAL });
      const down = machine("devbox", "#d2a8ff", "down");
      const pending = machine("build", "#7ee787", "pending");
      expect(tabMark(split(up, page)).lost).toBeUndefined();
      expect(tabMark(split(up, item({ machine: pending }))).lost).toStrictEqual(
        {
          health: "pending",
          machines: [pending],
        },
      );
      expect(
        tabMark(
          split(
            item({ machine: pending }),
            item({ machine: down }),
            item({ kind: "db", machine: down }),
          ),
        ).lost,
      ).toStrictEqual({ health: "down", machines: [pending, down] });
    });
  });
}
