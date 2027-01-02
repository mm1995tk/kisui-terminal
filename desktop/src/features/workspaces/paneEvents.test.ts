// ペインの中のコマンドの頼みを受け持つ所へ渡し、答えを返すこと（paneEvents.ts）のテスト
import { describe, expect, it } from "vitest";

import type {
  GuiNotifications,
  Notifications,
} from "../../infrastructure/rpc/protocol.ts";
import { routePaneEvents, type PaneEventTargets } from "./paneEvents.ts";

/** 頼みを受けた順に calls に、返した答えを sent に覚える。 */
function setup() {
  const calls: unknown[][] = [];
  const sent: unknown[][] = [];
  const handlers = new Map<string, (p: never) => void>();
  const log =
    (name: string) =>
    (...args: unknown[]) =>
      void calls.push([name, ...args]);
  const answer =
    <R>(name: string, r: R) =>
    async (...args: unknown[]) => {
      calls.push([name, ...args]);
      return r;
    };
  const to: PaneEventTargets = {
    paneShow: log("paneShow"),
    paneShowExtra: log("paneShowExtra"),
    openUrlFor: log("openUrlFor"),
    checkNow: answer("checkNow", { status: "latest", current: "0.1.0" }),
    openTab: answer("openTab", { termId: "t9" }),
    relay: answer("relay", { ok: true }),
    relayCancel: log("relayCancel"),
    dbPropose: answer("dbPropose", { status: "declined" }),
    dbProposeCancel: log("dbProposeCancel"),
    windowRun: answer("windowRun", { result: 1 }),
    windowRunCancel: log("windowRunCancel"),
    micStart: (target, rq, link) => {
      calls.push(["micStart", target, rq, link.alive()]);
      link.started();
    },
    micStop: log("micStop"),
  };
  const off = routePaneEvents(to, "dev", {
    on: (method, h) => {
      handlers.set(method, h);
      return () => void handlers.delete(method);
    },
    notify: <M extends keyof GuiNotifications>(
      method: M,
      params: GuiNotifications[M],
    ) => void sent.push([method, params]),
    connection: {
      client: { notify: (m: string, p: unknown) => void sent.push([m, p]) },
    } as never,
  });
  const emit = async (method: keyof Notifications, params: unknown) => {
    handlers.get(method)?.(params as never);
    await new Promise((r) => setTimeout(r));
    return { calls: calls.splice(0), sent: sent.splice(0) };
  };
  return { emit, off, handlers };
}

describe("routePaneEvents", () => {
  it("答えの要らない頼みを、受け持ちに渡す", async () => {
    const { emit } = setup();
    const cases: [keyof Notifications, unknown, unknown[]][] = [
      [
        "pane.show",
        { workspaceId: "w1", termId: "t2" },
        ["paneShow", "dev", "w1", "t2"],
      ],
      [
        "pane.show",
        { workspaceId: "w1", extraId: "x3" },
        ["paneShowExtra", "dev", "w1", "x3"],
      ],
      [
        "browser.open",
        { workspaceId: "w1", url: "http://localhost:3000/" },
        ["openUrlFor", "dev", "http://localhost:3000/", "w1"],
      ],
      ["pane.relayCancel", { id: "r1" }, ["relayCancel", "dev", "r1"]],
      ["window.runCancel", { id: "x1" }, ["windowRunCancel", "dev", "x1"]],
      ["db.proposeCancel", { id: "d1" }, ["dbProposeCancel", "dev", "d1"]],
      ["mic.stop", { id: "m1" }, ["micStop", "dev", "m1"]],
    ];
    for (const [method, params, call] of cases)
      expect(await emit(method, params)).toStrictEqual({
        calls: [call],
        sent: [],
      });
  });

  it("答えの要る頼みは、受け持ちの答えに頼みの id を付けて返す", async () => {
    const { emit } = setup();
    const open = { id: "o1", workspace: "w", name: "n", dir: "/src" };
    expect(await emit("update.check", { id: "u1" })).toStrictEqual({
      calls: [["checkNow"]],
      sent: [
        ["update.result", { id: "u1", status: "latest", current: "0.1.0" }],
      ],
    });
    expect(await emit("pane.open", open)).toStrictEqual({
      calls: [["openTab", "dev", open]],
      sent: [["pane.opened", { id: "o1", termId: "t9" }]],
    });
    expect(
      await emit("pane.relay", {
        id: "r1",
        machine: "build",
        pane: "t1",
        request: { cmd: "list" },
      }),
    ).toStrictEqual({
      calls: [
        [
          "relay",
          "dev",
          "build",
          { cmd: "list" },
          { id: "r1", pane: "t1", ancestry: undefined },
        ],
      ],
      sent: [["pane.relayed", { id: "r1", reply: { ok: true } }]],
    });
    const propose = { id: "d1", connection: "shop", sql: "SELECT 1" };
    expect(await emit("db.propose", propose)).toStrictEqual({
      calls: [["dbPropose", "dev", propose]],
      sent: [["db.proposed", { id: "d1", status: "declined" }]],
    });
    const run = {
      id: "x1",
      pane: "t1",
      tab: "w1",
      command: "tab.list",
      args: {},
    };
    expect(await emit("window.run", run)).toStrictEqual({
      calls: [["windowRun", "dev", run]],
      sent: [["window.ran", { id: "x1", result: 1 }]],
    });
    const mic = { id: "m1", pane: "t1", workspaceId: "w1" };
    expect(await emit("mic.start", mic)).toStrictEqual({
      calls: [["micStart", "dev", { ...mic, program: "" }, true]],
      sent: [["mic.started", { id: "m1" }]],
    });
  });

  it("形の違う頼みは捨てる。やめたら、何も受けない", async () => {
    const { emit, off, handlers } = setup();
    const methods = [...handlers.keys()] as (keyof Notifications)[];
    for (const method of methods)
      for (const bad of [null, {}, { id: 1 }, { workspaceId: "w1" }])
        expect(await emit(method, bad)).toStrictEqual({ calls: [], sent: [] });
    off();
    expect(handlers.size).toBe(0);
  });
});
