// Detached Window に置いた Terminal tab の中継（detachedRelay.ts。#609）を、偽の native 側と偽の kisui serve で確かめる。
// native 側が確かめること（ほかのタブのものを断る）は、native 側のテスト（native/src/detached_term.rs）が見る。
import { describe, expect, it } from "vitest";

import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  TermInfo,
  Workspace,
} from "#desktop/infrastructure/rpc/protocol.ts";
import { createAppPort } from "#desktop/features/apps/link.ts";
import type { TermEvent } from "#desktop/features/sessions/session.ts";
import {
  DetachedTermClient,
  TermRelay,
  type DetachedTermOs,
  type DetachedTermState,
  type FromDetached,
  type Refused,
  type RelayAppSession,
  type RelaySession,
  type ToDetached,
} from "#desktop/features/serve-panes/detachedRelay.ts";
import {
  TermGroup,
  type RunningPane,
} from "#desktop/features/serve-panes/group.ts";
import { encodeBase64, newTermLink, TermLink, type TermSink } from "./link.ts";

const enc = new TextEncoder();
const dec = new TextDecoder();
const b64 = (s: string) => encodeBase64(enc.encode(s));

/** 待っている処理（native 側への頼み・返事）が済むまで待つ。 */
async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
}

function workspace(id: string, terms: string[], more = {}): Workspace {
  return { id, folder: "/w", kind: "cwd", name: id, terms, ...more };
}

function info(termId: string, workspaceId: string): TermInfo {
  return {
    termId,
    pid: 1,
    cwd: "/w",
    workspaceId,
    title: "",
    cols: 80,
    rows: 24,
    alive: true,
  };
}

/** 偽の kisui serve への接続。要求と term.ack を覚え、返事は handlers で決める。 */
function fakeSession() {
  const calls: { method: string; params: any }[] = [];
  const acks: { termId: string; seq: number }[] = [];
  const handlers: Record<string, (params: any) => unknown> = {
    "term.attach": () => ({ seq: 0, snapshot: "", cols: 80, rows: 24 }),
    "term.list": () => ({
      terms: [info("t1", "w1"), info("t2", "w1"), info("t9", "w2")],
    }),
    "term.input": () => ({}),
    "term.resize": () => ({}),
    "term.create": () => ({ termId: "t3", pid: 3, cwd: "/w" }),
  };
  const session: RelaySession & { state: { kind: string } } = {
    state: { kind: "connected" },
    async request(method, params) {
      calls.push({ method, params });
      const h = handlers[method];
      if (!h) throw new Error(`unexpected ${method}`);
      const r = h(params);
      if (r instanceof Error) throw r;
      return r;
    },
    ackTerm(termId, seq) {
      acks.push({ termId, seq });
    },
  };
  return { session, calls, acks, handlers };
}

/**
 * Main Window の画面の側（TermRelay）と、偽の native 側。native 側の代わりに、渡されたものを順に覚える（deliver は、次の回まで待たせる
 * ことで、native 側への頼みが 1 つずつであることを見る）。
 */
