import { describe, expect, it } from "vitest";

import {
  activeRunning,
  activeTab,
  closeTab,
  EMPTY_RUN,
  keepTab,
  MAX_RESULT_TABS,
  restartTab,
  resultTabLabel,
  runInOrder,
  settleTab,
  startStatement,
  stepTab,
  updateTab,
  type DbRun,
  type RunInto,
  type StatementOutcome,
} from "./results.ts";

const q = (queryId: string) => ({ queryId, target: "m" });
const ids = (r: DbRun) => r.tabs.map((t) => t.id);

/** r で、1 つ目の文 sql を into の先に実行し始める（新しいタブの名前は newId）。 */
function first(r: DbRun, newId: string, sql: string, into: RunInto = "active") {
  return startStatement(r, { sql, running: q(`q-${newId}`), newId, into });
}
/** r で、2 つ目からの文 sql を実行し始める（1 つ前の文のタブは prev）。 */
function next(r: DbRun, newId: string, sql: string, prev: string) {
  return startStatement(r, {
    sql,
    running: q(`q-${newId}`),
    newId,
    into: "active",
    prev,
  });
}
/** 結果のあるタブ a・b・c を持ち、b を出している状態。 */
const three: DbRun = {
  tabs: [
    { id: "a", sql: "select 1" },
    { id: "b", sql: "select 2", page: { sql: "select 2", back: [0] } },
    { id: "c", sql: "select 3" },
  ],
  active: "b",
};

describe("startStatement（1 つ目の文）", () => {
  it("タブが無ければ、足して出す", () => {
    const { run, tab } = first(EMPTY_RUN, "r1", "select 1");
    expect(tab).toBe("r1");
    expect(run.tabs).toStrictEqual([{ id: "r1", sql: "select 1" }]);
    expect(run.active).toBe("r1");
    expect(run.running).toStrictEqual({
      queryId: "q-r1",
      target: "m",
      tab: "r1",
    });
    expect(activeRunning(run)).toBe(true);
  });

  it("ふつうの実行は、出しているタブに上書きする（タブは増えない。前の結果・ページは捨てる）", () => {
    const { run, tab } = first(three, "r9", "select 2 where id = 3");
    expect(tab).toBe("b");
    expect(ids(run)).toStrictEqual(["a", "b", "c"]);
    expect(run.tabs[1]).toStrictEqual({
      id: "b",
      sql: "select 2 where id = 3",
    });
    expect(run.active).toBe("b");
    expect(run.running?.tab).toBe("b");
    // ほかのタブはそのまま
    expect(run.tabs[0]).toBe(three.tabs[0]);
    expect(run.tabs[2]).toBe(three.tabs[2]);
  });

  it("新しいタブへの実行は、出しているタブの右隣に足して、それを出す", () => {
    const { run, tab } = first(three, "r9", "select 9", "new");
    expect(tab).toBe("r9");
    expect(ids(run)).toStrictEqual(["a", "b", "r9", "c"]);
    expect(run.active).toBe("r9");
    expect(run.running?.tab).toBe("r9");
    // 出していたタブの結果・ページは残る
    expect(run.tabs[1]).toBe(three.tabs[1]);
  });
});

