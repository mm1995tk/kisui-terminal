// `kisui db propose`（#382）：コーディングエージェントが、DB のタブの入力欄に SQL を書く頼み。実行はしない（人が読んで実行する）。
// serve の db.propose を受け、今のワークスペースの、頼んだマシン・同じ接続（と変種）の DB のタブを探し（無ければ開き）、
// 入力欄が空ならそのまま書く。SQL があれば、上書きの前に Dialog で人に聞く。答え（db.proposed）は呼ぶ側が送る。
// フォーカスは移さない（今出しているタブも変えない）：人は別の作業をしていることがあるので、書いたことは短い知らせで伝える。
// エージェントの権限が許すかは、頼んだ serve が先に確かめている。画面にも Tauri にも触らない。
import { T } from "../i18n/index.ts";
import { createSignal, untrack } from "solid-js";

import type {
  DbProposeReport,
  DbProposeRequest,
} from "#desktop/infrastructure/rpc/protocol.ts";
import { addPage } from "#desktop/features/workspaces/membership.ts";
import {
  dbRefLabel,
  newDbTabId,
  type DbRef,
  type Gws,
  type GwsState,
} from "#desktop/features/workspaces/model.ts";
import { proposeTab, replaceable } from "./propose.ts";

/** 上書きしてよいかを聞いている Dialog に出すもの。 */
export interface DbProposeAsk {
  /** 書く先のタブ */
  tab: string;
  /** 接続の名前（環境の変種があれば `接続 (変種)`） */
  connection: string;
  /** 接続を書いたマシンの名前 */
  machine: string;
  /** 今、入力欄にある SQL（上書きで消えるもの） */
  current: string;
  /** エージェントが書こうとしている SQL */
  sql: string;
}

