// 切れたら自動でつなぎ直す接続（C4）。connectShj の上に、次の 3 つを足す。
//  - session.ping を一定間隔で送り、ssh が黙って切れたことに気づく
//  - 切れたら間隔を空けて何度かつなぎ直す。session.hello で resume を送り、つなぎ直したらワークスペースの一覧を取り直す
//  - 状態（State）を外に出す。一覧の表示はこれを読む
//  - ワークスペースの一覧と shj のフォーカスを持ち、workspace.focus でフォーカスを移す（D1）
//  - ツリーと git の要求（tree.list / tree.watch / git.status）を今の接続に流し、
//    その通知（tree.changed / git.changed）をつなぎ直しをまたいで渡す（D2）
//  - shj が出した・隠した欄の知らせ（pane.show・pane.hide）を渡す（#553）
//  - kisui serve の版が kisui attach（GUI と同じ版）と違えば、聞かずに server.handover で新しい版に切り替えさせ、
//    つなぎ直す（#8。needsHandover）
// Solid などの画面の仕組みには依存しない。

import { T } from "../../i18n/index.ts";
import type { Client } from "../../infrastructure/rpc/client.ts";
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import {
  hasCapability,
  type AttachInfo,
  type HelloResult,
  type Notifications,
  type GuiNotifications,
  type DbProposeReport,
  type DbProposeRequest,
  type PaneOpenReport,
  type PaneOpenRequest,
  type PaneRelayRequest,
  type GwsTab,
  type PaneRunReply,
  type PaneOrigin,
  type PaneRunRequest,
  type Requests,
  type TermId,
  type UpdateReport,
  type WindowRunReport,
  type WindowRunRequest,
  type WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { InstallPlan, ShellApi } from "./shell.ts";
import {
  CLOSE_ON_EXIT_CAPABILITY,
  createParams,
  shellParam,
  PANE_CWD_CAPABILITY,
  REQUIRE_DIR_CAPABILITY,
  TERM_DEFAULTS_CAPABILITY,
  TERM_DIR_CAPABILITY,
  type TermDefaults,
} from "./termDefaults.ts";
import {
  connectShj,
  newId,
  ShjMissingError,
  type Connection,
} from "./connect.ts";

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
  /**
   * このマシンの、新しいターミナルが始まるフォルダとシェル（手元の設定。termDefaults.ts）。ターミナルを始める要求のたびに呼ぶ
   * （設定を変えた次のターミナルから効くように）。無ければ、何も付けない。
   */
  termDefaults?: () => Promise<TermDefaults>;
}

/** Session.request で送れる要求（ツリーと git。tree.create・tree.rename・tree.delete は右クリックのメニューから）。 */
export type TreeMethod =
  | "tree.list"
  | "tree.watch"
  | "git.status"
  | "tree.create"
  | "tree.rename"
  | "tree.delete";
/** Session.request で送れる要求（ターミナル。F1）。 */
export type TermMethod =
  | "term.create"
  | "term.list"
  | "term.attach"
  | "term.close"
  | "term.restart"
  | "term.resize"
  | "term.input"
  | "term.cd"
  | "extra.close"
  | "layout.resize"
  | "layout.swap"
  | "pane.focus";
/** Session.request で送れる要求（ターミナルでない欄の中身。動画など（#555）と、文字のペイン（試作））。 */
export type BlobMethod = "media.read" | "text.open" | "text.lines";
/** Session.request で送れる要求（App のペイン。features/apps/link.ts）。 */
export type AppMethod = "app.open" | "app.send";
/** Session.request で送れる要求（サイドバーが相手にする shj にファイルを開かせる）。 */
export type ShjMethod = "shj.open" | "shj.diff" | "shj.changesKey";
/** Session.request で送れる要求（DB。#345・#347・#349。capabilities に "db" がある kisui serve だけが受ける）。 */
export type DbMethod =
  | "db.connections"
  | "db.query"
  | "db.cancel"
  | "db.releaseLogin"
  | "db.schema"
  | "db.structure"
  | "db.history"
  | "db.elevate"
  | "db.elevateEnd"
  | "db.remember";
/**
 * Session.request で送れる要求（プロキシ。#409。capabilities に "proxy" がある kisui serve だけが受ける。proxy.resend（#410）は
 * "proxy.resend"、proxy.hold・proxy.release（#411）は "proxy.hold"、proxy.layers は "proxy.pane" がある kisui serve だけ）。
 */
export type ProxyMethod =
  | "proxy.start"
  | "proxy.stop"
  | "proxy.layers"
  | "proxy.list"
  | "proxy.flows"
  | "proxy.detail"
  | "proxy.resend"
  | "proxy.hold"
  | "proxy.release";
/**
 * kisui serve が、始めるフォルダ dir を断った（invalid_params の data.reason が "dir"。workspace.create の requireDir・
 * term.create の dir）なら、その理由の文のエラー。ほかのエラーなら undefined。what は、開こうとしたもの（タブかペイン）。
 */
function dirRefusal(
  e: unknown,
  dir: string,
  what: "tab" | "pane",
): Error | undefined {
  if (!(e instanceof RpcError) || e.code !== ErrorCode.InvalidParams)
    return undefined;
  const d = e.data as { reason?: unknown; why?: unknown } | undefined;
  if (d?.reason !== "dir") return undefined;
  const missing = d.why === "missing";
  if (what === "tab")
    return new Error(
      T(missing ? "err.term.dirMissing" : "err.term.dirForm", { dir }),
    );
  return new Error(
    T(missing ? "err.pane.dirMissing" : "err.pane.dirForm", { dir }),
  );
}

/** ターミナルの通知（F1）。method で見分ける。 */
export type TermEvent =
  | { method: "term.output"; params: Notifications["term.output"] }
  | { method: "term.exit"; params: Notifications["term.exit"] }
  | { method: "term.title"; params: Notifications["term.title"] };

