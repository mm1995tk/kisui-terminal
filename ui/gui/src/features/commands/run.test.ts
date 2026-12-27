import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

// node では solid-js がサーバー用に解決されるので、ブラウザー用に向け直す（compose.test.ts と同じ。読み込む前に向け直す）
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});

const { createCommandRunner } = await import("./run.ts");

/** どの名前を引いても、何もしない関数を返す偽物（over は、その名前だけ差し替える）。 */
function stub(over: Record<string, unknown> = {}): never {
  return new Proxy(over, {
    get: (t, k) => (k in t ? t[k as string] : () => undefined),
  }) as never;
}

/** DB のタブを出しているか（tab）を決めて、コマンドを動かす道具を作る。 */
function setup(tab: { id: string } | undefined) {
  const seen: string[] = [];
  const run = createCommandRunner({
    workspaces: stub({
      cannot: (title: string) => void seen.push(`cannot ${title}`),
    }),
    tabs: stub(),
    emptyTabs: stub(),
    tabPanes: stub(),
    beside: stub(),
    detach: stub(),
    terminals: stub(),
    browserTabs: stub(),
    shownPages: stub(),
    pages: stub(),
    db: stub({
      shownDbTab: () => tab,
      reloadCatalog: (id: string) => void seen.push(`reload ${id}`),
      reloadStructure: (id: string) => void seen.push(`reloadStructure ${id}`),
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
    bookmarks: stub(),
    workspaceContext: stub(),
    downloads: stub(),
    updates: stub(),
    mascot: stub(),
    scale: stub(),
    proxy: stub(),
    os: stub(),
    setFocusError: () => undefined,
    showToast: () => undefined,
    focusTerminal: () => void seen.push("focusTerminal"),
    ui: stub({ focusAppSide: () => void seen.push("focusAppSide") }),
  });
  return { seen, runCommand: run.runCommand };
}

describe("db.tree（サイドバーの木にキーを向ける。#374）", () => {
  it("DB のタブを出していなければ、キーを向けず、その旨を伝える", () => {
    const { seen, runCommand } = setup(undefined);
    runCommand({ id: "db.tree" });
    assert.deepEqual(seen, ["cannot " + "No database tab is shown"]);
  });

  it("DB のタブを出していれば、続けて 2 回実行しても、2 回とも木にキーを向ける（出し隠しではない）", () => {
    const { seen, runCommand } = setup({ id: "t1" });
    runCommand({ id: "db.tree" });
    runCommand({ id: "db.tree" });
    assert.deepEqual(seen, ["focusAppSide", "focusAppSide"]);
  });

  it("db.refresh は木を読み直し、キーを入力欄に向ける（木にはキーを向けない）", () => {
    const { seen, runCommand } = setup({ id: "t1" });
    runCommand({ id: "db.refresh" });
    assert.deepEqual(seen, [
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
    assert.deepEqual(seen, ["cannot " + "No database tab is shown"]);
  });

  it("テーブルを選んだタブなら切り替える", () => {
    const { seen, runCommand } = setup({ id: "t1" });
    runCommand({ id: "db.view" });
    assert.deepEqual(seen, ["showView t1"]);
  });

  it("テーブルを選んでいないタブ（切り替えが無い）なら、その旨を伝える", () => {
    const { seen, runCommand } = setup({ id: "t2" });
    runCommand({ id: "db.view" });
    assert.deepEqual(seen, ["showView t2", "cannot " + "No table is chosen"]);
  });
});

describe("db.result・db.closeResult（結果のタブの切り替えと、閉じる。#404）", () => {
  it("DB のタブを出していなければ、何もせず、その旨を伝える", () => {
    const { seen, runCommand } = setup(undefined);
    runCommand({ id: "db.result", arg: "next" });
    runCommand({ id: "db.closeResult" });
    assert.deepEqual(seen, [
      "cannot " + "No database tab is shown",
      "cannot " + "No database tab is shown",
    ]);
  });

  it("d ] は次、d [ は前の結果のタブへ", () => {
    const { seen, runCommand } = setup({ id: "t1" });
    runCommand({ id: "db.result", arg: "next" });
    runCommand({ id: "db.result", arg: "prev" });
    assert.deepEqual(seen, ["stepResultTab t1 1", "stepResultTab t1 -1"]);
  });

  it("d x は、出している結果のタブを閉じる", () => {
    const { seen, runCommand } = setup({ id: "t1" });
    runCommand({ id: "db.closeResult" });
    assert.deepEqual(seen, ["closeResult t1"]);
  });
});

describe("db.elevate・db.elevateEnd（権限を時間を決めて強める・元に戻す。#383）", () => {
  it("DB のタブを出していなければ、何もせず、その旨を伝える", () => {
    const { seen, runCommand } = setup(undefined);
    runCommand({ id: "db.elevate" });
    runCommand({ id: "db.elevateEnd" });
    assert.deepEqual(seen, [
      "cannot " + "No database tab is shown",
      "cannot " + "No database tab is shown",
    ]);
  });

  it("d p は出している DB のタブの接続の強める Dialog を出し、d P は元に戻す", () => {
    const { seen, runCommand } = setup({ id: "t1" });
    runCommand({ id: "db.elevate" });
    runCommand({ id: "db.elevateEnd" });
    assert.deepEqual(seen, ["openElevate t1", "endElevation t1"]);
  });
});

describe("tab.panes（ペインの Dialog。リーダーの p）と app.window（App の Dialog。リーダーの a）", () => {
  /** 出しているタブ（shown）を決めて、コマンドを動かす道具を作る。Dialog があるのは windows の種類だけ。 */
  function setupWindows(shown: {
    browser?: boolean;
    db?: boolean;
    terminal?: boolean;
    detached?: boolean;
  }) {
    const seen: string[] = [];
    const windows = ["browser", "db"];
    const run = createCommandRunner({
      workspaces: stub({
        focus: () => (shown.terminal ? { target: "local", id: "w1" } : null),
        cannot: (title: string, text: string) =>
          void seen.push(`cannot ${title} / ${text}`),
      }),
      tabs: stub(),
      emptyTabs: stub(),
      tabPanes: stub(),
      beside: stub(),
      detach: stub({
        shown: () =>
          shown.browser || shown.db || shown.terminal ? "tab" : undefined,
        reveal: () => {
          if (shown.detached) seen.push("reveal");
          return !!shown.detached;
        },
      }),
      terminals: stub(),
      browserTabs: stub(),
      shownPages: stub(),
      pages: stub({
        shownBrowserTab: () => (shown.browser ? "b1" : undefined),
      }),
      db: stub({ shownDbTab: () => (shown.db ? { id: "d1" } : undefined) }),
      bookmarks: stub(),
      workspaceContext: stub(),
      downloads: stub(),
      updates: stub(),
      mascot: stub(),
      scale: stub(),
      proxy: stub(),
      os: stub(),
      setFocusError: () => undefined,
      showToast: () => undefined,
      focusTerminal: () => undefined,
      ui: stub({
        openPanes: () => void seen.push("open panes"),
        openAppWindow: (kind: string) => {
          if (!windows.includes(kind)) return false;
          seen.push(`open ${kind}`);
          return true;
        },
      }),
    });
    return { seen, runCommand: run.runCommand };
  }

  it("p は、どの種類のペインにキーがあっても、ペインの Dialog を 1 回で開く", () => {
    for (const shown of [
      { terminal: true },
      { browser: true, terminal: true },
      { browser: true },
      { db: true },
    ]) {
      const { seen, runCommand } = setupWindows(shown);
      runCommand({ id: "tab.panes" });
      assert.deepEqual(seen, ["open panes"]);
    }
  });

  it("p は、Detached Window に出しているタブなら、その Window を前に出す。タブを出していなければ、その旨を伝える", () => {
    const out = setupWindows({ browser: true, detached: true });
    out.runCommand({ id: "tab.panes" });
    assert.deepEqual(out.seen, ["reveal"]);
    const none = setupWindows({});
    none.runCommand({ id: "tab.panes" });
    assert.deepEqual(none.seen, [
      "cannot No panes here / " +
        "No tab is shown. Press n after the leader to create one.",
    ]);
  });

  it("a は、裏にほかの種類のタブがあっても、キーを向けている App の Dialog を開く（#458・#459）", () => {
    for (const [shown, kind] of [
      [{ db: true, terminal: true }, "db"],
      [{ db: true }, "db"],
      [{ browser: true, terminal: true }, "browser"],
      [{ browser: true, db: true }, "browser"],
    ] as const) {
      const { seen, runCommand } = setupWindows(shown);
      runCommand({ id: "app.window" });
      assert.deepEqual(seen, [`open ${kind}`]);
    }
  });

  it("a は、Detached Window に出している、並べていないタブなら、状態を持つ Main Window で開く", () => {
    const { seen, runCommand } = setupWindows({ db: true, detached: true });
    runCommand({ id: "app.window" });
    assert.deepEqual(seen, ["open db"]);
  });

  it("a は、Dialog の無い App（ターミナル）と、タブの無い所では、開かずに p を案内する", () => {
    for (const shown of [{ terminal: true }, {}]) {
      const { seen, runCommand } = setupWindows(shown);
      runCommand({ id: "app.window" });
      assert.deepEqual(seen, [
        "cannot This app has no dialog / Press p after the leader for the panes.",
      ]);
    }
  });
});
