import { describe, expect, it } from "vitest";

import type {
  PaneOpenRequest,
  PaneOrigin,
  PaneRunRequest,
} from "../../infrastructure/rpc/protocol.ts";
import {
  addMachine,
  localNamed,
  machineNames,
  machineTarget,
  fromConfig,
  localInAllowPaneTo,
  machineCliName,
  paneRelayAllowed,
  renameMachine,
  unknownAllowPaneTo,
  windowReachAllowed,
  type Machine,
} from "./machines.ts";
import { callerOrigin, createPaneRelay, type LocalGate } from "./paneRelay.ts";
import { LOCAL } from "./native.ts";

const machines: Machine[] = [
  { target: "dev-vm", name: "dev", fixed: true },
  { target: "build" },
];

describe("--machine のマシンの名前", () => {
  it("local は手元の PC。ほかは付けた名前、無ければ ssh の行き先", () => {
    expect(machineTarget(machines, "local")).toBe(LOCAL);
    expect(machineTarget(machines, "dev")).toBe("dev-vm");
    expect(machineTarget(machines, "build")).toBe("build");
    expect(machineTarget(machines, "dev-vm")).toBeUndefined();
    expect(machineTarget(machines, "nope")).toBeUndefined();
    expect(machineNames(machines)).toStrictEqual(["local", "dev", "build"]);
  });

  it("名前が local のマシンは選べず、名前の一覧にも出さない", () => {
    const list: Machine[] = [{ target: "pc", name: "local", fixed: true }];
    expect(machineTarget(list, "local")).toBe(LOCAL);
    expect(machineNames(list)).toStrictEqual(["local"]);
  });

  it("名前が local のマシンを知らせる（名前が無ければ ssh の行き先で見る。設定ファイルのものも、GUI で足したものも）", () => {
    expect(
      localNamed([
        { target: "a", name: "local", fixed: true },
        { target: "local" },
        { target: "local2", name: "other" },
        { target: "b" },
      ]),
    ).toStrictEqual(["a", "local"]);
    // 設定ファイルの一覧から作ったものも
    expect(
      localNamed(
        fromConfig([
          { ssh: "a", name: "local" },
          { ssh: "local", local: true },
        ]),
      ),
    ).toStrictEqual(["a", "local"]);
  });

  it("GUI で足す・名前を変えるときも local は断る", () => {
    expect("error" in addMachine([], "pc", "local")).toBeTruthy();
    expect("error" in addMachine([], "local")).toBeTruthy();
    expect("machines" in addMachine([], "local", "home")).toBeTruthy();
    expect(
      "error" in renameMachine([{ target: "pc" }], "pc", "local"),
    ).toBeTruthy();
    expect(
      "error" in renameMachine([{ target: "local", name: "x" }], "local", ""),
    ).toBeTruthy();
  });
});