describe("startStatement（仮のタブ。#405）", () => {
  /** テーブルを選んで、仮のタブに実行し始める */
  const pick = (r: DbRun, newId: string, label: string) =>
    startStatement(r, {
      sql: `select * from ${label}`,
      running: q(`q-${newId}`),
      newId,
      into: "preview",
      label,
    });

  it("仮のタブが無ければ、出しているタブの右隣に足して、仮のタブにする", () => {
    const { run, tab } = pick(three, "r9", "users");
    expect(tab).toBe("r9");
    expect(ids(run)).toStrictEqual(["a", "b", "r9", "c"]);
    expect(run.active).toBe("r9");
    expect(run.preview).toBe("r9");
    expect(run.tabs[2]?.label).toBe("users");
    // 出していたタブはそのまま
    expect(run.tabs[1]).toBe(three.tabs[1]);
  });

  it("別のテーブルを選ぶと、同じ仮のタブが置き換わる（出していなくても、出す）", () => {
    const one = pick(three, "r9", "users").run;
    const away = { ...one, active: "a" };
    const { run, tab } = pick(away, "r10", "orders");
    expect(tab).toBe("r9");
    expect(ids(run)).toStrictEqual(["a", "b", "r9", "c"]);
    expect(run.active).toBe("r9");
    expect(run.preview).toBe("r9");
    expect(run.tabs[2]).toStrictEqual({
      id: "r9",
      sql: "select * from orders",
      label: "orders",
    });
  });

  it("ふつうの実行（入力欄）で仮のタブを上書きすると、残るタブに変わる（見出しの字は外れる）", () => {
    const one = pick(three, "r9", "users").run;
    const { run, tab } = first(one, "r10", "select 1 from users");
    expect(tab).toBe("r9");
    expect(run.preview).toBeUndefined();
    expect(run.tabs[2]).toStrictEqual({ id: "r9", sql: "select 1 from users" });
  });

  it("仮のタブでないタブへの上書き・新しいタブへの実行は、仮のタブをそのままにする", () => {
    const one = pick(three, "r9", "users").run;
    expect(first({ ...one, active: "a" }, "r10", "select 1").run.preview).toBe(
      "r9",
    );
    expect(first(one, "r10", "select 1", "new").run.preview).toBe("r9");
    // その新しいタブは仮のタブではないので、次にテーブルを選んでも置き換わらない
    const after = first(one, "r10", "select 1", "new").run;
    expect(pick(after, "r11", "orders").tab).toBe("r9");
  });

  it("上限で仮のタブが閉じたら、仮の印も外れる", () => {
    const full: DbRun = {
      tabs: Array.from({ length: MAX_RESULT_TABS }, (_, i) => ({
        id: `t${i}`,
        sql: "select 1",
      })),
      active: `t${MAX_RESULT_TABS - 1}`,
      preview: "t0",
    };
    const { run } = first(full, "r99", "select 2", "new");
    expect(run.tabs.some((t) => t.id === "t0")).toBe(false);
    expect(run.preview).toBeUndefined();
  });

  it("keepTab は、仮のタブを残るタブに変える（ほかのタブなら何もしない）", () => {
    const one = pick(three, "r9", "users").run;
    expect(keepTab(one, "a")).toBe(one);
    expect(keepTab(one, "r9").preview).toBeUndefined();
    expect(keepTab(three, "a")).toBe(three);
  });

  it("仮のタブを閉じたら、仮の印も外れる。ほかのタブを閉じても残る", () => {
    const one = pick(three, "r9", "users").run;
    expect(closeTab(one, "r9").preview).toBeUndefined();
    expect(closeTab(one, "a").preview).toBe("r9");
  });

  it("settleTab は、結果を入れても見出しの字を残す", () => {
    const t = { id: "r9", sql: "select 1", label: "users" };
    expect(settleTab(t, { failure: { kind: "cancelled" } })).toStrictEqual({
      ...t,
      failure: { kind: "cancelled" },
    });
  });
});