/** App のペインの通知。method で見分ける。 */
export type AppEvent =
  | { method: "app.message"; params: Notifications["app.message"] }
  | { method: "app.exit"; params: Notifications["app.exit"] };

/** shj が出した・隠した欄の知らせ（連携している shj の端末のコマンド。#553）。 */
export type PaneEvent =
  | { kind: "show"; workspaceId: WorkspaceId; termId: TermId }
  | { kind: "show-extra"; workspaceId: WorkspaceId; extraId: string }
  | { kind: "hide"; workspaceId: WorkspaceId; termId?: TermId }
  | { kind: "open-url"; workspaceId: WorkspaceId; url: string }
  | { kind: "explorer"; workspaceId: WorkspaceId; start?: boolean }
  | { kind: "changes"; workspaceId: WorkspaceId }
  /** shj がマウスで選んだ文をコピーした（toast.copied。#703） */
  | { kind: "copied"; workspaceId: WorkspaceId }
  /** `kisui update`（#94）。新しい版を調べ直して答える（reportUpdate）。欄の知らせではないが、serve からの欄の中のコマンドの知らせなので同じ道で渡す */
  | { kind: "update-check"; id: string }
  /** `kisui pane open`（#343）。ワークスペースにターミナルのタブを足して答える（reportPaneOpened）。同じく欄の中のコマンドの知らせ */
  | ({ kind: "open-tab" } & PaneOpenRequest)
  /** `kisui pane … --machine`（#344）。別のマシンのペインへの頼みを中継して答える（reportPaneRelayed）。同じく欄の中のコマンドの知らせ */
  | ({ kind: "relay" } & PaneRelayRequest)
  /** 頼んだ serve が、pane.relay の頼み id を取り下げた（コマンドが止められた・時間切れ）。人に聞いている Dialog を閉じる */
  | { kind: "relay-cancel"; id: string }
  /** Window に頼む、Pane の中のコマンド（`kisui tab` など。#511）。行って答える（reportWindowRan） */
  | ({ kind: "window-run" } & WindowRunRequest)
  /** 頼んだ serve が、window.run の頼み id を取り下げた（コマンドが止められた・時間切れ） */
  | { kind: "window-run-cancel"; id: string }
  /** `kisui db propose`（#382）。DB のタブの入力欄に SQL を書いて答える（reportDbProposed）。同じくペインの中のコマンドの知らせ */
  | ({ kind: "db-propose" } & DbProposeRequest)
  /** db.propose の取り下げ（serve が答えを待つのをやめた）。人に聞いている途中なら、聞くのをやめる */
  | { kind: "db-propose-cancel"; id: string }
  /** `kisui arecord`（#717）。マイクで録って送る（micLink で答える）。同じくペインの中のコマンドの知らせ */
  | ({ kind: "mic-start" } & MicStart)
  /** serve が mic-start の録音 id をやめた（`kisui arecord` が止まった）。マイクを閉じる */
  | { kind: "mic-stop"; id: string };

/** `kisui arecord` の頼み（mic.start）。 */
export interface MicStart {
  id: string;
  /** 録りたいプログラムのいるターミナル */
  pane: TermId;
  /** そのターミナルの Terminal tab（マシンのワークスペース） */
  workspaceId: WorkspaceId;
  /** 録りたいプログラムの名前（ターミナルの中のプログラムが決める。信じてよい名前ではない）。分からなければ "" */
  program: string;
}

/** 1 つの録音の、serve への口。頼みを受けた接続に結び付いていて、つなぎ直したら alive が false になる。 */
export interface MicLink {
  /** 録り始めた（error 無し）か、断った・録れなかった（理由） */
  started(error?: string): void;
  /** 録った音（16kHz・16 bit・モノラルの raw の base64） */
  send(data: string): void;
  /** 録るのをやめた */
  stopped(): void;
  /** 頼みを受けた接続がまだ生きているか */
  alive(): boolean;
  /** 頼みを受けた接続が切れたら h を呼ぶ（もう切れていれば、すぐ呼ぶ）。返す関数で外す */
  onGone(h: () => void): () => void;
}

/** 1, 2, 4, 8, 16, 30 秒…（最後の値を繰り返す）。10 回で待ちは合わせて 151 秒ほど（ssh の接続待ちは別）。 */
export const DEFAULT_DELAYS = [1000, 2000, 4000, 8000, 16000, 30000];
/** 諦めるまでの試みの回数 */
export const DEFAULT_MAX_ATTEMPTS = 10;
/** 設計書 3 章：GUI は 15 秒ごとに session.ping を送る */
export const PING_INTERVAL_MS = 15000;
/** ping の返事を待つ時間（ms） */
export const PING_TIMEOUT_MS = 10000;
/** server.handover の返事を待つ時間（ms） */
export const HANDOVER_TIMEOUT_MS = 120000;

/**
 * 1 つのつなぎ先への接続。切れたら自動でつなぎ直し、state で今の様子を伝える。
 * start() で始め、close() で閉じる。
 */