function fakeMain(
  opts: {
    list?: Record<string, Workspace[] | undefined>;
    sessions?: Record<string, RelaySession | undefined>;
  } = {},
) {
  const serve = fakeSession();
  const sessions: Record<string, RelaySession | undefined> = opts.sessions ?? {
    m1: serve.session,
  };
  const list: Record<string, Workspace[] | undefined> = opts.list ?? {
    m1: [workspace("w1", ["t1", "t2"]), workspace("w2", ["t9"])],
  };
  const delivered: { label: string; messages: ToDetached[] }[] = [];
  const released: string[] = [];
  let changes = 0;
  /** App のペインについて、kisui serve に届いたもの */
  const appCalls: { method: string; params: any }[] = [];
  const apps: RelayAppSession = {
    async request(method, params) {
      appCalls.push({ method, params });
      return { pid: 7, received: 0, view: 1 } as never;
    },
    notifyApp: (method, params) => void appCalls.push({ method, params }),
  };
  /** Detached Window の画面の側（つないでいれば、渡されたものを受ける） */
  let toDetached: ((messages: ToDetached[]) => void) | undefined;
  const relay = new TermRelay({
    os: {
      async deliver(label, _tab, messages) {
        delivered.push({ label, messages });
        await new Promise((r) => setTimeout(r, 0));
        toDetached?.(messages);
      },
      async release({ workspace }) {
        released.push(workspace);
      },
    },
    session: (m) => sessions[m],
    appSession: (m) => (m === "m1" ? apps : undefined),
    workspaces: (m) => list[m],
    onChange: () => changes++,
  });
  return {
    relay,
    serve,
    sessions,
    list,
    delivered,
    released,
    changes: () => changes,
    appCalls,
    /** 渡したものの全部（まとめを開いて、順に） */
    sent: () => delivered.flatMap((d) => d.messages),
    connect(h: (messages: ToDetached[]) => void) {
      toDetached = h;
    },
  };
}

/** Main Window の側と、Detached Window の画面の側（DetachedTermClient）を、偽の native 側でつなぐ。refuse は、native 側が断るものを決める。 */
async function fakePair(
  refuse: (m: FromDetached) => string | undefined = () => undefined,
) {
  const main = fakeMain();
  main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
  const sentBatches: FromDetached[][] = [];
  const os: DetachedTermOs = {
    async send(messages) {
      sentBatches.push(messages);
      await new Promise((r) => setTimeout(r, 0));
      const refused: Refused[] = [];
      const pass = messages.filter((m, index) => {
        const reason = refuse(m);
        if (reason === undefined) return true;
        refused.push({
          index,
          id: m.kind === "request" ? m.id : null,
          reason,
        });
        return false;
      });
      main.relay.fromDetached("d1", W1, pass);
      return refused;
    },
    async onMessages(h) {
      main.connect(h);
      return () => main.connect(() => {});
    },
  };
  const client = new DetachedTermClient(os, "c1");
  const states: DetachedTermState[] = [];
  client.onState((s) => states.push(s));
  await client.start();
  await settle();
  return { main, client, states, sentBatches };
}

/** Window d1 が持つタブ。 */
const W1 = { machine: "m1", workspace: "w1" };

/** 書いたものを溜める偽の画面。done は手で呼ぶ（coneko-term の書き終わり）。 */
function fakeSink() {
  const out: string[] = [];
  const pending: (() => void)[] = [];
  const sink: TermSink = {
    write(data, done) {
      out.push(dec.decode(data));
      pending.push(done);
    },
    notice(text) {
      out.push(text);
    },
    reset() {
      out.length = 0;
    },
  };
  return {
    sink,
    text: () => out.join(""),
    waiting: () => pending.length,
    flush: () => pending.splice(0).forEach((f) => f()),
  };
}

const output = (termId: string, seq: number, data: string): TermEvent => ({
  method: "term.output",
  params: { termId, seq, data: b64(data) },
});

