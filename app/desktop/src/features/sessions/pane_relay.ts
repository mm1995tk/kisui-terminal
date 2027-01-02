// `kisui pane … --machine`（#344）：別のマシンのペインへの頼みの中継。
// serve はマシンごとに 1 つで、自分のマシンのペインしか知らない。GUI は全部のマシンの serve につながっているので、
// 頼まれた serve の pane.relay を受け、名前（[[gui.machines]] の名前。local は手元の PC）のマシンの serve に pane.run で送る。
// open-tab（kisui pane open）は、pane.open と同じく GUI がそのマシンにタブを作る（openTab）。
// 答え（pane.relayed）は呼ぶ側が送る。画面にも Tauri にも触らない。
//
// pane.relay は頼んだマシンの serve が作る通知なので、ssh 先のマシンのものは、手元の設定で許した先にだけ中継する
// （そのマシンの `allow_pane_to`。machine_reach.ts の paneRelayAllowed）。手元の PC の serve のものは、どのマシンにも中継する。
//
// ssh 先のマシンから手元の PC（local）への頼みは、設定では許せない。人に聞いて通す（local_gate.ts）。
import { untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type {
  PaneOpenReport,
  PaneOpenRequest,
  PaneOrigin,
  PaneRunReply,
  PaneRunRequest,
} from "../../infrastructure/rpc/protocol.ts";
import type { Sessions } from "./controller.ts";
import {
  machineNames,
  machineTarget,
  paneRelayAllowed,
} from "./machine_reach.ts";
import { passLocalGate, type LocalGate } from "./local_gate.ts";
import { LOCAL } from "./native.ts";
import type { Session } from "./session.ts";

/** 人に聞かない頼みで、相手のマシンの答えを待つ時間（ミリ秒）。過ぎたら、理由を付けて断る。 */
const RELAY_WAIT_MS = 8000;

/**
 * マシン from のペイン pane を、相手の serve に名乗る名前。serve は、この名前のペインが作ったペインと、その先にだけ届かせる
 * （app/core/server/internal/commands/reach.go）。どの serve のペインかは、Window が from の接続から決める（頼みの通知に書いてあっても使わない）。
 * serverId は serve が自分で言う値なので、ssh 先の serve は、ほかのマシンの serverId を言える。だから、ssh 先のマシン from の
 * serverId が、つないでいるほかのマシンのものと同じなら、名乗らない（ほかのマシンのペインになりすませないように、どこにも
 * 届かせない）。手元の PC の serve は信頼するので、いつも名乗る。from がつながっていない・pane が無い（古い serve）ときも名乗らない。
 */
function callerOrigin(
  serverIds: Record<string, string | undefined>,
  from: string,
  pane: string | undefined,
): PaneOrigin | undefined {
  const server = serverIds[from];
  if (!server || !pane) return undefined;
  for (const [target, id] of Object.entries(serverIds))
    if (from !== LOCAL && target !== from && id === server) return undefined;
  return { server, pane };
}

/**
 * ペインへの頼みを、マシンの接続 s の serve に pane.run で送る。from は頼んだペイン（serve は、from が作ったペインと、その先にだけ
 * 届かせる。無ければどのペインにも届かない）。つながっていない・古い serve（pane.run を知らない）なら投げる。
 */
const runPane = (
  s: Session,
  rq: PaneRunRequest,
  from?: PaneOrigin,
): Promise<PaneRunReply> =>
  s.request("pane.run", from ? { ...rq, from } : rq, "pane.run");

/** pane.relay を受けて、頼みをそのマシンで行う関数を作る。 */
export function createPaneRelay(deps: {
  sessions: Pick<Sessions, "sessions" | "states" | "machines" | "labelOf">;
  /** マシン target に、ワークスペースのターミナルのタブを開く（`kisui pane open`。投げずに、開けなければ理由を返す） */
  openTab(target: string, rq: PaneOpenRequest): Promise<PaneOpenReport>;
  /** ssh 先のマシンから手元の PC への頼みを通すかを決めるもの。無ければ、手元の PC へは中継しない */
  local?: LocalGate;
}) {
  const { sessions, states, machines, labelOf } = deps.sessions;

  /** p を RELAY_WAIT_MS まで待つ。過ぎたら、マシン machine が答えなかったという理由で断る（頼みは、そのマシンで行われるかもしれない）。 */
  function within<R extends object>(
    p: Promise<R>,
    machine: string,
  ): Promise<R | { error: string }> {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const late = new Promise<{ error: string }>((resolve) => {
      timer = setTimeout(
        () => resolve({ error: T("paneRelay.err.timeout", { machine }) }),
        RELAY_WAIT_MS,
      );
    });
    return Promise.race([p, late]).finally(() => clearTimeout(timer));
  }

  /**
   * マシン from（pane.relay を送ってきた serve のマシン）の頼み rq を、マシン machine で行い、答えを返す
   * （投げない。できなければ error に理由）。by は、待ちの id（取り下げで使う）・頼んだペインの id・作るタブに持たせる系譜。
   */
  return async function relay(
    from: string,
    machine: string,
    rq: PaneRunRequest,
    by: { id?: string; pane?: string; ancestry?: PaneOrigin[] } = {},
  ): Promise<PaneRunReply> {
    const list = untrack(machines);
    const name = machine.trim();
    const target = machineTarget(list, name);
    const gate = deps.local;
    const toLocal = from !== LOCAL && target === LOCAL;
    if (toLocal && !gate?.granted(from))
      return {
        error: T("paneRelay.err.localNotGranted", { from: labelOf(from) }),
      };
    // ssh 先のマシンには、許していない先のことを何も教えない（その名前のマシンがあるかも、マシンの名前の一覧も）
    if (
      from !== LOCAL &&
      (target === undefined || !paneRelayAllowed(list, from, target, toLocal))
    )
      return {
        error: T("paneRelay.err.notAllowed", {
          from: labelOf(from),
          machine: name,
        }),
      };
    if (target === undefined)
      return {
        error: T("paneRelay.err.noMachine", {
          machine: name,
          machines: machineNames(list).join(", "),
        }),
      };
    const all = untrack(sessions);
    const caller = callerOrigin(
      Object.fromEntries(
        Object.entries(all).map(([t, x]) => [t, x.connection?.hello.serverId]),
      ),
      from,
      by.pane,
    );
    const s = all[target];
    const up = (t: string) => untrack(states)[t]?.kind === "connected";
    /** 頼み q を、マシン target の serve に送る。送れなければ理由 */
    const send = async (q: PaneRunRequest): Promise<PaneRunReply> =>
      s && up(target)
        ? within(
            runPane(s, q, caller).catch((e: unknown): PaneRunReply => ({
              error: e instanceof Error ? e.message : String(e),
            })),
            labelOf(target),
          )
        : {
            error: T("err.session.notConnected", { machine: labelOf(target) }),
          };
    let run = rq;
    let askEach = false;
    if (toLocal && gate) {
      // 人に聞くので、頼んだ serve が答えを長く待てること（pane.relay.wait）と、頼んだペインを名乗れることが要る
      const server = all[LOCAL]?.connection?.hello.serverId;
      if (!caller || !server || !all[from]?.has("pane.relay.wait"))
        return {
          error: T("err.session.tooOld", { machine: labelOf(from) }),
        };
      const pass = await passLocalGate(
        gate,
        { from, id: by.id ?? "", rq },
        {
          server,
          list: () => send({ cmd: "list" }),
          up: () => up(from),
        },
      );
      if ("error" in pass) return pass;
      ({ run, askEach } = pass);
    }
    if (rq.cmd === "open-tab") {
      const r = await within(
        deps.openTab(target, {
          id: "",
          workspace: rq.workspace ?? "",
          name: rq.name ?? "",
          // 無ければそのマシンの始めのフォルダ（workspace.create の dir 無し）
          dir: rq.cwd ?? "",
          ...(rq.new === true ? { new: true } : {}),
          ...(rq.argv?.length ? { argv: rq.argv } : {}),
          // 名乗れない送り元（callerOrigin）の作ったタブには、系譜を持たせない（どのペインからも届かない）
          ...(caller && by.ancestry?.length ? { ancestry: by.ancestry } : {}),
        }),
        labelOf(target),
      );
      if ("error" in r) return { error: r.error };
      if (askEach) {
        const server = all[LOCAL]?.connection?.hello.serverId;
        if (server) gate?.markAskEach(server, r.termId);
      }
      return { ok: true, id: r.termId };
    }
    return send(run);
  };
}

if (import.meta.vitest) {
  const { describe, expect, it, vi } = import.meta.vitest;
  type Machine = import("./machines.ts").Machine;

  describe("callerOrigin（頼んだペインの名乗り。届くペインの範囲を、相手の serve が決めるためのもの）", () => {
    const ids = { [LOCAL]: "sid-local", dev: "sid-dev", build: "sid-build" };
    const pane = "t1";

    it.each([
      ["手元の PC", ids, LOCAL, pane, { server: "sid-local", pane }],
      ["ssh 先", ids, "dev", pane, { server: "sid-dev", pane }],
      ["ペインの id が無い（古い serve）", ids, "dev", undefined, undefined],
      ["ペインの id が空", ids, "dev", "", undefined],
      ["一覧に無いマシン", ids, "gone", pane, undefined],
      ["つながっていない", { ...ids, dev: undefined }, "dev", pane, undefined],
      [
        "ほかのマシンと同じ serverId を言う ssh 先",
        { ...ids, dev: "sid-build" },
        "dev",
        pane,
        undefined,
      ],
      [
        "手元の PC の serverId を言う ssh 先",
        { ...ids, dev: "sid-local" },
        "dev",
        pane,
        undefined,
      ],
      [
        "serverId を真似された手元の PC",
        { ...ids, dev: "sid-local" },
        LOCAL,
        pane,
        { server: "sid-local", pane },
      ],
    ])("%s", (_, serverIds, from, pane, want) => {
      expect(callerOrigin(serverIds, from, pane)).toStrictEqual(want);
    });
  });

  /** 手元の PC・dev（ssh の行き先は dev-vm。build だけを許している）・build をつないだ中継。 */
  function setup(
    opts: {
      /** dev がつながっていない */
      down?: boolean;
      /** dev の serve の serverId */
      devServer?: string;
      /** pane.run への答え */
      answer?: () => Promise<PaneRunReply>;
      gate?: Partial<LocalGate>;
      /** 人の答えを待てない（pane.relay.wait の無い）古い serve */
      cannotWait?: boolean;
    } = {},
  ) {
    const machines: Machine[] = [
      { target: "dev-vm", name: "dev", allowPaneTo: ["build"] },
      { target: "build" },
    ];
    /** マシンごとの、行った頼み */
    const runs: unknown[][] = [];
    const opens: unknown[][] = [];
    const session = (target: string, serverId = `sid-${target}`) => ({
      connection: { hello: { serverId } },
      has: () => !opts.cannotWait,
      request: async (method: string, rq: PaneRunRequest, needs: string) => {
        expect([method, needs]).toStrictEqual(["pane.run", "pane.run"]);
        runs.push([target, rq]);
        return opts.answer?.() ?? { ok: true, id: "t3" };
      },
    });
    const up = { kind: "connected" };
    const relay = createPaneRelay({
      sessions: {
        sessions: () =>
          ({
            [LOCAL]: session(LOCAL),
            "dev-vm": session("dev-vm", opts.devServer),
            build: session("build"),
          }) as never,
        states: () =>
          ({
            [LOCAL]: up,
            build: up,
            "dev-vm": opts.down ? { kind: "connecting" } : up,
          }) as never,
        machines: () => machines,
        labelOf: (t) => machines.find((m) => m.target === t)?.name ?? t,
      },
      local: opts.gate && {
        granted: () => true,
        askOpen: async () => "deny",
        askOp: async () => false,
        anyAskEach: () => false,
        mustAskEach: () => false,
        markAskEach() {},
        ...opts.gate,
      },
      openTab: async (target, rq) => {
        opens.push([target, rq]);
        return rq.workspace === "bad"
          ? { error: "no workspace" }
          : { termId: "t8" };
      },
    });
    return { relay, runs, opens };
  }

  const send = { cmd: "send", to: "foo", text: "echo hi" };
  const open = {
    cmd: "open-tab",
    workspace: "w",
    new: true,
    name: "a",
    argv: ["/bin/claude"],
  };
  const ancestry = [{ server: "sid-@local", pane: "t1" }];

  describe("手元の PC からの頼み", () => {
    it("名前のマシンの serve に、頼んだペインを名乗って pane.run で送り、答えをそのまま返す", async () => {
      const t = setup();
      const by = { pane: "t2" };
      const done = { ok: true, id: "t3" };
      expect(await t.relay(LOCAL, " dev ", send, by)).toStrictEqual(done);
      expect(await t.relay(LOCAL, "local", send, by)).toStrictEqual(done);
      const from = { server: "sid-@local", pane: "t2" };
      expect(t.runs).toStrictEqual([
        ["dev-vm", { ...send, from }],
        [LOCAL, { ...send, from }],
      ]);
    });

    it("open-tab は、そのマシンに、系譜を持たせたタブを開く。開けなければ理由を返す", async () => {
      const t = setup();
      const by = { pane: "t2", ancestry };
      expect(await t.relay(LOCAL, "dev", open, by)).toStrictEqual({
        ok: true,
        id: "t8",
      });
      const bad = {
        cmd: "open-tab",
        workspace: "bad",
        name: "a",
        cwd: "/src",
      };
      expect(await t.relay(LOCAL, "dev", bad)).toStrictEqual({
        error: "no workspace",
      });
      const rq = { id: "", name: "a" };
      const more = { new: true, argv: ["/bin/claude"], ancestry };
      expect(t.opens).toStrictEqual([
        // フォルダが無ければ、そのマシンの始めのフォルダ
        ["dev-vm", { ...rq, workspace: "w", dir: "", ...more }],
        ["dev-vm", { ...rq, workspace: "bad", dir: "/src" }],
      ]);
      expect(t.runs).toStrictEqual([]);
    });

    it("無いマシン・つながっていないマシン・断った serve・答えない serve は、理由を返す", async () => {
      const ask = (to: string, o: Parameters<typeof setup>[0]) =>
        setup(o).relay(LOCAL, to, { cmd: "list" });
      expect((await ask("nope", {})).error).toMatch(/nope.*local, dev, build/);
      expect(await ask("dev", { down: true })).toStrictEqual({
        error: T("err.session.notConnected", { machine: "dev" }),
      });
      expect(
        await ask("dev", { answer: () => Promise.reject(new Error("old")) }),
      ).toStrictEqual({ error: "old" });
      vi.useFakeTimers();
      const silent = ask("dev", { answer: () => new Promise(() => {}) });
      await vi.advanceTimersByTimeAsync(RELAY_WAIT_MS);
      vi.useRealTimers();
      expect(await silent).toStrictEqual({
        error: T("paneRelay.err.timeout", { machine: "dev" }),
      });
    });
  });

  describe("ssh 先のマシンからの頼み", () => {
    it("自分のマシンと、許した先にだけ中継する。許していない先では何もせず、そのマシンがあるかも教えない", async () => {
      const t = setup();
      await t.relay("dev-vm", "dev", send);
      await t.relay("dev-vm", "build", send);
      const passed = [
        ["dev-vm", send],
        ["build", send],
      ];
      expect(t.runs).toStrictEqual(passed);
      for (const rq of [open, send, { cmd: "read", to: "a" }, { cmd: "list" }])
        for (const to of ["dev", "nope"]) {
          expect(await t.relay("build", to, rq)).toStrictEqual({
            error: T("paneRelay.err.notAllowed", {
              from: "build",
              machine: to,
            }),
          });
        }
      expect(t.runs).toStrictEqual(passed);
      expect(t.opens).toStrictEqual([]);
    });

    it("名乗れない送り元の頼みは、名乗りも系譜も付けずに送る（相手の serve が、どこにも届かせない）", async () => {
      // dev の serve が、build の serve と同じ serverId を言っている
      const t = setup({ devServer: "sid-build" });
      const by = { pane: "t1", ancestry };
      await t.relay("dev-vm", "build", send, by);
      await t.relay("dev-vm", "build", open, by);
      expect(t.runs).toStrictEqual([["build", send]]);
      expect(t.opens[0]![1]).not.toHaveProperty("ancestry");
    });
  });

  describe("ssh 先のマシンから手元の PC への頼み", () => {
    const by = { id: "r7", pane: "t4" };
    const asked: unknown[] = [];
    const allow = async (a: unknown) => {
      asked.push(a);
      return "allow" as const;
    };

    it("許していなければ、人に聞かずに断り、許し方を返す", async () => {
      const t = setup({ gate: { granted: () => false, askOpen: allow } });
      for (const rq of [open, send, { cmd: "list" }])
        expect(await t.relay("dev-vm", "local", rq, by)).toStrictEqual({
          error: T("paneRelay.err.localNotGranted", { from: "dev" }),
        });
      expect([...asked, ...t.opens, ...t.runs]).toStrictEqual([]);
    });

    it("人の答えを待てない古い serve・名乗れない頼みは、聞かずに断る", async () => {
      const tooOld = { error: T("err.session.tooOld", { machine: "dev" }) };
      const old = setup({ gate: { askOpen: allow }, cannotWait: true });
      expect(await old.relay("dev-vm", "local", open, by)).toStrictEqual(
        tooOld,
      );
      const t = setup({ gate: { askOpen: allow } });
      expect(await t.relay("dev-vm", "local", open)).toStrictEqual(tooOld);
      expect([...asked, ...old.opens, ...t.opens]).toStrictEqual([]);
    });

    it("人が許したら手元の PC で行う。「毎回聞く」を選んだら、作ったペインを覚える。断ったら行わない", async () => {
      const each: string[] = [];
      const answers = ["allow", "allow-ask", "deny"] as const;
      let n = 0;
      const t = setup({
        gate: {
          askOpen: async () => answers[n++]!,
          markAskEach: (server, pane) => each.push(`${server}/${pane}`),
        },
      });
      const ask = (rq: PaneRunRequest) => t.relay("dev-vm", "local", rq, by);
      expect(await ask(open)).toStrictEqual({ ok: true, id: "t8" });
      expect(each).toStrictEqual([]);
      await ask(open);
      expect(each).toStrictEqual(["sid-@local/t8"]);
      expect(await ask(open)).toStrictEqual({
        error: T("paneRelay.err.refused"),
      });
      expect(t.opens.map((o) => o[0])).toStrictEqual([LOCAL, LOCAL]);
      await ask(send);
      const from = { server: "sid-dev-vm", pane: "t4" };
      expect(t.runs).toStrictEqual([[LOCAL, { ...send, from }]]);
    });
  });
}