export class Session {
  readonly target: string;
  private readonly api: ShellApi;
  private readonly opts: Required<
    Omit<SessionOptions, "onDiscard" | "termDefaults">
  > &
    Pick<SessionOptions, "onDiscard">;
  private readonly termDefaults?: () => Promise<TermDefaults>;
  private _state: SessionState = { kind: "connecting", attempt: 0, max: 0 };
  private conn?: Connection;
  /** 最後につながった shj の serverId と、その hello の版 */
  private serverId?: string;
  /** 今つながっている kisui serve の serverId（つながっていなければ無い）。ペインを、マシンをまたいで見分けるのに使う（paneRelay.ts） */
  get connectedServerId(): string | undefined {
    return this.conn?.hello.serverId;
  }
  /**
   * 今つながっている kisui serve が、pane.relay の答えを人が決めるまで待ち、待つのをやめたら pane.relayCancel を知らせるか
   * （capabilities の pane.relay.wait）。無い serve の頼みには、人に聞く Dialog を出さない（paneRelay.ts）。
   */
  get canWaitRelay(): boolean {
    return !!this.conn && hasCapability(this.conn.hello, "pane.relay.wait");
  }
  private rev = 0;
  private _workspaces: HelloResult["workspaces"] = [];
  /**
   * workspace.changed で消えたと知ったワークスペースの id（新しいものを後ろに、64 個まで）。workspace.create の返事より先に、
   * 作ったワークスペースが消えた知らせまで届くことがある（終われば閉じるコマンドがすぐ終わった）ので、作った側が wasRemoved で確かめる
   */
  private removedIds: WorkspaceId[] = [];
  /** shj がフォーカスしているワークスペース（workspace.list と workspace.focus で知る） */
  private _focus: WorkspaceId | null = null;
  /** この接続で、workspace.list の答えから shj のフォーカスを知ったか（kisui serve が起動時に戻したワークスペースには、フォーカスが無い） */
  private _focusKnown = false;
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
  /** 最後に gws.set で知らせた中身と、その接続（syncGws） */
  private gwsSent?: { conn: Connection; body: string };
  private readonly stateHandlers = new Set<(s: SessionState) => void>();
  private readonly workspaceHandlers = new Set<
    (w: HelloResult["workspaces"]) => void
  >();
  private readonly focusHandlers = new Set<(id: WorkspaceId | null) => void>();
  private readonly treeHandlers = new Set<
    (n: Notifications["tree.changed"]) => void
  >();
  private readonly gitHandlers = new Set<
    (n: Notifications["git.changed"]) => void
  >();
  private readonly termHandlers = new Set<(e: TermEvent) => void>();

  private readonly appHandlers = new Set<(e: AppEvent) => void>();
  private readonly paneHandlers = new Set<(e: PaneEvent) => void>();
  private readonly proxyHandlers = new Set<
    (n: Notifications["proxy.flow"]) => void
  >();
  private readonly textHandlers = new Set<
    (n: Notifications["text.changed"]) => void
  >();

  constructor(api: ShellApi, target: string, opts: SessionOptions = {}) {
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
    this.termDefaults = opts.termDefaults;
  }

  /**
   * conn の先の kisui serve に渡す、このマシンのターミナルの始め方（手元の設定）。渡せない（設定を受け取っていない・
   * 古い serve）なら undefined。
   */
  private defaultsFor(conn: Connection): Promise<TermDefaults> | undefined {
    if (!this.termDefaults) return undefined;
    if (!hasCapability(conn.hello, TERM_DEFAULTS_CAPABILITY)) return undefined;
    return this.termDefaults();
  }

  get state(): SessionState {
    return this._state;
  }

  get workspaces(): HelloResult["workspaces"] {
    return this._workspaces;
  }
  get connection(): Connection | undefined {
    return this.conn;
  }
  /** shj がフォーカスしているワークスペース。知らないうちは null。 */
  get focus(): WorkspaceId | null {
    return this._focus;
  }

  /** 今の接続で、shj のフォーカスを尋ね終えたか。focus が null でも、これが true なら「フォーカスしているものが無い」と分かっている。 */
  get focusKnown(): boolean {
    return this._focusKnown;
  }

  onState(h: (s: SessionState) => void): () => void {
    this.stateHandlers.add(h);
    return () => this.stateHandlers.delete(h);
  }
  /** ワークスペースの一覧が変わったとき（つながったとき、workspace.changed）。 */
  onWorkspaces(h: (w: HelloResult["workspaces"]) => void): () => void {
    this.workspaceHandlers.add(h);
    return () => this.workspaceHandlers.delete(h);
  }
  /** shj のフォーカスが分かったとき・変わったとき（つながった後の workspace.list、focusWorkspace、フォーカス先が消えたとき）。 */
  onFocus(h: (id: WorkspaceId | null) => void): () => void {
    this.focusHandlers.add(h);
    return () => this.focusHandlers.delete(h);
  }

