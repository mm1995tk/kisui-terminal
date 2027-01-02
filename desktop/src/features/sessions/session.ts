// 切れたら自動でつなぎ直す接続（C4）。connectShj の上に、次のことを足す。
//  - session.ping を一定間隔で送り、ssh が黙って切れたことに気づく
//  - 切れたら間隔を空けて何度かつなぎ直す。session.hello で resume を送り、つなぎ直したことを伝える（onConnect）
//  - 状態（State）を外に出す。一覧の表示はこれを読む
//  - 機能の要求と知らせを、今の接続で送る・受ける（中身は知らない。request・notify・on）
//  - kisui serve の版が kisui attach（GUI と同じ版）と違えば、聞かずに server.handover で新しい版に切り替えさせ、
//    つなぎ直す（#8。serve_handover.ts）
// Solid などの画面の仕組みには依存しない。

import { T } from "../../i18n/index.ts";
import type { Client } from "../../infrastructure/rpc/client.ts";
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import {
  hasCapability,
  type GuiNotifications,
  type HelloResult,
  type Notifications,
  type Requests,
} from "../../infrastructure/rpc/protocol.ts";
import type { InstallPlan, NativeApi } from "./native.ts";
import {
  connectShj,
  newId,
  ConfigMistakeError,
  ShjMissingError,
  type Connection,
} from "./connect.ts";
import { needsHandover, requestHandover } from "./serve_handover.ts";

/** 接続の状態。一覧の表示はこれを読む。 */
export type SessionState =
  /** まだ一度もつながっていない。2 回目以降の試みでは max と reason、待ち時間中は retryAt が付く */
  | {
      kind: "connecting";
      attempt: number;
      max: number;
      retryAt?: number;
      reason?: string;
      /** 新しい版の kisui serve に切り替えている（server.handover を頼んだ・その後つなぎ直している） */
      switching?: true;
    }
  /**
   * つながっている。handoverError は、新しい版への切り替え（server.handover）が失敗して、
   * 古い版の kisui serve のまま使っているときの理由。
   */
  | { kind: "connected"; hello: HelloResult; handoverError?: string }
  /** 切れて、つなぎ直す順番を待っている（または試している） */
  | {
      kind: "reconnecting";
      /** 何回目の試みか（1 始まり） */
      attempt: number;
      max: number;
      /** 次の試みの時刻（ms）。試している最中は undefined */
      retryAt?: number;
      reason: string;
      /** 新しい版の kisui serve に切り替えている */
      switching?: true;
    }
  /**
   * リモートに kisui が無い。ユーザーに聞くまで何も入れない。install() で入れ、declineInstall() で断る。
   * error は直前の入れ方が失敗した理由。
   */
  | { kind: "needs-install"; plan: InstallPlan; error?: string }
  /** kisui を取って、確かめて、リモートに送っている */
  | { kind: "installing"; plan: InstallPlan }
  /** 回数を使い切った。ボタンで retry() できる */
  | { kind: "failed"; message: string }
  /**
   * 別の GUI に引き継がれた。自動ではつなぎ直さない（あとからつないだほうが勝つ。取り返すと取り合いになる）。
   * retry() でつなぎ直せる（そのときは、あちらの GUI が切れる）。
   * by は引き継いだ GUI（session.superseded で来たとき）。not_owner で気づいたときは無い。
   */
  | { kind: "superseded"; by?: Notifications["session.superseded"]["by"] }
  | { kind: "closed" };

/** つながるたびに呼ばれるもの（onConnect）。 */
export type ConnectHandler = (conn: Connection) => void | (() => void);

/** Session の調整値。どれも省くと下の既定値。 */
export interface SessionOptions {
  /** つなぎ直しの間隔（ms）。n 回目の失敗の後は delays[n-1]、尽きたら最後の値。 */
  delays?: number[];
  /** 諦めるまでのつなぎ直しの回数。 */
  maxAttempts?: number;
  /** session.ping を送る間隔（ms） */
  pingIntervalMs?: number;
  /** ping の返事を待つ時間。これを過ぎたら切れたとみなす */
  pingTimeoutMs?: number;
  /** server.handover の返事を待つ時間。kisui serve の側の待ち（合わせて 95 秒）より長くする */
  handoverTimeoutMs?: number;
  /** 読めなかった行などの報告先（ログ用） */
  onDiscard?: (reason: string, line: string) => void;
}