describe("startStatement（2 つ目からの文）", () => {
  it("1 つ前の文のタブの右隣に足し、出しているタブは付いていく", () => {
    const a = first(three, "r1", "s1");
    const b = next(a.run, "r2", "s2", a.tab);
    const c = next(b.run, "r3", "s3", b.tab);
    expect(ids(c.run)).toStrictEqual(["a", "b", "r2", "r3", "c"]);
    expect(c.run.active).toBe("r3");
    expect(c.run.running?.tab).toBe("r3");
    // 1 つ目の文は、出していたタブに上書きした
    expect(c.run.tabs[1]?.sql).toBe("s1");
  });

  it("新しいタブへの実行でも、文の順に並ぶ", () => {
    const a = first(three, "r1", "s1", "new");
    const b = next(a.run, "r2", "s2", a.tab);
    expect(ids(b.run)).toStrictEqual(["a", "b", "r1", "r2", "c"]);
    expect(b.run.tabs[1]).toBe(three.tabs[1]);
  });

  it("ほかのタブに切り替えていたら、付いていかない", () => {
    const a = first(three, "r1", "s1");
    const b = next({ ...a.run, active: "a" }, "r2", "s2", a.tab);
    expect(b.run.active).toBe("a");
    expect(activeRunning(b.run)).toBe(false);
    expect(b.run.running?.tab).toBe("r2");
  });

  it("1 つ前の文のタブが無くなっていたら、列の後ろに足す", () => {
    const b = next(three, "r2", "s2", "gone");
    expect(ids(b.run)).toStrictEqual(["a", "b", "c", "r2"]);
    expect(b.run.active).toBe("b");
  });
});

describe("startStatement（タブの数の上限）", () => {
  const full: DbRun = {
    tabs: Array.from({ length: MAX_RESULT_TABS }, (_, i) => ({
      id: `t${i}`,
      sql: `select ${i}`,
    })),
    active: "t5",
  };

  it("上限を超えたら、左から閉じる", () => {
    const { run } = first(full, "new", "select 99", "new");
    expect(run.tabs.length).toBe(MAX_RESULT_TABS);
    expect(run.tabs[0]?.id).toBe("t1");
    expect(run.active).toBe("new");
  });

  it("出しているタブと、足したタブは閉じない", () => {
    // 2 つ目の文を、出しているタブ（左端）とは別のタブの隣に足す
    const { run } = next({ ...full, active: "t0" }, "new", "s", "t3");
    expect(run.tabs.length).toBe(MAX_RESULT_TABS);
    expect(ids(run).slice(0, 4)).toStrictEqual(["t0", "t2", "t3", "new"]);
    expect(run.active).toBe("t0");
  });

  it("上書きでは増えないので、閉じない", () => {
    const { run } = first(full, "new", "select 99");
    expect(ids(run)).toStrictEqual(ids(full));
  });
});

describe("restartTab（ページ送り・並べ替えの読み直し）", () => {
  it("前の結果を残したまま、実行している印だけ付ける", () => {
    const r = restartTab(three, "b", q("p"));
    expect(r?.tabs).toStrictEqual(three.tabs);
    expect(r?.active).toBe("b");
    expect(r?.running).toStrictEqual({ queryId: "p", target: "m", tab: "b" });
  });
  it("無いタブなら undefined", () => {
    expect(restartTab(three, "x", q("p"))).toBeUndefined();
  });
});

describe("updateTab", () => {
  it("そのタブだけを替える", () => {
    const r = updateTab(three, "b", (t) => ({
      ...t,
      failure: { kind: "cancelled" },
    }));
    expect(r.tabs[0]).toBe(three.tabs[0]);
    expect(activeTab(r)?.failure?.kind).toBe("cancelled");
    // ページ（と並べ替え）は、タブごとに残る
    expect(activeTab(r)?.page).toStrictEqual({ sql: "select 2", back: [0] });
  });
  it("無いタブなら、そのまま", () => {
    expect(updateTab(three, "x", (t) => t)).toBe(three);
  });
});

describe("closeTab", () => {
  it("出していないタブを閉じても、出しているタブは変わらない", () => {
    const r = closeTab(three, "a");
    expect(ids(r)).toStrictEqual(["b", "c"]);
    expect(r.active).toBe("b");
  });
  it("出しているタブを閉じたら、右隣を出す。右が無ければ左隣", () => {
    const r = closeTab(three, "b");
    expect(ids(r)).toStrictEqual(["a", "c"]);
    expect(r.active).toBe("c");
    expect(closeTab(r, "c").active).toBe("a");
  });
  it("最後のタブを閉じたら、まだ実行していない状態に戻る", () => {
    const r = closeTab({ tabs: [{ id: "a", sql: "s" }], active: "a" }, "a");
    expect(r).toStrictEqual(EMPTY_RUN);
    expect(activeTab(r)).toBeUndefined();
  });
  it("実行しているタブを閉じたら、実行中の印も外す。ほかのタブなら残す", () => {
    const running = { ...three, running: { ...q("x"), tab: "c" } };
    expect(closeTab(running, "c").running).toBeUndefined();
    expect(closeTab(running, "a").running).toStrictEqual(running.running);
  });
  it("無いタブなら、そのまま", () => {
    expect(closeTab(three, "x")).toBe(three);
  });
});