  /**
   * workspace.focus を送ってフォーカスを移す。
   * つながっていないとき・shj が断ったときは投げる（フォーカスは変えない）。
   */
  async focusWorkspace(id: WorkspaceId): Promise<void> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    const gen = this.generation;
    await conn.client.request("workspace.focus", { id });
    if (gen !== this.generation || this.conn !== conn) return;
    this.setFocus(id);
  }

  /**
   * workspace.create を送る。ワークスペースと、その最初のターミナルができる。
   * dir（絶対パス）があれば、そのフォルダでシェルを始める（無い・フォルダでなければ start_dir。古い kisui serve は dir を無視する）。
   * 手元の設定の、このマシンの始めのフォルダとシェルを付ける（termDefaults.ts。dir があれば、フォルダは dir が勝つ）。
   * from（今のタブのワークスペースの id）があれば、serve は、そのフォーカスしているペインのシェルの cwd で始める（dir より先。
   * from を知らない古い kisui serve は dir を使う）。
   * つながっていないとき・shj が断ったときは投げる。
   */
  async createWorkspace(
    dir?: string,
    cmd?: {
      argv?: string[];
      env?: string[];
      name: string;
      ancestry?: PaneOrigin[];
      /**
       * argv のコマンドが終わったら、ペイン（最後のペインならタブ）を閉じる（Workspace context のメモを書くエディタ）。
       * 無ければ kisui pane open と同じに、終わっても出力と一緒に残る。受けない古い serve には送らない（残るだけ）
       */
      closeOnExit?: boolean;
    },
    from?: WorkspaceId,
  ): Promise<{ id: WorkspaceId; termId: TermId }> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    // 古い kisui serve は argv・name を知らずにシェルを始めるので、送らずに断る
    if (cmd && !hasCapability(conn.hello, "workspace.create.command"))
      throw new Error(T("err.session.tooOld", { machine: this.target }));
    const close =
      cmd?.closeOnExit && hasCapability(conn.hello, CLOSE_ON_EXIT_CAPABILITY)
        ? { closeOnExit: true }
        : {};
    // 渡すものが無いときは、待たずにそのまま送る
    const defaults = this.defaultsFor(conn);
    if (!defaults) {
      if (!cmd)
        return conn.client.request("workspace.create", {
          ...(dir ? { dir } : {}),
          ...(from ? { from } : {}),
        });
      return conn.client.request("workspace.create", {
        ...(dir ? { dir } : {}),
        ...(cmd.argv?.length ? { argv: cmd.argv } : {}),
        ...(cmd.env?.length ? { env: cmd.env } : {}),
        name: cmd.name,
        ...(cmd.ancestry?.length ? { ancestry: cmd.ancestry } : {}),
        ...close,
      });
    }
    const start = createParams(await defaults);
    return shellChecked(
      conn.client.request("workspace.create", {
        ...start,
        ...(dir ? { dir } : {}),
        ...(from ? { from } : {}),
        ...(cmd?.argv?.length ? { argv: cmd.argv } : {}),
        ...(cmd?.env?.length ? { env: cmd.env } : {}),
        ...(cmd ? { name: cmd.name } : {}),
        ...(cmd?.ancestry?.length ? { ancestry: cmd.ancestry } : {}),
        ...close,
      }),
    );
  }

  /** この接続で、ワークスペース id が消えたと知ったか（workspace.changed の removed。最近の 64 個まで）。 */
  wasRemoved(id: WorkspaceId): boolean {
    return this.removedIds.includes(id);
  }

  /**
   * 今つながっている kisui serve が、workspace.create の requireDir（dir のフォルダでだけ始め、使えなければ断る。#607）を受けるか。
   * 無い（古い）serve は、使えない dir を黙って start_dir に替えるので、Workspace context のパスを開く操作を出さない。
   */
  get canRequireDir(): boolean {
    return (
      !!this.conn && hasCapability(this.conn.hello, REQUIRE_DIR_CAPABILITY)
    );
  }

  /**
   * workspace.create を、dir のフォルダでだけ始める指定（requireDir）で送る（Workspace context のパスを開く。#607）。
   * dir は絶対パスか、~・~/…（kisui serve が、そのマシンのホームに直す）。フォルダでなければ、ほかのフォルダでは始めずに断られる
   * （理由を付けて投げる）。つながっていないとき・古い kisui serve のときも投げる（送らない）。
   */
  async createWorkspaceAt(
    dir: string,
  ): Promise<{ id: WorkspaceId; termId: TermId }> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    if (!hasCapability(conn.hello, REQUIRE_DIR_CAPABILITY))
      throw new Error(T("err.session.tooOld", { machine: this.target }));
    const defaults = this.defaultsFor(conn);
    const start = defaults ? createParams(await defaults) : {};
    try {
      return await shellChecked(
        conn.client.request("workspace.create", {
          ...start,
          dir,
          requireDir: true,
        }),
      );
    } catch (e) {
      throw dirRefusal(e, dir, "tab") ?? e;
    }
  }

  /**
   * 今つながっている kisui serve が、term.create の dir（そのフォルダでだけ始めるペインを足し、使えなければ断る。#610）を受けるか。
   * 無い（古い）serve は、dir を無視して、分けるペインの cwd で始めるので、Workspace context のパスをペインで開く操作を出さない。
   */
  get canTermDir(): boolean {
    return !!this.conn && hasCapability(this.conn.hello, TERM_DIR_CAPABILITY);
  }

  /**
   * ワークスペース workspaceId のペイン pane（ターミナル。省くと、フォーカスしているターミナルのペイン）のシェルの、今の作業ディレクトリを
   * kisui serve に聞く（pane.cwd。#610）。つながっていないとき・古い kisui serve のとき・分からないときは投げる。
   * 答えは、そのマシンから来た値（外から来た値）なので、使う側が確かめる。
   */
  async paneCwd(workspaceId: WorkspaceId, pane?: string): Promise<string> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    if (!hasCapability(conn.hello, PANE_CWD_CAPABILITY))
      throw new Error(T("err.session.tooOld", { machine: this.target }));
    const r = await conn.client.request("pane.cwd", {
      workspaceId,
      ...(pane === undefined ? {} : { pane }),
    });
    // 形の違う答え（文字列でない）は、分からなかったものとして断る
    if (typeof (r as { cwd?: unknown } | null)?.cwd !== "string")
      throw new Error(T("err.session.badReply", { machine: this.target }));
    return r.cwd;
  }

  /**
   * workspace.close を送る。ターミナルを全部終わらせる。
   * プログラムが動いていれば busy（data.reason が "running"）で断られるので、force で送り直せる。
   */
  async closeWorkspace(id: WorkspaceId, force = false): Promise<void> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    await conn.client.request(
      "workspace.close",
      force ? { id, force } : { id },
    );
  }

  /**
   * workspace.rename を送る。name が空なら、つけた名前を外して自動の名前に戻す。
   * 長すぎる名前などは invalid_params で断られるので、投げる。
   */
  async renameWorkspace(id: WorkspaceId, name: string): Promise<void> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    await conn.client.request("workspace.rename", { id, name });
  }

  /**
   * ツリーと git（D2）・ターミナル（F1）・ペインの shj の要求を今の接続で送る。つながっていないときは投げる。
   * つなぎ直したら、呼ぶ側が取り直す（onState の connected で知る）。
   */
  async request<
    M extends
      | TreeMethod
      | TermMethod
      | BlobMethod
      | AppMethod
      | ShjMethod
      | DbMethod
      | ProxyMethod,
  >(method: M, params: Requests[M]["params"]): Promise<Requests[M]["result"]> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    // フォーカスしているペインの知らせは、受けられる kisui serve にだけ送る（古い serve は method を知らずに断る）
    if (method === "pane.focus" && !hasCapability(conn.hello, "pane.focus"))
      return {} as Requests[M]["result"];
    // このマシンでシェルを始める要求には、手元の設定のシェルを付ける（termDefaults.ts）
    if (method === "term.create" || method === "term.restart") {
      // フォルダを決めてペインを足す指定（term.create の dir。#610）は、受けられる kisui serve にだけ送る
      // （古い serve は dir を無視して、分けるペインの cwd で始めるので、送らずに断る）
      const dir =
        method === "term.create"
          ? (params as Requests["term.create"]["params"]).dir
          : undefined;
      if (dir !== undefined && !hasCapability(conn.hello, TERM_DIR_CAPABILITY))
        throw new Error(T("err.session.tooOld", { machine: this.target }));
      const defaults = this.defaultsFor(conn);
      const sent: Promise<Requests[M]["result"]> = defaults
        ? shellChecked(
            conn.client.request(method, {
              ...shellParam(await defaults),
              ...params,
            }),
          )
        : conn.client.request(method, params);
      if (dir === undefined) return sent;
      return sent.catch((e: unknown) => {
        throw dirRefusal(e, dir, "pane") ?? e;
      });
    }
    return conn.client.request(method, params);
  }

  /** pane.show・pane.hide（shj が端末のコマンドで欄を出した・隠した）。つなぎ直しても外れない。 */
  onPane(h: (e: PaneEvent) => void): () => void {
    this.paneHandlers.add(h);
    return () => this.paneHandlers.delete(h);
  }

  /** proxy.flow（プロキシを通った通信が始まった・変わった。#409）。つなぎ直しても外れない。 */
  onProxyFlow(h: (n: Notifications["proxy.flow"]) => void): () => void {
    this.proxyHandlers.add(h);
    return () => this.proxyHandlers.delete(h);
  }

  /** text.changed（文字のペイン（試作）の、前に渡した行が古くなった）。つなぎ直しても外れない。 */
  onTextChanged(h: (n: Notifications["text.changed"]) => void): () => void {
    this.textHandlers.add(h);
    return () => this.textHandlers.delete(h);
  }

  /** `kisui update` への答え（update.result）を今の接続で送る。つながっていなければ何もしない（serve は時間切れで断る）。 */
  reportUpdate(id: string, outcome: UpdateReport): void {
    this.conn?.client.notify("update.result", { ...outcome, id });
  }

  /** `kisui pane open` への答え（pane.opened）を今の接続で送る。つながっていなければ何もしない（serve は時間切れで断る）。 */
  reportPaneOpened(id: string, report: PaneOpenReport): void {
    this.conn?.client.notify("pane.opened", { ...report, id });
  }

  /**
   * 別のマシンのペインから中継した頼み（`kisui pane … --machine`。#344）を、このマシンの serve に pane.run で送る。
   * from は頼んだペイン（serve は、from が作ったペインと、その先にだけ届かせる。無ければどのペインにも届かない）。
   * つながっていない・古い serve（pane.run を知らない）なら投げる。
   */
  async runPane(rq: PaneRunRequest, from?: PaneOrigin): Promise<PaneRunReply> {
    const conn = this.conn;
    if (!conn)
      throw new Error(T("err.session.notConnected", { machine: this.target }));
    if (!hasCapability(conn.hello, "pane.run"))
      throw new Error(T("err.session.tooOld", { machine: this.target }));
    return conn.client.request("pane.run", from ? { ...rq, from } : rq);
  }

  /**
   * このマシンのターミナルのタブそれぞれが入っている、Window のワークスペースの id と名前を、今の接続の serve に知らせる（gws.set。#502）。
   * つながっていない・古い serve（gws.set を知らない）なら何もしない（`kisui pane list` にワークスペースが出ないだけ）。
   * 同じ接続に、前と同じ中身は送らない（つなぎ直したら送り直す）。
   * 送れなかったら忘れるだけで、ここからは送り直さない。次に呼ばれたとき（ワークスペースの記録・タブの一覧・つながりのどれかが
   * 変わったとき）に送り直すので、それまで serve は前の対応を出す。要求に時間切れは無いので、接続が生きたまま落ちるのは serve が
   * 断ったとき（引き継がれたあとの not_owner・形の違い）だけで、同じ中身をすぐ送り直しても同じく断られる。接続が切れて落ちたときは、
   * つなぎ直しで送り直す。
   */
  syncGws(tabs: GwsTab[]): void {
    const conn = this.conn;
    if (!conn || !hasCapability(conn.hello, "gws.set")) return;
    const body = JSON.stringify(tabs);
    if (this.gwsSent?.conn === conn && this.gwsSent.body === body) return;
    const sent = { conn, body };
    this.gwsSent = sent;
    conn.client.request("gws.set", { tabs }).catch(() => {
      if (this.gwsSent === sent) this.gwsSent = undefined;
    });
  }

  /** `kisui pane … --machine` への答え（pane.relayed）を今の接続で送る。つながっていなければ何もしない（serve は時間切れで断る）。 */
  reportPaneRelayed(id: string, reply: PaneRunReply): void {
    this.conn?.client.notify("pane.relayed", { id, reply });
  }

  /** `kisui arecord` の録音 id の、今の接続への口（MicLink）。 */
  micLink(id: string): MicLink {
    const conn = this.conn;
    const alive = () => conn !== undefined && this.conn === conn;
    const notify = <M extends "mic.started" | "mic.data" | "mic.stopped">(
      method: M,
      params: GuiNotifications[M],
    ) => {
      if (alive()) conn?.client.notify(method, params);
    };
    return {
      started: (error) =>
        notify("mic.started", error === undefined ? { id } : { id, error }),
      send: (data) => notify("mic.data", { id, data }),
      stopped: () => notify("mic.stopped", { id }),
      alive,
      onGone: (h) => {
        if (!alive() || conn === undefined) {
          h();
          return () => {};
        }
        return conn.client.onClose(() => h());
      },
    };
  }

  /** window.run への答え（window.ran）を今の接続で送る。つながっていなければ何もしない（serve は時間切れで断る）。 */
  reportWindowRan(id: string, report: WindowRunReport): void {
    this.conn?.client.notify("window.ran", { ...report, id });
  }

  /** `kisui db propose` への答え（db.proposed）を今の接続で送る。つながっていなければ何もしない（serve は時間切れで断る）。 */
  reportDbProposed(id: string, report: DbProposeReport): void {
    this.conn?.client.notify("db.proposed", { ...report, id });
  }

  /** tree.changed（開いているフォルダの中身が変わった）。つなぎ直しても外れない。 */
  onTreeChanged(h: (n: Notifications["tree.changed"]) => void): () => void {
    this.treeHandlers.add(h);
    return () => this.treeHandlers.delete(h);
  }
  /** git.changed（git の印が変わった）。つなぎ直しても外れない。 */
  onGitChanged(h: (n: Notifications["git.changed"]) => void): () => void {
    this.gitHandlers.add(h);
    return () => this.gitHandlers.delete(h);
  }

  /** term.output・term.exit・term.title（F1）。つなぎ直しても外れない。 */
  onTerm(h: (e: TermEvent) => void): () => void {
    this.termHandlers.add(h);
    return () => this.termHandlers.delete(h);
  }
  /** term.ack を今の接続で送る（F1）。つながっていなければ何もしない（つなぎ直したら term.attach で取り直す）。 */
  ackTerm(termId: string, seq: number): void {
    this.conn?.client.notify("term.ack", { termId, seq });
  }

  /** app.message・app.exit（App のペイン）。つなぎ直しても外れない。 */
  onApp(h: (e: AppEvent) => void): () => void {
    this.appHandlers.add(h);
    return () => this.appHandlers.delete(h);
  }
  /** app.ack・app.leave を今の接続で送る。つながっていなければ何もしない（つなぎ直したら app.open でつなぎ直す）。 */
  notifyApp<M extends "app.ack" | "app.leave">(
    method: M,
    params: GuiNotifications[M],
  ): void {
    this.conn?.client.notify(method, params);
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
   * 返事の前に切れた・時間切れのときは投げる（handover を見る）。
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
    const failed = await this.handover(conn, attach);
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
   * server.handover を頼む。切り替わったら undefined、kisui serve が断ったら（古い serve は動き続ける）その理由。
   * 返事の前に接続が切れた・時間切れのときは、切り替わったかは分からないので、switching を外して投げる
   * （普通のつなぎ直しに任せる）。
   */
  private async handover(
    conn: Connection,
    attach: AttachInfo,
  ): Promise<string | undefined> {
    let to: ReturnType<typeof setTimeout> | undefined;
    const timeout = new Promise<never>((_, rej) => {
      to = setTimeout(
        () => rej(new Error("server.handover timed out")),
        this.opts.handoverTimeoutMs,
      );
    });
    try {
      await Promise.race([
        conn.client.request("server.handover", {
          executable: attach.executable,
          ...(attach.env ? { env: attach.env } : {}),
        }),
        timeout,
      ]);
      return undefined;
    } catch (e) {
      if (e instanceof RpcError) return e.message;
      this.switching = false;
      conn.client.close(e instanceof Error ? e.message : String(e));
      throw e;
    } finally {
      clearTimeout(to);
    }
  }

  /**
   * つながった接続を受け取る。ワークスペースの一覧は hello と workspace.list から取り直す。
   * handoverError は、新しい版への切り替えが断られて古い serve のまま使うときの理由。
   */
  private async adopt(
    conn: Connection,
    gen: number,
    handoverError?: string,
  ): Promise<void> {
    this.conn = conn;
    this._focusKnown = false;
    this._workspaces = conn.hello.workspaces;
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
      conn.client.on("workspace.changed", (c) => {
        this._workspaces = applyWorkspaceChange(this._workspaces, c);
        if (c.removed?.length)
          this.removedIds = [...this.removedIds, ...c.removed].slice(-64);
        this.emitWorkspaces();
        if (this._focus !== null && c.removed?.includes(this._focus))
          this.setFocus(null);
      }),
      conn.client.on("tree.changed", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        for (const h of [...this.treeHandlers]) h(n);
      }),
      conn.client.on("git.changed", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        for (const h of [...this.gitHandlers]) h(n);
      }),
      conn.client.on("pane.show", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.workspaceId !== "string") return;
        const ev: PaneEvent | undefined =
          typeof n.termId === "string"
            ? { kind: "show", workspaceId: n.workspaceId, termId: n.termId }
            : typeof n.extraId === "string"
              ? {
                  kind: "show-extra",
                  workspaceId: n.workspaceId,
                  extraId: n.extraId,
                }
              : undefined;
        if (!ev) return;
        for (const h of [...this.paneHandlers]) h(ev);
      }),
      conn.client.on("pane.hide", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.workspaceId !== "string") return;
        const ev: PaneEvent =
          typeof n.termId === "string"
            ? { kind: "hide", workspaceId: n.workspaceId, termId: n.termId }
            : { kind: "hide", workspaceId: n.workspaceId };
        for (const h of [...this.paneHandlers]) h(ev);
      }),
      conn.client.on("browser.open", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.workspaceId !== "string" || typeof n.url !== "string")
          return;
        for (const h of [...this.paneHandlers])
          h({ kind: "open-url", workspaceId: n.workspaceId, url: n.url });
      }),
      conn.client.on("explorer.focus", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.workspaceId !== "string") return;
        for (const h of [...this.paneHandlers])
          h(
            n.start === true
              ? { kind: "explorer", workspaceId: n.workspaceId, start: true }
              : { kind: "explorer", workspaceId: n.workspaceId },
          );
      }),
      conn.client.on("mic.start", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (
          typeof n?.id !== "string" ||
          typeof n.pane !== "string" ||
          typeof n.workspaceId !== "string"
        )
          return;
        const program = typeof n.program === "string" ? n.program : "";
        for (const h of [...this.paneHandlers])
          h({
            kind: "mic-start",
            id: n.id,
            pane: n.pane,
            workspaceId: n.workspaceId,
            program,
          });
      }),
      conn.client.on("mic.stop", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.id !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "mic-stop", id: n.id });
      }),
      conn.client.on("update.check", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.id !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "update-check", id: n.id });
      }),
      conn.client.on("pane.open", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        const ev = parsePaneOpen(n);
        if (!ev) return;
        for (const h of [...this.paneHandlers]) h({ kind: "open-tab", ...ev });
      }),
      conn.client.on("pane.relay", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        const ev = parsePaneRelay(n);
        if (!ev) return;
        for (const h of [...this.paneHandlers]) h({ kind: "relay", ...ev });
      }),
      conn.client.on("pane.relayCancel", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.id !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "relay-cancel", id: n.id });
      }),
      conn.client.on("window.run", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        const ev = parseWindowRun(n);
        if (!ev) return;
        for (const h of [...this.paneHandlers])
          h({ kind: "window-run", ...ev });
      }),
      conn.client.on("window.runCancel", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.id !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "window-run-cancel", id: n.id });
      }),
      conn.client.on("db.propose", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        const ev = parseDbPropose(n);
        if (!ev) return;
        for (const h of [...this.paneHandlers])
          h({ kind: "db-propose", ...ev });
      }),
      conn.client.on("db.proposeCancel", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.id !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "db-propose-cancel", id: n.id });
      }),
      conn.client.on("changes.focus", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.workspaceId !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "changes", workspaceId: n.workspaceId });
      }),
      conn.client.on("toast.copied", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.workspaceId !== "string") return;
        for (const h of [...this.paneHandlers])
          h({ kind: "copied", workspaceId: n.workspaceId });
      }),
      conn.client.on("proxy.flow", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        if (typeof n?.scope !== "string" || typeof n.flow?.id !== "number")
          return;
        for (const h of [...this.proxyHandlers]) h(n);
      }),
      conn.client.on("text.changed", (n) => {
        if (gen !== this.generation || this.conn !== conn) return;
        for (const h of [...this.textHandlers]) h(n);
      }),
      ...(["app.message", "app.exit"] as const).map((method) =>
        conn.client.on(method, (params) => {
          if (gen !== this.generation || this.conn !== conn) return;
          const e = { method, params } as AppEvent;
          for (const h of [...this.appHandlers]) h(e);
        }),
      ),
      ...(["term.output", "term.exit", "term.title"] as const).map((method) =>
        conn.client.on(method, (params) => {
          if (gen !== this.generation || this.conn !== conn) return;
          const e = { method, params } as TermEvent;
          for (const h of [...this.termHandlers]) h(e);
        }),
      ),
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

    this.setState(
      handoverError === undefined
        ? { kind: "connected", hello: conn.hello }
        : { kind: "connected", hello: conn.hello, handoverError },
    );
    this.emitWorkspaces();
    // hello にはフォーカスが無いので、workspace.list で尋ねる
    void this.fetchFocus(conn, gen);
  }

  private setFocus(id: WorkspaceId | null): void {
    if (this._focus === id) return;
    this._focus = id;
    this.emitFocus();
  }

  private emitFocus(): void {
    for (const h of [...this.focusHandlers]) h(this._focus);
  }

  private async fetchFocus(conn: Connection, gen: number): Promise<void> {
    try {
      const r = await conn.client.request("workspace.list", {});
      if (gen !== this.generation || this.conn !== conn) return;
      this._workspaces = r.workspaces;
      this.emitWorkspaces();
      this._focusKnown = true;
      this._focus = r.focus;
      this.emitFocus();
    } catch (e) {
      // 切れたなら onClose が見る。フォーカスが分からないだけで、帯は出せる
      // 尋ね終えたことにして、ほかのマシンの行に入れるようにする（フォーカスは分からないまま）
      if (gen === this.generation && this.conn === conn) {
        this._focusKnown = true;
        this.emitFocus();
      }
      this.opts.onDiscard?.(
        `workspace.list failed: ${e instanceof Error ? e.message : String(e)}`,
        "",
      );
    }
  }

  private emitWorkspaces(): void {
    for (const h of [...this.workspaceHandlers]) h(this._workspaces);
  }
}