/** Session.request で送れる要求。接続そのもの（session.…・server.…）は、Session だけが送る。 */
export type FeatureMethod = Exclude<
  keyof Requests,
  `session.${string}` | `server.${string}`
>;

/** ターミナルの通知（F1）。method で見分ける。 */
export type TermEvent =
  | { method: "term.output"; params: Notifications["term.output"] }
  | { method: "term.exit"; params: Notifications["term.exit"] }
  | { method: "term.title"; params: Notifications["term.title"] };

/** App のペインの通知。method で見分ける。 */
export type AppEvent =
  | { method: "app.message"; params: Notifications["app.message"] }
  | { method: "app.exit"; params: Notifications["app.exit"] }
  | { method: "app.again"; params: Notifications["app.again"] };

/** 1, 2, 4, 8, 16, 30 秒…（最後の値を繰り返す）。10 回で待ちは合わせて 151 秒ほど（ssh の接続待ちは別）。 */
const DEFAULT_DELAYS = [1000, 2000, 4000, 8000, 16000, 30000];
/** 諦めるまでの試みの回数 */
const DEFAULT_MAX_ATTEMPTS = 10;
/** 設計書 3 章：GUI は 15 秒ごとに session.ping を送る */
const PING_INTERVAL_MS = 15000;
/** ping の返事を待つ時間（ms） */
const PING_TIMEOUT_MS = 10000;
/** server.handover の返事を待つ時間（ms） */
const HANDOVER_TIMEOUT_MS = 120000;

/**
 * 1 つのつなぎ先への接続。切れたら自動でつなぎ直し、state で今の様子を伝える。
 * start() で始め、close() で閉じる。
 */
export class Session {
  readonly target: string;
  private readonly api: NativeApi;
  private readonly opts: Required<Omit<SessionOptions, "onDiscard">> &
    Pick<SessionOptions, "onDiscard">;
  private _state: SessionState = { kind: "connecting", attempt: 0, max: 0 };
  private conn?: Connection;
  /** 最後につながった shj の serverId と、その hello の版 */
  private serverId?: string;
  private rev = 0;
  private wake?: () => void;
  /** 入れている最中の id（「切る」で askpass の質問を取り消すのに使う） */
  private installId?: string;
  /**
   * 新しい版への切り替えを、この Session ですでに頼んだか。1 回だけ頼む（切り替えた先の版がまだ違っても、
   * 失敗しても、繰り返さない）。
   */
  private handoverTried = false;
  /** 切り替えを頼んでから、つなぎ直し終わるまで（connecting・reconnecting に switching を付ける） */
  private switching = false;
  private generation = 0;
  private readonly stateHandlers = new Set<(s: SessionState) => void>();
  private readonly connectHandlers = new Set<ConnectHandler>();
  /** 知らせの名前 → 受けるもの（on） */
  private readonly handlers = new Map<
    keyof Notifications,
    Set<(params: never) => void>
  >();

  constructor(api: NativeApi, target: string, opts: SessionOptions = {}) {
    this.api = api;
    this.target = target;
    this.opts = {
      delays: opts.delays ?? DEFAULT_DELAYS,
      maxAttempts: opts.maxAttempts ?? DEFAULT_MAX_ATTEMPTS,
      pingIntervalMs: opts.pingIntervalMs ?? PING_INTERVAL_MS,
      pingTimeoutMs: opts.pingTimeoutMs ?? PING_TIMEOUT_MS,
      handoverTimeoutMs: opts.handoverTimeoutMs ?? HANDOVER_TIMEOUT_MS,
      onDiscard: opts.onDiscard,
    };
  }

  get state(): SessionState {
    return this._state;
  }
  get connection(): Connection | undefined {
    return this.conn;
  }

