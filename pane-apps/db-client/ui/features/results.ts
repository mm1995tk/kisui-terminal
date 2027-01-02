// DB のタブの結果のタブ（#404）の、画面にも Solid にも依存しない部分。
// 結果の場所の上に、結果のタブの列を 1 つ出す。タブ 1 つは、実行した文 1 つとその結果（ページ・並べ替えを含む）を持ち、
// 実行し直しても、ほかのタブの結果は残る。タブは増やせる数に上限があり（MAX_RESULT_TABS）、メモリだけに持つ。
// - ふつうの実行は、出しているタブに上書きする（タブが無ければ足す）。新しいタブに出すのは、そう頼んだ実行だけ。
// - 文を 2 つ以上順に実行したとき（#380）は、1 つ目の文を上の決まりのタブに出し、残りの文はそれぞれ新しいタブに出す。
//   文は、上から 1 つずつ別の db.query で送る（1 つのトランザクションでは包まない）。失敗した・取り消したら、そこで止める。

import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";
import type { QueryFailure } from "./failure.ts";
import type { DbPage } from "./paging.ts";

/** 結果のタブ 1 つ：実行した文 1 つと、その結果。 */
export interface DbResultTab {
  /** タブの名前（開いている間は変わらない。上書きで実行し直しても同じ。Dialog の中で重ならない） */
  id: string;
  /** 実行した文（タブの見出しと、ツールチップ） */
  sql: string;
  /** 見出しに文の先頭の代わりに出す字（木で選んだテーブルの名前。#405）。上書きで実行し直すと外れる */
  label?: string;
  /** 文の結果 */
  result?: DbQueryResult;
  /** result がどの SQL のどのページか（ページ送り。#373）。result があれば入っている */
  page?: DbPage;
  /** 文が失敗した・取り消した理由（あれば result の代わりに出す） */
  failure?: Exclude<QueryFailure, { kind: "password" }>;
}

/** DB のタブ 1 つの、メモリだけに持つ状態。 */
export interface DbRun {
  /** 実行している SQL（db.cancel に渡す名前と、送ったマシンと、どの結果のタブの結果になるか）。パスワードを聞いている間も入っている */
  running?: { queryId: string; target: string; tab: string };
  /** 結果のタブ（左から順） */
  tabs: readonly DbResultTab[];
  /** 結果の場所に出しているタブ（tabs が空のときだけ undefined） */
  active?: string;
  /** 仮のタブ（#405。木でテーブルを選ぶと、その中身が出るタブ。1 つだけ。残るタブに変わると undefined） */
  preview?: string;
}

/** まだ実行していない DB のタブの状態。 */
export const EMPTY_RUN: DbRun = { tabs: [] };

/** 結果のタブの数の上限。超えたら、左から（出しているタブ・実行しているタブは除いて）閉じる。 */
const MAX_RESULT_TABS = 20;

/**
 * 実行の結果を出す先。active：出しているタブに上書きする（無ければ足す）、new：新しいタブを足す、
 * preview：仮のタブに出す（木でテーブルを選んだとき。#405。仮のタブがあれば置き換え、無ければ足して仮のタブにする）。
 */
export type RunInto = "active" | "new" | "preview";

/** 結果の場所に出しているタブ（まだ実行していなければ undefined）。 */
export function activeTab(r: DbRun): DbResultTab | undefined {
  return r.tabs.find((t) => t.id === r.active);
}

/** 結果の場所に出しているタブの文を、今実行しているか。 */
export function activeRunning(r: DbRun): boolean {
  return r.running !== undefined && r.running.tab === r.active;
}

/** 文 1 つを実行し始めるときに決めること。 */
export interface StatementStart {
  sql: string;
  /** 送った db.query の名前と、送ったマシン */
  running: { queryId: string; target: string };
  /** 新しいタブを足すことになったときに付ける名前 */
  newId: string;
  /** 1 つ目の文のタブの見出しに出す字（省くと、文の先頭） */
  label?: string;
  /** 1 つ目の文を出す先（2 つ目からの文は、いつも新しいタブ） */
  into: RunInto;
  /** 2 つ目からの文なら、1 つ前の文を出したタブ（その右隣に足す） */
  prev?: string;
}

