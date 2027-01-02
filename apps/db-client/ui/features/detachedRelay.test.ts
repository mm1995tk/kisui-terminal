// Detached Window に置いた Database tab の中継（detachedRelay.ts。#611）を、偽の native 側と偽の Database tab の持ち物で確かめる。
// native 側が確かめること（決まった形の操作だけを通す・ほかのタブに渡さない）は、native 側のテスト（apps/db-client/native/src/detached_db.rs）が見る。
import { describe, expect, it } from "vitest";

import type { AppHandlers } from "#desktop/features/apps/port.ts";
import {
  DbRelay,
  DetachedDbClient,
  runForDetached,
  type DbHead,
  type DbRelayTabs,
  type DetachedDbOs,
  type FromDetachedDb,
  type ToDetachedDb,
} from "./detachedRelay.ts";
import { EMPTY_RUN, type DbRun } from "./results.ts";

async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
}

/** 偽の Database tab の持ち物。行った操作を calls に覚える。 */
function fakeTabs(ids: string[]) {
  const alive = new Set(ids);
  const drafts: Record<string, string> = {};
  const runs: Record<string, DbRun> = {};
  const calls: unknown[][] = [];
  const fields: AppHandlers[] = [];
  const tabs: DbRelayTabs = {
    exists: (t) => alive.has(t),
    sql: (t) => drafts[t] ?? "",
    head: (t): DbHead => ({ connection: `c-${t}`, elevated: [] }),
    run: (t) => runs[t] ?? EMPTY_RUN,
    structure: () => undefined,
    fieldPort: () => ({
      start: (handlers) => {
        calls.push(["fieldStart"]);
        fields.push(handlers);
        return () => calls.push(["fieldStop"]);
      },
      send: (messages) => calls.push(["fieldSend", ...messages]),
    }),
    setDraft: (t, s) => {
      calls.push(["setDraft", t, s]);
      drafts[t] = s;
    },
    runSelection: (...a) => void calls.push(["runSelection", ...a]),
    stepPage: (...a) => void calls.push(["stepPage", ...a]),
    sortBy: (...a) => void calls.push(["sortBy", ...a]),
    cancel: (...a) => void calls.push(["cancel", ...a]),
    showResult: (...a) => void calls.push(["showResult", ...a]),
    stepResultTab: (...a) => void calls.push(["stepResultTab", ...a]),
    closeResult: (...a) => void calls.push(["closeResult", ...a]),
    keepResult: (...a) => void calls.push(["keepResult", ...a]),
    showView: (...a) => void calls.push(["showView", ...a]),
  };
  return { tabs, alive, drafts, runs, calls, fields };
}

/** 偽の native 側の、Main Window の画面の側。渡したもの（宛先の Window とタブごと）と、Window から外したタブを覚える。 */
function fakeRelayOs() {
  const delivered: { label: string; tab: string; messages: ToDetachedDb[] }[] =
    [];
  const released: string[] = [];
  return {
    delivered,
    released,
    os: {
      deliver: async (label: string, tab: string, messages: ToDetachedDb[]) => {
        delivered.push({ label, tab, messages });
      },
      release: async (tab: string) => {
        released.push(tab);
      },
    },
  };
}

const sent = (d: { messages: ToDetachedDb[] }[]) =>
  d.flatMap((x) => x.messages);