describe("TermRelay（Main Window の画面の側）", () => {
  it("Detached Window の画面が動き出したら、タブの状態を渡す。ペインの並びを決める部分だけで、ほかのタブのものは渡さない", async () => {
    const main = fakeMain({
      list: {
        m1: [
          workspace("w1", ["t1", "t2"], {
            branch: "main",
            titles: { t1: "a" },
            places: { t2: { target: "t1", dir: "down" } },
            focused: "t2",
          }),
          workspace("w2", ["t9"]),
        ],
      },
    });
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    expect(main.relay.holder("m1", "w1")).toBe("d1");
    expect(main.relay.holder("m1", "w2")).toBeUndefined();
    expect(main.changes()).toBe(1);
    // 画面が動き出す前は、何も渡さない（画面は聞いていない）
    main.relay.listChanged("m1");
    main.relay.termEvent("m1", output("t1", 1, "a"));
    await settle();
    expect(main.delivered).toStrictEqual([]);

    main.relay.fromDetached("d1", W1, [{ kind: "hello", client: "c1" }]);
    await settle();
    expect(main.delivered).toStrictEqual([
      {
        label: "d1",
        messages: [
          {
            kind: "state",
            workspace: {
              id: "w1",
              terms: ["t1", "t2"],
              titles: { t1: "a" },
              places: { t2: { target: "t1", dir: "down" } },
              focused: "t2",
            },
            connected: true,
          },
        ],
      },
    ]);
  });

  it("そのタブのターミナルの通知だけを、届いた順に渡す。ほかのタブ・ほかのマシンのものは渡さない", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [{ kind: "hello", client: "c1" }]);
    await settle();
    main.delivered.length = 0;
    main.relay.termEvent("m1", output("t1", 1, "a"));
    main.relay.termEvent("m1", output("t9", 1, "x"));
    main.relay.termEvent("m2", output("t1", 1, "y"));
    main.relay.termEvent("m1", output("t2", 1, "b"));
    main.relay.termEvent("m1", output("t1", 2, "c"));
    await settle();
    expect(
      main.sent().map((m) => m.kind === "event" && [m.params.termId, m.params]),
    ).toStrictEqual([
      ["t1", output("t1", 1, "a").params],
      ["t2", output("t2", 1, "b").params],
      ["t1", output("t1", 2, "c").params],
    ]);
    // native 側への頼みは 1 つずつ：最初の 1 つのあとは、溜まった分をまとめて送る
    expect(main.delivered.map((d) => d.messages.length)).toStrictEqual([1, 2]);
  });

  it("ワークスペースの一覧が変わったら状態を渡し直す。ペインに関わらない変化では渡し直さない", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [{ kind: "hello", client: "c1" }]);
    await settle();
    main.delivered.length = 0;
    // ブランチが変わっただけ・ほかのタブが変わっただけ
    main.list.m1 = [
      workspace("w1", ["t1", "t2"], { branch: "next" }),
      workspace("w2", ["t9", "t10"]),
    ];
    main.relay.listChanged("m1");
    await settle();
    expect(main.delivered).toStrictEqual([]);
    // ペインが閉じた。閉じたターミナルの出力は、もう渡さない
    main.list.m1 = [workspace("w1", ["t2"]), workspace("w2", ["t9", "t10"])];
    main.relay.listChanged("m1");
    main.relay.termEvent("m1", output("t1", 1, "a"));
    main.relay.termEvent("m1", output("t2", 1, "b"));
    await settle();
    expect(main.sent()).toStrictEqual([
      {
        kind: "state",
        workspace: { id: "w1", terms: ["t2"] },
        connected: true,
      },
      { kind: "event", ...output("t2", 1, "b") },
    ]);
  });

  it("要求を kisui serve に送り、返事を同じ id で返す。失敗は理由のコードごと返す", async () => {
    const main = fakeMain();
    main.serve.handlers["term.resize"] = () =>
      new RpcError({ code: ErrorCode.NotFound, message: "no such terminal" });
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c1" },
      {
        kind: "request",
        id: 7,
        method: "term.input",
        params: { termId: "t1", data: "YQ==" },
      },
      {
        kind: "request",
        id: 8,
        method: "term.resize",
        params: { termId: "t1", cols: 80, rows: 24 },
      },
      { kind: "ack", termId: "t1", seq: 42 },
    ]);
    await settle();
    expect(main.serve.calls).toStrictEqual([
      { method: "term.input", params: { termId: "t1", data: "YQ==" } },
      { method: "term.resize", params: { termId: "t1", cols: 80, rows: 24 } },
    ]);
    expect(main.serve.acks).toStrictEqual([{ termId: "t1", seq: 42 }]);
    expect(main.sent().slice(1)).toStrictEqual([
      { kind: "reply", id: 7, client: "c1", result: {} },
      {
        kind: "reply",
        id: 8,
        client: "c1",
        error: {
          code: ErrorCode.NotFound,
          message: "no such terminal",
          data: undefined,
        },
      },
    ]);
  });

  it("term.list の返事は、そのタブのターミナルだけにする", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c1" },
      { kind: "request", id: 1, method: "term.list", params: {} },
    ]);
    await settle();
    expect(main.sent().slice(1)).toStrictEqual([
      {
        kind: "reply",
        id: 1,
        client: "c1",
        result: { terms: [info("t1", "w1"), info("t2", "w1")] },
      },
    ]);
  });

  it("term.create で足したターミナルは、返事より先に知らせ、一覧が届く前でも出力を渡す", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c1" },
      {
        kind: "request",
        id: 1,
        method: "term.create",
        params: { workspaceId: "w1", cols: 80, rows: 24 },
      },
    ]);
    await settle();
    main.relay.termEvent("m1", output("t3", 1, "a"));
    await settle();
    expect(
      main
        .sent()
        .slice(1)
        .map((m) => (m.kind === "event" ? "event" : m)),
    ).toStrictEqual([
      { kind: "pane", id: "t3" },
      {
        kind: "reply",
        id: 1,
        client: "c1",
        result: { termId: "t3", pid: 3, cwd: "/w" },
      },
      "event",
    ]);
  });

  it("つないでいないマシンへの要求は、失敗として返す。切れている間は、Window を閉じない", async () => {
    const main = fakeMain();
    main.serve.session.state = { kind: "reconnecting" };
    main.serve.handlers["term.input"] = () => new Error("not connected");
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    // 切れている間は、一覧に無くても閉じない（つなぎ直せば続けられる）
    main.list.m1 = [];
    main.relay.listChanged("m1");
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c1" },
      {
        kind: "request",
        id: 1,
        method: "term.input",
        params: { termId: "t1", data: "YQ==" },
      },
    ]);
    await settle();
    expect(main.released).toStrictEqual([]);
    expect(main.sent()).toStrictEqual([
      { kind: "state", workspace: null, connected: false },
      {
        kind: "reply",
        id: 1,
        client: "c1",
        error: { code: ErrorCode.InternalError, message: "not connected" },
      },
    ]);
    // つなぎ直したら、状態を渡し直して、画面の状態を取り直させる
    main.delivered.length = 0;
    main.list.m1 = [workspace("w1", ["t1"])];
    main.serve.session.state = { kind: "connected" };
    main.relay.sessionChanged("m1");
    await settle();
    expect(main.sent()).toStrictEqual([
      {
        kind: "state",
        workspace: { id: "w1", terms: ["t1"] },
        connected: true,
      },
      { kind: "connected" },
    ]);
  });

  it("タブが閉じた（つながっている kisui serve の一覧から消えた）ら、持っている Window を閉じる", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [{ kind: "hello", client: "c1" }]);
    await settle();
    main.delivered.length = 0;
    main.list.m1 = [workspace("w2", ["t9"])];
    main.relay.listChanged("m1");
    await settle();
    expect(main.released).toStrictEqual(["w1"]);
    expect(main.sent()).toStrictEqual([
      { kind: "state", workspace: null, connected: false },
    ]);
    // 閉じたことは native 側の知らせで届き、そこで忘れる
    main.relay.moved({ machine: "m1", workspace: "w1", label: null });
    expect(main.relay.holder("m1", "w1")).toBeUndefined();
    expect(main.changes()).toBe(2);
    main.relay.fromDetached("d1", W1, [{ kind: "hello", client: "c1" }]);
    main.relay.termEvent("m1", output("t1", 1, "a"));
    await settle();
    expect(main.delivered.length).toBe(1);
  });

  it("接続を外したマシンのタブ・無いタブは、持たせた Window から外す", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    // 無いワークスペース・つないでいないマシン
    main.relay.moved({ machine: "m1", workspace: "nope", label: "d2" });
    main.relay.moved({ machine: "m9", workspace: "w1", label: "d3" });
    expect(main.released).toStrictEqual(["nope", "w1"]);
    main.sessions.m1 = undefined;
    main.relay.sessionChanged("m1");
    expect(main.released).toStrictEqual(["nope", "w1", "w1", "nope"]);
  });

  it("返事を待つ間にタブが Main Window に戻ったら、返事は渡さない", async () => {
    const main = fakeMain();
    let answer: ((v: unknown) => void) | undefined;
    main.serve.handlers["term.attach"] = () => new Promise((r) => (answer = r));
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c1" },
      {
        kind: "request",
        id: 1,
        method: "term.attach",
        params: { termId: "t1" },
      },
    ]);
    await settle();
    main.delivered.length = 0;
    main.relay.moved({ machine: "m1", workspace: "w1", label: null });
    answer!({ seq: 0, snapshot: "", cols: 80, rows: 24 });
    await settle();
    expect(main.delivered).toStrictEqual([]);
  });
});

