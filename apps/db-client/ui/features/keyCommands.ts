// DB のタブのコマンド（db.*）が何をするか。キーの割り当てと名前は kisui の表（desktop/src/features/commands/commands.ts）にある。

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

  /** どの名前を引いても、何もしない関数を返す偽物（over は、その名前だけ差し替える）。 */
  function stub(over: Record<string, unknown> = {}): never {
    return new Proxy(over, {
      get: (t, k) => (k in t ? t[k as string] : () => undefined),
    }) as never;
  }

  /** DB のタブを出しているか（tab）を決めて、コマンドを動かす道具を作る。 */
  function setup(tab: { id: string } | undefined) {
    const seen: string[] = [];
    const runCommand = createDbKeyCommands({
      db: stub({
        shownDbTab: () => tab,
        reloadCatalog: (id: string) => void seen.push(`reload ${id}`),
        reloadStructure: (id: string) =>
          void seen.push(`reloadStructure ${id}`),
        stepResultTab: (id: string, step: number) =>
          void seen.push(`stepResultTab ${id} ${step}`),
        closeResult: (id: string) => {
          seen.push(`closeResult ${id}`);
          return true;
        },
        openElevate: (id: string) => void seen.push(`openElevate ${id}`),
        endElevation: (id: string) => void seen.push(`endElevation ${id}`),
        showView: (id: string) => {
          seen.push(`showView ${id}`);
          return id === "t1";
        },
      }),
      cannot: (title) => void seen.push(`cannot ${title}`),
      focusTerminal: () => void seen.push("focusTerminal"),
      focusAppSide: () => void seen.push("focusAppSide"),
    });
    return { seen, runCommand };
  }

  describe("db.tree（サイドバーの木にキーを向ける。#374）", () => {
    it("DB のタブを出していなければ、キーを向けず、その旨を伝える", () => {
      const { seen, runCommand } = setup(undefined);
      runCommand({ id: "db.tree" });
      expect(seen).toStrictEqual(["cannot " + "No database tab is shown"]);
    });

    it("DB のタブを出していれば、続けて 2 回実行しても、2 回とも木にキーを向ける（出し隠しではない）", () => {
      const { seen, runCommand } = setup({ id: "t1" });
      runCommand({ id: "db.tree" });
      runCommand({ id: "db.tree" });
      expect(seen).toStrictEqual(["focusAppSide", "focusAppSide"]);
    });

    it("db.refresh は木を読み直し、キーを入力欄に向ける（木にはキーを向けない）", () => {
      const { seen, runCommand } = setup({ id: "t1" });
      runCommand({ id: "db.refresh" });
      expect(seen).toStrictEqual([
        "reload t1",
        "reloadStructure t1",
        "focusTerminal",
      ]);
    });
  });

  describe("db.view（結果の場所のデータと Structure の切り替え。#379）", () => {
    it("DB のタブを出していなければ、切り替えず、その旨を伝える", () => {
      const { seen, runCommand } = setup(undefined);
      runCommand({ id: "db.view" });
      expect(seen).toStrictEqual(["cannot " + "No database tab is shown"]);
    });

    it("テーブルを選んだタブなら切り替える", () => {
      const { seen, runCommand } = setup({ id: "t1" });
      runCommand({ id: "db.view" });
      expect(seen).toStrictEqual(["showView t1"]);
    });

    it("テーブルを選んでいないタブ（切り替えが無い）なら、その旨を伝える", () => {
      const { seen, runCommand } = setup({ id: "t2" });
      runCommand({ id: "db.view" });
      expect(seen).toStrictEqual([
        "showView t2",
        "cannot " + "No table is chosen",
      ]);
    });
  });

  describe("db.result・db.closeResult（結果のタブの切り替えと、閉じる。#404）", () => {
    it("DB のタブを出していなければ、何もせず、その旨を伝える", () => {
      const { seen, runCommand } = setup(undefined);
      runCommand({ id: "db.result", arg: "next" });
      runCommand({ id: "db.closeResult" });
      expect(seen).toStrictEqual([
        "cannot " + "No database tab is shown",
        "cannot " + "No database tab is shown",
      ]);
    });

    it("d ] は次、d [ は前の結果のタブへ", () => {
      const { seen, runCommand } = setup({ id: "t1" });
      runCommand({ id: "db.result", arg: "next" });
      runCommand({ id: "db.result", arg: "prev" });
      expect(seen).toStrictEqual(["stepResultTab t1 1", "stepResultTab t1 -1"]);
    });

    it("d x は、出している結果のタブを閉じる", () => {
      const { seen, runCommand } = setup({ id: "t1" });
      runCommand({ id: "db.closeResult" });
      expect(seen).toStrictEqual(["closeResult t1"]);
    });
  });

  describe("db.elevate・db.elevateEnd（権限を時間を決めて強める・元に戻す。#383）", () => {
    it("DB のタブを出していなければ、何もせず、その旨を伝える", () => {
      const { seen, runCommand } = setup(undefined);
      runCommand({ id: "db.elevate" });
      runCommand({ id: "db.elevateEnd" });
      expect(seen).toStrictEqual([
        "cannot " + "No database tab is shown",
        "cannot " + "No database tab is shown",
      ]);
    });

    it("d p は出している DB のタブの接続の強める Dialog を出し、d P は元に戻す", () => {
      const { seen, runCommand } = setup({ id: "t1" });
      runCommand({ id: "db.elevate" });
      runCommand({ id: "db.elevateEnd" });
      expect(seen).toStrictEqual(["openElevate t1", "endElevation t1"]);
    });
  });
}
