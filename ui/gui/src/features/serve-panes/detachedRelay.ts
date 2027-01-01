// Detached Window（タブを 1 つ表示する別の Window。docs/glossary.md）に置いた Terminal tab の中継（#609）。
// 設計は docs/design/ の、Detached Window の文書の「Terminal tab を移す」。
//
// kisui serve への接続は Main Window の画面が持ったまま（kisui serve が受け付ける GUI は 1 つだけで、term.ack による流量の
// 調整も受け手が 1 つである前提）。Detached Window の画面は、native 側（native/src/detached_term.rs）を通して、Main Window の画面に
// 中継してもらう。画面どうしは直に知らせを送り合わない。
//
//   Detached Window の画面（DetachedTermClient）──▶ native 側（確かめる）──▶ Main Window の画面（TermRelay）──▶ kisui serve
//   Detached Window の画面（DetachedTermClient）◀── native 側（確かめる）◀── Main Window の画面（TermRelay）◀── kisui serve
//
// - Detached Window の画面は、ターミナルの持ち物（TermGroup・PaneProgram）をそのまま使う。それらが kisui serve に頼む口（TermPort）を、
//   DetachedTermClient が中継で満たす。
// - 流量の調整は、端から端まで 1 本のまま：term.ack を送るのは、Detached Window の画面が出力を書き終えたときだけで、Main Window の
//   画面は自分では返さない（渡すだけ）。画面が遅れると kisui serve が送るのを待つので、中継の途中に溜まる出力は、
//   ターミナルごとに kisui serve の決めた量（256 KiB）まで。
// - 順を保つ：native 側への頼みは 1 つずつ送り、待っている間に溜まった分は、次の 1 回でまとめて送る（Batcher）。キーの入力も、
//   出力（seq の順に書く）も、入れ替わらない。
// - 中継するのは、そのタブのペインのものだけ（1 つの Window が、並べた Terminal tab を 2 つ以上持つことがある。#753）。使える要求と、ペインがそのタブのものかは、native 側が確かめる（画面の言い分は使わない）。
//   人に聞く Dialog になる知らせ（ssh の質問・ペインへの操作の確認など）は中継しないので、Main Window の画面だけが受ける。
//
// DOM も Tauri も使わない。native 側とのやりとりは受け口（DetachedTermOs・TermRelayOs）で受け取り、本物は
// infrastructure/tauri/detachedTerm.ts にある。

import { Batcher } from "../batcher.ts";
import {
  ErrorCode,
  RpcError,
  type ErrorObject,
} from "../../infrastructure/rpc/message.ts";
import type {
  GuiNotifications,
  Requests,
  TermId,
  Workspace,
} from "../../infrastructure/rpc/protocol.ts";
import type {
  AppEvent,
  AppMethod,
  TermEvent,
  TermMethod,
} from "../sessions/session.ts";
import type { AppSession } from "../apps/link.ts";
import type { TermLayout } from "./group.ts";
import type { TermPort } from "./program.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** 中継できる要求（native 側の detached_term.rs の METHODS と同じ）。 */
export type RelayMethod = TermMethod | "media.read" | AppMethod;

/** App のペインについて kisui serve に知らせること。 */
type AppNote = "app.ack" | "app.leave";

/** Detached Window の画面から、Main Window の画面へ。 */
export type FromDetached =
  /**
   * 画面が動き出した。タブの状態を送ってほしい。client は、この画面（読み込み 1 回分）を見分ける文字。Main Window の画面は、
   * 要求の返事に、頼んだ画面の client を付けて返す
   */
  | { kind: "hello"; client: string }
  /** kisui serve への要求。返事は、同じ id の reply で届く */
  | { kind: "request"; id: number; method: RelayMethod; params: unknown }
  /** term.ack（画面が seq までの出力を書き終えた） */
  | { kind: "ack"; termId: TermId; seq: number }
  /** app.ack・app.leave。app.send（request）と、送った順に届く */
  | { kind: "app"; method: AppNote; params: GuiNotifications[AppNote] };

