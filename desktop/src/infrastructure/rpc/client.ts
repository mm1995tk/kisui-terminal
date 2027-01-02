// プロトコルのクライアント。要求と応答の対応、通知の受け取り、1 行 1 メッセージの切り分け、
// 始まりの目印より前の行の読み捨てを受け持つ。
// 線（ssh の標準入出力や Tauri の IPC など）は Transport で差し替える。ブラウザの API には依存しない。

import type { GuiNotifications, Notifications, Requests } from "./protocol.ts";
import {
  ConnectionClosedError,
  ErrorCode,
  MARKER,
  RpcError,
  VERSION,
  isNotification,
  isRequest,
  isResponse,
  parseMessage,
  type Id,
  type ErrorResponse,
  type Message,
  type SuccessResponse,
} from "./message.ts";

/** 線。送る側だけ持つ。受け取ったテキストは Client.feed に、閉じたら Client.close に渡す。 */
export interface Transport {
  /** 1 メッセージ（JSON 1 件。末尾の改行は含まない）を送る。1 行にするための改行は Transport が足す。 */
  write(text: string): void;
  /** 接続を閉じる。 */
  close?(): void;
}

export interface ClientOptions {
  /** 読めない行や、対応する要求の無い応答など、捨てたものの報告先（ログ用）。 */
  onDiscard?: (reason: string, line: string) => void;
}

type NotificationHandler<P> = (params: P) => void;

interface Pending {
  resolve: (v: unknown) => void;
  reject: (e: unknown) => void;
}

export class Client {
  private readonly transport: Transport;
  private readonly onDiscard?: (reason: string, line: string) => void;
  /** 始まりの目印 `@@shj-rpc 1@@` を受け取ったか。受け取るまでの行は、全部捨てる */
  private ready = false;
  private buf = "";
  private nextId = 1;
  private closed = false;
  private closeReason?: string;
  private readonly pending = new Map<Id, Pending>();
  private readonly handlers = new Map<string, Set<(params: unknown) => void>>();
  private readonly closeHandlers = new Set<(reason?: string) => void>();

  constructor(transport: Transport, opts: ClientOptions = {}) {
    this.transport = transport;
    this.onDiscard = opts.onDiscard;
  }

  get isClosed(): boolean {
    return this.closed;
  }

  /** shj への要求。返事（結果）を待つ。エラー応答は RpcError で、接続が閉じたら ConnectionClosedError で失敗する。 */
  request<M extends keyof Requests>(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]> {
    if (this.closed) {
      return Promise.reject(new ConnectionClosedError(this.closeReason));
    }
    const id = this.nextId++;
    return new Promise((resolve, reject) => {
      this.pending.set(id, {
        resolve: resolve as (v: unknown) => void,
        reject,
      });
      try {
        this.transport.write(
          JSON.stringify({ jsonrpc: VERSION, id, method, params }),
        );
      } catch (e) {
        this.pending.delete(id);
        reject(e);
      }
    });
  }

  /** shj への通知（返事は来ない）。 */
  notify<M extends keyof GuiNotifications>(
    method: M,
    params: GuiNotifications[M],
  ): void {
    if (this.closed) return;
    this.transport.write(JSON.stringify({ jsonrpc: VERSION, method, params }));
  }

  /** shj からの通知を受ける。外す関数を返す。知らない通知は何も起きない。 */
  on<M extends keyof Notifications>(
    method: M,
    handler: NotificationHandler<Notifications[M]>,
  ): () => void {
    let set = this.handlers.get(method);
    if (!set) {
      set = new Set();
      this.handlers.set(method, set);
    }
    const h = handler as (params: unknown) => void;
    set.add(h);
    return () => {
      set.delete(h);
    };
  }

  /** 接続が閉じたときに呼ばれる。 */
  onClose(handler: (reason?: string) => void): () => void {
    this.closeHandlers.add(handler);
    return () => {
      this.closeHandlers.delete(handler);
    };
  }

  /** 線から受け取ったテキストを渡す。途中で切れていてもよい（改行までためる）。 */
  feed(chunk: string): void {
    if (this.closed) return;
    this.buf += chunk;
    let nl: number;
    while ((nl = this.buf.indexOf("\n")) >= 0) {
      const line = this.buf.slice(0, nl).replace(/\r$/, "");
      this.buf = this.buf.slice(nl + 1);
      this.handleLine(line);
      if (this.closed) return;
    }
  }