describe("DbRelay（Main Window の画面の側）", () => {
  it("hello で、そのタブの SQL・見出し・結果を、そのタブを持つ Window にだけ渡す", async () => {
    const f = fakeTabs(["d1", "d2"]);
    f.drafts.d1 = "select 1";
    f.drafts.d2 = "secret";
    const o = fakeRelayOs();
    const relay = new DbRelay({ os: o.os, tabs: f.tabs });
    relay.moved({ tab: "d1", label: "detached-1" });
    expect(relay.holder("d1")).toBe("detached-1");
    // hello の前は何も渡さない（画面は聞いていない）
    relay.sync("d1");
    await settle();
    expect(o.delivered.length).toBe(0);
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c1" }]);
    await settle();
    expect(
      o.delivered.every((d) => d.label === "detached-1" && d.tab === "d1"),
    ).toBeTruthy();
    const all = sent(o.delivered);
    expect(all[0]).toStrictEqual({
      kind: "sql",
      client: "c1",
      seq: 0,
      sql: "select 1",
    });
    expect(all[1]!.kind).toBe("head");
    expect(all[2]!.kind).toBe("run");
    expect(!JSON.stringify(all).includes("secret")).toBeTruthy();
  });

  it("native 側の付けた Window とタブが、覚えているものと違う操作は行わない", () => {
    const f = fakeTabs(["d1", "d2"]);
    const o = fakeRelayOs();
    const relay = new DbRelay({ os: o.os, tabs: f.tabs });
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c1" }]);
    const cancel: FromDetachedDb = { kind: "cancel", client: "c1" };
    // 別の Window の名で、このタブを
    relay.fromDetached("detached-2", "d1", [cancel]);
    // Detached Window に無いタブを
    relay.fromDetached("detached-1", "d2", [cancel]);
    expect(f.calls).toStrictEqual([]);
    relay.fromDetached("detached-1", "d1", [cancel]);
    expect(f.calls).toStrictEqual([["cancel", "d1"]]);
  });

  it("画面が読み込み直されたら、前の画面の操作を捨て、新しい画面に渡し直す", async () => {
    const f = fakeTabs(["d1"]);
    const o = fakeRelayOs();
    const relay = new DbRelay({ os: o.os, tabs: f.tabs });
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "old" }]);
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "new" }]);
    relay.fromDetached("detached-1", "d1", [
      { kind: "sql", client: "old", seq: 5, sql: "stale" },
      { kind: "run", client: "old", text: "x", from: 0, to: 1, into: "active" },
    ]);
    expect(f.calls).toStrictEqual([]);
    await settle();
    const after = sent(o.delivered).filter(
      (m) => m.client === "new" && m.kind === "sql",
    );
    expect(after.length).toBe(1);
  });

  it("操作を、そのタブの持ち物で行う。SQL は受けた seq を付けて返す", async () => {
    const f = fakeTabs(["d1"]);
    const o = fakeRelayOs();
    const relay = new DbRelay({ os: o.os, tabs: f.tabs });
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [
      { kind: "hello", client: "c" },
      { kind: "sql", client: "c", seq: 1, sql: "select 2" },
      {
        kind: "run",
        client: "c",
        text: "select 2",
        from: 0,
        to: 0,
        into: "new",
      },
      { kind: "page", client: "c", step: "next" },
      { kind: "sort", client: "c", column: 1 },
      { kind: "result", client: "c", tab: "r1" },
      { kind: "stepResult", client: "c", step: -1 },
      { kind: "closeResult", client: "c", tab: "r2" },
      { kind: "keepResult", client: "c", tab: "r1" },
      { kind: "view", client: "c", view: "structure" },
    ]);
    expect(f.calls).toStrictEqual([
      ["setDraft", "d1", "select 2"],
      ["runSelection", "d1", "select 2", 0, 0, "new"],
      ["stepPage", "d1", "next"],
      ["sortBy", "d1", 1],
      ["showResult", "d1", "r1"],
      ["stepResultTab", "d1", -1],
      ["closeResult", "d1", "r2"],
      ["keepResult", "d1", "r1"],
      ["showView", "d1", "structure"],
    ]);
    await settle();
    const sqls = sent(o.delivered).filter((m) => m.kind === "sql");
    expect(sqls.at(-1)).toStrictEqual({
      kind: "sql",
      client: "c",
      seq: 1,
      sql: "select 2",
    });
  });

  it("同じものは渡し直さない。結果が変わったら渡す", async () => {
    const f = fakeTabs(["d1"]);
    const o = fakeRelayOs();
    const relay = new DbRelay({ os: o.os, tabs: f.tabs });
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c" }]);
    await settle();
    const n = sent(o.delivered).length;
    relay.sync("d1");
    await settle();
    expect(sent(o.delivered).length).toBe(n);
    f.runs.d1 = { tabs: [{ id: "r1", sql: "select 1" }], active: "r1" };
    relay.sync("d1");
    await settle();
    expect(sent(o.delivered).slice(n)).toStrictEqual([
      { kind: "run", client: "c", run: f.runs.d1, structure: null },
    ]);
  });

  it("タブが閉じたら Window を閉じ、もう操作を行わない。戻ったら忘れる", () => {
    const f = fakeTabs(["d1"]);
    const o = fakeRelayOs();
    let changes = 0;
    const relay = new DbRelay({
      os: o.os,
      tabs: f.tabs,
      onChange: () => changes++,
    });
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c" }]);
    f.alive.delete("d1");
    relay.sync("d1");
    expect(o.released).toStrictEqual(["d1"]);
    relay.fromDetached("detached-1", "d1", [{ kind: "cancel", client: "c" }]);
    expect(f.calls).toStrictEqual([]);
    relay.moved({ tab: "d1", label: null });
    expect(relay.holder("d1")).toBeUndefined();
    expect(changes).toBe(2);
    // 無いタブを持たせた Window からは、すぐ外す
    relay.moved({ tab: "gone", label: "detached-2" });
    expect(o.released).toStrictEqual(["d1", "gone"]);
  });

  it("出していない結果のタブの行は渡さない", () => {
    const run: DbRun = {
      tabs: [
        {
          id: "r1",
          sql: "a",
          result: {
            columns: [],
            rows: [["x"]],
            rowCount: 1,
            truncated: false,
            elapsedMs: 1,
          },
        },
        {
          id: "r2",
          sql: "b",
          result: {
            columns: [],
            rows: [["y"]],
            rowCount: 1,
            truncated: false,
            elapsedMs: 1,
          },
        },
      ],
      active: "r2",
    };
    const r = runForDetached(run);
    expect(r.tabs[0]).toStrictEqual({ id: "r1", sql: "a" });
    expect(r.tabs[1]).toBe(run.tabs[1]);
    expect(r.active).toBe("r2");
  });
});