/** Main Window の画面から、Detached Window の画面へ。 */
export type ToDetached =
  /**
   * タブの状態。workspace は kisui serve のワークスペースのうち、ペインの並びを決める部分（タブが無くなったら null）。
   * connected は、そのマシンにつながっているか。native 側は、ここのペインの一覧で、どのペインがタブのものかを覚え直す
   */
  | { kind: "state"; workspace: TermLayout | null; connected: boolean }
  /** タブに足したターミナル（term.create の返事で分かったもの）。状態より先に返事が届いても、そのターミナルにつなげるように送る */
  | { kind: "pane"; id: TermId }
  /**
   * 要求の返事。client は、頼んだ画面の client（hello で名乗ったもの）。画面は、自分のものでない返事を捨てる
   * （画面が読み込み直されると、要求の id はまた 1 から始まるので、id だけでは前の画面の要求の返事と見分けられない）
   */
  | { kind: "reply"; id: number; client: string; result: unknown }
  | { kind: "reply"; id: number; client: string; error: ErrorObject }
  /** ターミナルの通知（term.output・term.exit・term.title）。そのタブのターミナルのものだけ */
  | ({ kind: "event" } & TermEvent)
  /** App の通知（app.message・app.exit・app.again）。そのタブの App のものだけ */
  | ({ kind: "app" } & AppEvent)
  /** そのマシンにつなぎ直した。画面の状態を取り直す */
  | { kind: "connected" };

/** native 側が断ったもの（native 側の Refused）。index は渡した並びの中の位置。 */
export interface Refused {
  index: number;
  id: number | null;
  reason: string;
}

function errorObject(e: unknown): ErrorObject {
  if (e instanceof RpcError)
    return { code: e.code, message: e.reason, data: e.data };
  return {
    code: ErrorCode.InternalError,
    message: e instanceof Error ? e.message : String(e),
  };
}

// ---- Detached Window の画面の側 ----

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

// ---- Main Window の画面の側 ----

/** Terminal tab を持つ Window が替わった知らせ。label は、持っている Detached Window（Main Window に戻った・その Window が閉じたら null）。 */
export interface TermDetachedEvent extends RelayTab {
  label: string | null;
}

/** Terminal tab（マシンと、kisui serve のワークスペース）。 */
export interface RelayTab {
  machine: string;
  workspace: string;
}

/** Main Window の画面が、Detached Window に置いた Terminal tab の中継のために、外（Tauri の native 側）に頼むこと。 */
export interface TermRelayOs {
  /**
   * Window label の画面に、そこにある Terminal tab tab の状態・要求の返事・出力を渡す。native 側は、そのタブのペインのものだけを、
   * その Window の画面にだけ渡す。その Window がそのタブを持っていなければ失敗する。
   */
  deliver(label: string, tab: RelayTab, messages: ToDetached[]): Promise<void>;
  /** 無くなったタブ tab を、持っている Window から外す（並べたほかの中身が残っていなければ、native 側がその Window も閉じる）。 */
  release(tab: RelayTab): Promise<void>;
  /**
   * Detached Window の画面からの要求と term.ack。label は native 側が付けたもの（どの Window から来たか）で、タブは、その Window が
   * 持っていると native 側が確かめたもの。
   */
  onFromDetached(
    h: (e: RelayTab & { label: string; messages: FromDetached[] }) => void,
  ): Promise<Off>;
  /** Terminal tab を持つ Window が替わった。 */
  onTermDetached(h: (e: TermDetachedEvent) => void): Promise<Off>;
  /**
   * Terminal tab を持つ Detached Window（label）を、利用者が閉じようとした（Window の閉じるボタンなど）。native 側は Window を
   * まだ閉じていない。そのタブを閉じる（Detached Window を閉じると、タブも閉じる）。渡さなければ聞かない。
   */
  onCloseRequested?(h: (e: RelayTab & { label: string }) => void): Promise<Off>;
}

/** 中継が使う、接続（Session）の部分。 */
export interface RelaySession {
  request(
    method: Exclude<RelayMethod, AppMethod>,
    params: never,
  ): Promise<unknown>;
  ackTerm(termId: TermId, seq: number): void;
  readonly state: { kind: string };
}

/** 中継が使う、接続（Session）の部分のうち、App のペインのもの。 */
export type RelayAppSession = Pick<AppSession, "request" | "notifyApp">;

/** タブ（マシンと、kisui serve のワークスペース）を指すキー。 */
const tabKey = (machine: string, workspace: string): string =>
  JSON.stringify([machine, workspace]);

/** Detached Window に渡す、ワークスペースのうちペインの並びを決める部分（フォルダやブランチは渡さない）。 */
function layoutOf(w: Workspace): TermLayout {
  return {
    id: w.id,
    terms: w.terms,
    ...(w.extras ? { extras: w.extras } : {}),
    ...(w.layout ? { layout: w.layout } : {}),
    ...(w.titles ? { titles: w.titles } : {}),
    ...(w.places ? { places: w.places } : {}),
    ...(w.focused !== undefined ? { focused: w.focused } : {}),
  };
}

