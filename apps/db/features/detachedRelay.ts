// Detached Window（タブを 1 つ表示する別の Window。docs/glossary.md）に置いた Database tab の中継（#611）。
// 設計は docs/design/ の、Detached Window の文書の「Database tab を移す」。
//
// kisui serve への接続も、Database tab の状態（書きかけの SQL・結果のタブ・実行中の印）も、Main Window の画面が持ったまま
// （kisui serve が受け付ける GUI は 1 つだけ。書きかけの SQL を webview の記録に書くのも Main Window の画面だけ）。
// Detached Window の画面は、Main Window の画面が渡す状態を描き、そこでした操作を、殻（src-tauri/src/detached_db.rs）を通して
// Main Window の画面に渡す。Main Window の画面は、それを Main Window の Database tab の画面でした操作と同じに行う。
// 画面どうしは直に知らせを送り合わない。
//
//   Detached Window の画面（DetachedDbClient）──操作──▶ 殻（確かめ、タブの id を付ける）──▶ Main Window の画面（DbRelay）──▶ kisui serve
//   Detached Window の画面（DetachedDbClient）◀──状態── 殻（宛先とタブを確かめる）◀── Main Window の画面（DbRelay）
//
// - 渡せる操作は、Database tab の画面でできることだけ（殻の OPS と同じ）。kisui serve への要求そのものは渡さない。どの接続に
//   何を送るかは、Main Window の画面が、そのタブの記録から決める。
// - 人に聞く Dialog（パスワード・kisui db propose の上書き・権限を強める）は、Main Window に出す。
// - 書きかけの SQL：Detached Window の画面は、入力欄の字を自分で持ち、変わるたびに順番（seq）を付けて送る。Main Window の
//   画面は、受けた最後の seq を付けて SQL を返す。Detached Window の画面は、まだ届いていない自分の書いた分があれば
//   （返ってきた seq が、最後に送った seq より前なら）、返ってきた SQL を入力欄に入れない（打っている字が、古い字で戻らない）。
// - 画面が読み込み直されたあとに、前の画面宛ての状態を取り違えない：画面は hello で、自分（読み込み 1 回分）を見分ける文字
//   client を名乗り、Main Window の画面は、渡すものに、その client を付ける。Detached Window の画面は、自分の client でない
//   ものを捨てる。Main Window の画面は、今の client でない操作を捨てる。
//
// DOM も Tauri も Solid も使わない。殻とのやりとりは受け口（DetachedDbOs・DbRelayOs）で受け取り、本物は
// infrastructure/tauri/detachedDb.ts にある。

import { Batcher } from "#gui/features/batcher.ts";
import type { DbRun, RunInto } from "./results.ts";
import type { PageStep } from "./paging.ts";
import type { DbResultView, DbStructureState } from "./structure.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面でした、Database tab の操作（殻の detached_db.rs の OPS と同じ）。 */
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
  | { kind: "view"; view: DbResultView };

/** Detached Window の画面から、Main Window の画面へ。client は、その画面（読み込み 1 回分）を見分ける文字。 */
export type FromDetachedDb = ({ kind: "hello" } | DbOp) & { client: string };

/** Database tab の見出し。 */
export interface DbHead {
  /** 接続の名前（環境の変種があれば `接続 (変種)`） */
  connection: string;
  /** マシンの名前 */
  machine: string;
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
    };

/** 殻が断ったもの（殻の Refused）。index は渡した並びの中の位置。 */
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

