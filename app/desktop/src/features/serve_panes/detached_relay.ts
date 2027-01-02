// Detached Window（タブを 1 つ表示する別の Window。docs/glossary.md）に置いた Terminal tab の中継（#609）。
// 設計は docs/design/ の、Detached Window の文書の「Terminal tab を移す」。
//
// kisui serve への接続は Main Window の画面が持ったまま（kisui serve が受け付ける GUI は 1 つだけで、term.ack による流量の
// 調整も受け手が 1 つである前提）。Detached Window の画面は、native 側（native/src/detached_term.rs）を通して、Main Window の画面に
// 中継してもらう。画面どうしは直に知らせを送り合わない。
//
//   Detached Window の画面（DetachedTermClient。detached_relay-client.ts）──▶ native 側（確かめる）──▶ Main Window の画面（TermRelay）──▶ kisui serve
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
// ここにあるのは、画面どうしの取り決めと、Main Window の画面の側。DOM も Tauri も使わない。native 側とのやりとりは受け口
// （DetachedTermOs・TermRelayOs）で受け取り、本物は infrastructure/tauri/detached_term.ts にある。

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
import type { AppEvent, TermEvent } from "../sessions/session.ts";
import type { AppMethod, AppSession } from "../apps/link.ts";
import type { TermLayout } from "./group.ts";
import type { TermMethod } from "./program.ts";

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