interface Entry {
  machine: string;
  workspace: string;
  label: string;
  out: Batcher<ToDetached>;
  /** 画面が動き出して、状態を頼んできたか（それまでは、状態も出力も送らない。画面は聞いていない） */
  ready: boolean;
  /**
   * 今の画面が hello で名乗った client。画面が読み込み直されると替わる。要求の返事には、頼んだ画面の client を付ける
   */
  client?: string;
  /** タブのターミナル（最後に送った状態と、term.create の返事で足した分）。出力を渡すかを決める */
  terms: Set<TermId>;
  /** 最後に送った状態（同じ状態を送り直さない） */
  sent?: string;
}

/**
 * Main Window の画面の側の中継。Detached Window にある Terminal tab ごとに、その画面からの要求を kisui serve に送り、返事と、
 * そのタブのターミナルの通知と、タブの状態を渡す。知らせの受け口（moved・fromDetached・termEvent・sessionChanged・
 * listChanged）は、呼ぶ側（createTermRelay）がつなぐ。
 */
export class TermRelay {
  private readonly os: Pick<TermRelayOs, "deliver" | "release">;
  private readonly session: (machine: string) => RelaySession | undefined;
  private readonly appSession: (machine: string) => RelayAppSession | undefined;
  private readonly list: (machine: string) => readonly Workspace[] | undefined;
  private readonly onChange: () => void;
  private readonly entries = new Map<string, Entry>();

  constructor(deps: {
    os: Pick<TermRelayOs, "deliver" | "release">;
    /** マシンの接続。つないでいないマシンは undefined */
    session: (machine: string) => RelaySession | undefined;
    /** App のペインのことを頼む、マシンの接続。渡さなければ、App のペインは中継しない */
    appSession?: (machine: string) => RelayAppSession | undefined;
    /** マシンのワークスペースの一覧。まだ分からなければ undefined */
    workspaces: (machine: string) => readonly Workspace[] | undefined;
    /** Detached Window にあるタブが増えた・減った */
    onChange?: () => void;
  }) {
    this.os = deps.os;
    this.session = deps.session;
    this.appSession = deps.appSession ?? (() => undefined);
    this.list = deps.workspaces;
    this.onChange = deps.onChange ?? (() => {});
  }

  /** タブ（マシンと、kisui serve のワークスペース）を今持っている Detached Window のラベル。Main Window にあれば undefined。 */
  holder(machine: string, workspace: string): string | undefined {
    return this.entries.get(tabKey(machine, workspace))?.label;
  }

  /** Terminal tab を持つ Window が替わった（native 側の知らせ）。 */
  moved(e: TermDetachedEvent): void {
    const key = tabKey(e.machine, e.workspace);
    if (e.label === null) {
      if (this.entries.delete(key)) this.onChange();
      return;
    }
    const label = e.label;
    const entry: Entry = {
      machine: e.machine,
      workspace: e.workspace,
      label,
      out: new Batcher<ToDetached>((batch) =>
        this.os.deliver(
          label,
          { machine: e.machine, workspace: e.workspace },
          batch,
        ),
      ),
      ready: false,
      terms: new Set(),
    };
    this.entries.set(key, entry);
    this.onChange();
    // 無いタブ（つないでいないマシン・もう閉じたワークスペース）を持たせた Window は、閉じる
    this.closeIfGone(entry);
  }

  /** Detached Window の画面からの要求と term.ack（native 側が、そのタブのペインのものだけを通したもの）。 */
  fromDetached(
    label: string,
    tab: RelayTab,
    messages: readonly FromDetached[],
  ): void {
    const entry = this.entries.get(tabKey(tab.machine, tab.workspace));
    // native 側の付けた Window が、ここの覚えているものと違えば（行き違い）、何もしない
    if (!entry || entry.label !== label) return;
    for (const m of messages) {
      switch (m.kind) {
        case "hello":
          entry.ready = true;
          entry.client = m.client;
          entry.sent = undefined;
          this.sendState(entry);
          break;
        case "request":
          this.request(entry, m.id, m.method, m.params);
          break;
        case "ack":
          this.session(entry.machine)?.ackTerm(m.termId, m.seq);
          break;
        case "app":
          this.appSession(entry.machine)?.notifyApp(m.method, m.params);
          break;
      }
    }
  }

  /** マシン machine の接続に届いた、ターミナルの通知。Detached Window にあるタブのターミナルのものなら、その Window に渡す。 */
  termEvent(machine: string, e: TermEvent): void {
    for (const entry of this.entries.values())
      if (
        entry.machine === machine &&
        entry.ready &&
        entry.terms.has(e.params.termId)
      )
        entry.out.push({ kind: "event", ...e });
  }

  /** マシン machine の接続に届いた、App の通知。Detached Window にあるタブの App のものなら、その Window に渡す。 */
  appEvent(machine: string, e: AppEvent): void {
    const entry = this.entries.get(tabKey(machine, e.params.workspaceId));
    if (entry?.ready) entry.out.push({ kind: "app", ...e });
  }