describe("DetachedTermClient（Detached Window の画面の側）と TermRelay をつないで", () => {
  it("動き出したら状態を頼み、受け取る", async () => {
    const { states, sentBatches } = await fakePair();
    expect(sentBatches).toStrictEqual([[{ kind: "hello", client: "c1" }]]);
    expect(states).toStrictEqual([
      { workspace: { id: "w1", terms: ["t1", "t2"] }, connected: true },
    ]);
  });

  it("要求は Main Window の画面を通って kisui serve に届き、返事が戻る。順は変わらない", async () => {
    const { main, client } = await fakePair();
    const results = await Promise.all([
      client.request("term.input", { termId: "t1", data: b64("a") }),
      client.request("term.input", { termId: "t1", data: b64("b") }),
      client.request("term.input", { termId: "t1", data: b64("c") }),
      client.request("term.list", {}),
    ]);
    expect(
      main.serve.calls.map((c) => c.params.data ?? c.method),
    ).toStrictEqual([b64("a"), b64("b"), b64("c"), "term.list"]);
    expect(results[3]).toStrictEqual({
      terms: [info("t1", "w1"), info("t2", "w1")],
    });
  });

  it("kisui serve が断った要求は、同じコードの RpcError で失敗する", async () => {
    const { main, client } = await fakePair();
    main.serve.handlers["term.create"] = () =>
      new RpcError({ code: ErrorCode.Busy, message: "too small" });
    await expect(
      client.request("term.create", { workspaceId: "w1", cols: 80, rows: 24 }),
    ).rejects.toSatisfy(
      (e) => e instanceof RpcError && e.code === ErrorCode.Busy,
    );
  });

  it("native 側が断った要求（ほかのタブのターミナルへの入力）は、kisui serve に届かず、not_found で失敗する。一緒に送ったほかの要求は通る", async () => {
    const { main, client } = await fakePair((m) =>
      m.kind === "request" && (m.params as { termId?: string }).termId === "t9"
        ? "term.input: not a terminal of this window's tab"
        : undefined,
    );
    const first = client.request("term.input", {
      termId: "t1",
      data: b64("a"),
    });
    const other = client.request("term.input", {
      termId: "t9",
      data: b64("x"),
    });
    const last = client.request("term.input", { termId: "t1", data: b64("b") });
    await expect(other).rejects.toSatisfy(
      (e) => e instanceof RpcError && e.code === ErrorCode.NotFound,
    );
    await Promise.all([first, last]);
    expect(main.serve.calls.map((c) => c.params.termId)).toStrictEqual([
      "t1",
      "t1",
    ]);
  });

  it("タブを持たされた知らせ（onHeld）で、タブの状態を頼み直す（最初の hello が、タブを持たされる前で断られていたときのため）", async () => {
    const sent: FromDetached[][] = [];
    let held: (() => void) | undefined;
    let holding = false;
    const os: DetachedTermOs = {
      send: async (messages) => {
        if (!holding) throw new Error("no terminal tab in this window");
        sent.push(messages);
        return [];
      },
      onMessages: async () => () => {},
      onHeld: async (h) => {
        held = h;
        return () => (held = undefined);
      },
    };
    const client = new DetachedTermClient(os, "c1");
    await client.start();
    await settle();
    expect(sent, "タブを持つ前の hello は、native 側に断られる").toStrictEqual(
      [],
    );
    holding = true;
    held?.();
    await settle();
    expect(sent).toStrictEqual([[{ kind: "hello", client: "c1" }]]);
    client.dispose();
    expect(held, "やめたら、聞くのもやめる").toBeUndefined();
  });

  it("native 側に渡せなかった要求（この Window がタブを持っていない）は失敗する。やめたあとの要求も失敗する", async () => {
    const os: DetachedTermOs = {
      send: async () => {
        throw new Error("no terminal tab in this window");
      },
      onMessages: async () => () => {},
    };
    const client = new DetachedTermClient(os, "c1");
    await client.start();
    await expect(client.request("term.list", {})).rejects.toThrow(
      /no terminal tab/,
    );
    client.dispose();
    await expect(client.request("term.list", {})).rejects.toThrow(/closed/);
  });

  it("流量の調整は端から端まで 1 本：term.ack は、Detached Window の画面が書き終えた分だけ kisui serve に届く", async () => {
    const { main, client } = await fakePair();
    const link = new TermLink(client, "t1");
    client.onEvent((e) => link.handle(e));
    const screen = fakeSink();
    link.bind(screen.sink);
    await settle();
    main.serve.calls.length = 0;

    // kisui serve が、まとめて 300 個の出力を送る（Main Window の画面は、受けた順に渡すだけ）
    const N = 300;
    let seq = 0;
    let want = "";
    for (let i = 0; i < N; i++) {
      const data = `line ${i}\r\n`;
      seq += data.length;
      want += data;
      main.relay.termEvent("m1", output("t1", seq, data));
    }
    // ほかのタブの出力が混ざっても、渡さない
    main.relay.termEvent("m1", output("t9", 5, "other"));
    await settle();
    // 全部が、欠けも入れ替わりも無く画面に届く（欠けていたら、TermLink が term.attach で取り直す）
    expect(screen.text()).toBe(want);
    expect(main.serve.calls).toStrictEqual([]);
    // 画面が書き終えるまで、term.ack は kisui serve に届かない（Main Window の画面は、自分では返さない）。
    // kisui serve は ack から 256 KiB より先を送らないので、画面が遅れている間、中継の途中に溜まる量は増えない
    expect(screen.waiting()).toBe(N);
    expect(main.serve.acks.length).toBe(0);
    // 書き終えたら、書き終えた分の ack が、順に届く
    screen.flush();
    await settle();
    expect(main.serve.acks.length).toBe(N);
    expect(main.serve.acks.at(-1)).toStrictEqual({ termId: "t1", seq });
    expect(main.serve.acks.map((a) => a.seq)).toStrictEqual(
      [...main.serve.acks.map((a) => a.seq)].sort((a, b) => a - b),
    );
    // native 側への頼みは 1 つずつで、溜まった分はまとめる（出力 1 つごとに native 側を呼ばない）
    expect(
      main.delivered.length < N / 10,
      `${main.delivered.length}`,
    ).toBeTruthy();
  });

  it("つなぎ直した知らせで、画面の状態を取り直す", async () => {
    const { main, client } = await fakePair();
    const link = new TermLink(client, "t1");
    client.onEvent((e) => link.handle(e));
    client.onConnected(() => link.reconnected());
    link.bind(fakeSink().sink);
    await settle();
    main.serve.calls.length = 0;
    main.relay.sessionChanged("m1");
    await settle();
    expect(main.serve.calls.map((c) => c.method)).toStrictEqual([
      "term.attach",
      "term.list",
    ]);
  });

  it("ターミナルのペインを閉じる：プログラムが動いていれば、閉じずに人に確かめ、閉じると決めたら閉じる", async () => {
    const { main, client } = await fakePair();
    main.serve.handlers["term.close"] = (p) =>
      p.keepRunning
        ? new RpcError({
            code: ErrorCode.Busy,
            message: "busy",
            data: { reason: "running" },
          })
        : {};
    const asked: RunningPane[] = [];
    const kept: string[] = [];
    const g = new TermGroup(
      client,
      newTermLink,
      { id: "w1", terms: ["t1", "t2"] },
      () => {},
      undefined,
      undefined,
      (why) => kept.push(why),
      (p) => asked.push(p),
    );
    const closes = () =>
      main.serve.calls
        .filter((c) => c.method === "term.close")
        .map((c) => c.params);
    g.closePane("t1");
    await settle();
    expect(closes()).toStrictEqual([{ termId: "t1", keepRunning: true }]);
    expect(asked.length).toBe(1);
    expect(
      g.list.map((l) => l.id),
      "聞いている間は残す",
    ).toStrictEqual(["t1", "t2"]);
    asked[0].close();
    await settle();
    expect(closes().at(-1)).toStrictEqual({ termId: "t1" });
    expect(g.list.map((l) => l.id)).toStrictEqual(["t2"]);
    expect(kept).toStrictEqual([]);
  });
});

