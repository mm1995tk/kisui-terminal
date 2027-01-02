// Detached Window に置いた Database tab の中継（#611）の、Detached Window の画面の側。流れと決まりは detached_relay-messages.ts の頭。
import type { AppHandlers, AppPort } from "#desktop/features/apps/port.ts";
import { Batcher } from "#desktop/features/batcher.ts";
import type {
  DbHead,
  DbOp,
  FromDetachedDb,
  Refused,
  ToDetachedDb,
} from "./detached_relay-messages.ts";
import type { DbRun } from "./results.ts";
import type { DbStructureState } from "./structure.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { settle } = await import("../tests/support/relay_tabs.ts");

  // Main Window の画面とつないだ流れは、pane-apps/db-client/ui/tests/detached_tab-sql_field.ts。

  /** native 側（偽物）につないだ画面。client は "me"。 */
  function setup() {
    const messages: FromDetachedDb[] = [];
    let deliver: (m: ToDetachedDb[]) => void = () => {};
    let held = () => {};
    const c = new DetachedDbClient(
      {
        send: async (batch) => {
          messages.push(...batch);
          return [];
        },
        onMessages: async (h) => {
          deliver = h;
          return () => {};
        },
        onHeld: async (h) => {
          held = h;
          return () => {};
        },
      },
      "me",
    );
    return {
      c,
      /** 送った操作を取り出す（読むと空になる） */
      sent: async () => {
        await settle();
        return messages.splice(0);
      },
      deliver: (...m: ToDetachedDb[]) => deliver(m),
      held: () => held(),
    };
  }
  const hello = { kind: "hello", client: "me" };

  describe("DetachedDbClient", () => {
    it("動き出したら hello を送り、持たされた知らせで送り直す。操作は、動き出してから client を付けて送る", async () => {
      const t = setup();
      t.c.op({ kind: "cancel" }); // 動き出す前の操作は送らない
      await t.c.start();
      expect(await t.sent()).toStrictEqual([hello]);
      t.held();
      expect(await t.sent()).toStrictEqual([hello]);
      t.c.op({ kind: "page", step: "next" });
      expect(await t.sent()).toStrictEqual([
        { kind: "page", step: "next", client: "me" },
      ]);
    });

    it("自分宛てでないものは捨てる", async () => {
      const t = setup();
      const heads: DbHead[] = [];
      t.c.onHead((h) => heads.push(h));
      await t.c.start();
      const head = { kind: "head", elevated: [] } as const;
      t.deliver(
        { ...head, client: "old", connection: "x" },
        { ...head, client: "me", connection: "y" },
      );
      expect(heads).toStrictEqual([{ connection: "y", elevated: [] }]);
    });

    it("書いた分が全部届くまでは、返ってきた SQL で入力欄を戻さない", async () => {
      const t = setup();
      const sqls: string[] = [];
      t.c.onSql((s) => sqls.push(s));
      await t.c.start();
      await t.sent();
      for (const sql of ["s", "se", "sel"]) t.c.setSql(sql);
      expect(await t.sent()).toStrictEqual([
        { kind: "sql", client: "me", seq: 1, sql: "s" },
        { kind: "sql", client: "me", seq: 2, sql: "se" },
        { kind: "sql", client: "me", seq: 3, sql: "sel" },
      ]);
      const back = (seq: number, sql: string) =>
        t.deliver({ kind: "sql", client: "me", seq, sql });
      back(1, "s"); // まだ 2・3 が届いていない
      expect(sqls).toStrictEqual([]);
      back(3, "sel");
      back(3, "select 1"); // Main Window の側で書き換わった（kisui db propose）
      expect(sqls).toStrictEqual(["sel", "select 1"]);
    });
  });
}