  onState(h: (s: SessionState) => void): () => void {
    this.stateHandlers.add(h);
    return () => this.stateHandlers.delete(h);
  }
  /**
   * つながる（つなぎ直す）たびに、状態を伝える前に h を呼ぶ。h が関数を返したら、状態を伝えた後に呼ぶ。返す関数で外す。
   * 接続のたびに始め直すもの（serve_workspaces.ts）が使う。
   */
  onConnect(h: ConnectHandler): () => void {
    this.connectHandlers.add(h);
    return () => void this.connectHandlers.delete(h);
  }

  /**
   * 機能の要求を今の接続で送る。つながっていないときは投げる。needs は、受けるのに要る capability（無い古い kisui serve には、
   * 送らずに投げる）。
   * つなぎ直したら、呼ぶ側が取り直す（onState の connected で知る）。
   */
  async request<M extends FeatureMethod>(
    method: M,
    params: Requests[M]["params"],
    needs?: string,
  ): Promise<Requests[M]["result"]> {
    return this.need(needs).client.request(method, params);
  }

  /** 今の接続。つながっていない・capability（省けば、何も確かめない）を持たない古い kisui serve なら、理由を付けて投げる。 */
  need(capability?: string): Connection {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    if (capability !== undefined && !hasCapability(conn.hello, capability))
      throw new Error(T("err.session.tooOld", { machine: this.target }));
    return conn;
  }

  /** 今つながっている kisui serve が、capability を持つか。つながっていなければ false。 */
  has(capability: string): boolean {
    return !!this.conn && hasCapability(this.conn.hello, capability);
  }

  /**
   * kisui serve からの知らせ method を受ける。つなぎ直しても外れない。閉じた・つなぎ直したあとに届いた、前の接続の知らせは渡さない。
   * 中身の形は確かめていないので、受ける側が確かめる。返す関数で外す。
   */
  on<M extends keyof Notifications>(
    method: M,
    h: (params: Notifications[M]) => void,
  ): () => void {
    let set = this.handlers.get(method);
    if (!set) {
      set = new Set();
      this.handlers.set(method, set);
      if (this.conn) this.listen(this.conn, method);
    }
    set.add(h);
    return () => void set.delete(h);
  }

  /** 接続 conn の知らせ method を、受けるものに渡す。 */
  private listen(conn: Connection, method: keyof Notifications): void {
    conn.client.on(method, (params) => {
      if (this.conn !== conn) return;
      for (const h of [...(this.handlers.get(method) ?? [])])
        h(params as never);
    });
  }

  /** 知らせ method を、今の接続で送る。つながっていなければ何もしない。 */
  notify<M extends keyof GuiNotifications>(
    method: M,
    params: GuiNotifications[M],
  ): void {
    this.conn?.client.notify(method, params);
  }

  /** term.output・term.exit・term.title（F1）。つなぎ直しても外れない。 */
  onTerm(h: (e: TermEvent) => void): () => void {
    return this.onEach(["term.output", "term.exit", "term.title"], h);
  }
  /** methods のどれかが届いたら、名前を付けて h に渡す。 */
  private onEach<E extends TermEvent | AppEvent>(
    methods: readonly E["method"][],
    h: (e: E) => void,
  ): () => void {
    const offs = methods.map((method) =>
      this.on(method, (params) => h({ method, params } as E)),
    );
    return () => offs.forEach((off) => off());
  }
  /** app.message・app.exit・app.again（App のペイン）。つなぎ直しても外れない。 */
  onApp(h: (e: AppEvent) => void): () => void {
    return this.onEach(["app.message", "app.exit", "app.again"], h);
  }
  /** app.ack・app.leave を今の接続で送る。つながっていなければ何もしない（つなぎ直したら app.open でつなぎ直す）。 */
  notifyApp<M extends "app.ack" | "app.leave">(
    method: M,
    params: GuiNotifications[M],
  ): void {
    this.notify(method, params);
  }

  /** つなぎ始める。最初の接続で失敗したときも、つなぎ直しと同じ回数まで試す。 */
  start(): void {
    void this.run(0, "");
  }