  /** 線が閉じた（または閉じる）。待っていた要求は全部 ConnectionClosedError で失敗する。 */
  close(reason?: string): void {
    if (this.closed) return;
    this.closed = true;
    this.closeReason = reason;
    this.buf = "";
    const err = new ConnectionClosedError(reason);
    const pending = [...this.pending.values()];
    this.pending.clear();
    for (const p of pending) p.reject(err);
    for (const h of [...this.closeHandlers]) h(reason);
    try {
      this.transport.close?.();
    } catch {
      // 閉じるときの失敗は報告先が無い
    }
  }

  private handleLine(line: string): void {
    if (!this.ready) {
      if (line.trim() === MARKER) this.ready = true;
      return; // 目印より前は捨てる
    }
    if (line.trim() === "") return;
    let msg: Message;
    try {
      msg = parseMessage(line);
    } catch (e) {
      this.onDiscard?.(e instanceof Error ? e.message : String(e), line);
      return;
    }
    if (isResponse(msg)) {
      this.handleResponse(msg, line);
    } else if (isRequest(msg)) {
      // shj から GUI への要求は今のところ無い。知らないものは「無い」と返す。
      try {
        this.transport.write(
          JSON.stringify({
            jsonrpc: VERSION,
            id: msg.id,
            error: {
              code: ErrorCode.MethodNotFound,
              message: `method not found: ${msg.method}`,
            },
          }),
        );
      } catch (e) {
        this.onDiscard?.(
          `failed to reply to : ${e instanceof Error ? e.message : String(e)}`,
          line,
        );
      }
    } else if (isNotification(msg)) {
      this.dispatch(msg.method, msg.params);
    }
  }

  private handleResponse(
    msg: SuccessResponse | ErrorResponse,
    line: string,
  ): void {
    const p = msg.id == null ? undefined : this.pending.get(msg.id);
    if (msg.id == null || !p) {
      // id を読めなかったエラーや、待っていない要求の返事
      this.onDiscard?.("response without a pending request", line);
      return;
    }
    this.pending.delete(msg.id);
    if ("error" in msg) {
      p.reject(new RpcError(msg.error));
    } else {
      p.resolve(msg.result);
    }
  }

