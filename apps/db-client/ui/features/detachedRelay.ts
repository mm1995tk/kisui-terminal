// Detached Window（タブを 1 つ表示する別の Window。docs/glossary.md）に置いた Database tab の中継（#611）。
// 設計は docs/design/ の、Detached Window の文書の「Database tab を移す」。
//
// kisui serve への接続も、Database tab の状態（書きかけの SQL・結果のタブ・実行中の印）も、Main Window の画面が持ったまま
// （kisui serve が受け付ける GUI は 1 つだけ。書きかけの SQL を webview の記録に書くのも Main Window の画面だけ）。
// Detached Window の画面は、Main Window の画面が渡す状態を描き、そこでした操作を、native 側（apps/db-client/native/src/detached_db.rs）を通して
// Main Window の画面に渡す。Main Window の画面は、それを Main Window の Database tab の画面でした操作と同じに行う。
// 画面どうしは直に知らせを送り合わない。
//
//   Detached Window の画面（DetachedDbClient）──操作──▶ native 側（確かめ、タブの id を付ける）──▶ Main Window の画面（DbRelay）──▶ kisui serve
//   Detached Window の画面（DetachedDbClient）◀──状態── native 側（宛先とタブを確かめる）◀── Main Window の画面（DbRelay）
//
// - 渡せる操作は、Database tab の画面でできることだけ（native 側の OPS と同じ）。kisui serve への要求そのものは渡さない。どの接続に
//   何を送るかは、Main Window の画面が、そのタブの記録から決める。
// - 人に聞く Dialog（パスワード・kisui db propose の上書き・権限を強める）は、Main Window に出す。
// - 書きかけの SQL：Detached Window の画面は、入力欄の字を自分で持ち、変わるたびに順番（seq）を付けて送る。Main Window の
//   画面は、受けた最後の seq を付けて SQL を返す。Detached Window の画面は、まだ届いていない自分の書いた分があれば
//   （返ってきた seq が、最後に送った seq より前なら）、返ってきた SQL を入力欄に入れない（打っている字が、古い字で戻らない）。
// - 画面が読み込み直されたあとに、前の画面宛ての状態を取り違えない：画面は hello で、自分（読み込み 1 回分）を見分ける文字
//   client を名乗り、Main Window の画面は、渡すものに、その client を付ける。Detached Window の画面は、自分の client でない
//   ものを捨てる。Main Window の画面は、今の client でない操作を捨てる。
//
// DOM も Tauri も Solid も使わない。native 側とのやりとりは受け口（DetachedDbOs・DbRelayOs）で受け取り、本物は
// apps/db-client/ui/infrastructure/detachedDb.ts にある。

import type {
  AppEnd,
  AppHandlers,
  AppPort,
} from "#desktop/features/apps/port.ts";
import { Batcher } from "#desktop/features/batcher.ts";
import type { DbRun, RunInto } from "./results.ts";
import type { PageStep } from "./paging.ts";
import type { DbResultView, DbStructureState } from "./structure.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面でした、Database tab の操作（native 側の detached_db.rs の OPS と同じ）。 */
export type DbOp =
  /** 入力欄の SQL が変わった。seq は、その画面が書いた順（1 から） */
  | { kind: "sql"; seq: number; sql: string }
  /** 入力欄の字 text のうち、from〜to（選んだ範囲。選んでいなければカーソルの位置）を実行する。結果は into の先 */
  | {
      kind: "run";
      text: string;
      from: number;
      to: number;
      into: Exclude<RunInto, "preview">;
    }
  | { kind: "page"; step: PageStep }
  | { kind: "sort"; column: number }
  | { kind: "cancel" }
  /** 結果のタブ（tab はその名前）の操作 */
  | { kind: "result"; tab: string }
  | { kind: "stepResult"; step: 1 | -1 }
  | { kind: "closeResult"; tab: string }
  | { kind: "keepResult"; tab: string }
  | { kind: "view"; view: DbResultView }
  /**
   * SQL の入力欄のエディタ（手元のマシンの kisui serve が動かす）を始める・終える・エディタに送る。field は、画面が付けた名前
   * （始めるたびに替わる）
   */
  | { kind: "fieldOpen"; field: string }
  | { kind: "fieldClose"; field: string }
  | { kind: "fieldSend"; field: string; messages: readonly unknown[] };

/** Detached Window の画面から、Main Window の画面へ。client は、その画面（読み込み 1 回分）を見分ける文字。 */
export type FromDetachedDb = ({ kind: "hello" } | DbOp) & { client: string };

/** Database tab の見出し。 */
export interface DbHead {
  /** 接続の名前（環境の変種があれば `接続 (変種)`） */
  connection: string;
  /** この接続で今強めている権限の字（#383） */
  elevated: readonly string[];
  /** 接続の種類（SQL の入力欄の色付けと補完の予約語に使う。#682）。サイドバーの木がまだスキーマを読んでいなければ無い */
  dialect?: "postgres" | "mysql" | undefined;
}

