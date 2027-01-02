// ペインの中のコマンド（`kisui tab`・`kisui workspace`・`kisui pane`・`kisui browser` など）が指せるタブと、届く範囲の決まり。
//
// どのマシンのタブに届くかは、頼みを送ってきた serve のマシンで決める（sessions/machines.ts の windowReachAllowed）。ブラウザのタブと
// DB のタブは、手元の PC のタブとして扱う。画面にも Tauri にも触らない。

import { T } from "../../../i18n/index.ts";
import { WindowCommandError } from "../../commands/window_run.ts";
import { type Machine } from "../../sessions/machines.ts";
import { windowReachAllowed } from "../../sessions/machine_reach.ts";
import { LOCAL } from "../../sessions/native.ts";
import { refKey, type Gws, type GwsState, type TabRef } from "../model.ts";
import type { Row } from "../rows.ts";

/** 指せる Tab 1 つ（Sidebar に出ている Tab）。 */
export interface TabEntry {
  /** CLI で指す id。Terminal tab は Machine のワークスペースの id、ほかの Tab はその Tab の id */
  id: string;
  /** Sidebar に出ている名前 */
  name: string;
  /** Tab が入っている Workspace */
  gws: Gws;
  /** Tab の Machine（ssh の行き先。手元の PC は LOCAL）。ほかの Tab は LOCAL */
  target: string;
  ref: TabRef;
  /** その Workspace が今表示している Tab か */
  shown: boolean;
  /** 人のキーが今この Tab に向いているか（今いる Workspace が表示している Tab） */
  focused: boolean;
}

/** Sidebar の行 rows から、指せる Tab を並びの順に作る（Sidebar に出ていない Workspace と Tab は入らない）。 */
export function tabEntries(s: GwsState, rows: readonly Row[]): TabEntry[] {
  const out: TabEntry[] = [];
  for (const row of rows) {
    const g = s.list.find((x) => x.id === row.gws);
    if (!g) continue;
    // 種類の違う Pane を並べた Tab は、中身を 1 つずつの Tab として指す
    for (const item of row.tabs.items.flatMap((i) => i.members ?? i)) {
      const ref = g.tabs.find((r) => refKey(r) === item.key);
      if (!ref) continue;
      out.push({
        id: ref.kind === "term" ? ref.ws : ref.id,
        name: item.title,
        gws: g,
        target: ref.kind === "term" ? ref.target : LOCAL,
        ref,
        shown: row.tabs.active === item.key,
        focused: row.tabs.focused && row.tabs.active === item.key,
      });
    }
  }
  return out;
}

/**
 * 引数 tab（id か名前。前後の空白は落とす）が指す Tab を、届く Tab の並び list から探す。先に id で探し、無ければ名前で探す。
 * 1 つに決まればそれ。2 つ以上なら、それら（呼ぶ側が、id を並べて断る）。無ければ空。
 */
export function findTabs(list: readonly TabEntry[], tab: string): TabEntry[] {
  const t = tab.trim();
  if (t === "") return [];
  const byId = list.filter((e) => e.id === t);
  return byId.length > 0 ? byId : list.filter((e) => e.name === t);
}

/** 人のキーが今、Machine from の Terminal tab に向いているか（リモートの Machine の Pane が、キーの行き先を変えてよいかの決まり。`kisui workspace` も使う）。 */
function keysOnMachine(entries: readonly TabEntry[], from: string): boolean {
  const now = entries.find((e) => e.focused);
  return now?.ref.kind === "term" && now.target === from;
}

/**
 * Machine from の Pane が、人のキーの行き先を変えてよいか（キーの行き先を変える頼み全部の決まり。`kisui tab`・`kisui workspace`・
 * `kisui pane` が使う）。手元の PC の Pane と、Window の前の人が時間を決めて許している Machine（granted。pane_grant.ts）の Pane は、
 * いつでもよい。ほかのリモートの Machine の Pane は、キーが今その Machine の Terminal tab に向いているときだけ。
 * 行き先の Machine dest が決まっているときは、それも from のときだけ（キーの行き先が同じ Machine の中でしか変わらないので、手元の PC や
 * ほかの Machine で打っているキーを、その Machine に向けさせない）。dest を省くと、行き先は確かめない。
 */
export function keysMayMove(
  entries: readonly TabEntry[],
  from: string,
  granted: boolean,
  dest?: string,
): boolean {
  if (from === LOCAL || granted) return true;
  return keysOnMachine(entries, from) && (dest === undefined || dest === from);
}

/**
 * Machine from（手元の PC は LOCAL）の Pane から届く Tab（Sidebar の並びの順）。届く範囲の決まりは windowReachAllowed
 * （granted は、Window の前の人が from を、時間を決めて許しているか）。`kisui tab`・`kisui browser` が使う（片方だけ直す事故を防ぐ）。
 */
export function reachableTabs(
  machines: Machine[],
  gws: GwsState,
  rows: readonly Row[],
  from: string,
  granted: boolean,
): TabEntry[] {
  return tabEntries(gws, rows).filter((e) =>
    windowReachAllowed(machines, from, e.target, granted),
  );
}

/**
 * 届く Tab の並び reach から、引数 tab（id か名前）が指す 1 つを決める。無い・届かない・2 つ以上に当たるときは、#511 の文で断る
 * （届かない Tab があるかは教えない。labelOf は Machine の表示名）。
 */