  /** 諦めた後に、回数を数え直してつなぐ。 */
  retry(): void {
    if (this._state.kind !== "failed" && this._state.kind !== "superseded")
      return;
    void this.run(0, "");
  }

  /** 待たずに今すぐつなぎ直す（つなぎ直しの待ち時間のとき）。 */
  retryNow(): void {
    this.wake?.();
  }

  /**
   * kisui が無いリモートに、ユーザーが「入れる」と答えたあとで呼ぶ。GUI と同じ版の kisui を取り、
   * SHA-256 を確かめて入れ、つなぎ直す。失敗したら needs-install（error 付き）に戻る。
   */
  async install(): Promise<void> {
    const s = this._state;
    if (s.kind !== "needs-install") return;
    const gen = ++this.generation;
    const plan = s.plan;
    this.setState({ kind: "installing", plan });
    const id = newId();
    this.installId = id;
    try {
      await this.api.installRemote(id, this.target);
    } catch (e) {
      if (this.installId === id) this.installId = undefined;
      if (gen !== this.generation) return;
      this.setState({
        kind: "needs-install",
        plan,
        error: e instanceof Error ? e.message : String(e),
      });
      return;
    }
    if (this.installId === id) this.installId = undefined;
    if (gen !== this.generation) return;
    await this.run(0, "");
  }

  /** 入れない。何も入れず、「つながりません」にする（つなぎ直すと、もう一度聞く）。 */
  declineInstall(): void {
    if (this._state.kind !== "needs-install") return;
    this.generation++;
    this.setState({
      kind: "failed",
      message: T("err.session.noKisui", { machine: this.target }),
    });
  }