describe("App のペインの中継", () => {
  const at = { workspaceId: "w1", id: "x1" };

  it("App とのやりとりは、送った順のまま両方に届く。ほかのタブの App のものは渡さない。切れてつなぎ直したら、App につなぎ直す", async () => {
    const { main, client } = await fakePair();
    const log: unknown[] = [];
    const port = createAppPort(client.apps, at);
    const stop = port.start({
      onUp: () => log.push("up"),
      onMessages: (ms) => log.push(...ms),
      onDown: () => log.push("down"),
      onExit: (e) => log.push(e),
    });
    port.send(["a"]);
    await settle();
    expect(log).toStrictEqual(["up"]);
    const message = (workspaceId: string, seq: number, m: unknown) =>
      main.relay.appEvent("m1", {
        method: "app.message",
        params: { workspaceId, id: "x1", seq, messages: [m] },
      });
    message("w1", 5, "one");
    message("w2", 5, "other");
    await settle();
    expect(log).toStrictEqual(["up", "one"]);
    expect(main.appCalls).toStrictEqual([
      { method: "app.open", params: at },
      { method: "app.send", params: { ...at, messages: ["a"] } },
      { method: "app.ack", params: { ...at, seq: 5 } },
    ]);

    const state = main.serve.session.state;
    state.kind = "reconnecting";
    main.relay.sessionChanged("m1");
    await settle();
    state.kind = "connected";
    main.relay.sessionChanged("m1");
    await settle();
    expect(log).toStrictEqual(["up", "one", "down", "up"]);
    expect(main.appCalls.at(-1)?.method).toBe("app.open");

    stop();
    await settle();
    expect(main.appCalls.at(-1)).toStrictEqual({
      method: "app.leave",
      params: { ...at, view: 1 },
    });
  });
});