/**
 * r で文を実行し始めた状態と、その結果を出すタブ。
 * - 1 つ目の文（prev が無い）で into が active なら、出しているタブを上書きする（前の結果は捨てる。タブが無ければ足す）
 * - 1 つ目の文で into が new なら、出しているタブの右隣に新しいタブを足して、それを出す
 * - 1 つ目の文で into が preview なら、仮のタブ（#405）があれば置き換えて出し、無ければ出しているタブの右隣に足して、
 *   それを仮のタブにする。active で仮のタブを上書きしたときは、仮の印を外す（残るタブに変わる）
 * - 2 つ目からの文は、1 つ前の文のタブの右隣に新しいタブを足す。出しているタブは、実行している文に付いていく。ただし、
 *   順に実行している間に利用者がほかのタブに切り替えていたら、そのまま（1 つ前の文のタブを出しているときだけ付いていく）
 * タブが上限（MAX_RESULT_TABS）を超えたら、左から閉じる（出しているタブ・実行しているタブは残す）。
 */
export function startStatement(
  r: DbRun,
  s: StatementStart,
): { run: DbRun; tab: string } {
  const first = s.prev === undefined;
  const cur = activeTab(r);
  const fresh = (id: string): DbResultTab => ({
    id,
    sql: s.sql,
    ...(first && s.label !== undefined ? { label: s.label } : {}),
  });
  // 1 つ目の文が上書きするタブ：active なら出しているタブ、preview なら仮のタブ。
  // 上書きするタブの仮の印は、preview なら付けたまま、active なら（残るタブに変わるので）外す。
  const over = !first
    ? undefined
    : s.into === "active"
      ? cur
      : s.into === "preview"
        ? r.tabs.find((t) => t.id === r.preview)
        : undefined;
  if (over) {
    const { preview: _, ...rest } = r;
    // preview なら上書き先を仮のタブにする。active なら、上書き先が仮のタブだったときだけ印を外す
    const preview =
      s.into === "preview"
        ? over.id
        : r.preview === over.id
          ? undefined
          : r.preview;
    return {
      run: {
        ...rest,
        tabs: r.tabs.map((t) => (t.id === over.id ? fresh(t.id) : t)),
        active: over.id,
        ...(preview !== undefined ? { preview } : {}),
        running: { ...s.running, tab: over.id },
      },
      tab: over.id,
    };
  }
  const after = first ? r.active : s.prev;
  const at = r.tabs.findIndex((t) => t.id === after);
  const tabs = [...r.tabs];
  tabs.splice(at < 0 ? tabs.length : at + 1, 0, fresh(s.newId));
  const follow = first || cur === undefined || r.active === s.prev;
  const active = follow ? s.newId : r.active;
  const trimmed = trimTabs(tabs, new Set([s.newId, active]));
  const preview = first && s.into === "preview" ? s.newId : r.preview;
  const { preview: _, ...rest } = r;
  return {
    run: {
      ...rest,
      tabs: trimmed,
      active,
      ...(preview !== undefined && trimmed.some((t) => t.id === preview)
        ? { preview }
        : {}),
      running: { ...s.running, tab: s.newId },
    },
    tab: s.newId,
  };
}

/** r のタブ tab を、残るタブにした状態（仮のタブでなければ、そのまま）。並べ替え・ページ送り・ダブルクリックで呼ぶ。 */
export function keepTab(r: DbRun, tab: string): DbRun {
  if (r.preview !== tab) return r;
  const { preview: _, ...rest } = r;
  return rest;
}

/** 文の結果（result と page。失敗なら failure）を出した、タブ t の状態。文と見出しの字は残し、前の結果と失敗は捨てる。 */
export function settleTab(
  t: DbResultTab,
  outcome: Pick<DbResultTab, "result" | "page" | "failure">,
): DbResultTab {
  return {
    id: t.id,
    sql: t.sql,
    ...(t.label !== undefined ? { label: t.label } : {}),
    ...outcome,
  };
}

/** tabs が上限を超えた分を、左から閉じた列（keep のタブは残す）。 */
function trimTabs(
  tabs: readonly DbResultTab[],
  keep: ReadonlySet<string | undefined>,
): readonly DbResultTab[] {
  let over = tabs.length - MAX_RESULT_TABS;
  if (over <= 0) return tabs;
  return tabs.filter((t) => {
    if (over <= 0 || keep.has(t.id)) return true;
    over--;
    return false;
  });
}

/**
 * r のタブ tab の結果を読み直し始めた（ページ送り・並べ替え）状態。前の結果は、新しい結果が来るまで残す。
 * タブが無ければ undefined。
 */
export function restartTab(
  r: DbRun,
  tab: string,
  running: { queryId: string; target: string },
): DbRun | undefined {
  if (!r.tabs.some((t) => t.id === tab)) return undefined;
  return { ...r, running: { ...running, tab } };
}