/** 失敗を、返事に載せる形にする。 */
export function errorObject(e: unknown): ErrorObject {
  if (e instanceof RpcError)
    return { code: e.code, message: e.reason, data: e.data };
  return {
    code: ErrorCode.InternalError,
    message: e instanceof Error ? e.message : String(e),
  };
}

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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { readFileSync } = await import("node:fs");
  const { settle } = await import("../../../tests/support/term_port.ts");

  const workspace = (id: string, terms: string[], more = {}): Workspace => ({
    id,
    folder: "/w",
    kind: "cwd",
    name: id,
    terms,
    ...more,
  });
  const output = (termId: string, seq = 1) =>
    ({
      method: "term.output",
      params: { termId, seq, data: "YQ==" },
    }) as const;
  /** Window d1 が持つタブ。 */
  const W1 = { machine: "m1", workspace: "w1" };
  const hello = (client = "c1"): FromDetached => ({ kind: "hello", client });
  const ask = (
    id: number,
    method: RelayMethod,
    params: object = {},
  ): FromDetached => ({ kind: "request", id, method, params });
  const reply = (id: number, r: object, client = "c1") => ({
    kind: "reply",
    id,
    client,
    ...r,
  });
  const state = (terms: string[], more = {}) => ({
    kind: "state",
    workspace: { id: "w1", terms, ...more },
    connected: true,
  });
  const NO_TAB = { kind: "state", workspace: null, connected: false };

  /** マシン m1 のタブ w1（t1・t2）と w2（t9）があり、w1 を Window d1 に移した Main Window の側。 */
  function setup() {
    const calls: unknown[][] = [];
    /** kisui serve の返事。Error を返すと断る */
    const handlers: Record<string, () => unknown> = {};
    const answer = async (method: string, params: unknown) => {
      calls.push([method, params]);
      const r = await handlers[method]?.();
      if (r instanceof Error) throw r;
      return r ?? {};
    };
    const session: RelaySession & { state: { kind: string } } = {
      state: { kind: "connected" },
      request: answer,
      ackTerm: (termId, seq) => void calls.push(["ack", termId, seq]),
    };
    const sessions: Record<string, RelaySession | undefined> = { m1: session };
    const list: Record<string, Workspace[]> = {
      m1: [workspace("w1", ["t1", "t2"]), workspace("w2", ["t9"])],
    };
    /** Window に渡したもの */
    const sent: ToDetached[] = [];
    const released: string[] = [];
    let changes = 0;
    const relay = new TermRelay({
      os: {
        async deliver(label, tab, messages) {
          expect([label, tab]).toStrictEqual(["d1", W1]);
          sent.push(...messages);
        },
        release: async ({ workspace }) => void released.push(workspace),
      },
      session: (m) => sessions[m],
      appSession: () => ({
        request: answer as never,
        notifyApp: (method, params) => void calls.push([method, params]),
      }),
      workspaces: (m) => list[m],
      onChange: () => changes++,
    });
    const move = (label: string | null, tab = W1) =>
      relay.moved({ ...tab, label });
    move("d1");
    return {
      relay,
      calls,
      handlers,
      session,
      sessions,
      list,
      released,
      move,
      changes: () => changes,
      /** Window d1 の画面から届いたもの */
      from: (...m: FromDetached[]) => relay.fromDetached("d1", W1, m),
      /** 前に見たあとに、Window に渡したもの */
      async sent() {
        await settle();
        return sent.splice(0);
      },
    };
  }

  describe("TermRelay", () => {
    it("Window の画面が動き出したら、タブの状態を渡す。ペインの並びを決める部分だけで、動き出す前は何も渡さず、要求にも答えない", async () => {
      const t = setup();
      expect(t.relay.holder("m1", "w1")).toBe("d1");
      expect(t.relay.holder("m1", "w2")).toBeUndefined();
      expect(t.changes()).toBe(1);
      const more = {
        titles: { t1: "a" },
        places: { t2: { target: "t1", dir: "down" } },
        focused: "t2",
      };
      t.list.m1 = [workspace("w1", ["t1", "t2"], { branch: "main", ...more })];
      t.relay.listChanged("m1");
      t.relay.termEvent("m1", output("t1"));
      t.from(ask(1, "term.list"));
      expect(await t.sent()).toStrictEqual([]);
      expect(t.calls).toStrictEqual([]);
      t.from(hello());
      expect(await t.sent()).toStrictEqual([state(["t1", "t2"], more)]);
    });

    it("そのタブのターミナルと App の知らせだけを、届いた順に渡す。ほかのタブ・ほかのマシンのものは渡さない", async () => {
      const t = setup();
      t.from(hello());
      await t.sent();
      const exit = (workspaceId: string) =>
        ({
          method: "app.exit",
          params: { workspaceId, id: "x1", code: 0, error: "" },
        }) as const;
      for (const [machine, e] of [
        ["m1", output("t1")],
        ["m1", output("t9")],
        ["m2", output("t1")],
        ["m1", output("t2")],
      ] as const)
        t.relay.termEvent(machine, e);
      for (const ws of ["w1", "w2"]) t.relay.appEvent("m1", exit(ws));
      expect(await t.sent()).toStrictEqual([
        { kind: "event", ...output("t1") },
        { kind: "event", ...output("t2") },
        { kind: "app", ...exit("w1") },
      ]);
    });

    it("一覧が変わったら状態を渡し直す。ペインに関わらない変化では渡し直さない。閉じたターミナルの出力は、もう渡さない", async () => {
      const t = setup();
      t.from(hello());
      await t.sent();
      t.list.m1 = [
        workspace("w1", ["t1", "t2"], { branch: "next" }),
        workspace("w2", ["t9", "t10"]),
      ];
      t.relay.listChanged("m1");
      expect(await t.sent()).toStrictEqual([]);
      t.list.m1 = [workspace("w1", ["t2"])];
      t.relay.listChanged("m1");
      t.relay.termEvent("m1", output("t1"));
      expect(await t.sent()).toStrictEqual([state(["t2"])]);
    });

    it("要求と、書き終えた・受け取った知らせを、届いた順に kisui serve へ送る。返事は同じ id で、失敗は理由のコードごと返す", async () => {
      const t = setup();
      const error = { code: ErrorCode.NotFound, message: "no such terminal" };
      t.handlers["term.resize"] = () => new RpcError(error);
      const at = { workspaceId: "w1", id: "x1" };
      const input = { termId: "t1", data: "YQ==" };
      const send = { ...at, messages: ["a"] };
      t.from(
        hello(),
        ask(7, "term.input", input),
        { kind: "ack", termId: "t1", seq: 42 },
        ask(8, "term.resize"),
        ask(9, "app.send", send),
        { kind: "app", method: "app.ack", params: { ...at, seq: 5 } },
      );
      expect(t.calls).toStrictEqual([
        ["term.input", input],
        ["ack", "t1", 42],
        ["term.resize", {}],
        ["app.send", send],
        ["app.ack", { ...at, seq: 5 }],
      ]);
      const replies = (await t.sent()).slice(1);
      expect(replies).toStrictEqual(
        expect.arrayContaining([
          reply(7, { result: {} }),
          reply(8, { error: { ...error, data: undefined } }),
          reply(9, { result: {} }),
        ]),
      );
      expect(replies.length).toBe(3);
    });

    it("term.list の返事は、そのタブのターミナルだけにする", async () => {
      const t = setup();
      const term = (termId: string, workspaceId: string) => ({
        termId,
        workspaceId,
      });
      const ours = term("t1", "w1");
      t.handlers["term.list"] = () => ({ terms: [ours, term("t9", "w2")] });
      t.from(hello(), ask(1, "term.list"));
      expect((await t.sent())[1]).toStrictEqual(
        reply(1, { result: { terms: [ours] } }),
      );
    });

    it("term.create で足したターミナルは、返事より先に知らせ、一覧が届く前でも出力を渡す", async () => {
      const t = setup();
      const result = { termId: "t3", pid: 3, cwd: "/w" };
      t.handlers["term.create"] = () => result;
      t.from(hello(), ask(1, "term.create"));
      expect((await t.sent()).slice(1)).toStrictEqual([
        { kind: "pane", id: "t3" },
        reply(1, { result }),
      ]);
      t.relay.termEvent("m1", output("t3"));
      expect((await t.sent()).length).toBe(1);
    });

    it("返事を待つ間に、画面が読み込み直された・タブが Main Window に戻ったら、返事は渡さない", async () => {
      const t = setup();
      const answers: ((v: unknown) => void)[] = [];
      t.handlers["term.attach"] = () => new Promise((r) => answers.push(r));
      // 読み込み直した画面の要求の id は、また 1 から始まる
      t.from(hello("old"), ask(1, "term.attach"));
      t.from(hello("new"), ask(1, "term.attach"));
      t.from(ask(2, "term.attach"));
      await t.sent();
      answers[0]!({ seq: 111 });
      expect(await t.sent()).toStrictEqual([]);
      answers[1]!({ seq: 222 });
      expect(await t.sent()).toStrictEqual([
        reply(1, { result: { seq: 222 } }, "new"),
      ]);
      t.move(null);
      answers[2]!({ seq: 333 });
      expect(await t.sent()).toStrictEqual([]);
    });
  });

  describe("TermRelay：タブを持つ Window を閉じる", () => {
    it("タブが閉じたら（つながっている kisui serve の一覧から消えた）、Window から外す。外れた知らせで忘れる", async () => {
      const t = setup();
      t.from(hello());
      await t.sent();
      t.list.m1 = [];
      t.relay.listChanged("m1");
      expect(t.released).toStrictEqual(["w1"]);
      expect(await t.sent()).toStrictEqual([NO_TAB]);
      t.move(null);
      expect(t.relay.holder("m1", "w1")).toBeUndefined();
      expect(t.changes()).toBe(2);
      t.from(hello());
      t.relay.termEvent("m1", output("t1"));
      expect(await t.sent()).toStrictEqual([]);
    });

    it("切れている間は、一覧に無くても閉じず、要求は失敗として返す。つなぎ直したら、状態を渡し直して、画面の状態を取り直させる", async () => {
      const t = setup();
      t.session.state = { kind: "reconnecting" };
      t.handlers["term.input"] = () => new Error("not connected");
      const { m1 } = t.list;
      t.list.m1 = [];
      t.relay.listChanged("m1");
      t.from(hello(), ask(1, "term.input"));
      expect(t.released).toStrictEqual([]);
      const error = {
        code: ErrorCode.InternalError,
        message: "not connected",
      };
      expect(await t.sent()).toStrictEqual([NO_TAB, reply(1, { error })]);
      t.list.m1 = m1!;
      t.session.state = { kind: "connected" };
      t.relay.sessionChanged("m1");
      expect(await t.sent()).toStrictEqual([
        state(["t1", "t2"]),
        { kind: "connected" },
      ]);
    });

    it("接続を外したマシンのタブ・無いタブは、持たせた Window から外す", () => {
      const t = setup();
      t.move("d2", { machine: "m1", workspace: "nope" });
      t.move("d3", { machine: "m9", workspace: "w5" });
      expect(t.released).toStrictEqual(["nope", "w5"]);
      t.sessions.m1 = undefined;
      t.relay.sessionChanged("m1");
      expect(t.released).toStrictEqual(["nope", "w5", "w1", "nope"]);
    });
  });

  /**
   * 中継する要求の、項目の全部。true は native 側が通すもの、false は Detached Window の画面から送ってはいけないもの。
   * 要求か項目を protocol.ts に足すと、ここに書くまで型の検査（tsc）が落ちる。true にしたら、native 側の METHODS と
   * detached_term_methods.json にも足す。
   */
  const FIELDS: {
    [M in RelayMethod]: Record<keyof Requests[M]["params"], boolean>;
  } = {
    "term.attach": { termId: true },
    "term.close": { termId: true, keepRunning: true },
    // シェルは、Main Window の画面が設定から付ける
    "term.restart": { termId: true, shell: false },
    "term.resize": { termId: true, cols: true, rows: true },
    "term.input": { termId: true, data: true },
    "term.cd": { termId: true, path: true },
    "term.putFile": {
      termId: true,
      name: true,
      path: true,
      data: true,
      more: true,
    },
    "term.list": {},
    "term.create": {
      workspaceId: true,
      cols: true,
      rows: true,
      split: true,
      // シェルと環境変数は、Main Window の画面だけが付ける
      shell: false,
      env: false,
      // Workspace context のパスを開く・プロキシに通して始めるのは、Main Window だけの操作
      dir: false,
      proxy: false,
    },
    "pane.focus": { workspaceId: true, pane: true },
    "layout.resize": { workspaceId: true, pane: true, ratio: true },
    "layout.swap": { workspaceId: true, pane: true, other: true },
    "extra.close": { workspaceId: true, id: true, force: true },
    "media.read": { workspaceId: true, id: true, offset: true, length: true },
    // App の中の欄は、Main Window の画面だけが始める
    "app.open": { workspaceId: true, id: true, field: false },
    "app.send": { workspaceId: true, id: true, messages: true },
  };

  it("native 側は、画面が送る項目を全部通し、送ってはいけない項目は通さない", () => {
    // native 側が知らない項目を付けると、要求ごと断られ、画面は「もう無い」と受け取る（Cmd+W で閉じなくなった）
    const native: Record<string, string[]> = JSON.parse(
      readFileSync("app/desktop/native/src/detached_term_methods.json", "utf8"),
    );
    const sent = Object.entries(FIELDS).map(([m, keys]) => [
      m,
      Object.keys(keys)
        .filter((k) => (keys as Record<string, boolean>)[k])
        .sort(),
    ]);
    for (const keys of Object.values(native)) keys.sort();
    expect(native).toStrictEqual(Object.fromEntries(sent));
  });
}
