import assert from "node:assert/strict";
import { describe, it, mock } from "node:test";

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type { AppEvent } from "../sessions/session.ts";
import { BUSY_RETRY_MS, createAppPort, type AppSession } from "./link.ts";

const AT = { workspaceId: "w1", id: "x1" };

interface Asked {
  method: string;
  params: Record<string, unknown>;
  ok(result?: unknown): Promise<void>;
  fail(e: unknown): Promise<void>;
}

const settled = () => new Promise<void>((done) => setImmediate(done));

/** 要求に答える時を選べる接続。 */
function fakeSession(kind = "connected") {
  const asked: Asked[] = [];
  const told: { method: string; params: unknown }[] = [];
  const order: string[] = [];
  const states = new Set<(s: { kind: string }) => void>();
  const apps = new Set<(e: AppEvent) => void>();
  const s = {
    state: { kind },
    onState(h: (s: { kind: string }) => void) {
      states.add(h);
      return () => states.delete(h);
    },
    onApp(h: (e: AppEvent) => void) {
      apps.add(h);
      return () => apps.delete(h);
    },
    request: (method: string, params: Record<string, unknown>) =>
      new Promise((resolve, reject) => {
        order.push(method);
        asked.push({
          method,
          params,
          ok: (r = {}) => (resolve(r), settled()),
          fail: (e) => (reject(e), settled()),
        });
      }),
    notifyApp: (method: string, params: unknown) => {
      told.push({ method, params });
      order.push(method);
    },
  };
  return {
    session: s as unknown as AppSession,
    asked,
    told,
    /** 要求と通知のメソッド（出た順） */
    order,
    handlers: () => states.size + apps.size,
    state(kind: string) {
      s.state = { kind };
      for (const h of [...states]) h(s.state);
    },
    message(seq: number, ...messages: unknown[]) {
      for (const h of [...apps])
        h({ method: "app.message", params: { ...AT, seq, messages } });
    },
    exit(code: number, error = "") {
      for (const h of [...apps])
        h({ method: "app.exit", params: { ...AT, code, error } });
    },
    /** 次の要求（method のはず）を取り出す */
    next(method: string): Asked {
      const a = asked.shift();
      assert.equal(a?.method, method);
      return a;
    },
  };
}

/** 呼ばれたことを順に書き留めて、始める。 */
function startLog(f: ReturnType<typeof fakeSession>) {
  const port = createAppPort(f.session, AT);
  const log: unknown[] = [];
  const stop = port.start({
    onUp: () => log.push("up"),
    onMessages: (ms) => log.push(...ms),
    onDown: () => log.push("down"),
    onExit: (e) => log.push(e),
  });
  return { port, log, stop };
}

const opened = (pid: number, received = 0, view = 1) => ({
  pid,
  received,
  view,
});
const busy = (reason?: string) =>
  new RpcError({
    code: ErrorCode.Busy,
    message: "busy",
    ...(reason ? { data: { reason } } : {}),
  });