/** r のタブ tab を f で替えた状態（running は変えない）。タブが無ければ r のまま。 */
export function updateTab(
  r: DbRun,
  tab: string,
  f: (t: DbResultTab) => DbResultTab,
): DbRun {
  if (!r.tabs.some((t) => t.id === tab)) return r;
  return { ...r, tabs: r.tabs.map((t) => (t.id === tab ? f(t) : t)) };
}

/**
 * r のタブ tab を閉じた状態。出しているタブを閉じたら、右隣（無ければ左隣）を出す。実行しているタブを閉じたら、
 * 実行中の印も外す（呼ぶ側が db.cancel を送る）。タブが無ければ r のまま。
 */
export function closeTab(r: DbRun, tab: string): DbRun {
  const at = r.tabs.findIndex((t) => t.id === tab);
  if (at < 0) return r;
  const tabs = r.tabs.filter((t) => t.id !== tab);
  const active =
    r.active === tab ? (tabs[at] ?? tabs[tabs.length - 1])?.id : r.active;
  const { running, active: _, preview, ...rest } = r;
  return {
    ...rest,
    tabs,
    ...(preview !== undefined && preview !== tab ? { preview } : {}),
    ...(active !== undefined ? { active } : {}),
    ...(running && running.tab !== tab ? { running } : {}),
  };
}

/** 出しているタブから step（1 は次、-1 は前）だけ動いた先のタブ。端では動かない（回らない）。タブが無ければ undefined。 */
export function stepTab(r: DbRun, step: 1 | -1): string | undefined {
  const at = r.tabs.findIndex((t) => t.id === r.active);
  if (at < 0) return r.active;
  return r.tabs[Math.min(r.tabs.length - 1, Math.max(0, at + step))]!.id;
}

/** 文 1 つを実行した結果。ok：うまくいった、failed：失敗した・取り消した、gone：タブが閉じた・ほかの実行に替わった。 */
export type StatementOutcome = "ok" | "failed" | "gone";

/**
 * 文 sqls を上から 1 つずつ runOne で実行する（#380）。前の文が終わってから次を送る。
 * - 文が ok でなければ（failed・gone）、そこで止めて、その結果を返す（後の文は送らない）
 * - 後に文が残っていて stopRequested が真なら（取り消しが届く前に文が終わっていた）、"stopped" を返す
 * - 全部 ok なら "done"。最後の文の後では stopRequested を見ない（残りが無いので）
 * runOne の more は、後に文が残っているか。
 */