/** Main Window の画面から、Detached Window の画面へ。client は、宛先の画面の client（hello で名乗ったもの）。 */
export type ToDetachedDb =
  /** 入力欄の SQL。seq は、Main Window の画面が受けた、その画面の最後の sql の seq（まだ受けていなければ 0） */
  | { kind: "sql"; client: string; seq: number; sql: string }
  | ({ kind: "head"; client: string } & DbHead)
  /**
   * 結果のタブと実行中の印・出している結果のタブのテーブルの構造（無ければ null）。結果の中身（行）は、出している結果のタブの
   * ものだけ（runForDetached）
   */
  | {
      kind: "run";
      client: string;
      run: DbRun;
      structure: DbStructureState | null;
    }
  /** SQL の入力欄のエディタ field とのやりとり（AppHandlers の 4 つ） */
  | ({ kind: "field"; client: string; field: string } & FieldEvent);

type FieldEvent =
  | { event: "up" }
  | { event: "down" }
  | { event: "messages"; messages: readonly unknown[] }
  | { event: "exit"; end: AppEnd };

/** native 側が断ったもの（native 側の Refused）。index は渡した並びの中の位置。 */
export interface Refused {
  index: number;
  reason: string;
}

/**
 * Detached Window に渡す DbRun。出していない結果のタブの結果（行）とページは外す（見出しと失敗だけで描ける。行は大きいことが
 * あり、渡すたびに全部の結果のタブの行を送らない）。結果のタブを切り替えると、Main Window の画面が、そのタブの行を渡し直す。
 */
export function runForDetached(run: DbRun): DbRun {
  return {
    ...run,
    tabs: run.tabs.map((t) => {
      if (t.id === run.active) return t;
      const { result: _r, page: _p, ...rest } = t;
      return rest;
    }),
  };
}

// ---- Detached Window の画面の側 ----

/** Detached Window の画面が、自分の Window にある Database tab 1 つについて、外（Tauri の native 側）に頼むこと。 */
export interface DetachedDbOs {
  /**
   * 操作を、Main Window の画面に渡してもらう。native 側は、決まった形の操作だけを通し、断ったものを返す。この Window が
   * そのタブを持っていなければ失敗する。
   */
  send(messages: FromDetachedDb[]): Promise<Refused[]>;
  /** Main Window の画面が、この Window に渡したもの（届いた順）。 */
  onMessages(h: (messages: ToDetachedDb[]) => void): Promise<Off>;
  /**
   * この Window に Database tab が持たされた（native 側の知らせ）。画面が、タブを持たされる前に動き出していると、最初の hello は
   * native 側に断られるので、この知らせで頼み直す。渡さなければ聞かない。
   */
  onHeld?(h: () => void): Promise<Off>;
}

/**
 * Detached Window の画面の側の中継。start() のあと、入力欄の SQL（onSql）・見出し（onHead）・結果（onRun）が届く。
 * 操作は op()、入力欄の字の変化は setSql() で渡す。
 */
export class DetachedDbClient {
  private readonly os: DetachedDbOs;
  private readonly out: Batcher<FromDetachedDb>;
  private readonly sqlHandlers = new Set<(sql: string) => void>();
  private readonly headHandlers = new Set<(h: DbHead) => void>();
  private readonly runHandlers = new Set<
    (run: DbRun, structure: DbStructureState | undefined) => void
  >();
  private off?: Off;
  private disposed = false;
  /** start() で hello を送ったか。それまでは操作を渡さない（Main Window の画面が、この画面をまだ知らない） */
  private started = false;
  /** 最後に送った sql の seq */
  private seq = 0;
  /** この画面（読み込み 1 回分）を見分ける文字 */
  private readonly me: string;
  /** 動かしている、SQL の入力欄のエディタ */
  private field?: { name: string; handlers: AppHandlers };
  private fields = 0;

  constructor(
    os: DetachedDbOs,
    /** この画面を見分ける文字（テストで決めるためのもの。省くと作る） */
    client: string = `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`,
  ) {
    this.os = os;
    this.me = client;
    // 渡せなかった（この Window が Database tab を持っていない）ときは、何もしない（持たされたら hello からやり直す）
    this.out = new Batcher<FromDetachedDb>(async (batch) => {
      await os.send(batch);
    });
  }

