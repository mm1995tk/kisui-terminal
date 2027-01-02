// `kisui db`（#516）の、Window の操作：Pane の中のコマンドが Window に頼む、Database tab の画面の操作（open・refresh・export・history・page・
// view・result・elevate-end）。commands/window_run.ts の受け持ちの表を作る。行うことは、キー操作の Command（db.open・db.refresh・db.export・
// db.history・db.page・db.view・db.result・db.closeResult・db.elevateEnd）と同じで、違いは、相手の Tab を引数（id か名前。Database tab でなければ断る）で
// 指すことと、Dialog を出さないこと（今できないときは理由で断る）と、人のキーをどこにも向けないこと（`open` だけは、キーの
// db.open と同じく、足した Tab を表示する）。画面にも Tauri にも触らない。
// `kisui db query・schema・propose・connections`（Pane の serve が DB に直接つなぐもの）とは別の口で、それらは変えない。
//
// 作らないもの：
//   - db.elevate（権限を強める）：権限を強めるのは、人が Window で行う。docs/database.md の「Only you elevate」を、CLI でも守る
//     （強めた権限は、エージェントが自分で上げられない）。db.elevateEnd（強めた権限を今すぐ終える）は、弱める向きなので作る。
//   - db.tree（キーを Sidebar の schema tree に移す）：フォーカスを動かすだけ。
//
// 届く範囲：Database tab は手元の PC の Tab として扱う（`kisui tab` と同じ。sessions/machine_reach.ts の windowReachAllowed）。
//   - 手元の PC の Pane からは、いつでも届く。
//   - リモートの Machine の Pane からは、Window の前の人が時間を決めて許している間（pane_grant.ts。Machine の Dialog の `p`）だけ届く。
//     許していなければ、一覧にも出さず、指されたら「無い」ときと同じ文で断る。`open` も、同じ許しが要る。
//   - 許している間でも、手元の PC に「操作のたびに聞く」と決めた Pane があるうちは、結果や DB の情報を Pane に返す頼み（export・history）は
//     リモートの Machine には通さない（needNoAskEach に理由を書いた）。
//   - export と history は、手元の PC の Pane にも、エージェントの権限が none の接続と、エージェントの DB のユーザー（agent-user）が接続の
//     user と違う接続では通さない（結果と履歴は、人が接続の user で実行した SQL のもの。`kisui db query` が断られる、または agent-user の
//     GRANT で読めない行を、エージェントが受け取れてはいけない）。
//   - 人のキーの行き先が変わるのは、`open` が足した Tab を表示するときだけ。行き先は手元の PC なので、keysMayMove を通す。
import { untrack, type Accessor } from "solid-js";

import { T } from "../i18n/index.ts";
import {
  argOptionalString,
  argString,
  WindowCommandError,
  type WindowCaller,
  type WindowCommandTable,
} from "#desktop/features/commands/window_run.ts";
import type { Sessions } from "#desktop/features/sessions/controller.ts";
import { windowReachAllowed } from "#desktop/features/sessions/machine_reach.ts";
import { LOCAL } from "#desktop/features/sessions/native.ts";
import {
  gwsOfTerm,
  type Gws,
  type GwsState,
} from "#desktop/features/workspaces/model.ts";
import { gwsByRef } from "#desktop/features/workspaces/names.ts";
import { hiddenGws } from "#desktop/features/workspaces/shown_content.ts";
import type { Row } from "#desktop/features/workspaces/rows.ts";
import {
  keysMayMove,
  pickTab,
  reachableTabs,
  tabEntries,
  type TabEntry,
} from "#desktop/features/workspaces/tabs/reachable_tabs.ts";
import type { DbTabs } from "./controller.ts";
import type { ExportFormat } from "./export.ts";

/** `kisui db history --json` の 1 つ（pane-apps/db-client/backend/driver の履歴と同じ形）。 */
export interface HistoryInfo {
  sql: string;
  at: string;
  ok: boolean;
  /** エージェントが実行した文なら "agent" */
  actor?: string;
}

const FORMATS: readonly ExportFormat[] = ["csv", "tsv", "json"];