function setup(opts: {
  connected?: boolean;
  old?: boolean;
  machines?: Machine[];
  /** マシンごとの serverId（書かなければ "sid-" と行き先） */
  serverIds?: Record<string, string>;
  /** ssh 先のマシンから手元の PC への頼みを通すかを決めるもの */
  gate?: LocalGate;
  /** 人の答えを待てない（pane.relay.wait の無い）古い serve のマシン */
  cannotWait?: string;
  /** list の答えのペイン */
  panes?: unknown[];
  /** 答えない相手（pane.run の返事が来ない）と、待つ時間 */
  hang?: boolean;
  waitMs?: number;
}) {
  const runs: { target: string; rq: PaneRunRequest }[] = [];
  const opens: { target: string; rq: PaneOpenRequest }[] = [];
  // pane.run に付けた、頼んだペインの名乗り（runs と同じ順）
  const froms: (PaneOrigin | undefined)[] = [];
  const session = (target: string) => ({
    connection: {
      hello: { serverId: opts.serverIds?.[target] ?? `sid-${target}` },
    },
    has: () => opts.cannotWait !== target,
    request: async (
      method: string,
      { from, ...rq }: PaneRunRequest & { from?: PaneOrigin },
      needs: string,
    ) => {
      expect([method, needs]).toStrictEqual(["pane.run", "pane.run"]);
      if (opts.old) throw new Error("too old");
      runs.push({ target, rq });
      froms.push(from);
      if (opts.hang) return new Promise<never>(() => {});
      if (rq.cmd === "list" && opts.panes)
        return { ok: true, panes: opts.panes };
      return { ok: true, id: "t3" };
    },
  });
  const relay = createPaneRelay({
    sessions: {
      sessions: () =>
        ({
          [LOCAL]: session(LOCAL),
          "dev-vm": session("dev-vm"),
          build: session("build"),
        }) as never,
      states: () =>
        ({
          [LOCAL]: { kind: "connected" },
          build: { kind: "connected" },
          "dev-vm": {
            kind: opts.connected === false ? "connecting" : "connected",
          },
        }) as never,
      machines: () => opts.machines ?? machines,
      labelOf: (t: string) => (t === "dev-vm" ? "dev" : t),
    },
    ...(opts.gate ? { local: opts.gate } : {}),
    ...(opts.waitMs !== undefined ? { waitMs: opts.waitMs } : {}),
    openTab: async (target, rq) => {
      opens.push({ target, rq });
      return rq.workspace === "bad"
        ? { error: "no workspace" }
        : { termId: "t8" };
    },
  });
  return { relay, runs, opens, froms };
}

describe("--machine の頼みの中継", () => {
  it("名前のマシンの serve に pane.run で送り、答えをそのまま返す", async () => {
    const t = setup({});
    const rq = { cmd: "send", to: "foo", text: "echo hi" };
    expect(await t.relay(LOCAL, " dev ", rq)).toStrictEqual({
      ok: true,
      id: "t3",
    });
    expect(await t.relay(LOCAL, "local", { cmd: "list" })).toStrictEqual({
      ok: true,
      id: "t3",
    });
    expect(t.runs).toStrictEqual([
      { target: "dev-vm", rq },
      { target: LOCAL, rq: { cmd: "list" } },
    ]);
  });

  it("open-tab は、そのマシンにタブを開く（フォルダが無ければ始めのフォルダ）", async () => {
    const t = setup({});
    expect(
      await t.relay(LOCAL, "dev", {
        cmd: "open-tab",
        workspace: "w",
        new: true,
        name: "a",
        argv: ["/bin/claude"],
      }),
    ).toStrictEqual({ ok: true, id: "t8" });
    expect(t.opens).toStrictEqual([
      {
        target: "dev-vm",
        rq: {
          id: "",
          workspace: "w",
          name: "a",
          dir: "",
          new: true,
          argv: ["/bin/claude"],
        },
      },
    ]);
    expect(
      await t.relay(LOCAL, "dev", {
        cmd: "open-tab",
        workspace: "bad",
        name: "a",
        cwd: "/src",
      }),
    ).toStrictEqual({ error: "no workspace" });
    expect(t.opens[1].rq.dir).toBe("/src");
    expect(t.runs.length).toBe(0);
  });

  it("無いマシン・つながっていないマシン・古い serve は、理由を返す", async () => {
    const t = setup({ connected: false });
    const nope = await t.relay(LOCAL, "nope", { cmd: "list" });
    expect(nope.error ?? "").toMatch(/nope/);
    expect(nope.error ?? "").toMatch(/local, dev, build/);
    expect((await t.relay(LOCAL, "dev", { cmd: "list" })).error ?? "").toMatch(
      /dev/,
    );
    expect(
      await setup({ old: true }).relay(LOCAL, "dev", { cmd: "list" }),
    ).toStrictEqual({
      error: "too old",
    });
    expect(t.runs.length).toBe(0);
  });
});

