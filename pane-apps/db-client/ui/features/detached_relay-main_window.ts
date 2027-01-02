// Detached Window に置いた Database tab の中継（#611）の、Main Window の画面の側。流れと決まりは detached_relay-messages.ts の頭。
import type { AppPort } from "#desktop/features/apps/port.ts";
import { Batcher } from "#desktop/features/batcher.ts";
import type {
  DbHead,
  DbOp,
  FieldEvent,
  FromDetachedDb,
  ToDetachedDb,
} from "./detached_relay-messages.ts";
import type { PageStep } from "./paging.ts";
import type { DbRun, RunInto } from "./results.ts";
import type { DbResultView, DbStructureState } from "./structure.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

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

/** 中継が使う、Main Window の画面の Database tab の持ち物（pane-apps/db-client/ui/features/controller.ts）の部分。 */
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
  const { fakeRelayTabs, settle } =
    await import("../tests/support/relay_tabs.ts");

  // native 側が確かめること（決まった形の操作だけを通す・ほかのタブに渡さない）は、native 側のテスト（pane-apps/db-client/native/src/detached_db.rs）が見る。
  // 2 つの画面をつないだ流れは、pane-apps/db-client/ui/tests/detached_tab-sql_field.ts。

  type DbResultTab = import("./results.ts").DbResultTab;

  const W = "detached-1";

  /** タブ d1・d2 のうち、d1 を Detached Window の W が持っている中継。client が名乗っていれば、その画面が hello を送った所から。 */
  async function setup(client?: string) {
    const f = fakeRelayTabs("d1", "d2");
    f.drafts.d1 = "select 1";
    /** native 側に渡した状態と、その宛先 */
    const delivered: [string, string, ToDetachedDb][] = [];
    const released: string[] = [];
    let changes = 0;
    const relay = new DbRelay({
      os: {
        deliver: async (label, tab, messages) => {
          for (const m of messages) delivered.push([label, tab, m]);
        },
        release: async (tab) => void released.push(tab),
      },
      tabs: f.tabs,
      onChange: () => changes++,
    });
    relay.moved({ tab: "d1", label: W });
    /** W の画面が、タブ d1 でした操作 */
    const from = (...messages: FromDetachedDb[]) =>
      relay.fromDetached(W, "d1", messages);
    /** 渡した状態を取り出す（読むと空になる） */
    const sent = async () => {
      await settle();
      return delivered.splice(0);
    };
    if (client !== undefined) {
      from({ kind: "hello", client });
      await sent();
    }
    return { ...f, relay, from, sent, released, changes: () => changes };
  }
  const cancel = (client: string): FromDetachedDb => ({
    kind: "cancel",
    client,
  });

  describe("状態を渡す", () => {
    it("hello を受けたら、そのタブの SQL・見出し・結果を、そのタブを持つ Window にだけ渡す", async () => {
      const t = await setup();
      expect(t.relay.holder("d1")).toBe(W);
      // hello の前は何も渡さない（画面は聞いていない）
      t.relay.sync("d1");
      expect(await t.sent()).toStrictEqual([]);
      t.from({ kind: "hello", client: "c" });
      expect(await t.sent()).toStrictEqual([
        [W, "d1", { kind: "sql", client: "c", seq: 0, sql: "select 1" }],
        [
          W,
          "d1",
          { kind: "head", client: "c", connection: "c-d1", elevated: [] },
        ],
        [
          W,
          "d1",
          { kind: "run", client: "c", run: EMPTY_RUN, structure: null },
        ],
      ]);
    });

    it("同じものは渡し直さない。結果が変わったら渡す", async () => {
      const t = await setup("c");
      t.relay.sync("d1");
      expect(await t.sent()).toStrictEqual([]);
      const run = { tabs: [{ id: "r1", sql: "select 1" }], active: "r1" };
      t.runs.d1 = run;
      t.relay.sync("d1");
      expect(await t.sent()).toStrictEqual([
        [W, "d1", { kind: "run", client: "c", run, structure: null }],
      ]);
    });

    it("出していない結果のタブの行は渡さない", () => {
      const tab = (id: string): DbResultTab => ({
        id,
        sql: "a",
        page: { sql: "a", back: [] },
        result: {
          columns: [],
          rows: [["x"]],
          rowCount: 1,
          truncated: false,
          elapsedMs: 1,
        },
      });
      const r2 = tab("r2");
      expect(
        runForDetached({ tabs: [tab("r1"), r2], active: "r2" }),
      ).toStrictEqual({ tabs: [{ id: "r1", sql: "a" }, r2], active: "r2" });
    });
  });

  describe("操作を受ける", () => {
    it("そのタブの持ち物で行う", async () => {
      const t = await setup("c");
      const ops: [DbOp, unknown[]][] = [
        [
          {
            kind: "run",
            text: "select 2",
            from: 0,
            to: 8,
            into: "new",
          },
          ["runSelection", "d1", "select 2", 0, 8, "new"],
        ],
        [{ kind: "page", step: "next" }, ["stepPage", "d1", "next"]],
        [{ kind: "sort", column: 1 }, ["sortBy", "d1", 1]],
        [{ kind: "cancel" }, ["cancel", "d1"]],
        [{ kind: "result", tab: "r1" }, ["showResult", "d1", "r1"]],
        [{ kind: "stepResult", step: -1 }, ["stepResultTab", "d1", -1]],
        [{ kind: "closeResult", tab: "r2" }, ["closeResult", "d1", "r2"]],
        [{ kind: "keepResult", tab: "r1" }, ["keepResult", "d1", "r1"]],
        [{ kind: "view", view: "structure" }, ["showView", "d1", "structure"]],
      ];
      t.from(...ops.map(([op]) => ({ ...op, client: "c" })));
      expect(t.calls).toStrictEqual(ops.map(([, call]) => call));
    });

    it("SQL は覚えて、受けた seq を付けて返す", async () => {
      const t = await setup("c");
      const sql = {
        kind: "sql",
        client: "c",
        seq: 1,
        sql: "select 2",
      } as const;
      t.from(sql);
      expect(t.calls).toStrictEqual([["setDraft", "d1", "select 2"]]);
      expect(await t.sent()).toStrictEqual([[W, "d1", sql]]);
    });

    it("native 側の付けた Window とタブが、覚えているものと違う操作は行わない", async () => {
      const t = await setup("c");
      t.relay.fromDetached("detached-2", "d1", [cancel("c")]);
      t.relay.fromDetached(W, "d2", [cancel("c")]); // Main Window にあるタブ
      expect(t.calls).toStrictEqual([]);
    });

    it("画面が読み込み直されたら、前の画面の操作を捨て、新しい画面に渡し直す", async () => {
      const t = await setup("old");
      t.from({ kind: "hello", client: "new" }, cancel("old"));
      expect(t.calls).toStrictEqual([]);
      expect(
        (await t.sent()).map(([, , m]) => [m.kind, m.client]),
      ).toStrictEqual([
        ["sql", "new"],
        ["head", "new"],
        ["run", "new"],
      ]);
    });

    it("同じ Window の知らせが重ねて来ても、その画面を忘れない", async () => {
      const t = await setup("c");
      t.relay.moved({ tab: "d1", label: W });
      t.from(cancel("c"));
      expect(t.calls).toStrictEqual([["cancel", "d1"]]);
    });
  });

  it("タブが無くなったら Window から外し、もう操作を行わない。Main Window に戻ったら忘れる", async () => {
    const t = await setup("c");
    t.alive.delete("d1");
    t.relay.sync("d1");
    expect(t.released).toStrictEqual(["d1"]);
    t.from(cancel("c"));
    expect(t.calls).toStrictEqual([]);
    t.relay.moved({ tab: "d1", label: null });
    expect(t.relay.holder("d1")).toBeUndefined();
    expect(t.changes()).toBe(2);
    // 無いタブを持たせた Window からは、すぐ外す
    t.relay.moved({ tab: "gone", label: "detached-2" });
    expect(t.released).toStrictEqual(["d1", "gone"]);
  });
}