/** kisui db propose の持ち物を作る。頼みを受けて書く・上書きを聞く・取り下げを受け持つ。 */
export function createDbPropose(deps: {
  /** 今のワークスペース（無ければ undefined） */
  currentGws: () => Gws | undefined;
  setGws: (f: (g: GwsState) => GwsState) => void;
  /** 今のワークスペースで出している DB のタブ（ほかのタブを出していれば undefined） */
  shownDbTab: () => DbRef | undefined;
  refOf: (id: string) => DbRef | undefined;
  /** タブ id の入力欄の SQL */
  draftOf: (id: string) => string;
  setDraft: (id: string, sql: string) => void;
  /** マシンの名前 */
  labelOf: (target: string) => string;
  /** 少しの間だけ出る短い知らせ */
  showToast: (text: string) => void;
  /** 今使っているペインにキーを向ける */
  focusTerminal: () => void;
  /** 新しいタブの id（テストで決める） */
  newId?: () => string;
}) {
  const [ask, setAsk] = createSignal<DbProposeAsk | null>(null);
  /** 聞いている頼み（マシンと頼みの id）と、その答えの口。 */
  let asking:
    | { key: string; answer: (a: "yes" | "no" | "withdrawn") => void }
    | undefined;
  /** 受けたが、まだ済んでいない頼み。 */
  const pending = new Set<string>();
  /** 順番を待つ間に取り下げられた頼み。 */
  const withdrawn = new Set<string>();
  /** 頼みは 1 つずつ順に扱う（聞く Dialog は 1 つ。前の頼みが書いた SQL を、次の頼みが見てから決める）。 */
  let queue: Promise<unknown> = Promise.resolve();
  const keyOf = (target: string, id: string) => `${target}\n${id}`;

  /**
   * マシン target の頼み rq を行う。書けたら written、人が上書きを断ったら declined、書けなければ理由を返す（投げない）。
   */
  function propose(
    target: string,
    rq: DbProposeRequest,
  ): Promise<DbProposeReport> {
    const key = keyOf(target, rq.id);
    pending.add(key);
    const done = queue
      .then(() => handle(target, rq, key))
      .catch((e: unknown): DbProposeReport => ({
        error: e instanceof Error ? e.message : String(e),
      }));
    queue = done.then(() => {
      pending.delete(key);
      withdrawn.delete(key);
    });
    return done;
  }

  async function handle(
    target: string,
    rq: DbProposeRequest,
    key: string,
  ): Promise<DbProposeReport> {
    // 取り下げられた頼みの答えは、serve がもう待っていない（捨てられる）
    const gone: DbProposeReport = { error: T("db.propose.err.withdrawn") };
    if (withdrawn.has(key)) return gone;
    const g = untrack(deps.currentGws);
    if (!g) return { error: T("db.propose.err.noWorkspace") };
    let ref = proposeTab(
      g.tabs,
      untrack(deps.shownDbTab)?.id,
      target,
      rq.connection,
      rq.variant,
    );
    if (!ref) {
      const made: DbRef = {
        kind: "db",
        id: (deps.newId ?? newDbTabId)(),
        target,
        connection: rq.connection,
        ...(rq.variant ? { variant: rq.variant } : {}),
      };
      deps.setGws((s) => addPage(s, g.id, made));
      ref = made;
    }
    const tab = ref.id;
    const connection = dbRefLabel(ref);
    const machine = deps.labelOf(target);
    const current = deps.draftOf(tab);
    if (!replaceable(current, rq.sql)) {
      const a = await new Promise<"yes" | "no" | "withdrawn">((answer) => {
        asking = { key, answer };
        setAsk({ tab, connection, machine, current, sql: rq.sql });
      });
      if (a === "withdrawn") return gone;
      if (a === "no") return { status: "declined" };
      // 聞いている間にタブが閉じられていたら、書く先が無い
      if (!deps.refOf(tab)) return { error: T("db.propose.err.closed") };
    }
    deps.setDraft(tab, rq.sql);
    deps.showToast(T("db.propose.written", { connection, machine }));
    return { status: "written" };
  }

  /** 聞いている Dialog を閉じて、答えを渡す。 */
  function settle(a: "yes" | "no" | "withdrawn") {
    const cur = asking;
    asking = undefined;
    setAsk(null);
    cur?.answer(a);
  }

  /** 上書きしてよいかの Dialog の答え（false はやめた）。キーを今のペインに戻す。 */
  function replyPropose(yes: boolean) {
    if (!asking) return;
    settle(yes ? "yes" : "no");
    deps.focusTerminal();
  }

  /**
   * マシン target の頼み id の取り下げ（serve が答えを待つのをやめた）。聞いている途中なら Dialog を閉じて書かない。
   * 順番を待っている頼みなら、順番が来ても何もしない。もう済んだ頼みなら何もしない。
   */
  function cancelPropose(target: string, id: string) {
    const key = keyOf(target, id);
    if (!pending.has(key)) return;
    if (asking?.key === key) {
      settle("withdrawn");
      deps.focusTerminal();
    } else withdrawn.add(key);
  }

  /**
   * gone が true を返すマシンの、まだ済んでいない頼みを、全部取り下げとして扱う。マシンとの接続が切れたときに呼ぶ：
   * 切れている間は serve の取り下げ（db.proposeCancel）が届かないので、聞く Dialog が残って、serve が待つのをやめたあとで
   * 上書きされてしまう。答えも届かないので、待たせておく意味が無い。
   */
  function withdrawProposesWhere(gone: (target: string) => boolean) {
    for (const key of [...pending]) {
      const at = key.indexOf("\n");
      const target = key.slice(0, at);
      if (gone(target)) cancelPropose(target, key.slice(at + 1));
    }
  }

  return {
    /** 上書きしてよいかを聞いている Dialog（無ければ null） */
    proposeAsk: ask,
    propose,
    replyPropose,
    cancelPropose,
    withdrawProposesWhere,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { addEmptyWorkspace, dbTabsOf, EMPTY_GWS } =
    await import("#desktop/features/workspaces/model.ts");

  /** 接続 shop (prod) に SQL を書く頼み。variant が空なら、変種の無い接続 shop。 */
  const rq = (id: string, sql: string, variant = "prod"): DbProposeRequest => ({
    id,
    connection: "shop",
    sql,
    ...(variant ? { variant } : {}),
  });
  const dbTab = (id: string, target: string, variant?: string): DbRef => ({
    kind: "db",
    id,
    target,
    connection: "shop",
    ...(variant ? { variant } : {}),
  });

  /** 今のワークスペース g1 に shop (prod) のタブ d1、別のワークスペース g2 に shop (dev) のタブ d9。draft は d1 の入力欄の SQL。 */
  function setup(draft = "", current = "g1") {
    let gws = ["g1", "g2"].reduce<GwsState>(
      (s, id) => addEmptyWorkspace(s, "", id),
      EMPTY_GWS,
    );
    gws = addPage(gws, "g1", dbTab("d1", "a", "prod"));
    gws = addPage(gws, "g2", dbTab("d9", "a", "dev"));
    const drafts: Record<string, string> = draft ? { d1: draft } : {};
    const toasts: string[] = [];
    let focused = 0;
    let n = 0;
    const p = createDbPropose({
      currentGws: () => gws.list.find((g) => g.id === current),
      setGws: (f) => (gws = f(gws)),
      shownDbTab: () => undefined,
      refOf: (id) => dbTabsOf(gws).find((r) => r.id === id),
      draftOf: (id) => drafts[id] ?? "",
      setDraft: (id, sql) => (drafts[id] = sql),
      labelOf: (t) => `machine ${t}`,
      showToast: (text) => toasts.push(text),
      focusTerminal: () => focused++,
      newId: () => `new${++n}`,
    });
    return {
      ...p,
      drafts,
      toasts,
      focused: () => focused,
      /** 今のワークスペースのタブ */
      tabs: () => gws.list.find((g) => g.id === "g1")?.tabs,
      closeTabs: () =>
        (gws = { ...gws, list: gws.list.map((g) => ({ ...g, tabs: [] })) }),
    };
  }
  /** 約束が進むのを待つ（聞く Dialog が出るまで）。 */
  const tick = () => new Promise((r) => setTimeout(r, 0));
  const written = { status: "written" };
  const refused = { error: expect.any(String) };

  describe("聞かずに書く", () => {
    it("今のワークスペースの同じ接続のタブの、空の入力欄。タブは増えず、キーの行き先も変えない", async () => {
      const t = setup();
      expect(await t.propose("a", rq("x1", "SELECT 1"))).toStrictEqual(written);
      expect(t.drafts).toStrictEqual({ d1: "SELECT 1" });
      expect(t.proposeAsk()).toBeNull();
      expect(t.toasts).toStrictEqual([
        T("db.propose.written", {
          connection: "shop (prod)",
          machine: "machine a",
        }),
      ]);
      expect(t.tabs()).toStrictEqual([dbTab("d1", "a", "prod")]);
      expect(t.focused()).toBe(0);
    });

    it("同じ接続のタブが今のワークスペースに無ければ、新しく開いて書く（ほかのワークスペースのタブ・別のマシンの同じ名前の接続は使わない）", async () => {
      const t = setup();
      await t.propose("a", rq("x1", "SELECT 1", "dev"));
      await t.propose("b", rq("x2", "SELECT 2", ""));
      expect(t.tabs()).toStrictEqual([
        dbTab("d1", "a", "prod"),
        dbTab("new1", "a", "dev"),
        dbTab("new2", "b"),
      ]);
      expect(t.drafts).toStrictEqual({ new1: "SELECT 1", new2: "SELECT 2" });
    });

    it("今のワークスペースが無ければ、書かずに理由を返す", async () => {
      const t = setup("", "none");
      expect(await t.propose("a", rq("x1", "SELECT 1"))).toStrictEqual(refused);
      expect(t.drafts).toStrictEqual({});
    });
  });

  describe("入力欄に SQL があれば人に聞く", () => {
    it("上書きを許されたら書き、キーを今のペインに戻す", async () => {
      const t = setup("SELECT old");
      const done = t.propose("a", rq("x1", "SELECT new"));
      await tick();
      expect(t.proposeAsk()).toStrictEqual({
        tab: "d1",
        connection: "shop (prod)",
        machine: "machine a",
        current: "SELECT old",
        sql: "SELECT new",
      });
      expect(t.drafts.d1).toBe("SELECT old");
      t.replyPropose(true);
      expect(await done).toStrictEqual(written);
      expect(t.drafts.d1).toBe("SELECT new");
      expect(t.proposeAsk()).toBeNull();
      expect(t.focused()).toBe(1);
    });

    it("断られたら、書かずに declined を返す", async () => {
      const t = setup("SELECT old");
      const done = t.propose("a", rq("x1", "SELECT new"));
      await tick();
      t.replyPropose(false);
      expect(await done).toStrictEqual({ status: "declined" });
      expect(t.drafts.d1).toBe("SELECT old");
      expect(t.toasts).toStrictEqual([]);
      expect(t.proposeAsk()).toBeNull();
    });

    it("聞いている間にタブが閉じられたら、書かずに理由を返す", async () => {
      const t = setup("SELECT old");
      const done = t.propose("a", rq("x1", "SELECT new"));
      await tick();
      t.closeTabs();
      t.replyPropose(true);
      expect(await done).toStrictEqual(refused);
      expect(t.drafts.d1).toBe("SELECT old");
    });

    it("頼みは 1 つずつ扱う：前の頼みが書いた SQL を、次の頼みは上書きとして聞く", async () => {
      const t = setup();
      const first = t.propose("a", rq("x1", "SELECT 1"));
      const second = t.propose("a", rq("x2", "SELECT 2"));
      expect(await first).toStrictEqual(written);
      await tick();
      expect(t.proposeAsk()).toMatchObject({
        current: "SELECT 1",
        sql: "SELECT 2",
      });
      t.replyPropose(true);
      expect(await second).toStrictEqual(written);
      expect(t.drafts.d1).toBe("SELECT 2");
    });
  });

  describe("取り下げ", () => {
    it("聞いている頼みなら、Dialog を閉じて書かない。順番を待っている頼みは、順番が来ても何もしない。次の頼みは続ける", async () => {
      const t = setup("SELECT old");
      const first = t.propose("a", rq("x1", "SELECT 1"));
      const second = t.propose("a", rq("x2", "SELECT 2"));
      const third = t.propose("a", rq("x3", "SELECT 3"));
      await tick();
      // 別のマシンの同じ id・もう無い id の取り下げは、何もしない
      t.cancelPropose("b", "x1");
      t.cancelPropose("a", "nope");
      expect(t.proposeAsk()?.sql).toBe("SELECT 1");
      t.cancelPropose("a", "x2");
      t.cancelPropose("a", "x1");
      expect(await first).toStrictEqual(refused);
      expect(await second).toStrictEqual(refused);
      await tick();
      expect(t.proposeAsk()?.sql).toBe("SELECT 3");
      expect(t.drafts.d1).toBe("SELECT old");
      t.replyPropose(true);
      expect(await third).toStrictEqual(written);
      // 済んだ頼みの取り下げは、何もしない
      t.cancelPropose("a", "x3");
      expect(t.drafts.d1).toBe("SELECT 3");
    });

    it("マシンとの接続が切れたら、そのマシンの頼みだけを取り下げる（聞く Dialog を残さない）", async () => {
      const t = setup("SELECT old");
      const first = t.propose("a", rq("x1", "SELECT 1"));
      const second = t.propose("a", rq("x2", "SELECT 2"));
      const other = t.propose("b", rq("x1", "SELECT 3", ""));
      await tick();
      expect(t.proposeAsk()?.sql).toBe("SELECT 1");
      t.withdrawProposesWhere((target) => target === "a");
      expect(await first).toStrictEqual(refused);
      expect(await second).toStrictEqual(refused);
      expect(await other).toStrictEqual(written);
      expect(t.proposeAsk()).toBeNull();
      expect(t.drafts.d1).toBe("SELECT old");
    });
  });
}
