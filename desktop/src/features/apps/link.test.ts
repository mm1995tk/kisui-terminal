import { assert, describe, expect, it, vi } from "vitest";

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
    again(pid: number) {
      for (const h of [...apps])
        h({ method: "app.again", params: { ...AT, pid } });
    },
    /** 次の要求（method のはず）を取り出す */
    next(method: string): Asked {
      const a = asked.shift();
      assert(a?.method === method, `${a?.method} が来た（${method} のはず）`);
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

const NO_HANDLERS = {
  onUp() {},
  onMessages() {},
  onDown() {},
  onExit() {},
};

/** 要求を届いた順に扱い、返事を遅らせる kisui serve のまね（App は 1 つで、終わらない）。 */
function lateServe() {
  const f = fakeSession();
  const got: unknown[] = [];
  const replies: Asked[] = [];
  const results = new Map<Asked, unknown>();
  let views = 0;
  /** 次の要求が serve に届く（返事はまだ GUI に届かない） */
  const arrive = () => {
    const a = f.asked.shift();
    if (!a) return;
    if (a.method === "app.open") results.set(a, opened(1, got.length, ++views));
    else got.push(...(a.params.messages as unknown[]));
    replies.push(a);
  };
  /** 次の返事が GUI に届く */
  const reply = async () => {
    const a = replies.shift();
    await a?.ok(results.get(a));
  };
  return {
    f,
    /** App が受けたもの */
    got,
    arrive,
    reply,
    /** 全部の要求と返事が届くまで進める（返事は、出ている要求が全部届いてから） */
    async drain() {
      await settled();
      while (f.asked.length + replies.length > 0) {
        while (f.asked.length > 0) arrive();
        await reply();
      }
    },
    /** 接続が切れる。まだ届いていない要求と返事は失われる */
    async cut() {
      const lost = [...replies.splice(0), ...f.asked.splice(0)];
      f.state("reconnecting");
      for (const a of lost) await a.fail(new Error("closed"));
    },
  };
}

/** seed で決まる順に、始める・送る・やめる・切れる・つなぎ直すをして、App に届いたものを確かめる。 */
async function randomRun(seed: number): Promise<void> {
  let x = seed * 7919;
  const below = (n: number) => {
    x = (x * 48271) % 0x7fffffff; // MINSTD
    return x % n;
  };
  const cuts = seed % 4 !== 0; // 4 回に 1 回は、切れない
  const v = lateServe();
  const port = createAppPort(v.f.session, AT);
  /** つながり（start）ごとの、送った数 */
  const sent: number[] = [];
  let stop: (() => void) | undefined;
  let connected = true;
  const start = () => {
    stop = port.start(NO_HANDLERS); // 見ているなら、前のものはやめることになる
    sent.push(0);
  };
  const send = () => {
    const link = sent.length - 1;
    port.send([{ link, n: sent[link]++ }]);
  };
  const reconnect = () => {
    connected = true;
    v.f.state("connected");
  };
  start();
  for (let i = 0; i < 60; i++) {
    const act = below(20);
    if (act < 7) {
      if (stop) send();
      else start();
    } else if (act < 11) v.arrive();
    else if (act < 15) await v.reply();
    else if (act === 15) {
      stop?.();
      stop = undefined;
    } else if (act === 16) start();
    else if (!connected) reconnect();
    else if (cuts && act === 17) {
      connected = false;
      await v.cut();
    }
    if (below(2) === 0) await settled(); // しなければ、次も同じ処理の中で起きる
  }
  if (!connected) reconnect();
  if (!stop) start();
  send();
  await v.drain();

  const got = v.got as { link: number; n: number }[];
  sent.forEach((count, link) => {
    const ns = got.filter((m) => m.link === link).map((m) => m.n);
    // 切れたあとにやめたつながりは、終わりのほうが届かないことがある
    const whole = !cuts || link === sent.length - 1;
    expect(ns, `seed ${seed}, link ${link}`).toStrictEqual(
      Array.from({ length: whole ? count : ns.length }, (_, n) => n),
    );
  });
}

describe("createAppPort", () => {
  it("app.open の返事のあとに onUp を呼び、先に届いたメッセージはそのあとに渡す", async () => {
    const f = fakeSession();
    const { log } = startLog(f);
    const open = f.next("app.open");
    expect(open.params).toStrictEqual(AT);
    f.message(10, "a");
    expect(log).toStrictEqual([]);
    await open.ok(opened(1));
    f.message(30, "b", "c");
    expect(log).toStrictEqual(["up", "a", "b", "c"]);
    expect(f.told).toStrictEqual([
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
    expect(log).toStrictEqual([]);
    expect(f.told).toStrictEqual([]);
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
    expect(f.asked.map((a) => a.params.messages)).toStrictEqual([
      [0],
      [1, 2, 3],
      [4],
    ]);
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
    expect(f.asked.length).toBe(0);
    f.state("connected");
    // a・b と、c d のうち c までが届いていた
    await f.next("app.open").ok(opened(1, 8, 2));
    expect(f.next("app.send").params.messages).toStrictEqual(["d", "e"]);
    expect(log).toStrictEqual(["up", "down", "up"]);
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
    expect(f.asked.length).toBe(0);
    port.send(["b"]);
    await settled();
    expect(f.next("app.send").params.messages).toStrictEqual(["b"]);
    expect(log).toStrictEqual(["up", "down", "up"]);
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
    expect(f.next("app.send").params.messages).toStrictEqual(["a"]);
    expect(log).toStrictEqual(["up", "down", "down", "up"]);
  });

  it("App が読みきれずに断られたら、少し待ってつなぎ直し、続きから送る", async () => {
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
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
      vi.advanceTimersByTime(BUSY_RETRY_MS);
      await f.next("app.open").ok(opened(1, 0, 2));
      expect(f.next("app.send").params.messages).toStrictEqual(["a", "b"]);
      expect(f.asked.length).toBe(0);
    } finally {
      vi.useRealTimers();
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
    expect(log).toStrictEqual(["up", { code: 2, error: "panic: boom" }]);
    expect(f.asked.length).toBe(0);
    expect(f.handlers()).toBe(0);
  });

  it("App が自分を始め直したら、つなぎ直して、前の App に送ったものは捨てる", async () => {
    const f = fakeSession();
    const { port, log } = startLog(f);
    await f.next("app.open").ok(opened(1));
    port.send(["a"]);
    await settled();
    f.asked.length = 0;
    f.again(2);
    await f.next("app.open").ok(opened(2));
    expect(f.asked.length).toBe(0);
    f.message(5, "m");
    port.send(["b"]);
    await settled();
    expect(f.next("app.send").params.messages).toStrictEqual(["b"]);
    expect(log).toStrictEqual(["up", "down", "up", "m"]);
    f.again(2); // もうつないでいる App の知らせ
    expect(f.asked.length).toBe(0);
  });

  it("app.open の返事の前に始め直した知らせは、返事のあとで見る", async () => {
    const f = fakeSession();
    const { log } = startLog(f);
    f.again(2);
    await f.next("app.open").ok(opened(1)); // 始め直す前の App
    await f.next("app.open").ok(opened(2));
    f.again(3);
    f.again(4); // 続けて始め直した
    await f.next("app.open").ok(opened(4));
    await settled();
    expect(f.asked.length).toBe(0);
    expect(log).toStrictEqual(["up", "down", "up", "down", "up"]);
  });

  it("始められなければ、理由を onExit で知らせる", async () => {
    const f = fakeSession();
    const { log } = startLog(f);
    await f
      .next("app.open")
      .fail(new RpcError({ code: ErrorCode.NotFound, message: "no such app" }));
    expect(log).toStrictEqual([{ code: -1, error: "no such app" }]);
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
    expect(f.told).toStrictEqual([
      { method: "app.leave", params: { ...AT, view: 3 } },
      { method: "app.leave", params: { ...AT, view: 4 } },
    ]);
    expect(b.log).toStrictEqual([]);
    expect(f.handlers()).toBe(0);
  });

  it("送ってすぐ見るのをやめても、送ったものは app.leave より先に届く", async () => {
    const f = fakeSession();
    const a = startLog(f);
    await f.next("app.open").ok(opened(1));
    a.port.send(["a"]);
    a.port.send(["b"]);
    a.stop();
    await settled();
    expect(f.next("app.send").params.messages).toStrictEqual(["a", "b"]);
    expect(f.order).toStrictEqual(["app.open", "app.send", "app.leave"]);
    expect(f.asked.length).toBe(0);
  });

  it("初めての app.open の返事の前に送って見るのをやめたら、返事を待たずに送り、app.leave は返事のあとに送る", async () => {
    const f = fakeSession();
    const { port, stop } = startLog(f);
    port.send(["a"]);
    port.send(["b"]);
    stop();
    await settled();
    expect(f.order).toStrictEqual(["app.open", "app.send"]);
    await f.next("app.open").ok(opened(1, 0, 7));
    const send = f.next("app.send");
    expect(send.params.messages).toStrictEqual(["a", "b"]);
    await send.fail(busy()); // 断られても、何も起きない
    expect(f.told).toStrictEqual([
      { method: "app.leave", params: { ...AT, view: 7 } },
    ]);
    expect(f.asked.length).toBe(0);
  });

  it("つなぎ直しの app.open の返事の前に見るのをやめたら、まだのものは捨てる", async () => {
    const f = fakeSession();
    const { port, stop } = startLog(f);
    await f.next("app.open").ok(opened(1, 5));
    port.send(["a"]);
    await settled();
    f.state("reconnecting");
    f.state("connected");
    port.send(["b"]);
    f.asked.shift(); // 返事が来ないまま切れた app.send
    f.order.length = 0;
    stop();
    await f.next("app.open").ok(opened(1, 6, 2));
    expect(f.order).toStrictEqual(["app.leave"]);
    expect(f.asked.length).toBe(0);
  });

  it("app.open の返事の前にやめて見始めても、切れたときに、次に送ったものが抜けない", async () => {
    const v = lateServe();
    const { port, stop } = startLog(v.f);
    port.send(["x"]);
    stop();
    port.start(NO_HANDLERS);
    await v.drain();
    port.send(["a"]);
    await v.drain();
    await v.cut();
    port.send(["b"]);
    v.f.state("connected");
    await v.drain();
    port.send(["c"]);
    await v.drain();
    expect(v.got).toStrictEqual(["x", "a", "b", "c"]);
  });

  it("いつ始めても・やめても・切れても、App には、つながりごとに、送った順に、抜けも重なりも無く届く", async () => {
    for (let seed = 1; seed <= 400; seed++) await randomRun(seed);
  });

  it("つながっていなければ、つながってから始める", async () => {
    const f = fakeSession("connecting");
    const { log } = startLog(f);
    expect(f.asked.length).toBe(0);
    f.state("connected");
    await f.next("app.open").ok(opened(1));
    expect(log).toStrictEqual(["up"]);
  });
});
