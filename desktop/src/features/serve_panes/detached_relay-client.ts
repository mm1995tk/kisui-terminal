// Detached Window に置いた Terminal tab の中継の、Detached Window の画面の側（#609）。全体の形と取り決めは detached_relay.ts。
// DOM も Tauri も使わない。
import { Batcher } from "../batcher.ts";
import {
  ErrorCode,
  RpcError,
  type ErrorObject,
} from "../../infrastructure/rpc/message.ts";
import type { Requests, TermId } from "../../infrastructure/rpc/protocol.ts";
import type { AppMethod, AppSession } from "../apps/link.ts";
import type { AppEvent, TermEvent } from "../sessions/session.ts";
import {
  errorObject,
  type FromDetached,
  type RelayMethod,
  type ToDetached,
} from "./detached_relay.ts";
import type { TermLayout } from "./group.ts";
import type { TermMethod, TermPort } from "./program.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** native 側が断ったもの（native 側の Refused）。index は渡した並びの中の位置。 */
export interface Refused {
  index: number;
  id: number | null;
  reason: string;
}

/** Detached Window の画面が、自分の Window にある Terminal tab 1 つについて、外（Tauri の native 側）に頼むこと。 */
export interface DetachedTermOs {
  /**
   * 要求と term.ack を、Main Window の画面に中継してもらう。native 側は、そのタブのペインのものだけを通し、断ったものを返す。
   * この Window がそのタブを持っていなければ失敗する。
   */
  send(messages: FromDetached[]): Promise<Refused[]>;
  /** Main Window の画面が、この Window に渡したもの（届いた順）。 */
  onMessages(h: (messages: ToDetached[]) => void): Promise<Off>;
  /**
   * この Window に Terminal tab が持たされた（native 側の知らせ）。画面が、タブを持たされる前に動き出していると、最初の hello は
   * native 側に断られるので、この知らせで頼み直す。渡さなければ聞かない。
   */
  onHeld?(h: () => void): Promise<Off>;
}

/** Detached Window の画面が受け取る、タブの状態。 */
export interface DetachedTermState {
  workspace: TermLayout | null;
  connected: boolean;
}

/**
 * Detached Window の画面の側の中継。ターミナルの持ち物（TermGroup・PaneProgram）が kisui serve に頼む口（TermPort）を、
 * Main Window の画面への中継で満たす。start() のあと、タブの状態（onState）・ターミナルの通知（onEvent）・
 * つなぎ直し（onConnected）が届く。
 */
export class DetachedTermClient implements TermPort {
  private readonly os: DetachedTermOs;
  private readonly out: Batcher<FromDetached>;
  private nextId = 1;
  private readonly pending = new Map<
    number,
    { resolve: (v: unknown) => void; reject: (e: unknown) => void }
  >();
  private readonly stateHandlers = new Set<(s: DetachedTermState) => void>();
  private readonly eventHandlers = new Set<(e: TermEvent) => void>();
  private readonly connectedHandlers = new Set<() => void>();
  private readonly appHandlers = new Set<(e: AppEvent) => void>();
  private readonly linkHandlers = new Set<(s: { kind: string }) => void>();
  /** Main Window の画面が、タブのマシンにつながっているか（最後に届いた状態） */
  private connected = false;
  private off?: Off;
  private disposed = false;
  /** start() で hello を送ったか。それまでは要求を出せない（返事の宛先を、Main Window の画面がまだ知らない） */
  private started = false;
  /** この画面（読み込み 1 回分）を見分ける文字。前の画面の要求への遅れた返事を、自分の要求の返事と取り違えないために使う */
  private readonly me: string;