describe("ssh 先のマシンからの --machine の頼み", () => {
  // dev は build にだけ届いてよい。build は allow_pane_to を書いていない
  const allowBuild: Machine[] = [
    { target: "dev-vm", name: "dev", fixed: true, allowPaneTo: ["build"] },
    { target: "build" },
  ];
  const allowLocal: Machine[] = [
    { target: "dev-vm", name: "dev", fixed: true, allowPaneTo: ["local"] },
    { target: "build" },
  ];

  it("手元の PC からは、どのマシンにも中継してよい。自分のマシンを指すのもよい", () => {
    expect(paneRelayAllowed(machines, LOCAL, "dev-vm")).toBeTruthy();
    expect(paneRelayAllowed(machines, LOCAL, "build")).toBeTruthy();
    expect(paneRelayAllowed(machines, LOCAL, LOCAL)).toBeTruthy();
    expect(paneRelayAllowed(machines, "dev-vm", "dev-vm")).toBeTruthy();
    expect(paneRelayAllowed(machines, "build", "build")).toBeTruthy();
  });

  it("ssh 先のマシンからは、allow_pane_to に名前のある先にだけ中継してよい", () => {
    // 書いていなければ、手元の PC にもほかのマシンにも中継しない
    expect(!paneRelayAllowed(machines, "dev-vm", LOCAL)).toBeTruthy();
    expect(!paneRelayAllowed(machines, "dev-vm", "build")).toBeTruthy();
    expect(!paneRelayAllowed(machines, "build", LOCAL)).toBeTruthy();
    expect(!paneRelayAllowed(machines, "build", "dev-vm")).toBeTruthy();
    // 一覧に無いマシン（つないだことの無い行き先）からも中継しない
    expect(!paneRelayAllowed(machines, "unknown", LOCAL)).toBeTruthy();
    expect(paneRelayAllowed(allowBuild, "dev-vm", "build")).toBeTruthy();
    expect(!paneRelayAllowed(allowBuild, "dev-vm", LOCAL)).toBeTruthy();
    // 手元の PC は、設定に local と書いてあっても中継しない。人が時間を決めて許している間（granted）だけ
    expect(!paneRelayAllowed(allowLocal, "dev-vm", LOCAL)).toBeTruthy();
    expect(paneRelayAllowed(allowLocal, "dev-vm", LOCAL, true)).toBeTruthy();
    expect(paneRelayAllowed(machines, "dev-vm", LOCAL, true)).toBeTruthy();
    expect(!paneRelayAllowed(machines, "dev-vm", "build", true)).toBeTruthy();
    expect(localInAllowPaneTo(allowLocal)).toStrictEqual(["dev"]);
    expect(localInAllowPaneTo(allowBuild)).toStrictEqual([]);
    expect(!paneRelayAllowed(allowLocal, "dev-vm", "build")).toBeTruthy();
    // 許しは片方向（build から dev へは別に書く）
    expect(!paneRelayAllowed(allowBuild, "build", "dev-vm")).toBeTruthy();
  });

  it("allow_pane_to は設定ファイルの一覧から付く（書いていなければ付かない。Dialog で足したばかりのマシンにも付かない）", () => {
    const list = fromConfig([
      { ssh: "dev-vm", name: "dev", allowPaneTo: ["build"] },
      { ssh: "ci", allowPaneTo: [] },
      { ssh: "build", local: true },
    ]);
    expect(list).toStrictEqual([
      { target: "dev-vm", name: "dev", allowPaneTo: ["build"], fixed: true },
      { target: "ci", fixed: true },
      { target: "build" },
    ]);
    expect(paneRelayAllowed(list, "dev-vm", "build")).toBeTruthy();
    expect(!paneRelayAllowed(list, "ci", "build")).toBeTruthy();
    expect(!paneRelayAllowed(list, "build", LOCAL)).toBeTruthy();
  });

  it("allow_pane_to の、どのマシンの名前でもない語を知らせる", () => {
    expect(unknownAllowPaneTo(machines)).toStrictEqual([]);
    expect(unknownAllowPaneTo(allowLocal)).toStrictEqual([]);
    expect(
      unknownAllowPaneTo([
        {
          target: "dev-vm",
          name: "dev",
          fixed: true,
          // 名前でなく ssh の行き先で書いたもの（dev-vm）も、名前ではないので知らせる
          allowPaneTo: ["local", "buld", "build", "dev-vm"],
        },
        { target: "build" },
      ]),
    ).toStrictEqual([{ machine: "dev", names: ["buld", "dev-vm"] }]);
  });

  it("許していない先への頼みは、何もせずに断る（open-tab・send・read・list のどれも）", async () => {
    const t = setup({});
    for (const rq of [
      {
        cmd: "open-tab",
        workspace: "w",
        new: true,
        name: "a",
        argv: ["/bin/sh"],
      },
      { cmd: "send", to: "foo", text: "echo hi" },
      { cmd: "read", to: "foo" },
      { cmd: "list" },
    ]) {
      for (const to of ["local", "build"]) {
        const r = await t.relay("dev-vm", to, rq);
        expect(r.error ?? "", `${rq.cmd} ${to}`).toMatch(
          to === "local" ? /machine dialog/ : /allow_pane_to/,
        );
        expect(r.ok).toBeUndefined();
      }
    }
    expect(t.runs.length).toBe(0);
    expect(t.opens.length).toBe(0);
  });

  it("断るときは、その名前のマシンがあるかも、マシンの名前の一覧も教えない", async () => {
    const t = setup({});
    const nope = await t.relay("dev-vm", "nope", { cmd: "list" });
    const build = await t.relay("dev-vm", "build", { cmd: "list" });
    expect(nope.error ?? "").toMatch(/allow_pane_to/);
    expect(
      nope.error?.replaceAll("nope", "build"),
      "無い名前と、許していない名前で、同じ文を返す",
    ).toBe(build.error);
    expect(build.error ?? "").not.toMatch(/local, dev, build/);
  });

  it("許した先には中継する。許していない先は断る", async () => {
    const t = setup({ machines: allowBuild });
    const rq = { cmd: "send", to: "foo", text: "echo hi" };
    expect(await t.relay("dev-vm", "build", rq)).toStrictEqual({
      ok: true,
      id: "t3",
    });
    expect((await t.relay("dev-vm", "local", rq)).error ?? "").toMatch(
      /machine dialog/,
    );
    expect(t.runs).toStrictEqual([{ target: "build", rq }]);

    // 設定に local と書いてあっても、手元の PC には中継しない
    const l = setup({ machines: allowLocal });
    expect(
      (
        await l.relay("dev-vm", "local", {
          cmd: "open-tab",
          workspace: "w",
          name: "a",
        })
      ).error ?? "",
    ).toMatch(/machine dialog/);
    expect(
      (await l.relay("dev-vm", "build", { cmd: "list" })).error ?? "",
    ).toMatch(/allow_pane_to/);
    expect(l.opens.length).toBe(0);
    expect(l.runs.length).toBe(0);
  });

  it("自分のマシンを指した頼みは、書いていなくても通す", async () => {
    const t = setup({});
    expect(await t.relay("dev-vm", "dev", { cmd: "list" })).toStrictEqual({
      ok: true,
      id: "t3",
    });
    expect(t.runs).toStrictEqual([{ target: "dev-vm", rq: { cmd: "list" } }]);
  });
});