  /**
   * マシン machine の接続の状態が変わった（つながった・切れた・接続を外した）。つながったら、Detached Window の画面に
   * 画面の状態を取り直させる。接続を外したマシンのタブを持つ Window は閉じる。
   */
  sessionChanged(machine: string): void {
    for (const entry of [...this.entries.values()]) {
      if (entry.machine !== machine) continue;
      if (this.closeIfGone(entry)) continue;
      this.sendState(entry);
      if (entry.ready && this.session(machine)?.state.kind === "connected")
        entry.out.push({ kind: "connected" });
    }
  }

  /** マシン machine のワークスペースの一覧が変わった。タブの状態を渡し直す。閉じたタブを持つ Window は閉じる。 */
  listChanged(machine: string): void {
    for (const entry of [...this.entries.values()]) {
      if (entry.machine !== machine) continue;
      if (this.closeIfGone(entry)) continue;
      this.sendState(entry);
    }
  }

  private current(entry: Entry): boolean {
    return this.entries.get(tabKey(entry.machine, entry.workspace)) === entry;
  }

  private workspaceOf(entry: Entry): Workspace | undefined {
    return this.list(entry.machine)?.find((w) => w.id === entry.workspace);
  }

  /**
   * タブがもう無ければ（マシンの接続を外した・つながっている kisui serve の一覧にワークスペースが無い）、持っている Window から
   * 外して true。切れている間・一覧がまだ分からない間は、無いとは決めない（つなぎ直せば続けられる）。
   */
  private closeIfGone(entry: Entry): boolean {
    const s = this.session(entry.machine);
    const list = this.list(entry.machine);
    const gone =
      !s ||
      (s.state.kind === "connected" &&
        list !== undefined &&
        !list.some((w) => w.id === entry.workspace));
    if (!gone) return false;
    if (entry.ready) {
      entry.terms = new Set();
      entry.out.push({ kind: "state", workspace: null, connected: false });
    }
    // 外したことは、native 側の知らせ（moved の label が null）で届く。そこで忘れる
    const { machine, workspace } = entry;
    this.os.release({ machine, workspace }).catch(() => {});
    return true;
  }

  private sendState(entry: Entry): void {
    if (!entry.ready) return;
    const w = this.workspaceOf(entry);
    const state: ToDetached = {
      kind: "state",
      workspace: w ? layoutOf(w) : null,
      connected: this.session(entry.machine)?.state.kind === "connected",
    };
    const key = JSON.stringify(state);
    if (key === entry.sent) return;
    entry.sent = key;
    // 一覧がまだ分からない間（workspace が null）も、足したターミナルは残す
    if (w) entry.terms = new Set(w.terms);
    entry.out.push(state);
  }

  private request(
    entry: Entry,
    id: number,
    method: RelayMethod,
    params: unknown,
  ): void {
    // 頼んだ画面（hello で名乗った client）。hello の前の要求は、返す先が分からないので受けない
    const client = entry.client;
    if (client === undefined) return;
    const reply = (r: { result: unknown } | { error: ErrorObject }) => {
      // 返事を待つ間に、タブが Main Window に戻った・Window が閉じたら、渡す先はもう無い。画面が読み込み直されていたら
      // （別の client の hello が来た）、頼んだ画面はもう無い。ここを通ったあとに読み込み直された分（送る順番を待っている返事・
      // 新しい画面の hello が届く前の返事）は、返事に付けた client を見て、新しい画面が捨てる
      if (this.current(entry) && entry.client === client)
        entry.out.push({ kind: "reply", id, client, ...r });
    };
    const asked =
      method === "app.open" || method === "app.send"
        ? this.appSession(entry.machine)?.request(method, params as never)
        : this.session(entry.machine)?.request(method, params as never);
    if (!asked) {
      reply({ error: errorObject(new Error("not connected")) });
      return;
    }
    asked.then(
      (result) => {
        if (!this.current(entry)) return;
        if (method === "term.create") {
          // 足したターミナル。一覧（workspace.changed）より先に返事が届いても、画面がつなげるように、先に知らせる
          const termId = (result as Requests["term.create"]["result"]).termId;
          entry.terms.add(termId);
          entry.out.push({ kind: "pane", id: termId });
        }
        if (method === "term.list") {
          // そのマシンのターミナルの全部が返る。このタブのものだけにする
          const { terms } = result as Requests["term.list"]["result"];
          reply({
            result: {
              terms: terms.filter((t) => t.workspaceId === entry.workspace),
            },
          });
          return;
        }
        reply({ result });
      },
      (e) => reply({ error: errorObject(e) }),
    );
  }
}