export async function runInOrder(
  sqls: readonly string[],
  runOne: (
    index: number,
    sql: string,
    more: boolean,
  ) => Promise<StatementOutcome>,
  stopRequested: () => boolean,
): Promise<"done" | "stopped" | "failed" | "gone"> {
  for (let i = 0; i < sqls.length; i++) {
    const more = i < sqls.length - 1;
    const out = await runOne(i, sqls[i]!, more);
    if (out !== "ok") return out;
    if (more && stopRequested()) return "stopped";
  }
  return "done";
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const q = (queryId: string) => ({ queryId, target: "m" });

  /** r のタブの並び：名前を左から、出しているタブは [ ] で囲み、実行しているタブに *、仮のタブに ? を付ける（`a [b*] c?`）。 */
  const look = (r: DbRun) =>
    r.tabs
      .map(({ id }) => {
        const marks = `${r.running?.tab === id ? "*" : ""}${r.preview === id ? "?" : ""}`;
        return id === r.active ? `[${id}${marks}]` : `${id}${marks}`;
      })
      .join(" ");

  /** r で、文 sql を実行し始めた状態。1 つ目の文は into の先、2 つ目からの文は prev（1 つ前の文のタブ）を渡す。 */
  const start = (
    r: DbRun,
    newId: string,
    over: Partial<StatementStart> = {},
  ): DbRun =>
    startStatement(r, {
      sql: `sql of ${newId}`,
      running: q(`q-${newId}`),
      newId,
      into: "active",
      ...over,
    }).run;
  /** 木でテーブル label を選んで、仮のタブに実行し始めた状態。 */
  const pick = (r: DbRun, newId: string, label: string) =>
    start(r, newId, { into: "preview", label });

  /** 結果のあるタブ a・b・c を持ち、b を出している状態。 */
  const three: DbRun = {
    tabs: [
      { id: "a", sql: "select 1" },
      { id: "b", sql: "select 2", page: { sql: "select 2", back: [0] } },
      { id: "c", sql: "select 3" },
    ],
    active: "b",
  };
  /** three に、テーブル users の仮のタブ p を足した状態。 */
  const picked = pick(three, "p", "users");

  describe("startStatement（1 つ目の文）", () => {
    it("タブが無ければ、足して出す", () => {
      expect(
        startStatement(EMPTY_RUN, {
          sql: "select 1",
          running: q("q1"),
          newId: "r1",
          into: "active",
        }),
      ).toStrictEqual({
        run: {
          tabs: [{ id: "r1", sql: "select 1" }],
          active: "r1",
          running: { queryId: "q1", target: "m", tab: "r1" },
        },
        tab: "r1",
      });
    });

    it("ふつうの実行は、出しているタブに上書きする（タブは増えない。前の結果・ページは捨てる）", () => {
      const run = start(three, "r9");
      expect(look(run)).toBe("a [b*] c");
      expect(run.tabs).toStrictEqual([
        three.tabs[0],
        { id: "b", sql: "sql of r9" },
        three.tabs[2],
      ]);
      expect(activeRunning(run)).toBe(true);
    });

    it("新しいタブへの実行は、出しているタブの右隣に足して、それを出す。出していたタブの結果は残る", () => {
      const run = start(three, "r9", { into: "new" });
      expect(look(run)).toBe("a b [r9*] c");
      expect(run.tabs[1]).toBe(three.tabs[1]);
    });
  });

  describe("startStatement（仮のタブ。#405）", () => {
    it("仮のタブが無ければ、出しているタブの右隣に足して、仮のタブにする", () => {
      expect(look(picked)).toBe("a b [p*?] c");
      expect(picked.tabs[2]?.label).toBe("users");
      expect(picked.tabs[1]).toBe(three.tabs[1]);
    });

    it("別のテーブルを選ぶと、同じ仮のタブが置き換わる（出していなくても、出す）", () => {
      const run = pick({ ...picked, active: "a" }, "r9", "orders");
      expect(look(run)).toBe("a b [p*?] c");
      expect(run.tabs[2]).toStrictEqual({
        id: "p",
        sql: "sql of r9",
        label: "orders",
      });
    });

    it("ふつうの実行（入力欄）で仮のタブを上書きすると、残るタブに変わる（見出しの字は外れる）", () => {
      const run = start(picked, "r9");
      expect(look(run)).toBe("a b [p*] c");
      expect(run.tabs[2]).toStrictEqual({ id: "p", sql: "sql of r9" });
    });

    it("仮のタブでないタブへの上書き・新しいタブへの実行は、仮のタブをそのままにする", () => {
      expect(look(start({ ...picked, active: "a" }, "r9"))).toBe("[a*] b p? c");
      const after = start(picked, "r9", { into: "new" });
      expect(look(after)).toBe("a b p? [r9*] c");
      // その新しいタブは仮のタブではないので、次にテーブルを選んでも置き換わらない
      expect(look(pick(after, "r10", "orders"))).toBe("a b [p*?] r9 c");
    });

    it("keepTab は、仮のタブを残るタブに変える（ほかのタブなら何もしない）", () => {
      expect(keepTab(picked, "a")).toBe(picked);
      expect(look(keepTab(picked, "p"))).toBe("a b [p*] c");
    });
  });

  describe("startStatement（2 つ目からの文）", () => {
    it("1 つ前の文のタブの右隣に足し、出しているタブは付いていく", () => {
      const second = start(start(three, "r1"), "r2", { prev: "b" });
      expect(look(second)).toBe("a b [r2*] c");
      expect(look(start(second, "r3", { prev: "r2" }))).toBe("a b r2 [r3*] c");
      // 1 つ目の文は、出していたタブに上書きした
      expect(second.tabs[1]?.sql).toBe("sql of r1");
    });

    it("1 つ目の文を新しいタブに実行しても、文の順に並ぶ", () => {
      const first = start(three, "r1", { into: "new" });
      expect(look(start(first, "r2", { prev: "r1" }))).toBe("a b r1 [r2*] c");
    });

    it("ほかのタブに切り替えていたら、付いていかない", () => {
      const run = start({ ...start(three, "r1"), active: "a" }, "r2", {
        prev: "b",
      });
      expect(look(run)).toBe("[a] b r2* c");
      expect(activeRunning(run)).toBe(false);
    });

    it("1 つ前の文のタブが無くなっていたら、列の後ろに足す", () => {
      expect(look(start(three, "r2", { prev: "gone" }))).toBe("a [b] c r2*");
    });
  });

  describe("startStatement（タブの数の上限）", () => {
    const ids = Array.from({ length: MAX_RESULT_TABS }, (_, i) => `t${i}`);
    const full: DbRun = {
      tabs: ids.map((id) => ({ id, sql: "select 1" })),
      active: "t5",
      preview: "t0",
    };
    const closed = (r: DbRun) =>
      ids.filter((id) => !r.tabs.some((t) => t.id === id));

    it("超えたら、左から閉じる。閉じたのが仮のタブなら、仮の印も外れる", () => {
      const run = start(full, "new", { into: "new" });
      expect(closed(run)).toStrictEqual(["t0"]);
      expect(run.active).toBe("new");
      expect(run.preview).toBeUndefined();
    });

    it("出しているタブは閉じない", () => {
      const run = start({ ...full, active: "t0" }, "new", { prev: "t3" });
      expect(closed(run)).toStrictEqual(["t1"]);
      expect(run.active).toBe("t0");
    });

    it("上書きでは増えないので、閉じない", () => {
      expect(closed(start(full, "new"))).toStrictEqual([]);
    });
  });

  describe("実行したあとのタブ", () => {
    it("settleTab は、結果を入れても見出しの字を残す", () => {
      const t = { id: "r9", sql: "select 1", label: "users" };
      expect(settleTab(t, { failure: { kind: "cancelled" } })).toStrictEqual({
        ...t,
        failure: { kind: "cancelled" },
      });
    });

    it("restartTab（ページ送り・並べ替えの読み直し）は、前の結果を残したまま、実行している印だけ付ける。無いタブなら undefined", () => {
      expect(restartTab(three, "b", q("p"))).toStrictEqual({
        ...three,
        running: { queryId: "p", target: "m", tab: "b" },
      });
      expect(restartTab(three, "x", q("p"))).toBeUndefined();
    });

    it("updateTab は、そのタブだけを替える。無いタブなら、そのまま", () => {
      const fail = (t: DbResultTab): DbResultTab => ({
        ...t,
        failure: { kind: "cancelled" },
      });
      const r = updateTab(three, "b", fail);
      expect(r.tabs[0]).toBe(three.tabs[0]);
      expect(activeTab(r)).toStrictEqual(fail(three.tabs[1]!));
      expect(updateTab(three, "x", fail)).toBe(three);
    });
  });

  describe("closeTab", () => {
    it.each([
      ["出していないタブ", three, "a", "[b] c"],
      ["出しているタブなら、右隣を出す", three, "b", "a [c]"],
      ["右が無ければ左隣", { ...three, active: "c" }, "c", "a [b]"],
      ["実行しているタブなら、その印も外す", picked, "p", "a b [c]"],
      ["実行している・仮のタブでなければ、印は残す", picked, "a", "b [p*?] c"],
      ["無いタブなら、そのまま", three, "x", "a [b] c"],
    ])("%s", (_, run, tab, want) => {
      expect(look(closeTab(run, tab))).toBe(want);
    });

    it("最後のタブを閉じたら、まだ実行していない状態に戻る", () => {
      const r = closeTab({ tabs: [{ id: "a", sql: "s" }], active: "a" }, "a");
      expect(r).toStrictEqual(EMPTY_RUN);
      expect(activeTab(r)).toBeUndefined();
    });
  });

  describe("stepTab", () => {
    it("前・次へ動き、端では動かない", () => {
      expect(stepTab(three, 1)).toBe("c");
      expect(stepTab(three, -1)).toBe("a");
      expect(stepTab({ ...three, active: "c" }, 1)).toBe("c");
      expect(stepTab({ ...three, active: "a" }, -1)).toBe("a");
      expect(stepTab(EMPTY_RUN, 1)).toBeUndefined();
    });
  });

  describe("runInOrder（文を上から順に実行して、止める）", () => {
    it.each<[string, StatementOutcome[], boolean, number, string]>([
      ["全部 ok なら、全部送る", [], false, 3, "done"],
      ["失敗したら、次を送らない", ["ok", "failed"], false, 2, "failed"],
      ["タブが閉じたら止まる", ["gone"], false, 1, "gone"],
      ["取り消していたら、次を送らない", [], true, 1, "stopped"],
    ])("%s", async (_, outcomes, stop, sent, want) => {
      const calls: unknown[][] = [];
      const runOne = async (...args: [number, string, boolean]) => {
        calls.push(args);
        return outcomes[args[0]] ?? "ok";
      };
      const sqls = ["select 1", "select 2", "select 3"];
      expect(await runInOrder(sqls, runOne, () => stop)).toBe(want);
      expect(calls).toStrictEqual(
        [
          [0, "select 1", true],
          [1, "select 2", true],
          [2, "select 3", false],
        ].slice(0, sent),
      );
    });

    it("最後の文の後では、取り消しを見ない", async () => {
      const run = runInOrder(
        ["select 1"],
        async () => "ok",
        () => true,
      );
      expect(await run).toBe("done");
    });
  });
}