/** Detached Window の画面が、自分の Window にある Database tab 1 つについて、外（Tauri の殻）に頼むこと。 */
export interface DetachedDbOs {
  /**
   * 操作を、Main Window の画面に渡してもらう。殻は、決まった形の操作だけを通し、断ったものを返す。この Window が
   * そのタブを持っていなければ失敗する。
   */
  send(messages: FromDetachedDb[]): Promise<Refused[]>;
  /** Main Window の画面が、この Window に渡したもの（届いた順）。 */
  onMessages(h: (messages: ToDetachedDb[]) => void): Promise<Off>;
  /**
   * この Window に Database tab が持たされた（殻の知らせ）。画面が、タブを持たされる前に動き出していると、最初の hello は
   * 殻に断られるので、この知らせで頼み直す。渡さなければ聞かない。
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
          machine: m.machine,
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
    }
  }
}

// ---- Main Window の画面の側 ----

/** Database tab を持つ Window が替わった知らせ。label は、持っている Detached Window（Main Window に戻った・その Window が閉じたら null）。 */
export interface DbDetachedEvent {
  tab: string;
  label: string | null;
}

/** Main Window の画面が、Detached Window に置いた Database tab の中継のために、外（Tauri の殻）に頼むこと。 */
export interface DbRelayOs {
  /**
   * Window label の画面に、そこにある Database tab tab の状態を渡す。殻は、その Window がそのタブを今持っているときだけ、
   * その Window の画面にだけ渡す。持っていなければ失敗する。
   */
  deliver(label: string, tab: string, messages: ToDetachedDb[]): Promise<void>;
  /** 無くなったタブ tab を、持っている Window から外す（並べたほかの中身が残っていなければ、殻がその Window も閉じる）。 */
  release(tab: string): Promise<void>;
  /** Main Window を前に出す（Detached Window にあるタブのために、人に聞く Dialog を出した）。 */
  focusMain(): Promise<void>;
  /** Detached Window label を前に出す（そのタブのために Main Window で聞いたことに、答え終えた）。 */
  focusWindow(label: string): Promise<void>;
  /** Detached Window の画面でした操作。label と tab は殻が付けたもの（どの Window の、どのタブのものか）。 */
  onFromDetached(
    h: (e: { label: string; tab: string; messages: FromDetachedDb[] }) => void,
  ): Promise<Off>;
  /** Database tab を持つ Window が替わった。 */
  onDbDetached(h: (e: DbDetachedEvent) => void): Promise<Off>;
  /**
   * Database tab を持つ Detached Window（label）を、利用者が閉じようとした（Window の閉じるボタンなど）。殻は Window を
   * まだ閉じていない。そのタブを閉じる（Detached Window を閉じると、タブも閉じる）。渡さなければ聞かない。
   */
  onCloseRequested?(
    h: (e: { tab: string; label: string }) => void,
  ): Promise<Off>;
}

/** 中継が使う、Main Window の画面の Database tab の持ち物（apps/db/features/controller.ts）の部分。 */
export interface DbRelayTabs {
  /** タブ tab が記録にあるか */
  exists(tab: string): boolean;
  sql(tab: string): string;
  head(tab: string): DbHead;
  run(tab: string): DbRun;
  structure(tab: string): DbStructureState | undefined;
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

  /** Database tab を持つ Window が替わった（殻の知らせ）。 */
  moved(e: DbDetachedEvent): void {
    if (e.label === null) {
      if (this.entries.delete(e.tab)) this.onChange();
      return;
    }
    const label = e.label;
    const tab = e.tab;
    // 同じ Window の知らせが重ねて来た（殻が、同時に移そうとした分を取り消すときに、持っている Window を送り直す）。
    // 作り直すと、その画面の client を忘れ、画面は hello を送り直さないので、状態が届かなくなる
    if (this.entries.get(tab)?.label === label) return;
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

  /** Detached Window の画面でした操作（殻が、決まった形のものだけを通し、どの Window の、どのタブのものかを付けたもの）。 */
  fromDetached(
    label: string,
    tab: string,
    messages: readonly FromDetachedDb[],
  ): void {
    const entry = this.entries.get(tab);
    // 殻の付けた Window とタブが、ここの覚えているものと違えば（行き違い）、何もしない
    if (!entry || entry.label !== label || entry.closing) return;
    for (const m of messages) {
      if (m.kind === "hello") {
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
    }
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
    // 外したことは、殻の知らせ（moved の label が null）で届く。そこで忘れる
    this.os.release(entry.tab).catch(() => {});
    return true;
  }
}