  private async askInstall(gen: number): Promise<void> {
    try {
      const plan = await this.api.installPlan();
      if (gen === this.generation)
        this.setState({ kind: "needs-install", plan });
    } catch (e) {
      if (gen !== this.generation) return;
      this.setState({
        kind: "failed",
        message: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /** 閉じる（session.bye。shj とシェルは止まらない）。 */
  async close(): Promise<void> {
    this.generation++;
    this.switching = false;
    this.wake?.();
    const c = this.conn;
    this.conn = undefined;
    this.setState({ kind: "closed" });
    // 入れている最中なら取り消す（質問の Dialog が残ったり、パスワードの聞き直しで入れ続けたりしないように）
    const installId = this.installId;
    this.installId = undefined;
    if (installId) void this.api.installCancel(installId).catch(() => {});
    await c?.close();
  }

  private setState(s: SessionState) {
    this._state = s;
    for (const h of [...this.stateHandlers]) h(s);
  }

  private sleep(ms: number): Promise<void> {
    return new Promise((resolve) => {
      const done = () => {
        clearTimeout(t);
        this.wake = undefined;
        resolve();
      };
      const t = setTimeout(done, ms);
      this.wake = done;
    });
  }

  /** まだ一度もつながっていなければ connecting、一度つながっていれば reconnecting。 */
  private waiting(
    first: boolean,
    attempt: number,
    reason: string,
    retryAt?: number,
  ): SessionState {
    const max = this.opts.maxAttempts;
    const sw = this.switching ? { switching: true as const } : {};
    if (first) {
      return attempt === 1
        ? { kind: "connecting", attempt, max, ...sw }
        : { kind: "connecting", attempt, max, retryAt, reason, ...sw };
    }
    return { kind: "reconnecting", attempt, max, retryAt, reason, ...sw };
  }

  /**
   * 試みを繰り返す。startAttempt は数え始めの回数。reason は直前に切れた理由。
   * 古い run は generation が合わなくなって手を引く。
   */
  private async run(startAttempt: number, reason: string): Promise<void> {
    const gen = ++this.generation;
    const first = this.serverId === undefined;
    this.switching = false;
    let lastError = reason;
    for (let attempt = startAttempt + 1; ; attempt++) {
      if (attempt > this.opts.maxAttempts) {
        this.switching = false;
        this.setState({ kind: "failed", message: lastError });
        return;
      }
      this.setState(this.waiting(first, attempt, lastError));
      try {
        const conn = await connectShj(this.api, this.target, {
          resume:
            this.serverId !== undefined
              ? { serverId: this.serverId, rev: this.rev }
              : undefined,
          onDiscard: this.opts.onDiscard,
        });
        if (gen !== this.generation) {
          void conn.close();
          return;
        }
        const sw = await this.switchOver(conn, gen, () =>
          this.waiting(first, attempt, lastError),
        );
        if (sw === "resume") {
          attempt = 0; // つなぎ直しの回数は数え直す（次の周で 1 回目）
          continue;
        }
        if (sw === "stale") return;
        this.switching = false;
        if (conn.incompatible !== undefined) {
          // 1 つ前の major の serve を、新しい版に切り替えられなかった（頼めない・断られた）。この serve とは話せないので、
          // つながない（つなぎ直しても同じなので、繰り返さない）
          void conn.close();
          this.setState({
            kind: "failed",
            message: sw?.handoverError
              ? `${conn.incompatible}\n${sw.handoverError}`
              : conn.incompatible,
          });
          return;
        }
        await this.adopt(conn, gen, sw?.handoverError);
        return;
      } catch (e) {
        if (gen !== this.generation) return;
        if (e instanceof ShjMissingError) {
          // つなぎ直しても同じ。聞く段階へ進む（何も入れずに待つ）
          await this.askInstall(gen);
          return;
        }
        lastError = e instanceof Error ? e.message : String(e);
        if (e instanceof ConfigMistakeError) {
          // 設定を直すまで、つなぎ直しても同じ。すぐに理由を出す（直したあとの「つなぎ直す」で、もう一度つなぐ）
          this.switching = false;
          this.setState({ kind: "failed", message: e.stderr || lastError });
          return;
        }
      }
      if (attempt >= this.opts.maxAttempts) continue; // 次の周で failed
      const d = this.opts.delays;
      const wait = d[Math.min(attempt - 1, d.length - 1)] ?? 1000;
      this.setState(
        this.waiting(first, attempt + 1, lastError, Date.now() + wait),
      );
      await this.sleep(wait);
      if (gen !== this.generation) return;
    }
  }

  /**
   * つないだ kisui serve の版が違えば、新しい版への切り替え（server.handover）を頼み、その後始末をする。
   *  - undefined：切り替えない（版が同じ・頼めない・この Session ですでに頼んだ）。呼ぶ側はそのまま受け取る
   *    （1 つ前の major の serve（Connection.incompatible）は、切り替えないと話せないので、すでに頼んでいても頼む）
   *  - "resume"：切り替わった。古い serve の接続は閉じた。呼ぶ側は同じ serverId の resume でつなぎ直す
   *  - { handoverError }：断られた。古い serve は動き続けているので、呼ぶ側はそのまま受け取る
   *  - "stale"：待つ間に別の run・close に替わった。接続は閉じた
   * 返事の前に切れた・時間切れのときは投げる（requestHandover）。
   */
  private async switchOver(
    conn: Connection,
    gen: number,
    waiting: () => SessionState,
  ): Promise<undefined | "resume" | "stale" | { handoverError: string }> {
    const attach = conn.attach;
    const again = this.handoverTried && conn.incompatible === undefined;
    if (again || !attach || !needsHandover(conn)) return;
    this.handoverTried = true;
    this.switching = true;
    this.setState(waiting());
    let failed: string | undefined;
    try {
      failed = await requestHandover(
        conn.client,
        attach,
        this.opts.handoverTimeoutMs,
      );
    } catch (e) {
      // 切り替わったかは分からない。普通のつなぎ直しに任せる
      this.switching = false;
      conn.client.close(e instanceof Error ? e.message : String(e));
      throw e;
    }
    if (gen !== this.generation) {
      void conn.close();
      return "stale";
    }
    if (failed !== undefined) return { handoverError: failed };
    // 古い serve は返事のあと接続を閉じる。新しい serve は同じソケットで、同じ serverId の状態を持って
    // いるので、待たずに resume でつなぎ直す（欄は term.attach で引き継ぐ前の画面のまま続く）
    this.serverId = conn.hello.serverId;
    this.rev = conn.hello.rev;
    conn.client.close("handed over to the new kisui serve");
    return "resume";
  }

  /**
   * つながった接続を受け取る。
   * handoverError は、新しい版への切り替えが断られて古い serve のまま使うときの理由。
   */
  private async adopt(
    conn: Connection,
    gen: number,
    handoverError?: string,
  ): Promise<void> {
    this.conn = conn;
    this.serverId = conn.hello.serverId;
    this.rev = conn.hello.rev;
    // 引き継がれた。session.superseded か、閉じ損ねた接続への not_owner で気づく
    let superseded: SessionState | undefined;
    const offs = [
      conn.client.on("session.superseded", (p) => {
        superseded = { kind: "superseded", by: p?.by };
        // shj は送ったあと閉じるが、閉じ損ねても待たずにこちらから閉じる
        conn.client.close("superseded by another kisui-terminal");
      }),
      startPing(
        conn.client,
        this.opts.pingIntervalMs,
        this.opts.pingTimeoutMs,
        (e) => {
          if (isNotOwner(e)) superseded ??= { kind: "superseded" };
        },
      ),
    ];
    conn.client.onClose((why) => {
      offs.forEach((f) => f());
      if (gen !== this.generation || this.conn !== conn) return;
      this.conn = undefined;
      if (superseded) {
        this.setState(superseded);
        return;
      }
      void this.run(0, why ?? "connection ended");
    });

    for (const method of this.handlers.keys()) this.listen(conn, method);

    const after = [...this.connectHandlers].map((h) => h(conn));
    this.setState(
      handoverError === undefined
        ? { kind: "connected", hello: conn.hello }
        : { kind: "connected", hello: conn.hello, handoverError },
    );
    for (const f of after) f?.();
  }
}

/** 引き継がれたあとの古い接続が要求したときのエラー（not_owner）か。 */
function isNotOwner(e: unknown): boolean {
  return e instanceof RpcError && e.code === ErrorCode.NotOwner;
}

/**
 * session.ping を intervalMs ごとに送る。timeoutMs 経っても返事が無い（またはエラー）なら
 * 切れたとみなして client を閉じる（閉じる前に onError に理由を渡す）。止める関数を返す。
 */
function startPing(
  client: Client,
  intervalMs: number,
  timeoutMs: number,
  onError?: (e: unknown) => void,
): () => void {
  let pinging = false;
  const timer = setInterval(() => {
    if (pinging) return;
    pinging = true;
    let to: ReturnType<typeof setTimeout> | undefined;
    const timeout = new Promise<never>((_, rej) => {
      to = setTimeout(() => rej(new Error("ping timed out")), timeoutMs);
    });
    Promise.race([client.request("session.ping", {}), timeout])
      .catch((e) => {
        onError?.(e);
        client.close(e instanceof Error ? e.message : String(e));
      })
      .finally(() => {
        clearTimeout(to);
        pinging = false;
      });
  }, intervalMs);
  return () => clearInterval(timer);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { fakeNative, fast, reconnected, waitFor } =
    await import("../../../tests/support/fake_native.ts");

  type Serve = Parameters<typeof fakeNative>[0];
  const pause = (ms = 10) => new Promise((r) => setTimeout(r, ms));

  /** つなぎ始めた Session。serverIds は、n 回目の接続の serverId（つながらないものは fakeNative を見る）。 */
  function start(
    serverIds: string[],
    opts: SessionOptions = {},
    serve: Omit<Serve, "serverIds"> = {},
  ) {
    const f = fakeNative({ serverIds, ...serve });
    const s = new Session(f.api, "h", { ...fast, ...opts });
    s.start();
    return { f, s };
  }
  /** つながるまで待ったもの。 */
  async function connected(...args: Parameters<typeof start>) {
    const c = start(...args);
    await waitFor(c.s, "connected");
    return c;
  }
  const RESUME = { serverId: "A", rev: 3 };
  const resumes = (f: ReturnType<typeof fakeNative>) =>
    f.params("session.hello").map((p) => p.resume);

  describe("つなぎ直し", () => {
    it("切れたら、resume を付けてつなぎ直す。serverId が違う kisui serve でも、つなぎ直す", async () => {
      const { f, s } = await connected(["A", "B"]);
      f.drop();
      await reconnected(s);
      expect(resumes(f)).toStrictEqual([undefined, RESUME]);
      expect(s.connection?.hello.serverId).toBe("B");
      await s.close();
    });

    it("回数を使い切ったら failed になり、retry で数え直す", async () => {
      const { f, s } = start(["fail"], { maxAttempts: 3 });
      expect((await waitFor(s, "failed")).message).toMatch(/refused/);
      expect(f.connects).toBe(3);
      s.retry();
      await waitFor(s, "failed");
      expect(f.connects).toBe(6);
    });

    it("設定の誤りで kisui serve が動かなければ、つなぎ直さずに理由を出し、retry でつなぎ直す", async () => {
      const { f, s } = start(["mistake", "A"]);
      expect((await waitFor(s, "failed")).message).toBe("refused");
      expect(f.connects).toBe(1);
      s.retry();
      await waitFor(s, "connected");
      await s.close();
    });

    it("ping の返事が来なければ、切れたとみなしてつなぎ直す", async () => {
      let silent = true;
      const ping = { pingIntervalMs: 20, pingTimeoutMs: 20 };
      const { f, s } = await connected(["A"], ping, {
        pingReply: () => !silent,
      });
      await waitFor(s, "reconnecting");
      silent = false;
      await waitFor(s, "connected");
      expect(f.connects).toBeGreaterThanOrEqual(2);
      await s.close();
    });

    it("一度もつながっていないうちは connecting のまま、retryNow で待ちを飛ばす", async () => {
      const { f, s } = start(["fail", "A"], { delays: [60000] });
      const w = await waitFor(
        s,
        (st) => st.kind === "connecting" && st.retryAt !== undefined,
      );
      expect(w).toMatchObject({ kind: "connecting", attempt: 2 });
      s.retryNow();
      await waitFor(s, "connected");
      expect(f.connects).toBe(2);
      await s.close();
    });

    it("待っている最中に close すると、それ以上つなぎに行かない", async () => {
      const { f, s } = start(["fail"], { delays: [30] });
      await waitFor(s, (st) => st.kind === "connecting" && !!st.retryAt);
      await s.close();
      const n = f.connects;
      await pause(60);
      expect(f.connects).toBe(n);
      expect(s.state.kind).toBe("closed");
    });
  });

  describe("別の Window への引き継ぎ", () => {
    it("知らせを受けたら閉じて、引き継いだ Window を状態に載せ、自動では取り返さない。retry で、resume を付けてつなぎ直す", async () => {
      const { f, s } = await connected(["A"]);
      const by = {
        client: { name: "kisui-terminal", version: "2", kind: "web" },
        connectedAt: "2026-11-01T10:00:00Z",
      };
      f.notify("session.superseded", { by });
      // shj が閉じ損ねても、こちらから閉じる
      expect(await waitFor(s, "superseded")).toStrictEqual({
        kind: "superseded",
        by,
      });
      expect(s.connection).toBeUndefined();
      await pause(20);
      expect(f.connects).toBe(1);
      s.retry();
      await waitFor(s, "connected");
      expect(resumes(f)).toStrictEqual([undefined, RESUME]);
      await s.close();
    });

    it("ping に not_owner が返ったときも、引き継がれたとみなして取り返さない", async () => {
      const { f, s } = start(
        ["A"],
        { pingIntervalMs: 20 },
        { pingError: () => ({ code: ErrorCode.NotOwner, message: "no" }) },
      );
      expect(await waitFor(s, "superseded")).toStrictEqual({
        kind: "superseded",
      });
      await pause(40);
      expect(f.connects).toBe(1);
    });
  });

  describe("機能の要求と知らせ", () => {
    it("知らせを、受けるものに渡す。つなぎ直しても外れず、あとから足しても届く。外したら届かない", async () => {
      const { f, s } = start(["A"]);
      const got: string[] = [];
      const off = s.on("update.check", (n) => got.push(`first ${n.id}`));
      await waitFor(s, "connected");
      s.on("update.check", (n) => got.push(`second ${n.id}`));
      s.on("mic.stop", (n) => got.push(`mic ${n.id}`));
      f.notify("update.check", { id: "u1" });
      f.notify("mic.stop", { id: "m1" });
      expect(got.splice(0)).toStrictEqual(["first u1", "second u1", "mic m1"]);

      const before = f.sent[0]!.id;
      f.drop();
      await reconnected(s);
      off();
      // 前の接続から遅れて届いたもの
      const late = { method: "update.check", params: { id: "late" } };
      f.emit(before, { jsonrpc: "2.0", ...late });
      f.notify("update.check", { id: "u2" });
      expect(got).toStrictEqual(["second u2"]);
      await s.close();
    });

    it("notify は今の接続で送り、つながっていなければ何もしない", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const say = (id: string) => s.notify("pane.opened", { id, error: "no" });
      say("o0");
      s.start();
      await waitFor(s, "connected");
      say("o1");
      await pause();
      await s.close();
      say("o2");
      await pause();
      expect(f.params("pane.opened")).toStrictEqual([
        { id: "o1", error: "no" },
      ]);
    });

    it("つながっていない・要るものを持たない古い serve には、要求を送らずに投げる", async () => {
      const f = fakeNative({ serverIds: ["A"] });
      const s = new Session(f.api, "h", fast);
      const ask = () => s.request("pane.run", { cmd: "list" }, "pane.run");
      await expect(ask()).rejects.toThrow(
        T("err.session.notConnected", { machine: "h" }),
      );
      s.start();
      await waitFor(s, "connected");
      expect(s.has("pane.run")).toBe(false);
      await expect(ask()).rejects.toThrow(
        T("err.session.tooOld", { machine: "h" }),
      );
      expect(f.params("pane.run")).toStrictEqual([]);
      await s.close();
    });
  });

  describe("kisui が無いリモート", () => {
    const asked = async (serve: Omit<Serve, "serverIds"> = {}) => {
      const c = start(["missing"], {}, serve);
      const { plan } = await waitFor(c.s, "needs-install");
      expect(plan.version).toBe("0.0.0");
      return c;
    };

    it("つなぎ直さずに、聞く段階で止まる。入れると答えたら入れて、つなぎ直す", async () => {
      const { f, s } = await asked();
      await pause(20);
      expect(f.connects).toBe(1);
      expect(f.installs, "聞く前に入れない").toStrictEqual([]);
      const done = s.install();
      expect(s.state.kind).toBe("installing");
      await done;
      await waitFor(s, "connected");
      await s.install(); // 聞く段階でなければ、何もしない
      expect(f.installs).toStrictEqual(["h"]);
      await s.close();
    });

    it("入れるのに失敗したら、つながずに、理由付きで聞く段階に戻る", async () => {
      const { f, s } = await asked({ installFails: "SHA-256 mismatch" });
      await s.install();
      expect(s.state).toMatchObject({
        kind: "needs-install",
        error: "SHA-256 mismatch",
      });
      expect(f.connects).toBe(1);
      await s.close();
    });

    it("入れないと答えたら何も入れず failed。つなぎ直すと、もう一度聞く", async () => {
      const { f, s } = await asked();
      s.declineInstall();
      expect(s.state.kind).toBe("failed");
      s.retry();
      await waitFor(s, "needs-install");
      expect(f.installs).toStrictEqual([]);
      await s.close();
    });

    it("入れている最中に close すると、askpass の質問を取り消し、取り消しの失敗で状態を戻さない", async () => {
      const { f, s } = await asked({ installHangs: true });
      void s.install();
      await s.close();
      expect(f.cancels).toStrictEqual(f.installIds);
      expect(f.cancels.length).toBe(1);
      f.hang.forEach((h) => h());
      await pause();
      expect(s.state.kind).toBe("closed");
    });
  });
}