/** workspace.changed を一覧に当てる。 */
export function applyWorkspaceChange(
  workspaces: HelloResult["workspaces"],
  change: Notifications["workspace.changed"],
): HelloResult["workspaces"] {
  const ws = new Map(workspaces.map((w) => [w.id, w]));
  for (const w of change.added ?? []) ws.set(w.id, w);
  for (const w of change.updated ?? []) ws.set(w.id, w);
  for (const id of change.removed ?? []) ws.delete(id);
  return [...ws.values()];
}

/**
 * 動いている kisui serve を、新しい版に切り替えさせるか。kisui attach は GUI と同じ版の kisui（ローカルは
 * 同梱のもの、リモートは GUI の版のキャッシュ）なので、attach が名乗った版（attach.info）と serve の版
 * （hello の shj）を比べる。同じ形（version・commit）どうしなので、同じリリースの GUI と kisui は「同じ」に、
 * nightly どうし（version は X.Y.Z だけ）は commit で見分けられる。serve が server.handover を持たない
 * （#7 より前）か、attach が名乗らなかったときは切り替えない。
 */
export function needsHandover(
  conn: Pick<Connection, "hello" | "attach">,
): boolean {
  const a = conn.attach;
  if (!a || !hasCapability(conn.hello, "server.handover")) return false;
  const s = conn.hello.shj;
  return a.version !== s.version || a.commit !== s.commit;
}