describe("頼んだペインの名乗り（届くペインの範囲を、相手の serve が決めるためのもの）", () => {
  const ids = { [LOCAL]: "sid-local", "dev-vm": "sid-dev", build: "sid-build" };

  it("頼みを送ってきた接続の serverId と、頼んだペインの id で名乗る", () => {
    expect(callerOrigin(ids, LOCAL, "t1")).toStrictEqual({
      server: "sid-local",
      pane: "t1",
    });
    expect(callerOrigin(ids, "dev-vm", "t4")).toStrictEqual({
      server: "sid-dev",
      pane: "t4",
    });
  });

  it("ペインの id が無い（古い serve）・つながっていないマシンは名乗らない", () => {
    expect(callerOrigin(ids, "dev-vm", undefined)).toBeUndefined();
    expect(callerOrigin(ids, "dev-vm", "")).toBeUndefined();
    expect(callerOrigin(ids, "gone", "t1")).toBeUndefined();
    expect(
      callerOrigin({ ...ids, build: undefined }, "build", "t1"),
    ).toBeUndefined();
  });

  it("ssh 先の serve が、ほかのマシンと同じ serverId を言うなら名乗らない。手元の PC は名乗る", () => {
    const forged = { ...ids, "dev-vm": "sid-local" };
    expect(callerOrigin(forged, "dev-vm", "t1")).toBeUndefined();
    expect(callerOrigin(forged, LOCAL, "t1")).toStrictEqual({
      server: "sid-local",
      pane: "t1",
    });
    const same = { ...ids, build: "sid-dev" };
    expect(callerOrigin(same, "dev-vm", "t1")).toBeUndefined();
    expect(callerOrigin(same, "build", "t1")).toBeUndefined();
  });

  it("pane.run に名乗りを付け、open-tab には系譜をそのまま渡す", async () => {
    const t = setup({});
    await t.relay(LOCAL, "dev", { cmd: "read", to: "foo" }, { pane: "t2" });
    expect(t.froms).toStrictEqual([{ server: "sid-@local", pane: "t2" }]);
    const ancestry = [
      { server: "sid-@local", pane: "t1" },
      { server: "sid-@local", pane: "t2" },
    ];
    await t.relay(
      LOCAL,
      "dev",
      { cmd: "open-tab", workspace: "w", name: "a" },
      { pane: "t2", ancestry },
    );
    expect(t.opens[0].rq.ancestry).toStrictEqual(ancestry);
  });

  it("名乗れない送り元の頼みは、名乗りも系譜も付けずに送る（相手の serve が、どこにも届かせない）", async () => {
    const allow: Machine[] = [
      { target: "dev-vm", name: "dev", fixed: true, allowPaneTo: ["build"] },
      { target: "build" },
    ];
    // dev の serve が、build の serve と同じ serverId を言っている
    const t = setup({
      machines: allow,
      serverIds: { build: "same", "dev-vm": "same" },
    });
    await t.relay(
      "dev-vm",
      "build",
      { cmd: "read", to: "foo" },
      { pane: "t1" },
    );
    expect(t.froms).toStrictEqual([undefined]);
    await t.relay(
      "dev-vm",
      "build",
      { cmd: "open-tab", workspace: "w", name: "a" },
      { pane: "t1", ancestry: [{ server: "same", pane: "t1" }] },
    );
    expect(t.opens[0].rq.ancestry).toBeUndefined();
    // 古い serve（ペインの id を付けない）も同じ
    const old = setup({ machines: allow });
    await old.relay("dev-vm", "build", { cmd: "list" });
    expect(old.froms).toStrictEqual([undefined]);
  });
});