  /** 聞き始めて、タブの状態を頼む。聞き始める前に届いた状態は受け取れないので、聞き始めたあとで頼む。 */
  async start(): Promise<void> {
    const off = await this.os.onMessages((messages) => {
      for (const m of messages) this.receive(m);
    });
    const offHeld = await this.os.onHeld?.(() => {
      if (!this.disposed && this.started) this.hello();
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
    this.hello();
  }

  dispose(): void {
    this.disposed = true;
    this.off?.();
    this.off = undefined;
  }

  /** 入力欄の字が sql になった（打った・貼った）。 */
  setSql(sql: string): void {
    if (this.disposed || !this.started) return;
    this.seq += 1;
    this.out.push({ kind: "sql", client: this.me, seq: this.seq, sql });
  }

  /** 操作を渡す（入力欄の字は setSql）。 */
  op(o: Exclude<DbOp, { kind: "sql" }>): void {
    if (this.disposed || !this.started) return;
    this.out.push({ ...o, client: this.me });
  }

  /** SQL の入力欄のエディタとやりとりする口。Main Window の画面が、kisui serve につなぐ。 */
  readonly fieldPort: AppPort = {
    start: (handlers) => {
      const name = `${++this.fields}`;
      this.field = { name, handlers };
      this.op({ kind: "fieldOpen", field: name });
      return () => {
        if (this.field?.name === name) this.field = undefined;
        this.op({ kind: "fieldClose", field: name });
      };
    },
    send: (messages) => {
      if (this.field)
        this.op({ kind: "fieldSend", field: this.field.name, messages });
    },
  };

  onSql(h: (sql: string) => void): Off {
    this.sqlHandlers.add(h);
    return () => this.sqlHandlers.delete(h);
  }

  onHead(h: (head: DbHead) => void): Off {
    this.headHandlers.add(h);
    return () => this.headHandlers.delete(h);
  }

  onRun(h: (run: DbRun, structure: DbStructureState | undefined) => void): Off {
    this.runHandlers.add(h);
    return () => this.runHandlers.delete(h);
  }

  private hello(): void {
    // 頼み直すと、Main Window の画面は受けた seq を 0 に戻す。こちらも合わせる（送った分は、届いていれば入力欄と同じ）
    this.seq = 0;
    this.out.push({ kind: "hello", client: this.me });
    // Main Window の画面は、前の欄のエディタを終えている。始め直す
    if (this.field) {
      this.field.handlers.onDown();
      this.out.push({
        kind: "fieldOpen",
        client: this.me,
        field: this.field.name,
      });
    }
  }

  private receive(m: ToDetachedDb): void {
    // 前の画面（読み込み直す前）宛てのものは捨てる
    if (m.client !== this.me) return;
    switch (m.kind) {
      case "sql":
        // 自分の書いた分が、まだ全部は届いていない。打っている字を、古い字で戻さない（届いたら、もう一度返ってくる）
        if (m.seq !== this.seq) return;
        for (const h of [...this.sqlHandlers]) h(m.sql);
        return;
      case "head": {
        const head: DbHead = {
          connection: m.connection,
          elevated: m.elevated,
          ...(m.dialect !== undefined ? { dialect: m.dialect } : {}),
        };
        for (const h of [...this.headHandlers]) h(head);
        return;
      }
      case "run":
        for (const h of [...this.runHandlers])
          h(m.run, m.structure ?? undefined);
        return;
      case "field": {
        if (m.field !== this.field?.name) return;
        const { handlers } = this.field;
        switch (m.event) {
          case "up":
            return handlers.onUp();
          case "down":
            return handlers.onDown();
          case "messages":
            return handlers.onMessages(m.messages);
          case "exit":
            this.field = undefined;
            return handlers.onExit(m.end);
        }
      }
    }
  }
}

// ---- Main Window の画面の側 ----

/** Database tab を持つ Window が替わった知らせ。label は、持っている Detached Window（Main Window に戻った・その Window が閉じたら null）。 */
export interface DbDetachedEvent {
  tab: string;
  label: string | null;
}

/** Main Window の画面が、Detached Window に置いた Database tab の中継のために、外（Tauri の native 側）に頼むこと。 */
export interface DbRelayOs {
  /**
   * Window label の画面に、そこにある Database tab tab の状態を渡す。native 側は、その Window がそのタブを今持っているときだけ、
   * その Window の画面にだけ渡す。持っていなければ失敗する。
   */
  deliver(label: string, tab: string, messages: ToDetachedDb[]): Promise<void>;
  /** 無くなったタブ tab を、持っている Window から外す（並べたほかの中身が残っていなければ、native 側がその Window も閉じる）。 */
  release(tab: string): Promise<void>;
  /** Main Window を前に出す（Detached Window にあるタブのために、人に聞く Dialog を出した）。 */
  focusMain(): Promise<void>;
  /** Detached Window label を前に出す（そのタブのために Main Window で聞いたことに、答え終えた）。 */
  focusWindow(label: string): Promise<void>;
  /** Detached Window の画面でした操作。label と tab は native 側が付けたもの（どの Window の、どのタブのものか）。 */
  onFromDetached(
    h: (e: { label: string; tab: string; messages: FromDetachedDb[] }) => void,
  ): Promise<Off>;
  /** Database tab を持つ Window が替わった。 */
  onDbDetached(h: (e: DbDetachedEvent) => void): Promise<Off>;
  /**
   * Database tab を持つ Detached Window（label）を、利用者が閉じようとした（Window の閉じるボタンなど）。native 側は Window を
   * まだ閉じていない。そのタブを閉じる（Detached Window を閉じると、タブも閉じる）。渡さなければ聞かない。
   */
  onCloseRequested?(
    h: (e: { tab: string; label: string }) => void,
  ): Promise<Off>;
}

/** 中継が使う、Main Window の画面の Database tab の持ち物（apps/db-client/ui/features/controller.ts）の部分。 */
export interface DbRelayTabs {
  /** タブ tab が記録にあるか */
  exists(tab: string): boolean;
  sql(tab: string): string;
  head(tab: string): DbHead;
  run(tab: string): DbRun;
  structure(tab: string): DbStructureState | undefined;
  /** SQL の入力欄のエディタとやりとりする口を作る */
  fieldPort(): AppPort;
  setDraft(tab: string, sql: string): void;
  runSelection(
    tab: string,
    text: string,
    from: number,
    to: number,
    into: RunInto,
  ): void;
  stepPage(tab: string, step: PageStep): void;
  sortBy(tab: string, column: number): void;
  cancel(tab: string): void;
  showResult(tab: string, result: string): void;
  stepResultTab(tab: string, step: 1 | -1): void;
  closeResult(tab: string, result: string): void;
  keepResult(tab: string, result: string): void;
  showView(tab: string, view: DbResultView): void;
}

interface Entry {
  tab: string;
  label: string;
  out: Batcher<ToDetachedDb>;
  /** 今の画面が hello で名乗った client（まだ名乗っていなければ undefined。それまでは何も渡さない。画面は聞いていない） */
  client?: string;
  /** 今の画面から受けた、最後の sql の seq */
  seq: number;
  /** 最後に渡したもの（同じものを渡し直さない） */
  sentSql?: string;
  sentHead?: string;
  sentRun?: DbRun;
  sentStructure?: DbStructureState | null;
  /** 今の画面の、SQL の入力欄のエディタ */
  field?: { name: string; port: AppPort; stop: () => void };
  /** タブが無くなって、Window から外している */
  closing: boolean;
}

/**
 * Main Window の画面の側の中継。Detached Window にある Database tab ごとに、その画面の操作を Main Window の持ち物で行い、
 * タブの状態を渡す。知らせの受け口（moved・fromDetached）と、状態が変わったときの sync は、呼ぶ側（createDbRelay）がつなぐ。
 */
export class DbRelay {
  private readonly os: Pick<DbRelayOs, "deliver" | "release">;
  private readonly tabs: DbRelayTabs;
  private readonly onChange: () => void;
  private readonly entries = new Map<string, Entry>();

  constructor(deps: {
    os: Pick<DbRelayOs, "deliver" | "release">;
    tabs: DbRelayTabs;
    /** Detached Window にあるタブが増えた・減った */
    onChange?: () => void;
  }) {
    this.os = deps.os;
    this.tabs = deps.tabs;
    this.onChange = deps.onChange ?? (() => {});
  }

  /** タブ tab を今持っている Detached Window のラベル。Main Window にあれば undefined。 */
  holder(tab: string): string | undefined {
    return this.entries.get(tab)?.label;
  }

  /** Detached Window にあるタブ。 */
  detachedTabs(): string[] {
    return [...this.entries.keys()];
  }

  /** Database tab を持つ Window が替わった（native 側の知らせ）。 */
  moved(e: DbDetachedEvent): void {
    if (e.label === null) {
      this.closeField(this.entries.get(e.tab));
      if (this.entries.delete(e.tab)) this.onChange();
      return;
    }
    const label = e.label;
    const tab = e.tab;
    // 同じ Window の知らせが重ねて来た（native 側が、同時に移そうとした分を取り消すときに、持っている Window を送り直す）。
    // 作り直すと、その画面の client を忘れ、画面は hello を送り直さないので、状態が届かなくなる
    if (this.entries.get(tab)?.label === label) return;
    this.closeField(this.entries.get(tab));
    const entry: Entry = {
      tab,
      label,
      out: new Batcher<ToDetachedDb>((batch) =>
        this.os.deliver(label, tab, batch),
      ),
      seq: 0,
      closing: false,
    };
    this.entries.set(tab, entry);
    this.onChange();
    // 無いタブを持たせた Window は、閉じる
    this.closeIfGone(entry);
  }

  /** Detached Window の画面でした操作（native 側が、決まった形のものだけを通し、どの Window の、どのタブのものかを付けたもの）。 */
  fromDetached(
    label: string,
    tab: string,
    messages: readonly FromDetachedDb[],
  ): void {
    const entry = this.entries.get(tab);
    // native 側の付けた Window とタブが、ここの覚えているものと違えば（行き違い）、何もしない
    if (!entry || entry.label !== label || entry.closing) return;
    for (const m of messages) {
      if (m.kind === "hello") {
        this.closeField(entry);
        entry.client = m.client;
        entry.seq = 0;
        entry.sentSql = entry.sentHead = undefined;
        entry.sentRun = entry.sentStructure = undefined;
        this.sync(tab);
        continue;
      }
      // 前の画面の操作（読み込み直す前に送られ、あとで届いたもの）は捨てる
      if (entry.client === undefined || m.client !== entry.client) continue;
      if (!this.tabs.exists(tab)) return;
      this.apply(entry, m);
    }
  }

  private apply(entry: Entry, m: DbOp): void {
    const tab = entry.tab;
    switch (m.kind) {
      case "sql":
        entry.seq = m.seq;
        this.tabs.setDraft(tab, m.sql);
        // 受けたことを返す（字が変わらなかったときも。画面は、返ってきた seq で、自分の書いた分が届いたと分かる）
        this.sync(tab);
        return;
      case "run":
        this.tabs.runSelection(
          tab,
          m.text,
          m.from,
          m.to,
          m.into === "new" ? "new" : "active",
        );
        return;
      case "page":
        this.tabs.stepPage(tab, m.step);
        return;
      case "sort":
        this.tabs.sortBy(tab, m.column);
        return;
      case "cancel":
        this.tabs.cancel(tab);
        return;
      case "result":
        this.tabs.showResult(tab, m.tab);
        return;
      case "stepResult":
        this.tabs.stepResultTab(tab, m.step);
        return;
      case "closeResult":
        this.tabs.closeResult(tab, m.tab);
        return;
      case "keepResult":
        this.tabs.keepResult(tab, m.tab);
        return;
      case "view":
        this.tabs.showView(tab, m.view);
        return;
      case "fieldOpen":
        this.openField(entry, m.field);
        return;
      case "fieldClose":
        if (entry.field?.name === m.field) this.closeField(entry);
        return;
      case "fieldSend":
        if (entry.field?.name === m.field) entry.field.port.send(m.messages);
        return;
    }
  }

  private openField(entry: Entry, name: string): void {
    const { client } = entry;
    if (client === undefined) return;
    this.closeField(entry);
    const tell = (e: FieldEvent) =>
      entry.out.push({ kind: "field", client, field: name, ...e });
    const port = this.tabs.fieldPort();
    const stop = port.start({
      onUp: () => tell({ event: "up" }),
      onDown: () => tell({ event: "down" }),
      onMessages: (messages) => tell({ event: "messages", messages }),
      onExit: (end) => tell({ event: "exit", end }),
    });
    entry.field = { name, port, stop };
  }

  private closeField(entry: Entry | undefined): void {
    entry?.field?.stop();
    if (entry) entry.field = undefined;
  }

  /**
   * タブ tab の状態を、持っている Window の画面に渡す（前に渡したものと違う部分だけ）。タブが無くなっていたら、Window から外す。
   * 状態が変わるたびに、呼ぶ側が呼ぶ。
   */
  sync(tab: string): void {
    const entry = this.entries.get(tab);
    if (!entry || entry.closing) return;
    if (this.closeIfGone(entry)) return;
    const client = entry.client;
    if (client === undefined) return;
    const sql = this.tabs.sql(tab);
    const sqlKey = `${entry.seq}\n${sql}`;
    if (sqlKey !== entry.sentSql) {
      entry.sentSql = sqlKey;
      entry.out.push({ kind: "sql", client, seq: entry.seq, sql });
    }
    const head = this.tabs.head(tab);
    const headKey = JSON.stringify(head);
    if (headKey !== entry.sentHead) {
      entry.sentHead = headKey;
      entry.out.push({ kind: "head", client, ...head });
    }
    const run = this.tabs.run(tab);
    const structure = this.tabs.structure(tab) ?? null;
    if (run !== entry.sentRun || structure !== entry.sentStructure) {
      entry.sentRun = run;
      entry.sentStructure = structure;
      entry.out.push({
        kind: "run",
        client,
        run: runForDetached(run),
        structure,
      });
    }
  }

  /** タブが記録から無くなっていたら（Main Window で閉じた）、持っている Window から外して true。 */
  private closeIfGone(entry: Entry): boolean {
    if (entry.closing) return true;
    if (this.tabs.exists(entry.tab)) return false;
    entry.closing = true;
    this.closeField(entry);
    // 外したことは、native 側の知らせ（moved の label が null）で届く。そこで忘れる
    this.os.release(entry.tab).catch(() => {});
    return true;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { EMPTY_RUN } = await import("./results.ts");

  // Detached Window に置いた Database tab の中継（detachedRelay.ts。#611）を、偽の native 側と偽の Database tab の持ち物で確かめる。
  // native 側が確かめること（決まった形の操作だけを通す・ほかのタブに渡さない）は、native 側のテスト（apps/db-client/native/src/detached_db.rs）が見る。

  async function settle(): Promise<void> {
    for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
  }

  /** 偽の Database tab の持ち物。行った操作を calls に覚える。 */
  function fakeTabs(ids: string[]) {
    const alive = new Set(ids);
    const drafts: Record<string, string> = {};
    const runs: Record<string, DbRun> = {};
    const calls: unknown[][] = [];
    const fields: AppHandlers[] = [];
    const tabs: DbRelayTabs = {
      exists: (t) => alive.has(t),
      sql: (t) => drafts[t] ?? "",
      head: (t): DbHead => ({ connection: `c-${t}`, elevated: [] }),
      run: (t) => runs[t] ?? EMPTY_RUN,
      structure: () => undefined,
      fieldPort: () => ({
        start: (handlers) => {
          calls.push(["fieldStart"]);
          fields.push(handlers);
          return () => calls.push(["fieldStop"]);
        },
        send: (messages) => calls.push(["fieldSend", ...messages]),
      }),
      setDraft: (t, s) => {
        calls.push(["setDraft", t, s]);
        drafts[t] = s;
      },
      runSelection: (...a) => void calls.push(["runSelection", ...a]),
      stepPage: (...a) => void calls.push(["stepPage", ...a]),
      sortBy: (...a) => void calls.push(["sortBy", ...a]),
      cancel: (...a) => void calls.push(["cancel", ...a]),
      showResult: (...a) => void calls.push(["showResult", ...a]),
      stepResultTab: (...a) => void calls.push(["stepResultTab", ...a]),
      closeResult: (...a) => void calls.push(["closeResult", ...a]),
      keepResult: (...a) => void calls.push(["keepResult", ...a]),
      showView: (...a) => void calls.push(["showView", ...a]),
    };
    return { tabs, alive, drafts, runs, calls, fields };
  }

  /** 偽の native 側の、Main Window の画面の側。渡したもの（宛先の Window とタブごと）と、Window から外したタブを覚える。 */
  function fakeRelayOs() {
    const delivered: {
      label: string;
      tab: string;
      messages: ToDetachedDb[];
    }[] = [];
    const released: string[] = [];
    return {
      delivered,
      released,
      os: {
        deliver: async (
          label: string,
          tab: string,
          messages: ToDetachedDb[],
        ) => {
          delivered.push({ label, tab, messages });
        },
        release: async (tab: string) => {
          released.push(tab);
        },
      },
    };
  }

  const sent = (d: { messages: ToDetachedDb[] }[]) =>
    d.flatMap((x) => x.messages);

  describe("DbRelay（Main Window の画面の側）", () => {
    it("hello で、そのタブの SQL・見出し・結果を、そのタブを持つ Window にだけ渡す", async () => {
      const f = fakeTabs(["d1", "d2"]);
      f.drafts.d1 = "select 1";
      f.drafts.d2 = "secret";
      const o = fakeRelayOs();
      const relay = new DbRelay({ os: o.os, tabs: f.tabs });
      relay.moved({ tab: "d1", label: "detached-1" });
      expect(relay.holder("d1")).toBe("detached-1");
      // hello の前は何も渡さない（画面は聞いていない）
      relay.sync("d1");
      await settle();
      expect(o.delivered.length).toBe(0);
      relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c1" }]);
      await settle();
      expect(
        o.delivered.every((d) => d.label === "detached-1" && d.tab === "d1"),
      ).toBeTruthy();
      const all = sent(o.delivered);
      expect(all[0]).toStrictEqual({
        kind: "sql",
        client: "c1",
        seq: 0,
        sql: "select 1",
      });
      expect(all[1]!.kind).toBe("head");
      expect(all[2]!.kind).toBe("run");
      expect(!JSON.stringify(all).includes("secret")).toBeTruthy();
    });

    it("native 側の付けた Window とタブが、覚えているものと違う操作は行わない", () => {
      const f = fakeTabs(["d1", "d2"]);
      const o = fakeRelayOs();
      const relay = new DbRelay({ os: o.os, tabs: f.tabs });
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c1" }]);
      const cancel: FromDetachedDb = { kind: "cancel", client: "c1" };
      // 別の Window の名で、このタブを
      relay.fromDetached("detached-2", "d1", [cancel]);
      // Detached Window に無いタブを
      relay.fromDetached("detached-1", "d2", [cancel]);
      expect(f.calls).toStrictEqual([]);
      relay.fromDetached("detached-1", "d1", [cancel]);
      expect(f.calls).toStrictEqual([["cancel", "d1"]]);
    });

    it("画面が読み込み直されたら、前の画面の操作を捨て、新しい画面に渡し直す", async () => {
      const f = fakeTabs(["d1"]);
      const o = fakeRelayOs();
      const relay = new DbRelay({ os: o.os, tabs: f.tabs });
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [
        { kind: "hello", client: "old" },
      ]);
      relay.fromDetached("detached-1", "d1", [
        { kind: "hello", client: "new" },
      ]);
      relay.fromDetached("detached-1", "d1", [
        { kind: "sql", client: "old", seq: 5, sql: "stale" },
        {
          kind: "run",
          client: "old",
          text: "x",
          from: 0,
          to: 1,
          into: "active",
        },
      ]);
      expect(f.calls).toStrictEqual([]);
      await settle();
      const after = sent(o.delivered).filter(
        (m) => m.client === "new" && m.kind === "sql",
      );
      expect(after.length).toBe(1);
    });

    it("操作を、そのタブの持ち物で行う。SQL は受けた seq を付けて返す", async () => {
      const f = fakeTabs(["d1"]);
      const o = fakeRelayOs();
      const relay = new DbRelay({ os: o.os, tabs: f.tabs });
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [
        { kind: "hello", client: "c" },
        { kind: "sql", client: "c", seq: 1, sql: "select 2" },
        {
          kind: "run",
          client: "c",
          text: "select 2",
          from: 0,
          to: 0,
          into: "new",
        },
        { kind: "page", client: "c", step: "next" },
        { kind: "sort", client: "c", column: 1 },
        { kind: "result", client: "c", tab: "r1" },
        { kind: "stepResult", client: "c", step: -1 },
        { kind: "closeResult", client: "c", tab: "r2" },
        { kind: "keepResult", client: "c", tab: "r1" },
        { kind: "view", client: "c", view: "structure" },
      ]);
      expect(f.calls).toStrictEqual([
        ["setDraft", "d1", "select 2"],
        ["runSelection", "d1", "select 2", 0, 0, "new"],
        ["stepPage", "d1", "next"],
        ["sortBy", "d1", 1],
        ["showResult", "d1", "r1"],
        ["stepResultTab", "d1", -1],
        ["closeResult", "d1", "r2"],
        ["keepResult", "d1", "r1"],
        ["showView", "d1", "structure"],
      ]);
      await settle();
      const sqls = sent(o.delivered).filter((m) => m.kind === "sql");
      expect(sqls.at(-1)).toStrictEqual({
        kind: "sql",
        client: "c",
        seq: 1,
        sql: "select 2",
      });
    });

    it("同じものは渡し直さない。結果が変わったら渡す", async () => {
      const f = fakeTabs(["d1"]);
      const o = fakeRelayOs();
      const relay = new DbRelay({ os: o.os, tabs: f.tabs });
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c" }]);
      await settle();
      const n = sent(o.delivered).length;
      relay.sync("d1");
      await settle();
      expect(sent(o.delivered).length).toBe(n);
      f.runs.d1 = { tabs: [{ id: "r1", sql: "select 1" }], active: "r1" };
      relay.sync("d1");
      await settle();
      expect(sent(o.delivered).slice(n)).toStrictEqual([
        { kind: "run", client: "c", run: f.runs.d1, structure: null },
      ]);
    });

    it("タブが閉じたら Window を閉じ、もう操作を行わない。戻ったら忘れる", () => {
      const f = fakeTabs(["d1"]);
      const o = fakeRelayOs();
      let changes = 0;
      const relay = new DbRelay({
        os: o.os,
        tabs: f.tabs,
        onChange: () => changes++,
      });
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c" }]);
      f.alive.delete("d1");
      relay.sync("d1");
      expect(o.released).toStrictEqual(["d1"]);
      relay.fromDetached("detached-1", "d1", [{ kind: "cancel", client: "c" }]);
      expect(f.calls).toStrictEqual([]);
      relay.moved({ tab: "d1", label: null });
      expect(relay.holder("d1")).toBeUndefined();
      expect(changes).toBe(2);
      // 無いタブを持たせた Window からは、すぐ外す
      relay.moved({ tab: "gone", label: "detached-2" });
      expect(o.released).toStrictEqual(["d1", "gone"]);
    });

    it("出していない結果のタブの行は渡さない", () => {
      const run: DbRun = {
        tabs: [
          {
            id: "r1",
            sql: "a",
            result: {
              columns: [],
              rows: [["x"]],
              rowCount: 1,
              truncated: false,
              elapsedMs: 1,
            },
          },
          {
            id: "r2",
            sql: "b",
            result: {
              columns: [],
              rows: [["y"]],
              rowCount: 1,
              truncated: false,
              elapsedMs: 1,
            },
          },
        ],
        active: "r2",
      };
      const r = runForDetached(run);
      expect(r.tabs[0]).toStrictEqual({ id: "r1", sql: "a" });
      expect(r.tabs[1]).toBe(run.tabs[1]);
      expect(r.active).toBe("r2");
    });
  });

  /** 偽の native 側の、Detached Window の画面の側。 */
  function fakeDetachedOs() {
    const sentMsgs: FromDetachedDb[] = [];
    let handler: ((m: ToDetachedDb[]) => void) | undefined;
    let held: (() => void) | undefined;
    const os: DetachedDbOs = {
      send: async (messages) => {
        sentMsgs.push(...messages);
        return [];
      },
      onMessages: async (h) => {
        handler = h;
        return () => (handler = undefined);
      },
      onHeld: async (h) => {
        held = h;
        return () => (held = undefined);
      },
    };
    return {
      os,
      sent: sentMsgs,
      deliver: (m: ToDetachedDb[]) => handler?.(m),
      held: () => held?.(),
    };
  }

  describe("DetachedDbClient（Detached Window の画面の側）", () => {
    it("動き出したら hello を送り、持たされた知らせで送り直す", async () => {
      const f = fakeDetachedOs();
      const c = new DetachedDbClient(f.os, "me");
      // 動き出す前の操作は送らない
      c.op({ kind: "cancel" });
      await c.start();
      f.held();
      await settle();
      expect(f.sent).toStrictEqual([
        { kind: "hello", client: "me" },
        { kind: "hello", client: "me" },
      ]);
    });

    it("自分宛てでないものは捨てる", async () => {
      const f = fakeDetachedOs();
      const c = new DetachedDbClient(f.os, "me");
      const heads: DbHead[] = [];
      c.onHead((h) => heads.push(h));
      await c.start();
      f.deliver([
        {
          kind: "head",
          client: "old",
          connection: "x",
          elevated: [],
        },
        {
          kind: "head",
          client: "me",
          connection: "y",
          elevated: [],
        },
      ]);
      expect(heads).toStrictEqual([{ connection: "y", elevated: [] }]);
    });

    it("書いた分が全部届くまでは、返ってきた SQL で入力欄を戻さない", async () => {
      const f = fakeDetachedOs();
      const c = new DetachedDbClient(f.os, "me");
      const sqls: string[] = [];
      c.onSql((s) => sqls.push(s));
      await c.start();
      c.setSql("s");
      c.setSql("se");
      c.setSql("sel");
      await settle();
      expect(
        f.sent
          .filter((m) => m.kind === "sql")
          .map((m) => (m as { seq: number }).seq),
      ).toStrictEqual([1, 2, 3]);
      // 1 つ目だけを受けた返事：まだ 2・3 が届いていないので、入力欄を "s" に戻さない
      f.deliver([{ kind: "sql", client: "me", seq: 1, sql: "s" }]);
      expect(sqls).toStrictEqual([]);
      f.deliver([{ kind: "sql", client: "me", seq: 3, sql: "sel" }]);
      // Main Window の側で書き換わった（kisui db propose）
      f.deliver([{ kind: "sql", client: "me", seq: 3, sql: "select 1" }]);
      expect(sqls).toStrictEqual(["sel", "select 1"]);
    });

    it("操作に client を付けて送る", async () => {
      const f = fakeDetachedOs();
      const c = new DetachedDbClient(f.os, "me");
      await c.start();
      c.op({ kind: "run", text: "select 1", from: 0, to: 8, into: "active" });
      await settle();
      expect(f.sent.at(-1)).toStrictEqual({
        kind: "run",
        client: "me",
        text: "select 1",
        from: 0,
        to: 8,
        into: "active",
      });
    });
  });

  describe("DbRelay.moved", () => {
    it("同じ Window の知らせが重ねて来ても、その画面を忘れない", async () => {
      const f = fakeTabs(["d1"]);
      const o = fakeRelayOs();
      const relay = new DbRelay({ os: o.os, tabs: f.tabs });
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [{ kind: "hello", client: "c" }]);
      relay.moved({ tab: "d1", label: "detached-1" });
      relay.fromDetached("detached-1", "d1", [{ kind: "cancel", client: "c" }]);
      expect(f.calls).toStrictEqual([["cancel", "d1"]]);
    });
  });

