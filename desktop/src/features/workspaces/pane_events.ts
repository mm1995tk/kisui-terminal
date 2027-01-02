// ペインの中のコマンド（kisui pane …・kisui open・kisui update など）で GUI に頼んだことを、受け持つ所へ振り分ける。
import type {
  DbProposeReport,
  DbProposeRequest,
  Notifications,
  PaneOpenReport,
  PaneOpenRequest,
  PaneOrigin,
  PaneRunReply,
  PaneRunRequest,
  WindowRunReport,
  WindowRunRequest,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { createMicLink, type MicLink, type MicStart } from "../mic/mic_link.ts";
import type { Session } from "../sessions/session.ts";
import type { UpdateOutcome } from "../updates/store.ts";
import {
  parseBrowserOpen,
  parseDbPropose,
  parseId,
  parseMicStart,
  parsePaneOpen,
  parsePaneRelay,
  parsePaneShow,
  parseWindowRun,
} from "./pane_requests.ts";
import type { GuiNotifications } from "../../infrastructure/rpc/protocol.ts";

/** 頼みごとの行き先。 */
export interface PaneEventTargets {
  /** 欄を出した。隠していれば戻し、その欄にキーを向ける */
  paneShow(target: string, id: WorkspaceId, termId: string): void;
  /** 動画などの欄を出した */
  paneShowExtra(target: string, id: WorkspaceId, extraId: string): void;
  /** URL を開く（`kisui open`） */
  openUrlFor(target: string, url: string, ws?: WorkspaceId): void;
  /** 新しい版を調べ直す（`kisui update`） */
  checkNow(): Promise<UpdateOutcome>;
  /** マシン target に、ワークスペースのターミナルのタブを開く（`kisui pane open`。投げずに、開けなければ理由を返す） */
  openTab(target: string, rq: PaneOpenRequest): Promise<PaneOpenReport>;
  /**
   * マシン from のペインが頼んだ、別のマシン machine のペインへの頼みを中継する（`kisui pane … --machine`。投げずに、できなければ理由を返す）。
   * from は頼みの通知を送ってきた serve のマシン（中継してよいかを、これで決める）
   */
  relay(
    from: string,
    machine: string,
    rq: PaneRunRequest,
    /** 待ちの id（取り下げで使う）・頼んだペインの id（from の serve でのもの）・open-tab で作るタブに持たせる系譜 */
    by: { id?: string; pane?: string; ancestry?: PaneOrigin[] },
  ): Promise<PaneRunReply>;
  /** マシン from の serve が、頼み id を取り下げた（人に聞いている途中なら、聞くのをやめる） */
  relayCancel(from: string, id: string): void;
  /** マシン target の接続の DB のタブの入力欄に、SQL を書く（`kisui db propose`。投げずに、書けなければ理由を返す） */
  dbPropose(target: string, rq: DbProposeRequest): Promise<DbProposeReport>;
  /** マシン target の `kisui db propose` の取り下げ（人に聞いている途中なら、聞くのをやめる） */
  dbProposeCancel(target: string, id: string): void;
  /** Machine from の Pane が Window に頼んだコマンドを行う（`kisui tab` など。投げずに、行えなければ理由を返す） */
  windowRun(from: string, rq: WindowRunRequest): Promise<WindowRunReport>;
  /** Machine from の serve が、window.run の頼み id を取り下げた */
  windowRunCancel(from: string, id: string): void;
  /** マシン target の `kisui arecord` が、マイクで録りたい（#717）。聞いて、許せば録って link で送る */
  micStart(target: string, rq: MicStart, link: MicLink): void;
  /** マシン target の `kisui arecord` の録音 id が止まった。マイクを閉じる */
  micStop(target: string, id: string): void;
}

/** 知らせ 1 種類の受け方。read で中身を読み、読めたら take に渡す（形が違えば捨てる）。 */
interface Route<M extends keyof Notifications, V> {
  method: M;
  read(params: unknown): V | undefined;
  take(v: V): void;
}

/**
 * マシン target の接続 s に届く、ペインの中のコマンドの頼みを、to の受け持ちへ渡し、答えを返す。返す関数でやめる。
 * 頼みを足すときは、ここの表に 1 つ足す（中身の読み方・渡す先・答えの知らせ）。答えるときに切れていれば、答えは送らない
 * （serve は時間切れで断る）。
 */
export function routePaneEvents(
  to: PaneEventTargets,
  target: string,
  s: Pick<Session, "on" | "notify" | "connection">,
): () => void {
  const offs: (() => void)[] = [];
  const route = <M extends keyof Notifications, V>(r: Route<M, V>) => {
    offs.push(
      s.on(r.method, (params) => {
        const v = r.read(params);
        if (v !== undefined) r.take(v);
      }),
    );
  };

  route({
    method: "pane.show",
    read: parsePaneShow,
    take: (v) =>
      "termId" in v
        ? to.paneShow(target, v.workspaceId, v.termId)
        : to.paneShowExtra(target, v.workspaceId, v.extraId),
  });
  route({
    method: "browser.open",
    read: parseBrowserOpen,
    take: (v) => to.openUrlFor(target, v.url, v.workspaceId),
  });
  route({
    method: "update.check",
    read: parseId,
    take: (id) =>
      void to.checkNow().then((r) => s.notify("update.result", { ...r, id })),
  });
  route({
    method: "pane.open",
    read: parsePaneOpen,
    take: (rq) =>
      void to
        .openTab(target, rq)
        .then((r) => s.notify("pane.opened", { ...r, id: rq.id })),
  });
  route({
    method: "pane.relay",
    read: parsePaneRelay,
    take: ({ id, machine, request, pane, ancestry }) =>
      void to
        .relay(target, machine, request, { id, pane, ancestry })
        .then((reply) => s.notify("pane.relayed", { id, reply })),
  });
  route({
    method: "pane.relayCancel",
    read: parseId,
    take: (id) => to.relayCancel(target, id),
  });
  route({
    method: "window.run",
    read: parseWindowRun,
    take: (rq) =>
      void to
        .windowRun(target, rq)
        .then((r) => s.notify("window.ran", { ...r, id: rq.id })),
  });
  route({
    method: "window.runCancel",
    read: parseId,
    take: (id) => to.windowRunCancel(target, id),
  });
  route({
    method: "db.propose",
    read: parseDbPropose,
    take: (rq) =>
      void to
        .dbPropose(target, rq)
        .then((r) => s.notify("db.proposed", { ...r, id: rq.id })),
  });
  route({
    method: "db.proposeCancel",
    read: parseId,
    take: (id) => to.dbProposeCancel(target, id),
  });
  route({
    method: "mic.start",
    read: parseMicStart,
    take: (rq) => to.micStart(target, rq, createMicLink(s, rq.id)),
  });
  route({
    method: "mic.stop",
    read: parseId,
    take: (id) => to.micStop(target, id),
  });
  return () => offs.forEach((off) => off());
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  // ペインの中のコマンドの頼みを受け持つ所へ渡し、答えを返すこと（pane_events.ts）のテスト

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
          expect(await emit(method, bad)).toStrictEqual({
            calls: [],
            sent: [],
          });
      off();
      expect(handlers.size).toBe(0);
    });
  });
}