  constructor(
    os: DetachedTermOs,
    /** この画面を見分ける文字（テストで決めるためのもの。省くと作る） */
    client: string = `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`,
  ) {
    this.os = os;
    this.me = client;
    this.out = new Batcher<FromDetached>(
      async (batch) => {
        const refused = await os.send(batch);
        // native 側が断った要求（ほかのタブのもの・もう無いペインのもの）は、「無い」として返す
        // （PaneProgram は、not_found を「ターミナルがもう無い」と扱う）
        for (const r of refused)
          if (r.id !== null)
            this.settle(r.id, {
              error: { code: ErrorCode.NotFound, message: r.reason },
            });
      },
      (batch, e) => {
        // native 側に渡せなかった（この Window がタブを持っていない）。待っている要求を失敗させる
        for (const m of batch)
          if (m.kind === "request")
            this.settle(m.id, { error: errorObject(e) });
      },
    );
  }

  /** 聞き始めて、タブの状態を頼む。聞き始める前に届いた状態は受け取れないので、聞き始めたあとで頼む。 */
  async start(): Promise<void> {
    const off = await this.os.onMessages((messages) => {
      for (const m of messages) this.receive(m);
    });
    // タブを持たされた知らせで、頼み直す（最初の hello が、タブを持たされる前で断られていたときのため）
    const offHeld = await this.os.onHeld?.(() => {
      if (!this.disposed && this.started)
        this.out.push({ kind: "hello", client: this.me });
    });
    const offAll = () => {
      off();
      offHeld?.();
    };
    if (this.disposed) {
      offAll();
      return;
    }
    this.off = offAll;
    this.started = true;
    this.out.push({ kind: "hello", client: this.me });
  }

  /** 聞くのをやめ、待っている要求を失敗させる。 */
  dispose(): void {
    this.disposed = true;
    this.off?.();
    this.off = undefined;
    const pending = [...this.pending.values()];
    this.pending.clear();
    for (const p of pending) p.reject(new Error("the relay is closed"));
  }

  /** App のペインの口（features/apps/link.ts）を、この中継の上に作るための接続。 */
  readonly apps: AppSession = ((relay: DetachedTermClient): AppSession => ({
    get state() {
      return { kind: relay.connected ? "connected" : "disconnected" };
    },
    onState: (h) => {
      relay.linkHandlers.add(h);
      return () => relay.linkHandlers.delete(h);
    },
    onApp: (h) => {
      relay.appHandlers.add(h);
      return () => relay.appHandlers.delete(h);
    },
    request: (method, params) => relay.request(method, params),
    notifyApp: (method, params) => {
      if (relay.disposed || !relay.started) return;
      relay.out.push({ kind: "app", method, params });
    },
  }))(this);