  describe("Detached Window の SQL の入力欄のエディタ", () => {
    /** 2 つの画面をつないだ中継。 */
    async function connect() {
      const f = fakeTabs(["d1"]);
      let toDetached: ((m: ToDetachedDb[]) => void) | undefined;
      let held: (() => void) | undefined;
      const relay = new DbRelay({
        os: {
          deliver: async (_label, _tab, messages) => toDetached?.(messages),
          release: async () => {},
        },
        tabs: f.tabs,
      });
      relay.moved({ tab: "d1", label: "w" });
      const client = new DetachedDbClient(
        {
          send: async (messages) => {
            relay.fromDetached("w", "d1", messages);
            return [];
          },
          onMessages: async (h) => {
            toDetached = h;
            return () => {};
          },
          onHeld: async (h) => {
            held = h;
            return () => {};
          },
        },
        "c1",
      );
      await client.start();
      const got: unknown[] = [];
      const start = () =>
        client.fieldPort.start({
          onUp: () => got.push("up"),
          onDown: () => got.push("down"),
          onMessages: (ms) => got.push(...ms),
          onExit: (end) => got.push(end),
        });
      return { ...f, relay, client, got, start, held: () => held?.() };
    }

    it("Main Window の画面が動かし、届いたものを順に渡す", async () => {
      const c = await connect();
      const stop = c.start();
      c.client.fieldPort.send(["a", "b"]);
      await settle();
      c.fields[0]!.onUp();
      c.fields[0]!.onMessages(["x"]);
      c.fields[0]!.onMessages(["y"]);
      c.fields[0]!.onExit({ code: 1, error: "e" });
      await settle();
      expect(c.got).toStrictEqual(["up", "x", "y", { code: 1, error: "e" }]);
      stop();
      await settle();
      expect(c.calls).toStrictEqual([
        ["fieldStart"],
        ["fieldSend", "a", "b"],
        ["fieldStop"],
      ]);
    });

    it("前に始めたものから遅れて届いたものは捨てる", async () => {
      const c = await connect();
      c.start()();
      c.start();
      await settle();
      c.fields[0]!.onMessages(["古い"]);
      c.fields[1]!.onMessages(["新しい"]);
      await settle();
      expect(c.got).toStrictEqual(["新しい"]);
    });

    it("状態を頼み直したら、始め直す", async () => {
      const c = await connect();
      c.start();
      await settle();
      c.held();
      await settle();
      expect(c.got).toStrictEqual(["down"]);
      expect(c.calls).toStrictEqual([
        ["fieldStart"],
        ["fieldStop"],
        ["fieldStart"],
      ]);
    });

    it("タブが Main Window に戻ったら終える", async () => {
      const c = await connect();
      c.start();
      await settle();
      c.relay.moved({ tab: "d1", label: null });
      expect(c.calls).toStrictEqual([["fieldStart"], ["fieldStop"]]);
    });
  });
}
