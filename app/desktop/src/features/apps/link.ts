// AppPort（port.ts）を、マシンの接続（Session）の上に作る。kisui serve の側は app/core/server/apps.go。
//
// - つながるたびに app.open を送り、返事が来たら onUp を呼ぶ。返事より先に届いたメッセージは、onUp のあとに渡す。
// - 送ったものは、app.send の返事が来るまで取っておく。返事の前に接続が切れたら（kisui serve の引き継ぎでも切れる）、次の app.open の
//   received（App が受けた数）から届いた分を知って、残りだけを送り直す。
// - App が自分を始め直したら（app.again）、つなぎ直したときと同じに app.open を送る。
// - 受け取ったら app.ack を返す。返さないと、kisui serve は App の出力を読むのをやめる。
//
// DOM を使わない。

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type {
  GuiNotifications,
  Requests,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { AppEvent } from "../sessions/session.ts";
import type { AppEnd, AppHandlers, AppPort } from "./port.ts";

/** App のペインの要求。 */
export type AppMethod = "app.open" | "app.send";

/** マシンの接続のうち、App のペインが使うもの（Session が満たす）。 */
export interface AppSession {
  readonly state: { readonly kind: string };
  onState(h: (s: { readonly kind: string }) => void): () => void;
  onApp(h: (e: AppEvent) => void): () => void;
  request<M extends AppMethod>(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]>;
  notifyApp<M extends "app.ack" | "app.leave">(
    method: M,
    params: GuiNotifications[M],
  ): void;
}

/** App が app.send を読みきれずに断ったとき、つなぎ直すまで待つ長さ（ms） */
const BUSY_RETRY_MS = 1000;

/** App のいる所。field があれば、ペインではなく、App の中の欄（field_port.ts） */
export type AppPlace = Pick<
  Requests["app.open"]["params"],
  "workspaceId" | "id" | "field"
>;

/** ペイン at の App とのやりとり。s が無ければ（つながっていないマシン）、何も起きない。 */
export function createAppPort(
  s: AppSession | undefined,
  at: AppPlace,
): AppPort {
  let link: AppLink | undefined;
  return {
    start(handlers) {
      link?.stop();
      const l = s && new AppLink(s, at, handlers);
      link = l;
      return () => {
        l?.stop();
        if (link === l) link = undefined;
      };
    },
    send: (messages) => link?.send(messages),
  };
}

/** App 1 つとのつながり。作ると始まり、stop で終わる。 */
class AppLink {
  private readonly s: AppSession;
  private readonly at: { workspaceId: WorkspaceId; id: string };
  private readonly field: AppPlace["field"];
  private readonly handlers: AppHandlers;
  private readonly offs: (() => void)[];
  /** down：接続が無い。opening：app.open の返事待ち。up：つながっている。ended：終わった・やめた */
  private phase: "down" | "opening" | "up" | "ended" = "down";
  /** 古い返事を捨てるための番号（app.open のたびに進む） */
  private op = 0;
  /** app.open の返事より先に届いたもの */
  private early: AppEvent[] = [];
  /** つながっている App の pid */
  private pid?: number;
  /** 今の app.open の番号 */
  private view = 0;
  /** app.send の返事がまだのもの（前から sent 件は送った） */
  private pending: unknown[] = [];
  private sent = 0;
  /** pending の先頭より前に、App が受けた数 */
  private confirmed = 0;
  private flushing = false;
  private retry?: ReturnType<typeof setTimeout>;

  constructor(s: AppSession, at: AppPlace, handlers: AppHandlers) {
    this.s = s;
    this.at = { workspaceId: at.workspaceId, id: at.id };
    this.field = at.field;
    this.handlers = handlers;
    this.offs = [
      s.onApp((e) => {
        if (e.params.workspaceId !== at.workspaceId || e.params.id !== at.id)
          return;
        if (this.phase === "opening") this.early.push(e);
        else if (this.phase === "up") this.handle(e);
      }),
      s.onState((st) => {
        if (st.kind === "connected") void this.open();
        else this.down();
      }),
    ];
    if (s.state.kind === "connected") void this.open();
  }

  stop(): void {
    if (this.phase === "ended") return;
    if (this.phase === "up") {
      this.flush(); // 同じ処理の中で send されたものは、まだ送っていない
      this.leave(this.view);
    } else if (
      this.phase === "opening" &&
      this.pid === undefined &&
      this.pending.length > 0
    ) {
      // 初めての app.open の返事を待っている（まだ何も送っていない）。kisui serve は app.open と app.send を届いた順に扱うので、
      // 今送れば、同じペインの次の app.open の received にも入る。断られても、もう送り直さない
      this.s
        .request("app.send", { ...this.at, messages: this.pending })
        .catch(() => {});
    }
    // つなぎ直しの app.open の返事を待っているなら、どこまで届いたかが分からないので、まだのものは捨てる。
    // どちらの app.open も、番号が分かってから app.leave を送る（open）
    this.finish();
  }

  send(messages: readonly unknown[]): void {
    if (this.phase === "ended") return;
    this.pending.push(...messages);
    // 続けて送ったものは、1 通にまとめる
    if (this.flushing) return;
    this.flushing = true;
    queueMicrotask(() => {
      this.flushing = false;
      this.flush();
    });
  }

  private leave(view: number): void {
    this.s.notifyApp("app.leave", { ...this.at, view });
  }

  private finish(): void {
    this.phase = "ended";
    this.pending = [];
    clearTimeout(this.retry);
    for (const off of this.offs) off();
  }

  private down(): void {
    if (this.phase !== "up" && this.phase !== "opening") return;
    this.phase = "down";
    this.op++;
    clearTimeout(this.retry);
    this.handlers.onDown();
  }

  private async open(): Promise<void> {
    if (this.phase === "ended") return;
    const op = ++this.op;
    this.phase = "opening";
    this.early = [];
    let r: Requests["app.open"]["result"];
    try {
      r = await this.s.request("app.open", {
        ...this.at,
        ...(this.field && { field: this.field }),
      });
    } catch (e) {
      if (op !== this.op || this.isEnded()) return;
      // kisui serve が断ったなら、App は始められない。接続が切れた・serve が入れ替わったなら、つながったときにやり直す
      if (e instanceof RpcError && !isHandover(e))
        this.end({ code: -1, error: e.reason });
      return;
    }
    if (op !== this.op) return;
    if (this.isEnded()) {
      this.leave(r.view); // 返事を待っている間にやめた（stop）
      return;
    }
    this.view = r.view;
    this.settle(r);
    this.phase = "up";
    this.flush();
    this.handlers.onUp();
    const early = this.early;
    this.early = [];
    for (const e of early) this.handle(e);
  }

  /** await の間に変わりうるので、型の絞り込みを避けて読む */
  private isEnded(): boolean {
    return this.phase === "ended";
  }

  /** app.open の返事から、送ったもののうち届いていないものだけを残す。 */
  private settle(r: Requests["app.open"]["result"]): void {
    if (this.pid !== undefined) {
      // 別の App（切れている間に終わって、始め直した）なら、前の App に送ったものは捨てる
      const arrived =
        r.pid === this.pid ? r.received - this.confirmed : this.pending.length;
      this.pending.splice(0, Math.max(0, arrived));
    }
    this.pid = r.pid;
    this.confirmed = r.received;
    this.sent = 0;
  }

  private flush(): void {
    if (this.phase !== "up" || this.sent === this.pending.length) return;
    const messages = this.pending.slice(this.sent);
    this.sent = this.pending.length;
    const op = this.op;
    this.s.request("app.send", { ...this.at, messages }).then(
      () => {
        if (op !== this.op || this.phase !== "up") return;
        this.pending.splice(0, messages.length);
        this.sent -= messages.length;
        this.confirmed += messages.length;
      },
      (e: unknown) => {
        if (op !== this.op || this.phase !== "up") return;
        // App が読みきれていない。kisui serve は次の app.open まで断り続けるので、少し待ってつなぎ直す。
        // ほかの失敗（接続が切れた・App が終わった）は、onState と app.exit で分かる
        if (!(e instanceof RpcError) || e.code !== ErrorCode.Busy) return;
        if (isHandover(e)) return;
        clearTimeout(this.retry);
        this.retry = setTimeout(() => void this.open(), BUSY_RETRY_MS);
      },
    );
  }

  private handle(e: AppEvent): void {
    // 前のメッセージを渡した先が、見るのをやめた・終わったなら、残りは渡さない
    if (this.phase !== "up") return;
    if (e.method === "app.exit") {
      this.end({ code: e.params.code, error: e.params.error });
      return;
    }
    if (e.method === "app.again") {
      // App が新しい版で始め直した。つなぎ直したときと同じに、全部をもらい直す（もうそれにつないでいれば、何もしない）
      if (e.params.pid === this.pid) return;
      this.down();
      void this.open();
      return;
    }
    try {
      this.handlers.onMessages(e.params.messages);
    } finally {
      this.s.notifyApp("app.ack", { ...this.at, seq: e.params.seq });
    }
  }

  private end(end: AppEnd): void {
    this.finish();
    this.handlers.onExit(end);
  }
}

/** kisui serve が次の serve に引き継いだために断られた要求か（何もされていない。つなぎ直してから送り直す）。 */
function isHandover(e: RpcError): boolean {
  return (
    e.code === ErrorCode.Busy &&
    (e.data as { reason?: unknown } | undefined)?.reason === "handover"
  );
}

if (import.meta.vitest) {
  const { describe, expect, it, vi } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;

  const AT = { workspaceId: "w1", id: "x1" };
  const NO_HANDLERS = {
    onUp() {},
    onMessages() {},
    onDown() {},
    onExit() {},
  };

  interface Asked {
    method: string;
    params: Record<string, unknown>;
    ok(result?: unknown): Promise<void>;
    fail(e: unknown): Promise<void>;
  }

  const settled = () => new Promise<void>((done) => setImmediate(done));
  const opened = (pid: number, received = 0, view = 1) => ({
    pid,
    received,
    view,
  });
  const busy = (reason?: string) =>
    new RpcError({ code: ErrorCode.Busy, message: "busy", data: { reason } });

  /** 要求に答える時を選べる接続。 */
  function fakeSession(kind = "connected") {
    const asked: Asked[] = [];
    /** 要求と通知のメソッド（出た順） */
    const order: string[] = [];
    const told: unknown[][] = [];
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
      notifyApp(method: string, params: object) {
        told.push([method, params]);
        order.push(method);
      },
    };
    const state = (kind: string) => {
      s.state = { kind };
      for (const h of [...states]) h(s.state);
    };
    /** App x1 からの知らせが届く */
    const event = (method: AppEvent["method"], params: object) => {
      const e = { method, params: { ...AT, ...params } } as AppEvent;
      for (const h of [...apps]) h(e);
    };
    return {
      session: s as unknown as AppSession,
      asked,
      told,
      order,
      listeners: () => states.size + apps.size,
      state,
      /** 切れて、つなぎ直した */
      reconnect() {
        state("reconnecting");
        state("connected");
      },
      message: (seq: number, ...messages: unknown[]) =>
        event("app.message", { seq, messages }),
      exit: (code: number, error = "") => event("app.exit", { code, error }),
      again: (pid: number) => event("app.again", { pid }),
      /** 次の要求（method のはず）を取り出す */
      next(method: string): Asked {
        const a = asked.shift();
        assert(a?.method === method, `${a?.method} が来た（${method} のはず）`);
        return a;
      },
    };
  }

  /** 始めて、起きたことを順に書き留める。answer があれば、app.open にそう答える。 */
  async function start(
    answer?: ReturnType<typeof opened>,
    f = fakeSession(),
    at = AT,
  ) {
    const port = createAppPort(f.session, at);
    const log: unknown[] = [];
    const stop = port.start({
      onUp: () => log.push("up"),
      onMessages: (ms) => log.push(...ms),
      onDown: () => log.push("down"),
      onExit: (e) => log.push(e),
    });
    if (answer) await f.next("app.open").ok(answer);
    /** 送り、要求が出るまで待つ */
    const send = async (...messages: unknown[]) => {
      port.send(messages);
      await settled();
    };
    return { f, port, log, stop, send };
  }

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
      if (a.method === "app.open")
        results.set(a, opened(1, got.length, ++views));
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

  describe("つながり", () => {
    it("app.open の返事のあとに onUp を呼び、先に届いたメッセージはそのあとに渡す。受け取った分を ack し、ほかのペインのものは渡さない", async () => {
      const { f, log } = await start();
      const other = await start(undefined, f, { ...AT, id: "x2" });
      const open = f.next("app.open");
      expect(open.params).toStrictEqual(AT);
      await f.next("app.open").ok(opened(2));
      f.message(10, "a");
      expect(log).toStrictEqual([]);
      await open.ok(opened(1));
      f.message(30, "b", "c");
      expect(log).toStrictEqual(["up", "a", "b", "c"]);
      expect(f.told).toStrictEqual([
        ["app.ack", { ...AT, seq: 10 }],
        ["app.ack", { ...AT, seq: 30 }],
      ]);
      f.exit(0);
      expect(other.log).toStrictEqual(["up"]);
    });

    it("つながっていなければ、つながってから始める", async () => {
      const { f, log } = await start(undefined, fakeSession("connecting"));
      expect(f.asked).toStrictEqual([]);
      f.state("connected");
      await f.next("app.open").ok(opened(1));
      expect(log).toStrictEqual(["up"]);
    });

    it("App が終わったら知らせて、つなぎ直しても始め直さない。始められなければ、その理由を知らせる", async () => {
      const { f, log, send } = await start(opened(1));
      f.exit(2, "panic: boom");
      f.message(9, "late");
      await send("a");
      f.reconnect();
      await settled();
      expect(log).toStrictEqual(["up", { code: 2, error: "panic: boom" }]);
      expect(f.asked).toStrictEqual([]);
      expect(f.listeners()).toBe(0);

      const none = await start();
      const error = "no such app";
      await none.f
        .next("app.open")
        .fail(new RpcError({ code: ErrorCode.NotFound, message: error }));
      expect(none.log).toStrictEqual([{ code: -1, error }]);
    });

    it("App が自分を始め直したら、つなぎ直す。もうつないでいる App の知らせなら、何もしない。app.open の返事の前に届いたものは、返事のあとで見る", async () => {
      const { f, log } = await start();
      f.again(2);
      await f.next("app.open").ok(opened(1)); // 始め直す前の App
      await f.next("app.open").ok(opened(2));
      f.again(2);
      expect(f.asked).toStrictEqual([]);
      f.again(3);
      f.again(4); // 続けて始め直した
      await f.next("app.open").ok(opened(4));
      await settled();
      expect(f.asked).toStrictEqual([]);
      expect(log).toStrictEqual(["up", "down", "up", "down", "up"]);
    });

    it("見るのをやめたら app.leave を送る。app.open の返事の前なら、返事が来てから送る", async () => {
      const a = await start(opened(1, 0, 3));
      const { f } = a;
      a.stop();
      a.stop();
      const b = await start(undefined, f);
      b.stop();
      await f.next("app.open").ok(opened(1, 0, 4));
      f.message(1, "x");
      expect(f.told).toStrictEqual([
        ["app.leave", { ...AT, view: 3 }],
        ["app.leave", { ...AT, view: 4 }],
      ]);
      expect(b.log).toStrictEqual([]);
      expect(f.listeners()).toBe(0);
    });
  });

  describe("送ったもの", () => {
    it("続けて送ったものは 1 通にまとめ、返事を待たずに次を送る。つながる前に送ったものも、つながってから届く", async () => {
      const { f, port, send } = await start();
      port.send([0]);
      await f.next("app.open").ok(opened(1));
      port.send([1]);
      await send(2, 3);
      await send(4);
      expect(f.asked.map((a) => a.params.messages)).toStrictEqual([
        [0],
        [1, 2, 3],
        [4],
      ]);
    });

    it("切れたら、つなぎ直したあとに、App に届いていない分だけを先に送り直す", async () => {
      const { f, send } = await start(opened(1, 5));
      await send("a");
      await f.next("app.send").ok();
      await send("b");
      await send("c", "d");
      f.asked.length = 0; // どちらも返事が来ないまま切れた
      f.state("reconnecting");
      await send("e");
      expect(f.asked).toStrictEqual([]);
      f.state("connected");
      // a・b と、c d のうち c までが届いていた
      await f.next("app.open").ok(opened(1, 8, 2));
      expect(f.next("app.send").params.messages).toStrictEqual(["d", "e"]);
    });

    it.each([
      ["切れている間に", (f: ReturnType<typeof fakeSession>) => f.reconnect()],
      ["つないでいる間に", (f: ReturnType<typeof fakeSession>) => f.again(2)],
    ])(
      "%s App が始め直したら、前の App に送ったものは捨てる",
      async (_, restart) => {
        const { f, log, send } = await start(opened(1));
        await send("a");
        f.asked.length = 0;
        restart(f);
        await f.next("app.open").ok(opened(2));
        expect(f.asked).toStrictEqual([]);
        await send("b");
        expect(f.next("app.send").params.messages).toStrictEqual(["b"]);
        expect(log).toStrictEqual(["up", "down", "up"]);
      },
    );

    it("引き継ぎで断られたものは、次の serve につないでから送り直す", async () => {
      const { f, log, send } = await start(opened(1));
      await send("a");
      await f.next("app.send").fail(busy("handover"));
      f.reconnect();
      await f.next("app.open").fail(busy("handover")); // 続けて入れ替わった
      f.reconnect();
      await f.next("app.open").ok(opened(1, 0));
      expect(f.next("app.send").params.messages).toStrictEqual(["a"]);
      expect(log).toStrictEqual(["up", "down", "down", "up"]);
    });

    it("App が読みきれずに断られたら、少し待ってつなぎ直し、続きから送る", async () => {
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
      try {
        const { f, send } = await start(opened(1));
        await send("a");
        await send("b");
        await f.next("app.send").fail(busy());
        await f.next("app.send").fail(busy());
        vi.advanceTimersByTime(BUSY_RETRY_MS);
        await f.next("app.open").ok(opened(1, 0, 2));
        expect(f.next("app.send").params.messages).toStrictEqual(["a", "b"]);
        expect(f.asked).toStrictEqual([]);
      } finally {
        vi.useRealTimers();
      }
    });

    it("送ってすぐ見るのをやめても、送ったものは app.leave より先に届く", async () => {
      const { f, port, stop } = await start(opened(1));
      port.send(["a"]);
      port.send(["b"]);
      stop();
      await settled();
      expect(f.next("app.send").params.messages).toStrictEqual(["a", "b"]);
      expect(f.order).toStrictEqual(["app.open", "app.send", "app.leave"]);
    });

    it("初めての app.open の返事の前に送って見るのをやめたら、返事を待たずに送り、app.leave は返事のあとに送る", async () => {
      const { f, port, stop } = await start();
      port.send(["a", "b"]);
      stop();
      await settled();
      expect(f.order).toStrictEqual(["app.open", "app.send"]);
      await f.next("app.open").ok(opened(1, 0, 7));
      const sent = f.next("app.send");
      expect(sent.params.messages).toStrictEqual(["a", "b"]);
      await sent.fail(busy()); // 断られても、何も起きない
      expect(f.told).toStrictEqual([["app.leave", { ...AT, view: 7 }]]);
      expect(f.asked).toStrictEqual([]);
    });

    it("つなぎ直しの app.open の返事の前に見るのをやめたら、まだのものは捨てる", async () => {
      const { f, port, stop, send } = await start(opened(1, 5));
      await send("a");
      f.reconnect();
      port.send(["b"]);
      f.asked.shift(); // 返事が来ないまま切れた app.send
      f.order.length = 0;
      stop();
      await f.next("app.open").ok(opened(1, 6, 2));
      expect(f.order).toStrictEqual(["app.leave"]);
      expect(f.asked).toStrictEqual([]);
    });

    it("いつ始めても・やめても・切れても、App には、つながりごとに、送った順に、抜けも重なりも無く届く", async () => {
      for (let seed = 1; seed <= 400; seed++) await randomRun(seed);
    });
  });
}