describe("createAppPort", () => {
  it("app.open の返事のあとに onUp を呼び、先に届いたメッセージはそのあとに渡す", async () => {
    const f = fakeSession();
    const { log } = startLog(f);
    const open = f.next("app.open");
    assert.deepEqual(open.params, AT);
    f.message(10, "a");
    assert.deepEqual(log, []);
    await open.ok(opened(1));
    f.message(30, "b", "c");
    assert.deepEqual(log, ["up", "a", "b", "c"]);
    assert.deepEqual(f.told, [
      { method: "app.ack", params: { ...AT, seq: 10 } },
      { method: "app.ack", params: { ...AT, seq: 30 } },
    ]);
  });

  it("ほかのペインのメッセージは渡さない", async () => {
    const f = fakeSession();
    const port = createAppPort(f.session, { ...AT, id: "x2" });
    const log: unknown[] = [];
    port.start({
      onUp() {},
      onMessages: (ms) => log.push(...ms),
      onDown() {},
      onExit: (e) => log.push(e),
    });
    await f.next("app.open").ok(opened(1));
    f.message(1, "a");
    f.exit(1);
    assert.deepEqual(log, []);
    assert.deepEqual(f.told, []);
  });

  it("続けて送ったものは 1 通にまとめ、返事を待たずに次を送る", async () => {
    const f = fakeSession();
    const { port } = startLog(f);
    port.send([0]); // つながる前に送ったものも、つながってから届く
    await f.next("app.open").ok(opened(1));
    port.send([1]);
    port.send([2, 3]);
    await settled();
    port.send([4]);
    await settled();
    assert.deepEqual(
      f.asked.map((a) => a.params.messages),
      [[0], [1, 2, 3], [4]],
    );
  });

  it("切れたら、つなぎ直したあとに、App に届いていない分だけを先に送り直す", async () => {
    const f = fakeSession();
    const { port, log } = startLog(f);
    await f.next("app.open").ok(opened(1, 5));
    port.send(["a"]);
    await settled();
    await f.next("app.send").ok();
    port.send(["b"]);
    await settled();
    port.send(["c", "d"]);
    await settled();
    f.asked.length = 0; // どちらも返事が来ないまま切れた
    f.state("reconnecting");
    port.send(["e"]);
    await settled();
    assert.equal(f.asked.length, 0);
    f.state("connected");
    // a・b と、c d のうち c までが届いていた
    await f.next("app.open").ok(opened(1, 8, 2));
    assert.deepEqual(f.next("app.send").params.messages, ["d", "e"]);
    assert.deepEqual(log, ["up", "down", "up"]);
  });

  it("切れている間に App が始め直していたら、前の App に送ったものは捨てる", async () => {
    const f = fakeSession();
    const { port, log } = startLog(f);
    await f.next("app.open").ok(opened(1));
    port.send(["a"]);
    await settled();
    f.asked.length = 0;
    f.state("reconnecting");
    f.state("connected");
    await f.next("app.open").ok(opened(2, 0));
    assert.equal(f.asked.length, 0);
    port.send(["b"]);
    await settled();
    assert.deepEqual(f.next("app.send").params.messages, ["b"]);
    assert.deepEqual(log, ["up", "down", "up"]);
  });

  it("引き継ぎで断られたものは、次の serve につないでから送り直す", async () => {
    const f = fakeSession();
    const { port, log } = startLog(f);
    await f.next("app.open").ok(opened(1));
    port.send(["a"]);
    await settled();
    await f.next("app.send").fail(busy("handover"));
    f.state("reconnecting");
    f.state("connected");
    await f.next("app.open").fail(busy("handover")); // 続けて入れ替わった
    f.state("reconnecting");
    f.state("connected");
    await f.next("app.open").ok(opened(1, 0));
    assert.deepEqual(f.next("app.send").params.messages, ["a"]);
    assert.deepEqual(log, ["up", "down", "down", "up"]);
  });

  it("App が読みきれずに断られたら、少し待ってつなぎ直し、続きから送る", async () => {
    mock.timers.enable({ apis: ["setTimeout"] });
    try {
      const f = fakeSession();
      const { port } = startLog(f);
      await f.next("app.open").ok(opened(1));
      port.send(["a"]);
      await settled();
      port.send(["b"]);
      await settled();
      await f.next("app.send").fail(busy());
      await f.next("app.send").fail(busy());
      mock.timers.tick(BUSY_RETRY_MS);
      await f.next("app.open").ok(opened(1, 0, 2));
      assert.deepEqual(f.next("app.send").params.messages, ["a", "b"]);
      assert.equal(f.asked.length, 0);
    } finally {
      mock.timers.reset();
    }
  });

  it("App が終わったら知らせて、つなぎ直しても始め直さない", async () => {
    const f = fakeSession();
    const { port, log } = startLog(f);
    await f.next("app.open").ok(opened(1));
    f.exit(2, "panic: boom");
    f.message(9, "late");
    port.send(["a"]);
    f.state("reconnecting");
    f.state("connected");
    await settled();
    assert.deepEqual(log, ["up", { code: 2, error: "panic: boom" }]);
    assert.equal(f.asked.length, 0);
    assert.equal(f.handlers(), 0);
  });

  it("始められなければ、理由を onExit で知らせる", async () => {
    const f = fakeSession();
    const { log } = startLog(f);
    await f
      .next("app.open")
      .fail(new RpcError({ code: ErrorCode.NotFound, message: "no such app" }));
    assert.deepEqual(log, [{ code: -1, error: "no such app" }]);
  });

  it("見るのをやめたら app.leave を送る。app.open の返事の前なら、返事が来てから送る", async () => {
    const f = fakeSession();
    const a = startLog(f);
    await f.next("app.open").ok(opened(1, 0, 3));
    a.stop();
    a.stop();
    const b = startLog(f);
    b.stop();
    await f.next("app.open").ok(opened(1, 0, 4));
    f.message(1, "x");
    assert.deepEqual(f.told, [
      { method: "app.leave", params: { ...AT, view: 3 } },
      { method: "app.leave", params: { ...AT, view: 4 } },
    ]);
    assert.deepEqual(b.log, []);
    assert.equal(f.handlers(), 0);
  });

  it("送ってすぐ見るのをやめても、送ったものは app.leave より先に届く", async () => {
    const f = fakeSession();
    const a = startLog(f);
    await f.next("app.open").ok(opened(1));
    a.port.send(["a"]);
    a.port.send(["b"]);
    a.stop();
    await settled();
    assert.deepEqual(f.next("app.send").params.messages, ["a", "b"]);
    assert.deepEqual(f.order, ["app.open", "app.send", "app.leave"]);
    assert.equal(f.asked.length, 0);
  });

  it("app.open の返事の前に送って見るのをやめたら、返事が来てから送る", async () => {
    const f = fakeSession();
    const { port, stop } = startLog(f);
    await f.next("app.open").ok(opened(1, 5));
    port.send(["a"]);
    await settled();
    port.send(["b"]);
    f.state("reconnecting");
    f.state("connected");
    port.send(["c"]);
    f.asked.shift(); // 返事が来ないまま切れた app.send
    f.order.length = 0;
    stop();
    await settled();
    assert.deepEqual(f.order, []);
    await f.next("app.open").ok(opened(1, 6, 2)); // a までが届いていた
    const send = f.next("app.send");
    assert.deepEqual(send.params.messages, ["b", "c"]);
    assert.deepEqual(f.order, ["app.send", "app.leave"]);
    await send.fail(busy()); // 断られても、何も起きない
    assert.equal(f.asked.length, 0);
  });

  it("つながっていなければ、つながってから始める", async () => {
    const f = fakeSession("connecting");
    const { log } = startLog(f);
    assert.equal(f.asked.length, 0);
    f.state("connected");
    await f.next("app.open").ok(opened(1));
    assert.deepEqual(log, ["up"]);
  });
});