/** db.propose の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parseDbPropose(n: unknown): DbProposeRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  if (
    typeof p.id !== "string" ||
    typeof p.connection !== "string" ||
    typeof p.sql !== "string" ||
    (p.variant !== undefined && typeof p.variant !== "string")
  )
    return undefined;
  return {
    id: p.id,
    connection: p.connection,
    sql: p.sql,
    ...(p.variant ? { variant: p.variant } : {}),
  };
}

/**
 * pane.open・pane.relay の ancestry（作るタブのペインに持たせる系譜）を読む。形の合う項目だけを残す。
 * 無い・1 つも残らなければ、何も付けない（そのタブは、どのペインからも届かない）。
 */
function ancestryOf(v: unknown): { ancestry?: PaneOrigin[] } {
  if (!Array.isArray(v)) return {};
  const list: PaneOrigin[] = [];
  for (const x of v) {
    if (typeof x !== "object" || x === null) continue;
    const { server, pane } = x as { server?: unknown; pane?: unknown };
    if (typeof pane !== "string" || pane === "") continue;
    list.push(
      typeof server === "string" && server !== "" ? { server, pane } : { pane },
    );
  }
  return list.length > 0 ? { ancestry: list } : {};
}

/** window.run の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parseWindowRun(n: unknown): WindowRunRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  if (
    typeof p.id !== "string" ||
    typeof p.command !== "string" ||
    typeof p.args !== "object" ||
    p.args === null ||
    Array.isArray(p.args)
  )
    return undefined;
  return {
    id: p.id,
    pane: typeof p.pane === "string" ? p.pane : "",
    tab: typeof p.tab === "string" ? p.tab : "",
    command: p.command,
    args: p.args as Record<string, unknown>,
  };
}

/** pane.open の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parsePaneOpen(n: unknown): PaneOpenRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  const strings = (v: unknown): v is string[] =>
    Array.isArray(v) && v.every((x) => typeof x === "string");
  if (
    typeof p.id !== "string" ||
    typeof p.workspace !== "string" ||
    typeof p.name !== "string" ||
    typeof p.dir !== "string" ||
    (p.new !== undefined && typeof p.new !== "boolean") ||
    (p.argv !== undefined && !strings(p.argv)) ||
    (p.env !== undefined && !strings(p.env))
  )
    return undefined;
  return {
    id: p.id,
    workspace: p.workspace,
    name: p.name,
    dir: p.dir,
    ...(p.new === true ? { new: true } : {}),
    ...(p.argv !== undefined ? { argv: p.argv as string[] } : {}),
    ...(p.env !== undefined ? { env: p.env as string[] } : {}),
    ...ancestryOf(p.ancestry),
  };
}

/**
 * PaneRunRequest の cmd 以外の項目と、その型の確かめ方。pane.relay の確かめと写しは、この表だけから行う
 * （serve の panecmd.Request に項目を足したら、ここと PaneRunRequest に足す）。
 */