/** 偽の native 側の、Detached Window の画面の側。 */
function fakeDetachedOs() {
  const sentMsgs: FromDetachedDb[] = [];
  let handler: ((m: ToDetachedDb[]) => void) | undefined;
  let held: (() => void) | undefined;
  const os: DetachedDbOs = {
    send: async (messages) => {
      sentMsgs.push(...messages);
      return [];
    },
    onMessages: async (h) => {
      handler = h;
      return () => (handler = undefined);
    },
    onHeld: async (h) => {
      held = h;
      return () => (held = undefined);
    },
  };
  return {
    os,
    sent: sentMsgs,
    deliver: (m: ToDetachedDb[]) => handler?.(m),
    held: () => held?.(),
  };
}

describe("DetachedDbClient（Detached Window の画面の側）", () => {
  it("動き出したら hello を送り、持たされた知らせで送り直す", async () => {
    const f = fakeDetachedOs();
    const c = new DetachedDbClient(f.os, "me");
    // 動き出す前の操作は送らない
    c.op({ kind: "cancel" });
    await c.start();
    f.held();
    await settle();
    expect(f.sent).toStrictEqual([
      { kind: "hello", client: "me" },
      { kind: "hello", client: "me" },
    ]);
  });

  it("自分宛てでないものは捨てる", async () => {
    const f = fakeDetachedOs();
    const c = new DetachedDbClient(f.os, "me");
    const heads: DbHead[] = [];
    c.onHead((h) => heads.push(h));
    await c.start();
    f.deliver([
      {
        kind: "head",
        client: "old",
        connection: "x",
        elevated: [],
      },
      {
        kind: "head",
        client: "me",
        connection: "y",
        elevated: [],
      },
    ]);
    expect(heads).toStrictEqual([{ connection: "y", elevated: [] }]);
  });

  it("書いた分が全部届くまでは、返ってきた SQL で入力欄を戻さない", async () => {
    const f = fakeDetachedOs();
    const c = new DetachedDbClient(f.os, "me");
    const sqls: string[] = [];
    c.onSql((s) => sqls.push(s));
    await c.start();
    c.setSql("s");
    c.setSql("se");
    c.setSql("sel");
    await settle();
    expect(
      f.sent
        .filter((m) => m.kind === "sql")
        .map((m) => (m as { seq: number }).seq),
    ).toStrictEqual([1, 2, 3]);
    // 1 つ目だけを受けた返事：まだ 2・3 が届いていないので、入力欄を "s" に戻さない
    f.deliver([{ kind: "sql", client: "me", seq: 1, sql: "s" }]);
    expect(sqls).toStrictEqual([]);
    f.deliver([{ kind: "sql", client: "me", seq: 3, sql: "sel" }]);
    // Main Window の側で書き換わった（kisui db propose）
    f.deliver([{ kind: "sql", client: "me", seq: 3, sql: "select 1" }]);
    expect(sqls).toStrictEqual(["sel", "select 1"]);
  });

  it("操作に client を付けて送る", async () => {
    const f = fakeDetachedOs();
    const c = new DetachedDbClient(f.os, "me");
    await c.start();
    c.op({ kind: "run", text: "select 1", from: 0, to: 8, into: "active" });
    await settle();
    expect(f.sent.at(-1)).toStrictEqual({
      kind: "run",
      client: "me",
      text: "select 1",
      from: 0,
      to: 8,
      into: "active",
    });
  });
});