  request<M extends TermMethod | "media.read" | AppMethod>(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]> {
    if (this.disposed) return Promise.reject(new Error("the relay is closed"));
    if (!this.started)
      return Promise.reject(new Error("the relay has not started"));
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, {
        resolve: resolve as (v: unknown) => void,
        reject,
      });
      this.out.push({
        kind: "request",
        id,
        method: method as RelayMethod,
        params,
      });
    });
  }

  ackTerm(termId: TermId, seq: number): void {
    if (this.disposed || !this.started) return;
    this.out.push({ kind: "ack", termId, seq });
  }

  onState(h: (s: DetachedTermState) => void): Off {
    this.stateHandlers.add(h);
    return () => this.stateHandlers.delete(h);
  }

  onEvent(h: (e: TermEvent) => void): Off {
    this.eventHandlers.add(h);
    return () => this.eventHandlers.delete(h);
  }

  onConnected(h: () => void): Off {
    this.connectedHandlers.add(h);
    return () => this.connectedHandlers.delete(h);
  }

  private settle(
    id: number,
    r: { result: unknown } | { error: ErrorObject },
  ): void {
    const p = this.pending.get(id);
    if (!p) return;
    this.pending.delete(id);
    if ("error" in r) p.reject(new RpcError(r.error));
    else p.resolve(r.result);
  }

  private receive(m: ToDetached): void {
    switch (m.kind) {
      case "state":
        for (const h of [...this.stateHandlers])
          h({ workspace: m.workspace, connected: m.connected });
        if (m.connected !== this.connected) {
          this.connected = m.connected;
          for (const h of [...this.linkHandlers]) h(this.apps.state);
        }
        return;
      case "reply":
        // 前の画面（読み込み直す前）の要求への返事は捨てる
        if (m.client === this.me) this.settle(m.id, m);
        return;
      case "event": {
        const e = { method: m.method, params: m.params } as TermEvent;
        for (const h of [...this.eventHandlers]) h(e);
        return;
      }
      case "app": {
        const e = { method: m.method, params: m.params } as AppEvent;
        for (const h of [...this.appHandlers]) h(e);
        return;
      }
      case "connected":
        for (const h of [...this.connectedHandlers]) h();
        return;
      case "pane":
        return; // native 側が覚えるためのもの。画面は、term.create の返事で知る
    }
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { settle } = await import("../../../tests/support/term_port.ts");

  /** native 側の代わり。送られたものを覚え、deliver で画面に渡す。send が投げたら、渡せなかったことになる。 */
  function fakeNative(
    send: (messages: FromDetached[]) => Refused[] = () => [],
  ) {
    const sent: FromDetached[] = [];
    let receive: ((messages: ToDetached[]) => void) | undefined;
    let held: (() => void) | undefined;
    const os: DetachedTermOs = {
      async send(messages) {
        const refused = send(messages);
        sent.push(...messages);
        return refused;
      },
      async onMessages(h) {
        receive = h;
        return () => (receive = undefined);
      },
      async onHeld(h) {
        held = h;
        return () => (held = undefined);
      },
    };
    return {
      os,
      sent,
      deliver: (...m: ToDetached[]) => receive?.(m),
      held: () => held?.(),
      listening: () => receive !== undefined || held !== undefined,
    };
  }
  async function started(native: ReturnType<typeof fakeNative>, me = "c1") {
    const client = new DetachedTermClient(native.os, me);
    await client.start();
    return client;
  }
  const hello = { kind: "hello", client: "c1" };

  describe("DetachedTermClient", () => {
    it("動き出したらタブの状態を頼む。最初の頼みがタブを持たされる前で断られていても、持たされた知らせで頼み直す", async () => {
      let holding = false;
      const native = fakeNative(() => {
        if (!holding) throw new Error("no terminal tab in this window");
        return [];
      });
      const client = await started(native);
      expect(native.sent).toStrictEqual([]);
      holding = true;
      native.held();
      await settle();
      expect(native.sent).toStrictEqual([hello]);
      client.dispose();
      expect(native.listening()).toBe(false);
    });

    it("届いたものを、種類ごとに受けるものへ渡す", async () => {
      const native = fakeNative();
      const client = await started(native);
      const got: unknown[] = [];
      client.onState((s) => got.push(s));
      client.onEvent((e) => got.push(e));
      client.onConnected(() => got.push("つなぎ直した"));
      const state = { workspace: null, connected: true };
      const event = {
        method: "term.output",
        params: { termId: "t1", seq: 1, data: "YQ==" },
      } as const;
      native.deliver(
        { kind: "state", ...state },
        { kind: "event", ...event },
        { kind: "connected" },
      );
      expect(got).toStrictEqual([state, event, "つなぎ直した"]);
    });

    it("要求と term.ack を頼んだ順に送り、同じ id の返事を返す。断られた要求は、同じコードの RpcError で失敗する", async () => {
      const native = fakeNative();
      const client = await started(native);
      const params = { termId: "t1", data: "YQ==" };
      const ok = client.request("term.input", params);
      client.ackTerm("t1", 5);
      const no = client.request("term.list", {});
      await settle();
      expect(native.sent).toStrictEqual([
        hello,
        { kind: "request", id: 1, method: "term.input", params },
        { kind: "ack", termId: "t1", seq: 5 },
        { kind: "request", id: 2, method: "term.list", params: {} },
      ]);
      const error = { code: ErrorCode.Busy, message: "busy" };
      native.deliver(
        { kind: "reply", id: 2, client: "c1", error },
        { kind: "reply", id: 1, client: "c1", result: { a: 1 } },
      );
      expect(await ok).toStrictEqual({ a: 1 });
      await expect(no).rejects.toThrow(new RpcError(error));
    });

    it("native 側が断った要求（ほかのタブのもの）だけが、not_found で失敗する", async () => {
      const native = fakeNative((messages) =>
        messages.flatMap((m, index) =>
          m.kind === "request" && m.id === 2
            ? [{ index, id: 2, reason: "not a terminal of this tab" }]
            : [],
        ),
      );
      const client = await started(native);
      const ask = (termId: string) =>
        client.request("term.input", { termId, data: "" });
      const first = ask("t1");
      await expect(ask("t9")).rejects.toMatchObject({
        code: ErrorCode.NotFound,
      });
      native.deliver({ kind: "reply", id: 1, client: "c1", result: {} });
      expect(await first).toStrictEqual({});
    });

    it("動き出す前・native 側に渡せなかった・やめたあとの要求は失敗する", async () => {
      const native = fakeNative(() => {
        throw new Error("no terminal tab in this window");
      });
      const client = new DetachedTermClient(native.os);
      const ask = () => client.request("term.list", {});
      client.ackTerm("t1", 1);
      await expect(ask()).rejects.toThrow(/not started/);
      await client.start();
      await expect(ask()).rejects.toThrow(/no terminal tab/);
      const waiting = new DetachedTermClient(fakeNative().os);
      await waiting.start();
      const asked = waiting.request("term.list", {});
      waiting.dispose();
      await expect(asked).rejects.toThrow(/closed/);
      await expect(waiting.request("term.list", {})).rejects.toThrow(/closed/);
    });

    it("読み込み直す前の画面の要求への返事（同じ id でも、付いている client が違う）は捨てる。画面ごとに違う client を名乗る", async () => {
      const native = fakeNative();
      const client = await started(native);
      const got = client.request("term.attach", { termId: "t2" });
      const reply = (client: string, seq: number): ToDetached => ({
        kind: "reply",
        id: 1,
        client,
        result: { seq },
      });
      native.deliver(reply("old", 111), reply("c1", 222));
      expect(await got).toStrictEqual({ seq: 222 });

      const other = fakeNative();
      for (let i = 0; i < 2; i++)
        await new DetachedTermClient(other.os).start();
      await settle();
      const [a, b] = other.sent.map((m) => m.kind === "hello" && m.client);
      expect(a).not.toBe(b);
    });

    it("App のペインの口は、中継の上の接続になる：つながりの状態・App の知らせ・要求・知らせることを、同じ順の道で運ぶ", async () => {
      const native = fakeNative();
      const { apps } = await started(native);
      const at = { workspaceId: "w1", id: "x1" };
      const got: unknown[] = [];
      apps.onState((s) => got.push(s.kind));
      apps.onApp((e) => got.push(e));
      expect(apps.state.kind).toBe("disconnected");
      const exit = {
        method: "app.exit",
        params: { ...at, code: 0, error: "" },
      } as const;
      const state = (connected: boolean) =>
        ({ kind: "state", workspace: null, connected }) as const;
      native.deliver(
        state(true),
        state(true),
        { kind: "app", ...exit },
        state(false),
      );
      expect(got).toStrictEqual(["connected", exit, "disconnected"]);

      const messages = ["a"];
      void apps.request("app.send", { ...at, messages }).catch(() => {});
      apps.notifyApp("app.ack", { ...at, seq: 5 });
      await settle();
      expect(native.sent.slice(1)).toStrictEqual([
        {
          kind: "request",
          id: 1,
          method: "app.send",
          params: { ...at, messages },
        },
        { kind: "app", method: "app.ack", params: { ...at, seq: 5 } },
      ]);
    });
  });
}