describe("ssh 先のマシンから手元の PC への頼み（時間を決めた許可と、人への問い）", () => {
  type OpenAsk = Parameters<LocalGate["askOpen"]>[0];
  type OpAsk = Parameters<LocalGate["askOp"]>[0];
  /** 問いに answers の順で答える門。聞かれた中身と、「毎回聞く」にしたペインを覚える。 */
  function gateOf(o: {
    granted?: () => boolean;
    open?: ("allow" | "allow-ask" | "deny")[];
    op?: boolean[];
    each?: string[];
  }) {
    const asked: (OpenAsk | OpAsk)[] = [];
    const each = new Set(o.each ?? []);
    const gate: LocalGate = {
      granted: () => (o.granted ? o.granted() : true),
      askOpen: async (a) => {
        asked.push(a);
        return o.open?.shift() ?? "deny";
      },
      askOp: async (a) => {
        asked.push(a);
        return o.op?.shift() ?? false;
      },
      anyAskEach: () => each.size > 0,
      mustAskEach: (server, pane, from) =>
        [pane, ...from].some((p) => each.has(`${server}/${p}`)),
      markAskEach: (server, pane) => void each.add(`${server}/${pane}`),
    };
    return { gate, asked, each };
  }
  const open = {
    cmd: "open-tab",
    workspace: "w",
    new: true,
    name: "a",
    cwd: "/src",
    argv: ["/bin/sh", "-c", "echo hi"],
  };
  const by = { id: "r7", pane: "t4" };

  it("許していなければ、人に聞かずに断り、許し方を返す", async () => {
    const g = gateOf({ granted: () => false, open: ["allow"] });
    const t = setup({ gate: g.gate });
    for (const rq of [
      open,
      { cmd: "send", to: "a", text: "x" },
      { cmd: "list" },
    ]) {
      const r = await t.relay("dev-vm", "local", rq, by);
      expect(r.error ?? "", rq.cmd).toMatch(/machine dialog/);
    }
    expect(g.asked.length).toBe(0);
    expect(t.opens.length).toBe(0);
    expect(t.runs.length).toBe(0);
  });

  it("ペインを作る頼みは、中身を全部見せて聞く。断ったら作らない", async () => {
    const g = gateOf({ open: ["deny"] });
    const t = setup({ gate: g.gate });
    const r = await t.relay("dev-vm", "local", open, by);
    expect(r.error ?? "").toMatch(/did not allow/);
    expect(g.asked).toStrictEqual([
      {
        kind: "open",
        id: "r7",
        from: "dev-vm",
        workspace: "w",
        isNew: true,
        name: "a",
        cwd: "/src",
        argv: ["/bin/sh", "-c", "echo hi"],
      },
    ]);
    expect(t.opens.length).toBe(0);
  });

  it("許したら手元の PC に作る。「毎回聞く」を選んだら、作ったペインを覚える", async () => {
    const g = gateOf({ open: ["allow", "allow-ask"] });
    const t = setup({ gate: g.gate });
    const ancestry = [{ server: "sid-dev-vm", pane: "t4" }];
    expect(
      await t.relay("dev-vm", "local", open, { ...by, ancestry }),
    ).toStrictEqual({ ok: true, id: "t8" });
    expect(t.opens[0].target).toBe(LOCAL);
    expect(t.opens[0].rq.ancestry).toStrictEqual(ancestry);
    expect(g.each.size).toBe(0);
    await t.relay("dev-vm", "local", open, { ...by, ancestry });
    expect([...g.each]).toStrictEqual(["sid-@local/t8"]);
  });

  it("「毎回聞く」ペインが無ければ、操作は聞かずに送る（名乗りを付ける）", async () => {
    const g = gateOf({});
    const t = setup({ gate: g.gate });
    const rq = { cmd: "send", to: "a", text: "echo hi" };
    expect(await t.relay("dev-vm", "local", rq, by)).toStrictEqual({
      ok: true,
      id: "t3",
    });
    expect(g.asked.length).toBe(0);
    expect(t.runs).toStrictEqual([{ target: LOCAL, rq }]);
    expect(t.froms).toStrictEqual([{ server: "sid-dev-vm", pane: "t4" }]);
  });

  it("「毎回聞く」ペインと、そこから作られたペインへの操作は、中身を見せて聞く。聞いたペインを id で指して送る", async () => {
    const panes = [
      { id: "t8", name: "a", openedFrom: [] },
      { id: "t9", name: "child", openedFrom: ["t8"] },
      { id: "t5", name: "other", openedFrom: [] },
    ];
    const g = gateOf({ each: ["sid-@local/t8"], op: [true, false, true] });
    const t = setup({ gate: g.gate, panes });
    // 「毎回聞く」ペイン：許す
    expect(
      await t.relay(
        "dev-vm",
        "local",
        { cmd: "send", to: "a", text: "ls" },
        by,
      ),
    ).toStrictEqual({ ok: true, id: "t3" });
    // そこから作られたペイン：断る
    const no = await t.relay(
      "dev-vm",
      "local",
      { cmd: "keys", to: "child", keys: ["ctrl+c"] },
      by,
    );
    expect(no.error ?? "").toMatch(/did not allow/);
    // 聞かないペイン：聞かずに送る
    await t.relay("dev-vm", "local", { cmd: "read", to: "other" }, by);
    expect(
      g.asked.map((a) =>
        a.kind === "op" ? [a.cmd, a.pane, a.text, a.keys] : a,
      ),
    ).toStrictEqual([
      ["send", "a", "ls", undefined],
      ["keys", "child", undefined, ["ctrl+c"]],
    ]);
    expect(
      t.runs.filter((r) => r.rq.cmd !== "list").map((r) => r.rq),
    ).toStrictEqual([
      { cmd: "send", to: "t8", text: "ls" },
      { cmd: "read", to: "other" },
    ]);
    // list は聞かない
    await t.relay("dev-vm", "local", { cmd: "list" }, by);
    expect(g.asked.length).toBe(2);
  });

  it("聞いている間に許可が終わったら、許すと答えても断る", async () => {
    let granted = true;
    const g = gateOf({ granted: () => granted });
    g.gate.askOpen = async () => {
      granted = false;
      return "allow";
    };
    const t = setup({ gate: g.gate });
    const r = await t.relay("dev-vm", "local", open, by);
    expect(r.error ?? "").toMatch(/did not allow/);
    expect(t.opens.length).toBe(0);
  });

  it("人の答えを待てない古い serve・名乗れない頼みは、聞かずに断る", async () => {
    const g = gateOf({ open: ["allow"] });
    const old = setup({ gate: g.gate, cannotWait: "dev-vm" });
    expect((await old.relay("dev-vm", "local", open, by)).error ?? "").toMatch(
      /too old/,
    );
    const t = setup({ gate: g.gate });
    expect(
      (await t.relay("dev-vm", "local", open, { id: "r1" })).error ?? "",
    ).toMatch(/too old/);
    expect(g.asked.length).toBe(0);
  });

  it("相手のマシンが答えなければ、時間で断る", async () => {
    const t = setup({ hang: true, waitMs: 5 });
    const r = await t.relay(LOCAL, "dev", { cmd: "read", to: "x" }, by);
    expect(r.error ?? "").toMatch(/did not answer in time/);
  });
});