describe("DbRelay.moved", () => {
  it("同じ Window の知らせが重ねて来ても、その画面を忘れない", async () => {
    const f = fakeTabs(["d1"]);
    const o = fakeRelayOs();
    const relay = new DbRelay({ os: o.os, tabs: f.tabs });
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c" }]);
    relay.moved({ tab: "d1", label: "detached-1" });
    relay.fromDetached("detached-1", "d1", [{ kind: "cancel", client: "c" }]);
    expect(f.calls).toStrictEqual([["cancel", "d1"]]);
  });
});

describe("Detached Window の SQL の入力欄のエディタ", () => {
  /** 2 つの画面をつないだ中継。 */
  async function connect() {
    const f = fakeTabs(["d1"]);
    let toDetached: ((m: ToDetachedDb[]) => void) | undefined;
    let held: (() => void) | undefined;
    const relay = new DbRelay({
      os: {
        deliver: async (_label, _tab, messages) => toDetached?.(messages),
        release: async () => {},
      },
      tabs: f.tabs,
    });
    relay.moved({ tab: "d1", label: "w" });
    const client = new DetachedDbClient(
      {
        send: async (messages) => {
          relay.fromDetached("w", "d1", messages);
          return [];
        },
        onMessages: async (h) => {
          toDetached = h;
          return () => {};
        },
        onHeld: async (h) => {
          held = h;
          return () => {};
        },
      },
      "c1",
    );
    await client.start();
    const got: unknown[] = [];
    const start = () =>
      client.fieldPort.start({
        onUp: () => got.push("up"),
        onDown: () => got.push("down"),
        onMessages: (ms) => got.push(...ms),
        onExit: (end) => got.push(end),
      });
    return { ...f, relay, client, got, start, held: () => held?.() };
  }

  it("Main Window の画面が動かし、届いたものを順に渡す", async () => {
    const c = await connect();
    const stop = c.start();
    c.client.fieldPort.send(["a", "b"]);
    await settle();
    c.fields[0]!.onUp();
    c.fields[0]!.onMessages(["x"]);
    c.fields[0]!.onMessages(["y"]);
    c.fields[0]!.onExit({ code: 1, error: "e" });
    await settle();
    expect(c.got).toStrictEqual(["up", "x", "y", { code: 1, error: "e" }]);
    stop();
    await settle();
    expect(c.calls).toStrictEqual([
      ["fieldStart"],
      ["fieldSend", "a", "b"],
      ["fieldStop"],
    ]);
  });

  it("前に始めたものから遅れて届いたものは捨てる", async () => {
    const c = await connect();
    c.start()();
    c.start();
    await settle();
    c.fields[0]!.onMessages(["古い"]);
    c.fields[1]!.onMessages(["新しい"]);
    await settle();
    expect(c.got).toStrictEqual(["新しい"]);
  });

  it("状態を頼み直したら、始め直す", async () => {
    const c = await connect();
    c.start();
    await settle();
    c.held();
    await settle();
    expect(c.got).toStrictEqual(["down"]);
    expect(c.calls).toStrictEqual([
      ["fieldStart"],
      ["fieldStop"],
      ["fieldStart"],
    ]);
  });

  it("タブが Main Window に戻ったら終える", async () => {
    const c = await connect();
    c.start();
    await settle();
    c.relay.moved({ tab: "d1", label: null });
    expect(c.calls).toStrictEqual([["fieldStart"], ["fieldStop"]]);
  });
});