describe("TermRelay：Detached Window の画面が読み込み直されたとき", () => {
  it("読み込み直す前の要求への遅れた返事は渡さない（要求の id はまた 1 から始まるので、新しい要求の返事と取り違えない）", async () => {
    const main = fakeMain();
    const answers: ((v: unknown) => void)[] = [];
    main.serve.handlers["term.attach"] = () =>
      new Promise((r) => answers.push(r));
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    const attach = (termId: string): FromDetached => ({
      kind: "request",
      id: 1,
      method: "term.attach",
      params: { termId },
    });
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c1" },
      attach("t1"),
    ]);
    await settle();
    // 画面が読み込み直され、同じ id で別の要求を出す
    main.relay.fromDetached("d1", W1, [
      { kind: "hello", client: "c2" },
      attach("t2"),
    ]);
    await settle();
    main.delivered.length = 0;
    answers[0]!({ seq: 111, snapshot: "", cols: 80, rows: 24 });
    await settle();
    expect(main.delivered).toStrictEqual([]);
    answers[1]!({ seq: 222, snapshot: "", cols: 80, rows: 24 });
    await settle();
    expect(main.sent()).toStrictEqual([
      {
        kind: "reply",
        id: 1,
        client: "c2",
        result: { seq: 222, snapshot: "", cols: 80, rows: 24 },
      },
    ]);
  });
});