describe("stepTab", () => {
  it("前・次へ動く", () => {
    expect(stepTab(three, 1)).toBe("c");
    expect(stepTab(three, -1)).toBe("a");
  });
  it("端では動かない", () => {
    expect(stepTab({ ...three, active: "c" }, 1)).toBe("c");
    expect(stepTab({ ...three, active: "a" }, -1)).toBe("a");
    expect(stepTab(EMPTY_RUN, 1)).toBeUndefined();
  });
});

describe("resultTabLabel", () => {
  it("改行と空白を詰めて 1 行に", () => {
    expect(resultTabLabel("select\n  1")).toBe("select 1");
  });
  it("長ければ切って …", () => {
    expect(resultTabLabel("select * from users", 8)).toBe("select *…");
    expect(resultTabLabel("select 1", 8)).toBe("select 1");
  });
  it("前にあるコメントを除く", () => {
    expect(resultTabLabel("-- users\nselect 1")).toBe("select 1");
    expect(resultTabLabel("/* a */ /* b */\nselect 2")).toBe("select 2");
    expect(resultTabLabel("# my\nselect 3")).toBe("select 3");
  });
  it("コメントだけなら、そのまま詰めた字", () => {
    expect(resultTabLabel("-- only")).toBe("-- only");
  });
  it("字数はコードポイントで数える", () => {
    expect(resultTabLabel("select '日本語'", 9)).toBe("select '日…");
  });
});

describe("runInOrder（文を上から順に実行して、止める）", () => {
  /** 文ごとの結果を outcomes で返す偽の runOne。呼ばれた文と more を calls に残す */
  function fake(outcomes: StatementOutcome[]) {
    const calls: [number, string, boolean][] = [];
    const runOne = async (i: number, sql: string, more: boolean) => {
      calls.push([i, sql, more]);
      return outcomes[i] ?? "ok";
    };
    return { calls, runOne };
  }
  const sqls = ["select 1", "select 2", "select 3"];

  it("全部 ok なら、上から順に全部送って done", async () => {
    const f = fake([]);
    expect(await runInOrder(sqls, f.runOne, () => false)).toBe("done");
    expect(f.calls).toStrictEqual([
      [0, "select 1", true],
      [1, "select 2", true],
      [2, "select 3", false],
    ]);
  });

  it("2 つ目が failed なら、3 つ目を送らない", async () => {
    const f = fake(["ok", "failed", "ok"]);
    expect(await runInOrder(sqls, f.runOne, () => false)).toBe("failed");
    expect(f.calls.map((c) => c[0])).toStrictEqual([0, 1]);
  });

  it("gone で止まる", async () => {
    const f = fake(["gone"]);
    expect(await runInOrder(sqls, f.runOne, () => false)).toBe("gone");
    expect(f.calls.length).toBe(1);
  });

  it("1 つ目の後に取り消していたら、2 つ目を送らない", async () => {
    const f = fake([]);
    expect(await runInOrder(sqls, f.runOne, () => true)).toBe("stopped");
    expect(f.calls.length).toBe(1);
  });

  it("最後の文の後では、取り消しを見ない", async () => {
    const f = fake([]);
    let asked = 0;
    const stop = () => (asked++, f.calls.length >= 3);
    expect(await runInOrder(sqls, f.runOne, stop)).toBe("done");
    expect(asked).toBe(2);
  });
});