const PANE_RUN_FIELDS: {
  [K in Exclude<keyof PaneRunRequest, "cmd">]-?: (v: unknown) => boolean;
} = {
  to: (v) => typeof v === "string",
  text: (v) => typeof v === "string",
  keys: (v) => Array.isArray(v) && v.every((x) => typeof x === "string"),
  lines: (v) => typeof v === "number",
  workspace: (v) => typeof v === "string",
  new: (v) => typeof v === "boolean",
  name: (v) => typeof v === "string",
  cwd: (v) => typeof v === "string",
  argv: (v) => Array.isArray(v) && v.every((x) => typeof x === "string"),
};

/** pane.relay の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parsePaneRelay(n: unknown): PaneRelayRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  if (typeof p.id !== "string" || typeof p.machine !== "string")
    return undefined;
  const r = p.request;
  if (typeof r !== "object" || r === null) return undefined;
  const q = r as Record<string, unknown>;
  if (typeof q.cmd !== "string") return undefined;
  const request: Record<string, unknown> = { cmd: q.cmd };
  for (const [k, ok] of Object.entries(PANE_RUN_FIELDS)) {
    if (q[k] === undefined) continue;
    if (!ok(q[k])) return undefined;
    request[k] = q[k];
  }
  return {
    id: p.id,
    machine: p.machine,
    request: request as unknown as PaneRunRequest,
    ...(typeof p.pane === "string" && p.pane !== "" ? { pane: p.pane } : {}),
    ...ancestryOf(p.ancestry),
  };
}

/** 引き継がれたあとの古い接続が要求したときのエラー（not_owner）か。 */
export function isNotOwner(e: unknown): boolean {
  return e instanceof RpcError && e.code === ErrorCode.NotOwner;
}

/**
 * session.ping を intervalMs ごとに送る。timeoutMs 経っても返事が無い（またはエラー）なら
 * 切れたとみなして client を閉じる（閉じる前に onError に理由を渡す）。止める関数を返す。
 */
export function startPing(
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

/**
 * シェルを付けた要求の返事。kisui serve がシェルを断った（そのマシンで実行できるファイルでない。invalid_params の data.reason が "shell"）
 * ときは、設定の直し方を添えた文にして投げ直す。
 */
async function shellChecked<R>(reply: Promise<R>): Promise<R> {
  try {
    return await reply;
  } catch (e) {
    if (e instanceof RpcError && e.code === ErrorCode.InvalidParams) {
      const d = e.data as { reason?: unknown; shell?: unknown } | undefined;
      if (d?.reason === "shell")
        throw new Error(T("err.term.shell", { shell: String(d.shell ?? "") }));
    }
    throw e;
  }
}
