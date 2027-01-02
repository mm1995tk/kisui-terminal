// Database tab の持ち物（features/controller.ts）の代わり。中継（features/detached_relay-main_window.ts の DbRelay）に渡す。
import type { AppHandlers } from "#desktop/features/apps/port.ts";
import type { DbRelayTabs } from "../../features/detached_relay-main_window.ts";
import { EMPTY_RUN, type DbRun } from "../../features/results.ts";

/** タブ ids の持ち物。行った操作を calls に、始めた入力欄のエディタの受け口を fields に覚える。 */
export function fakeRelayTabs(...ids: string[]) {
  const alive = new Set(ids);
  const drafts: Record<string, string> = {};
  const runs: Record<string, DbRun> = {};
  const calls: unknown[][] = [];
  const fields: AppHandlers[] = [];
  const note =
    (name: string) =>
    (...args: unknown[]) =>
      void calls.push([name, ...args]);
  const tabs: DbRelayTabs = {
    exists: (t) => alive.has(t),
    sql: (t) => drafts[t] ?? "",
    head: (t) => ({ connection: `c-${t}`, elevated: [] }),
    run: (t) => runs[t] ?? EMPTY_RUN,
    structure: () => undefined,
    fieldPort: () => ({
      start: (handlers) => {
        note("fieldStart")();
        fields.push(handlers);
        return () => note("fieldStop")();
      },
      send: (messages) => note("fieldSend")(...messages),
    }),
    setDraft: (t, sql) => {
      note("setDraft")(t, sql);
      drafts[t] = sql;
    },
    runSelection: note("runSelection"),
    stepPage: note("stepPage"),
    sortBy: note("sortBy"),
    cancel: note("cancel"),
    showResult: note("showResult"),
    stepResultTab: note("stepResultTab"),
    closeResult: note("closeResult"),
    keepResult: note("keepResult"),
    showView: note("showView"),
  };
  return { tabs, alive, drafts, runs, calls, fields };
}

/** 画面どうしのやりとり（Batcher）が済むまで待つ。 */
export const settle = () => new Promise((r) => setTimeout(r, 10));