export function pickTab(
  reach: readonly TabEntry[],
  arg: string,
  from: string,
  labelOf: (target: string) => string,
): TabEntry {
  const tab = arg.trim();
  const found = findTabs(reach, tab);
  if (found.length === 1) return found[0];
  if (found.length > 1)
    throw new WindowCommandError(
      T("tabCli.err.ambiguous", {
        tab,
        count: found.length,
        ids: found.map((e) => e.id).join(", "),
      }),
    );
  throw new WindowCommandError(
    from === LOCAL
      ? T("tabCli.err.noTab", { tab })
      : T("tabCli.err.noTabReach", { tab, from: labelOf(from) }),
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { labelOf, machines, rowsWith, state } =
    await import("../../../../tests/support/window_commands.ts");

  const rows = rowsWith();
  const all = tabEntries(state, rows);
  const ids = (list: readonly TabEntry[]) => list.map((e) => e.id);

  describe("指せるタブ", () => {
    it("サイドバーの行から、id・名前・マシンを並びの順に作る（ブラウザのタブと DB のタブは手元の PC のもの）", () => {
      expect(
        all.map((e) => [e.id, e.name, e.target, e.shown, e.focused]),
      ).toStrictEqual([
        ["wlocal", "repo", LOCAL, true, true],
        ["wdev", "repo", "dev-vm", false, false],
        ["tpage", "Docs", LOCAL, false, false],
        ["wbuild", "ci", "build", true, false],
        ["dbmain", "main", LOCAL, false, false],
        ["wdev2", "logs", "dev-vm", true, false],
      ]);
      // サイドバーに出ていないワークスペースのタブは指せない
      expect(ids(tabEntries(state, rows.slice(2)))).toStrictEqual(["wdev2"]);
    });

    it("種類の違う Pane を並べた Tab は、中身を 1 つずつのタブとして指す", () => {
      const [first, ...rest] = rows;
      const { items } = first.tabs;
      const joined: Row = {
        ...first,
        tabs: {
          ...first.tabs,
          items: [{ ...items[0], members: items.slice(0, 2) }, items[2]],
        },
      };
      expect(tabEntries(state, [joined, ...rest])).toStrictEqual(all);
    });

    it("id で探し、無ければ名前で探す。同じ名前が 2 つあれば、どちらも返す", () => {
      expect(ids(findTabs(all, " wdev "))).toStrictEqual(["wdev"]);
      expect(ids(findTabs(all, "ci"))).toStrictEqual(["wbuild"]);
      expect(ids(findTabs(all, "repo"))).toStrictEqual(["wlocal", "wdev"]);
      expect(findTabs(all, "nope")).toStrictEqual([]);
      expect(findTabs(all, "")).toStrictEqual([]);
    });
  });

  describe("届くタブ", () => {
    it.each<[string, boolean, string[]]>([
      [LOCAL, false, ids(all)],
      // dev は build を許している。build は何も許していない
      ["dev-vm", false, ["wdev", "wbuild", "wdev2"]],
      ["build", false, ["wbuild"]],
      // 手元の PC のタブは、Window の前の人が許している間だけ
      ["build", true, ["wlocal", "tpage", "wbuild", "dbmain"]],
    ])("%s のペインから（許している間か：%s）", (from, granted, want) => {
      expect(
        ids(reachableTabs(machines, state, rows, from, granted)),
      ).toStrictEqual(want);
    });

    it("1 つに決まらなければ断る。リモートのマシンには、届かないタブがあるかを教えない", () => {
      const pick = (arg: string, from: string) =>
        pickTab(
          reachableTabs(machines, state, rows, from, false),
          arg,
          from,
          labelOf,
        );
      expect(pick(" ci ", LOCAL).id).toBe("wbuild");
      expect(() => pick("repo", LOCAL)).toThrow(
        T("tabCli.err.ambiguous", {
          tab: "repo",
          count: 2,
          ids: "wlocal, wdev",
        }),
      );
      expect(() => pick("nope", LOCAL)).toThrow(
        T("tabCli.err.noTab", { tab: "nope" }),
      );
      for (const tab of ["tpage", "nope"])
        expect(() => pick(tab, "dev-vm")).toThrow(
          T("tabCli.err.noTabReach", { tab, from: "dev-vm" }),
        );
    });
  });

  describe("人のキーの行き先を変えてよいか（keysMayMove）", () => {
    /** キーが今向いているタブ・許している間か・行き先のマシン → dev のペインが、行き先を変えてよいか */
    it.each<[string, boolean, string | undefined, boolean]>([
      [`${LOCAL}:wlocal`, false, undefined, false],
      ["build:wbuild", false, undefined, false],
      ["page:tpage", false, undefined, false],
      ["dev-vm:wdev", false, undefined, true],
      ["dev-vm:wdev", false, "dev-vm", true],
      ["dev-vm:wdev", false, LOCAL, false],
      ["dev-vm:wdev", false, "build", false],
      [`${LOCAL}:wlocal`, true, LOCAL, true],
    ])(
      "リモートのマシンは、キーが自分のターミナルのタブに向いていて、行き先も自分のときか、許している間だけ（%s・%s・%s）",
      (keysOn, granted, dest, want) => {
        const entries = tabEntries(state, rowsWith(keysOn));
        expect(keysMayMove(entries, "dev-vm", granted, dest)).toBe(want);
      },
    );

    it("手元の PC のペインは、いつでもよい", () => {
      const entries = tabEntries(state, rowsWith("build:wbuild"));
      expect(keysMayMove(entries, LOCAL, false, "dev-vm")).toBe(true);
    });
  });
}