describe("Window に頼むコマンド（kisui tab など）", () => {
  const list: Machine[] = [
    { target: "dev-vm", name: "dev", allowPaneTo: ["build", "local"] },
    { target: "build" },
  ];

  it("届く Machine は --machine と同じ：手元の PC からは全部、リモートからは自分と allow_pane_to の先", () => {
    for (const to of [LOCAL, "dev-vm", "build"])
      expect(windowReachAllowed(list, LOCAL, to, false)).toBe(true);
    expect(windowReachAllowed(list, "dev-vm", "dev-vm", false)).toBe(true);
    expect(windowReachAllowed(list, "dev-vm", "build", false)).toBe(true);
    expect(windowReachAllowed(list, "build", "dev-vm", false)).toBe(false);
  });

  it("手元の PC の Tab には、人が時間を決めて許している間だけ届く（allow_pane_to の local は数えない）", () => {
    expect(windowReachAllowed(list, "dev-vm", LOCAL, false)).toBe(false);
    expect(windowReachAllowed(list, "dev-vm", LOCAL, true)).toBe(true);
    expect(windowReachAllowed(list, "build", LOCAL, true)).toBe(true);
  });

  it("Machine の CLI での名前は、--machine で選ぶ名前", () => {
    expect(machineCliName(list, LOCAL)).toBe("local");
    expect(machineCliName(list, "dev-vm")).toBe("dev");
    expect(machineCliName(list, "build")).toBe("build");
  });
});