  private dispatch(method: string, params: unknown): void {
    // 受け取る側の失敗で、あとの通知や応答の処理を止めない。
    const guard = (f: () => void) => {
      try {
        f();
      } catch (e) {
        this.onDiscard?.(
          `handler for ${method} threw: ${e instanceof Error ? e.message : String(e)}`,
          "",
        );
      }
    };
    const set = this.handlers.get(method);
    if (!set) return;
    for (const h of [...set]) guard(() => h(params));
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** 始まりの目印を受けたクライアント。got は、届いた notify の本文。 */
  function setup(marker = true) {
    const sent: any[] = [];
    const discards: string[] = [];
    let closed = false;
    const c = new Client(
      {
        write: (text) => void sent.push(JSON.parse(text)),
        close: () => void (closed = true),
      },
      { onDiscard: (r) => discards.push(r) },
    );
    const got: string[] = [];
    c.on("notify", (p) => got.push(p.text));
    if (marker) c.feed(`${MARKER}\n`);
    return { c, sent, discards, got, closed: () => closed };
  }
  const line = (o: object) => JSON.stringify({ jsonrpc: VERSION, ...o }) + "\n";
  const notify = (text: string) =>
    line({ method: "notify", params: { level: "info", text } });

  describe("要求と応答", () => {
    it("要求に id を付けて送り、返事が前後しても取り違えない", async () => {
      const { c, sent } = setup();
      const a = c.request("server.info", {});
      const b = c.request("workspace.rename", { id: "w1", name: "a" });
      const [ida, idb] = sent.map((m) => m.id);
      expect(ida).not.toBe(idb);
      expect(sent[1]).toStrictEqual({
        jsonrpc: "2.0",
        id: idb,
        method: "workspace.rename",
        params: { id: "w1", name: "a" },
      });
      c.feed(line({ id: idb, result: { b: 1 } }));
      c.feed(line({ id: ida, result: { a: 1 } }));
      expect([await a, await b]).toStrictEqual([{ a: 1 }, { b: 1 }]);
    });

    it("エラー応答は、コードを持つ RpcError で失敗する。待っていない応答は捨てる", async () => {
      const { c, sent, discards } = setup();
      const p = c.request("term.close", { termId: "t1" });
      const error = { code: ErrorCode.NotFound, message: "no such terminal" };
      c.feed(line({ id: sent[0].id, error }));
      await expect(p).rejects.toThrow(new RpcError(error));
      c.feed(line({ id: sent[0].id, result: {} }));
      c.feed(line({ id: null, error }));
      expect(discards.length).toBe(2);
    });

    it("接続が閉じたら、待っていた要求も以後の要求も失敗する。目印が来ないまま閉じたときも", async () => {
      for (const marker of [true, false]) {
        const { c, closed } = setup(marker);
        const p = c.request("session.ping", {});
        let why: string | undefined;
        c.onClose((r) => (why = r));
        c.close("eof");
        for (const asked of [p, c.request("session.ping", {})])
          await expect(asked).rejects.toThrow(new ConnectionClosedError("eof"));
        expect(why).toBe("eof");
        expect(closed()).toBe(true);
      }
    });

    it("shj からの要求には method_not_found を返す", () => {
      const { c, sent } = setup();
      c.feed(line({ id: 1, method: "future.ask", params: {} }));
      expect(sent[0]).toMatchObject({
        id: 1,
        error: { code: ErrorCode.MethodNotFound },
      });
    });
  });

  describe("通知", () => {
    it("種類ごとに受け取り、外すと届かない。知らない通知は無視する", () => {
      const { c, got, discards } = setup();
      const shown: unknown[] = [];
      const off = c.on("pane.show", (p) => shown.push(p));
      const show = line({ method: "pane.show", params: { workspaceId: "w" } });
      c.feed(show + line({ method: "future.thing", params: { x: 1 } }));
      off();
      c.feed(show);
      expect(shown).toStrictEqual([{ workspaceId: "w" }]);
      expect([...got, ...discards]).toStrictEqual([]);
    });

    it("受け取る側が例外を投げても、続きの通知を処理する", () => {
      const { c, got, discards } = setup();
      c.on("pane.show", () => {
        throw new Error("boom");
      });
      c.feed(line({ method: "pane.show", params: {} }) + notify("ok"));
      expect(got).toStrictEqual(["ok"]);
      expect(discards).toStrictEqual(["handler for pane.show threw: boom"]);
    });

    it("送る通知には id を付けない", () => {
      const { c, sent } = setup();
      c.notify("term.ack", { termId: "t1", seq: 5 });
      expect(sent).toStrictEqual([
        {
          jsonrpc: "2.0",
          method: "term.ack",
          params: { termId: "t1", seq: 5 },
        },
      ]);
    });
  });

  describe("行の切り分け", () => {
    const text = "日本語\nの中の改行";
    it.each([
      ["途中で切れて届く", [...notify(text)], [text]],
      [
        "1 回に複数の行・CRLF・空行",
        [`${notify("a").trim()}\r\n\n${notify("b")}{"jsonrpc"`],
        ["a", "b"],
      ],
      [
        "読めない行は捨てて、続きを読む",
        ["not json\n", '{"jsonrpc":"1.0","method":"notify"}\n', notify("ok")],
        ["ok"],
      ],
    ])("%s", (_, chunks, want) => {
      const { c, got } = setup();
      for (const chunk of chunks) c.feed(chunk);
      expect(got).toStrictEqual(want);
    });

    it("始まりの目印より前の行は、JSON に見えるものも含めて捨てる。目印が途中で切れても、CRLF でも見つけ、同じ塊の続きは読む", () => {
      const { c, got } = setup(false);
      c.feed(`Welcome to host (motd)\r\n${notify("before")}@@shj-`);
      c.feed(`rpc 1@@\r\n${notify("after")}`);
      expect(got).toStrictEqual(["after"]);
    });
  });
}