/** `kisui db` の Window の受け持ちの表を作る。 */
export function createDbCommands(deps: {
  sessions: Pick<Sessions, "machines" | "labelOf">;
  gws: Accessor<GwsState>;
  /** Sidebar の行（workspaces/controller.ts の rows） */
  rows: Accessor<readonly Row[]>;
  /** 内蔵ブラウザを使うか（使わなければ、Browser tab だけの Workspace は Sidebar に出ないので、足す先にしない） */
  browser: boolean;
  db: Pick<
    DbTabs,
    | "openConnection"
    | "reloadCatalog"
    | "reloadStructure"
    | "stepPage"
    | "showView"
    | "stepResultTab"
    | "closeResult"
    | "exportData"
    | "historyOf"
    | "agentAccessOf"
    | "endNow"
    | "runOf"
  >;
  /** Machine from に、手元の PC の Pane の操作を、今、時間を決めて許しているか（pane_grant.ts） */
  granted(from: string): boolean;
  /** 手元の PC に、操作のたびに人に聞くと決めた Pane が 1 つでもあるか（pane_approval.ts） */
  anyAskEach(): boolean;
}): WindowCommandTable {
  const { machines, labelOf } = deps.sessions;

  /** 引数 tab が指す、届く Database tab 1 つ。Database tab でないときも断る（届く範囲の確かめのあとに。`kisui tab` と同じ決まり）。 */
  function resolve(
    args: Record<string, unknown>,
    c: WindowCaller,
  ): { e: TabEntry; id: string } {
    const tab = argString(args, "tab").trim();
    const e = pickTab(
      reachableTabs(
        untrack(machines),
        untrack(deps.gws),
        untrack(deps.rows),
        c.from,
        deps.granted(c.from),
      ),
      tab,
      c.from,
      labelOf,
    );
    if (e.ref.kind !== "db")
      throw new WindowCommandError(T("dbCli.err.notDb", { tab }));
    return { e, id: e.ref.id };
  }

  /**
   * 手元の PC に「操作のたびに聞く」と決めた Pane があるうちは、結果や DB の情報を Pane に返す頼み（export・history）を、リモートの Machine の
   * Pane には通さない（許している間でも）。人が「リモートの Machine の操作は、1 つずつ確かめる」と決めたことを、`kisui db` で聞かずに済ませない
   * ため（`kisui browser` の copy-url・find、`kisui tab close` と同じ）。結果と履歴は、人が人の権限で実行した SQL のもので、Pane の `read`
   * （これも「毎回聞く」の対象）と同じく、人の手元のデータそのもの。
   * 通す：何も返さず、人が Window で見て元に戻せる頼み（refresh・page・view・result・open）と、権限を弱める向きの elevate-end。
   * 手元の PC の Pane は、いつも通す（人が自分の Pane に決めたことは、人が見ている）。
   */
  function needNoAskEach(c: WindowCaller) {
    if (c.from !== LOCAL && deps.anyAskEach())
      throw new WindowCommandError(T("dbCli.err.askEach"));
  }

  /**
   * タブ id の接続で、エージェントが SQL を実行してよく（RUN が none でない）、エージェントの DB のユーザーが接続の user と同じときだけ
   * 通す（export・history）。none（権限を書いていない接続も）と、agent-user が違う接続は断る。聞けなかったときは、その理由で断る
   * （通さない側に倒す）。
   */
  async function needAgentAccess(id: string) {
    let a;
    try {
      a = await deps.db.agentAccessOf(id);
    } catch (e) {
      throw new WindowCommandError(e instanceof Error ? e.message : String(e));
    }
    if (a.run === "none")
      throw new WindowCommandError(T("dbCli.err.agentNone"));
    if (!a.sameUser) throw new WindowCommandError(T("dbCli.err.agentUser"));
  }

  /** 実行している間は、出している結果が変わるので、結果を返す頼みは断る。 */
  function needIdle(id: string) {
    if (deps.db.runOf(id).running)
      throw new WindowCommandError(T("dbCli.err.running"));
  }

  /** 引数 workspace（名前か id）が指す Workspace 1 つ。無い・2 つ以上に当たるときは断る。 */
  function workspaceOf(ref: string, c: WindowCaller): Gws {
    const found = gwsByRef(untrack(deps.gws), ref).filter(
      (g) => !hiddenGws(g, deps.browser),
    );
    if (found.length === 1) return found[0];
    throw new WindowCommandError(
      found.length === 0
        ? T("tabCli.err.noWorkspace", { name: ref.trim() })
        : T("paneOpen.err.ambiguous", {
            name: ref.trim(),
            count: found.length,
          }),
    );
  }

  return {
    "db.open": {
      remote: true,
      run: async (args, c) => {
        const connection = argString(args, "connection");
        const variant = argOptionalString(args, "variant");
        // 手元の PC の Pane と、許している Machine の Pane だけ。行き先は手元の PC の Tab
        if (
          !windowReachAllowed(
            untrack(machines),
            c.from,
            LOCAL,
            deps.granted(c.from),
          ) ||
          !keysMayMove(
            tabEntries(untrack(deps.gws), untrack(deps.rows)),
            c.from,
            deps.granted(c.from),
            LOCAL,
          )
        )
          throw new WindowCommandError(
            T("dbCli.err.reach", { from: labelOf(c.from) }),
          );
        const ws = argOptionalString(args, "workspace");
        // 足す先：--workspace、無ければ頼んだ Pane の Terminal tab がある Workspace（キーの db.open は、今いる Workspace）
        const to =
          ws !== undefined
            ? workspaceOf(ws, c)
            : gwsOfTerm(untrack(deps.gws), c.from, c.tab);
        if (!to) throw new WindowCommandError(T("dbCli.err.noOwnWorkspace"));
        try {
          const ref = await deps.db.openConnection(
            to.id,
            c.from,
            connection,
            variant,
          );
          return { id: ref.id, workspace: to.id };
        } catch (e) {
          throw new WindowCommandError(
            e instanceof Error ? e.message : String(e),
          );
        }
      },
    },

    "db.refresh": {
      remote: true,
      run: (args, c) => {
        const { id } = resolve(args, c);
        // 木の一覧と、選んだテーブルの構造を聞き直す（キーと同じ）。終わりは待たない
        void deps.db.reloadCatalog(id);
        deps.db.reloadStructure(id);
        return { id };
      },
    },

    "db.export": {
      remote: true,
      run: async (args, c) => {
        const { id } = resolve(args, c);
        needNoAskEach(c);
        const format = argString(args, "format");
        if (!FORMATS.includes(format as ExportFormat))
          throw new WindowCommandError(
            T("windowRun.err.arg", { name: "format" }),
          );
        await needAgentAccess(id);
        needIdle(id);
        const out = deps.db.exportData(id, format as ExportFormat);
        if (!out) throw new WindowCommandError(T("cannot.dbExport.text"));
        return {
          id,
          format,
          text: out.text,
          rows: out.rows,
          truncated: out.truncated,
          truncatedCells: out.truncatedCells,
        };
      },
    },

    "db.history": {
      remote: true,
      run: async (args, c): Promise<{ id: string; entries: HistoryInfo[] }> => {
        const { id } = resolve(args, c);
        needNoAskEach(c);
        await needAgentAccess(id);
        let entries;
        try {
          entries = await deps.db.historyOf(id);
        } catch (e) {
          throw new WindowCommandError(
            e instanceof Error ? e.message : String(e),
          );
        }
        return {
          id,
          entries: (entries ?? []).map((x) => ({
            sql: x.sql,
            at: x.at,
            ok: x.ok,
            ...(x.actor ? { actor: x.actor } : {}),
          })),
        };
      },
    },

    "db.page": {
      remote: true,
      run: (args, c) => {
        const { id } = resolve(args, c);
        const dir = argString(args, "dir");
        if (dir !== "next" && dir !== "prev")
          throw new WindowCommandError(T("windowRun.err.arg", { name: "dir" }));
        const why = deps.db.stepPage(id, dir);
        if (why === "none")
          throw new WindowCommandError(T("cannot.dbPage.none"));
        if (why === "edge")
          throw new WindowCommandError(
            T(dir === "next" ? "cannot.dbPage.noNext" : "cannot.dbPage.noPrev"),
          );
        // 次のページの結果を待たない（実行している間に頼んだ分は、結果が来てから順に送る）
        return { id };
      },
    },

    "db.view": {
      remote: true,
      run: (args, c) => {
        const { id } = resolve(args, c);
        const view = argString(args, "view");
        if (view !== "data" && view !== "structure")
          throw new WindowCommandError(
            T("windowRun.err.arg", { name: "view" }),
          );
        if (!deps.db.showView(id, view))
          throw new WindowCommandError(T("cannot.dbView.text"));
        return { id };
      },
    },

    "db.result": {
      remote: true,
      run: (args, c) => {
        const { id } = resolve(args, c);
        const to = argString(args, "to");
        if (to === "close") {
          if (!deps.db.closeResult(id))
            throw new WindowCommandError(T("dbCli.err.noResult"));
          return { id, moved: true };
        }
        if (to !== "next" && to !== "prev")
          throw new WindowCommandError(T("windowRun.err.arg", { name: "to" }));
        return { id, moved: deps.db.stepResultTab(id, to === "next" ? 1 : -1) };
      },
    },

    "db.elevateEnd": {
      remote: true,
      run: async (args, c) => {
        const { id } = resolve(args, c);
        // 権限を弱める向きなので、聞く Pane があっても通す。強めるほうは、CLI を作らない
        const r = await deps.db.endNow(id);
        if (!("who" in r)) throw new WindowCommandError(r.text);
        return { id, ended: r.who };
      },
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { browserKey, dbKey, termKey } =
    await import("#desktop/features/workspaces/model.ts");

  const GWS = "gaaaaaaaaaa";
  const state: GwsState = {
    list: [
      {
        id: GWS,
        name: "",
        num: 1,
        tabs: [
          { kind: "term", target: LOCAL, ws: "wlocal", title: "" },
          { kind: "term", target: "dev-vm", ws: "wdev", title: "" },
          { kind: "browser", id: "tpage" },
          { kind: "db", id: "dbmain", target: LOCAL, connection: "main" },
        ],
      },
    ],
  };
  const row = {
    gws: GWS,
    tabs: {
      shown: termKey(LOCAL, "wlocal"),
      focused: true,
      items: [
        { key: termKey(LOCAL, "wlocal"), title: "repo" },
        { key: termKey("dev-vm", "wdev"), title: "repo" },
        { key: browserKey("tpage"), title: "Docs" },
        { key: dbKey("dbmain"), title: "main" },
      ],
    },
  } as unknown as Row;

  /** `kisui db` を、手元の PC の Pane（local）と、リモートの Machine の Pane（remote）から動かす。calls は、DB のタブにしたこと。 */
  function setup(
    opts: {
      /** リモートの Machine に、手元の PC の操作を許している */
      granted?: boolean;
      /** 「操作のたびに聞く」と決めた Pane がある */
      askEach?: boolean;
      /** エージェントの実行の段階 */
      run?: "none" | "read";
      /** エージェントは、接続の user とは別の DB のユーザー */
      otherUser?: boolean;
      running?: boolean;
    } = {},
  ) {
    const calls: unknown[][] = [];
    const note =
      <R>(name: string, result: R) =>
      (...args: unknown[]) => {
        calls.push([name, ...args]);
        return result;
      };
    const table = createDbCommands({
      sessions: {
        machines: () => [{ target: "dev-vm", name: "dev" }],
        labelOf: (t) => t,
      },
      gws: () => state,
      rows: () => [row],
      browser: true,
      granted: () => opts.granted === true,
      anyAskEach: () => opts.askEach === true,
      db: {
        openConnection: note(
          "open",
          Promise.resolve({
            kind: "db" as const,
            id: "dbnew",
            target: LOCAL,
            connection: "shop",
          }),
        ),
        reloadCatalog: note("catalog", Promise.resolve()),
        reloadStructure: note("structure", undefined),
        stepPage: note("page", null),
        showView: note("view", true),
        stepResultTab: note("result", true),
        closeResult: note("closeResult", true),
        exportData: note("export", {
          tab: "dbmain",
          rows: 1,
          truncated: false,
          truncatedCells: false,
          text: "a\n1\n",
        }),
        historyOf: note(
          "history",
          Promise.resolve([
            { sql: "SELECT 1", at: "2026-01-01T00:00:00.000Z", ok: true },
          ]),
        ),
        agentAccessOf: async () => ({
          run: opts.run ?? "read",
          sameUser: opts.otherUser !== true,
        }),
        endNow: note("end", Promise.resolve({ who: "you" })),
        runOf: () =>
          (opts.running ? { running: { queryId: "q" } } : {}) as never,
      },
    });
    const from =
      (target: string, tab: string) =>
      async (command: string, args: Record<string, unknown>) =>
        table[command]!.run(args, {
          from: target,
          pane: "t1",
          tab,
          signal: new AbortController().signal,
        } satisfies WindowCaller);
    return {
      table,
      calls,
      local: from(LOCAL, "wlocal"),
      remote: from("dev-vm", "wdev"),
    };
  }

  /** 頼みが、画面の文 why で断られる。 */
  const refused = async (r: Promise<unknown>, why: RegExp) => {
    const e = await r.catch((e: unknown) => e);
    expect(e).toBeInstanceOf(WindowCommandError);
    expect((e as Error).message).toMatch(why);
  };
  const exportCsv = ["db.export", { tab: "main", format: "csv" }] as const;
  const history = ["db.history", { tab: "main" }] as const;

  it("権限を強めるコマンドと、木にキーを移すコマンドは無い", () => {
    expect(Object.keys(setup().table).sort()).toStrictEqual([
      "db.elevateEnd",
      "db.export",
      "db.history",
      "db.open",
      "db.page",
      "db.refresh",
      "db.result",
      "db.view",
    ]);
  });

  describe("手元の PC の Pane から", () => {
    it.each([
      [
        "db.refresh",
        { tab: "dbmain" }, // id でも名前でも指せる
        { id: "dbmain" },
        [
          ["catalog", "dbmain"],
          ["structure", "dbmain"],
        ],
      ],
      [
        "db.page",
        { tab: "main", dir: "next" },
        { id: "dbmain" },
        [["page", "dbmain", "next"]],
      ],
      [
        "db.view",
        { tab: "main", view: "structure" },
        { id: "dbmain" },
        [["view", "dbmain", "structure"]],
      ],
      [
        "db.result",
        { tab: "main", to: "prev" },
        { id: "dbmain", moved: true },
        [["result", "dbmain", -1]],
      ],
      [
        "db.result",
        { tab: "main", to: "close" },
        { id: "dbmain", moved: true },
        [["closeResult", "dbmain"]],
      ],
      [
        "db.elevateEnd",
        { tab: "main" },
        { id: "dbmain", ended: "you" },
        [["end", "dbmain"]],
      ],
      [
        "db.open", // 頼んだ Pane の Workspace に開く
        { connection: "shop", variant: "prod" },
        { id: "dbnew", workspace: GWS },
        [["open", GWS, LOCAL, "shop", "prod"]],
      ],
      [
        ...exportCsv,
        {
          id: "dbmain",
          format: "csv",
          text: "a\n1\n",
          rows: 1,
          truncated: false,
          truncatedCells: false,
        },
        [["export", "dbmain", "csv"]],
      ],
      [
        ...history,
        {
          id: "dbmain",
          entries: [
            { sql: "SELECT 1", at: "2026-01-01T00:00:00.000Z", ok: true },
          ],
        },
        [["history", "dbmain"]],
      ],
    ])("%s %j は、キーと同じことをする", async (command, args, want, did) => {
      const { calls, local } = setup();
      expect(await local(command, args)).toStrictEqual(want);
      expect(calls).toStrictEqual(did);
    });

    it("Database tab でない・無いタブは断る", async () => {
      const { local } = setup();
      await refused(local("db.refresh", { tab: "Docs" }), /not a database tab/);
      await refused(local("db.refresh", { tab: "none" }), /No tab/);
    });

    it.each([
      ["エージェントが SQL を実行できない", { run: "none" }, /RUN is none/],
      [
        "エージェントが別の DB のユーザーでログインする",
        { otherUser: true },
        /another database user/,
      ],
    ] as const)("%s接続では、結果と履歴を返さない", async (_, opts, why) => {
      const { calls, local } = setup(opts);
      await refused(local(...exportCsv), why);
      await refused(local(...history), why);
      expect(calls).toStrictEqual([]);
    });

    it("書き出しは、実行している間と、知らない形では断る", async () => {
      await refused(setup({ running: true }).local(...exportCsv), /running/);
      await refused(
        setup().local("db.export", { tab: "main", format: "xml" }),
        /format/,
      );
    });
  });

  describe("リモートの Machine の Pane から", () => {
    it("許していなければ、タブは無いものとして断り、新しくも開かない", async () => {
      const { calls, remote } = setup();
      await refused(remote("db.refresh", { tab: "dbmain" }), /No tab/);
      await refused(remote("db.open", { connection: "shop" }), /allows/);
      expect(calls).toStrictEqual([]);
    });

    it("人が許している間は届く", async () => {
      const { calls, remote } = setup({ granted: true });
      await remote("db.page", { tab: "dbmain", dir: "next" });
      await remote(...exportCsv);
      await remote("db.open", { connection: "shop" });
      expect(calls.map(([name]) => name)).toStrictEqual([
        "page",
        "export",
        "open",
      ]);
    });

    it("操作のたびに聞く Pane があるうちは、結果と履歴を返さない。何も返さない操作と、権限を弱める操作は通す", async () => {
      const { calls, remote } = setup({ granted: true, askEach: true });
      await refused(remote(...exportCsv), /ask the person every time/);
      await refused(remote(...history), /ask the person every time/);
      await remote("db.page", { tab: "dbmain", dir: "prev" });
      await remote("db.elevateEnd", { tab: "dbmain" });
      expect(calls).toStrictEqual([
        ["page", "dbmain", "prev"],
        ["end", "dbmain"],
      ]);
    });
  });
}
