// AppPort（port.ts）を、マシンの接続（Session）の上に作る。kisui serve の側は core/server/apps.go。
//
// - つながるたびに app.open を送り、返事が来たら onUp を呼ぶ。返事より先に届いたメッセージは、onUp のあとに渡す。
// - 送ったものは、app.send の返事が来るまで取っておく。返事の前に接続が切れたら（kisui serve の引き継ぎでも切れる）、次の app.open の
//   received（App が受けた数）から届いた分を知って、残りだけを送り直す。
// - App が自分を始め直したら（app.again）、つなぎ直したときと同じに app.open を送る。
// - 受け取ったら app.ack を返す。返さないと、kisui serve は App の出力を読むのをやめる。
//
// DOM を使わないので node --test で確かめられる。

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
export const BUSY_RETRY_MS = 1000;

/** App のいる所。field があれば、ペインではなく、App の中の欄（fieldPort.ts） */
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
