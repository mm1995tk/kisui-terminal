// DB のタブのコマンド（db.*）が何をするか。キーの割り当てと名前は kisui の表（app/desktop/src/features/commands/commands.ts）にある。

import { T } from "../i18n/index.ts";
import type { AppCommand } from "#desktop/features/apps/commands.ts";
import type { DbTabs } from "./controller.ts";

/** DB のコマンドを動かす関数を作る。 */
export function createDbKeyCommands(deps: {
  db: Pick<
    DbTabs,
    | "shownDbTab"
    | "openPicker"
    | "reloadCatalog"
    | "openExport"
    | "openHistory"
    | "stepPage"
    | "stepResultTab"
    | "closeResult"
    | "reloadStructure"
    | "showView"
    | "openElevate"
    | "endElevation"
  >;
  /** できないことを伝える */
  cannot: (title: string, text: string) => void;
  /** サイドバーの木にキーを向ける（閉じているサイドバーは開く） */
  focusAppSide: () => void;
  /** 今のペインの入力欄にキーを向ける */
  focusTerminal: () => void;
}): (c: AppCommand<"db">) => void {
  const { db, cannot } = deps;
  return (c) => {
    if (c.id === "db.open") {
      db.openPicker();
      return;
    }
    // ほかは、出している DB のタブに行う
    const tab = db.shownDbTab();
    if (!tab) {
      cannot(T("cannot.dbTree.title"), T("cannot.dbTree.text"));
      return;
    }
    switch (c.id) {
      case "db.tree":
      case "db.refresh": {
        // サイドバーの木（#348・#374）の操作
        // db.tree は木にキーを向ける（キーだけで j k と Enter に移れる。閉じているサイドバーは開く）。入力欄へは木の Esc で戻る
        if (c.id === "db.tree") {
          deps.focusAppSide();
          break;
        }
        if (c.id === "db.refresh") {
          void db.reloadCatalog(tab.id);
          // 選んだテーブルの構造（#379）も聞き直す
          db.reloadStructure(tab.id);
        }
        deps.focusTerminal();
        break;
      }
      case "db.export":
      case "db.history": {
        // 結果の書き出しと履歴の呼び出し（#349）
        if (c.id === "db.history") {
          void db.openHistory(tab.id);
          break;
        }
        if (!db.openExport(tab.id))
          cannot(T("cannot.dbExport.title"), T("cannot.dbExport.text"));
        break;
      }
      case "db.view": {
        // 結果の場所の「データ」と「Structure」の切り替え（#379）：木でテーブルを選んだ DB のタブを出している間だけ
        if (!db.showView(tab.id))
          cannot(T("cannot.dbView.title"), T("cannot.dbView.text"));
        break;
      }
      case "db.elevate":
      case "db.elevateEnd": {
        // 権限を、時間を決めて強める・時間の前に戻す（#383）。その接続（の変種）の権限に行う
        if (c.id === "db.elevate") void db.openElevate(tab.id);
        else void db.endElevation(tab.id);
        break;
      }
      case "db.page": {
        // 結果のページ送り（#373）。実行している間に押した分は、結果が来てから順に送る（controller.ts の queuedSteps）
        const step = c.arg === "prev" ? "prev" : "next";
        const why = db.stepPage(tab.id, step);
        if (why === "none")
          cannot(T("cannot.dbPage.title"), T("cannot.dbPage.none"));
        else if (why === "edge")
          cannot(
            T("cannot.dbPage.title"),
            T(
              step === "next" ? "cannot.dbPage.noNext" : "cannot.dbPage.noPrev",
            ),
          );
        break;
      }
      case "db.result":
      case "db.closeResult": {
        // 結果のタブ（#404）の切り替えと、閉じる。端のタブ・タブが無いときは何もしない
        if (c.id === "db.result")
          db.stepResultTab(tab.id, c.arg === "prev" ? -1 : 1);
        else db.closeResult(tab.id);
        break;
      }
    }
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  type Deps = Parameters<typeof createDbKeyCommands>[0];

  /** DB のタブ shown を出しているとき（省くと出していない）に、コマンドを順に実行する。行ったことの並びを返す。 */
  function run(shown: string | undefined, ...commands: AppCommand<"db">[]) {
    const seen: string[] = [];
    // db のどの操作も、名前と引数を覚える。showView だけは、テーブルを選んでいるタブ t1 でだけ切り替わる
    const db = new Proxy(
      {},
      {
        get: (_, name) =>
          name === "shownDbTab"
            ? () => (shown ? { id: shown } : undefined)
            : (...args: unknown[]) => {
                seen.push([name, ...args].join(" "));
                return args[0] === "t1";
              },
      },
    ) as Deps["db"];
    const runCommand = createDbKeyCommands({
      db,
      cannot: (title) => void seen.push(`cannot: ${title}`),
      focusTerminal: () => void seen.push("focusTerminal"),
      focusAppSide: () => void seen.push("focusAppSide"),
    });
    for (const c of commands) runCommand(c);
    return seen;
  }

  describe("DB のタブのコマンド", () => {
    it.each<[string, AppCommand<"db">, string[]]>([
      // サイドバーの木にキーを向ける（#374）
      ["木にキーを向ける", { id: "db.tree" }, ["focusAppSide"]],
      [
        "木を読み直し、キーを入力欄に向ける（木には向けない）",
        { id: "db.refresh" },
        ["reloadCatalog t1", "reloadStructure t1", "focusTerminal"],
      ],
      // データと Structure（#379）
      ["データと Structure を切り替える", { id: "db.view" }, ["showView t1"]],
      // 結果のタブ（#404）
      [
        "次の結果のタブ",
        { id: "db.result", arg: "next" },
        ["stepResultTab t1 1"],
      ],
      [
        "前の結果のタブ",
        { id: "db.result", arg: "prev" },
        ["stepResultTab t1 -1"],
      ],
      ["結果のタブを閉じる", { id: "db.closeResult" }, ["closeResult t1"]],
      // 権限を時間を決めて強める・元に戻す（#383）
      ["強める Dialog を出す", { id: "db.elevate" }, ["openElevate t1"]],
      ["元に戻す", { id: "db.elevateEnd" }, ["endElevation t1"]],
    ])(
      "%s。DB のタブを出していなければ、何もせず、その旨を伝える",
      (_, command, want) => {
        expect(run("t1", command)).toStrictEqual(want);
        expect(run(undefined, command)).toStrictEqual([
          "cannot: No database tab is shown",
        ]);
      },
    );

    it("木にキーを向けるのは、続けて 2 回実行しても同じ（出し隠しではない）", () => {
      expect(run("t1", { id: "db.tree" }, { id: "db.tree" })).toStrictEqual([
        "focusAppSide",
        "focusAppSide",
      ]);
    });

    it("テーブルを選んでいないタブで db.view を実行したら、その旨を伝える", () => {
      expect(run("t2", { id: "db.view" })).toStrictEqual([
        "showView t2",
        "cannot: No table is chosen",
      ]);
    });
  });
}