describe("DetachedTermClient：画面が読み込み直されたとき", () => {
  /** native 側の代わり。送られたものを覚え、渡す口を返す。 */
  function fakeNative() {
    const sent: FromDetached[] = [];
    let deliver: ((messages: ToDetached[]) => void) | undefined;
    const os: DetachedTermOs = {
      send: async (messages) => {
        sent.push(...messages);
        return [];
      },
      onMessages: async (h) => {
        deliver = h;
        return () => (deliver = undefined);
      },
    };
    return { os, sent, deliver: (m: ToDetached[]) => deliver?.(m) };
  }

  it("前の画面の要求への返事（同じ id でも、付いている client が違う）は捨てる。送る順番を待っていた返事と、hello が届く前に送られた返事のどちらも", async () => {
    const native = fakeNative();
    const client = new DetachedTermClient(native.os, "new");
    await client.start();
    let got: unknown;
    void client.request("term.attach", { termId: "t2" }).then((r) => (got = r));
    await settle();
    expect(native.sent).toStrictEqual([
      { kind: "hello", client: "new" },
      {
        kind: "request",
        id: 1,
        method: "term.attach",
        params: { termId: "t2" },
      },
    ]);
    // 読み込み直す前の画面（client は old）が出した、同じ id の要求への返事が、遅れて届く
    native.deliver([
      { kind: "reply", id: 1, client: "old", result: { seq: 111 } },
    ]);
    await settle();
    expect(got).toBeUndefined();
    native.deliver([
      { kind: "reply", id: 1, client: "new", result: { seq: 222 } },
    ]);
    await settle();
    expect(got).toStrictEqual({ seq: 222 });
  });

  it("動き出す（hello を送る）前の要求は失敗する（返事の宛先を、Main Window の画面がまだ知らない）", async () => {
    const native = fakeNative();
    const client = new DetachedTermClient(native.os);
    await expect(client.request("term.list", {})).rejects.toThrow(
      /not started/,
    );
    client.ackTerm("t1", 1);
    await settle();
    expect(native.sent.length).toBe(0);
    // 画面ごとに、違う client を名乗る
    await client.start();
    const other = new DetachedTermClient(native.os);
    await other.start();
    await settle();
    const names = native.sent.map((m) => m.kind === "hello" && m.client);
    expect(names.length).toBe(2);
    expect(names[0]).not.toBe(names[1]);
  });

  it("Main Window の画面は、hello の前に届いた要求には答えない（返す先の画面が分からない）", async () => {
    const main = fakeMain();
    main.relay.moved({ machine: "m1", workspace: "w1", label: "d1" });
    main.relay.fromDetached("d1", W1, [
      { kind: "request", id: 1, method: "term.list", params: {} },
    ]);
    await settle();
    expect(main.serve.calls).toStrictEqual([]);
    expect(main.delivered).toStrictEqual([]);
  });
});
