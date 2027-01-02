// `kisui workspace`（#512）：ペインの中のコマンドの頼みを Window が受け、見えるワークスペースの中から相手を決めて、操作に渡すまで。
// どのタブに届くか・キーの行き先を変えてよいかの決まりは、features/workspaces/tabs/reachable_tabs.ts の単体テスト。
import { describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { refKey, type TabRef } from "../src/features/workspaces/refs.ts";
import { createWorkspaceCommands } from "../src/features/workspaces/workspace-commands.ts";
import { T } from "../src/i18n/index.ts";
import {
  askerOf,
  DEVONLY,
  EMPTY,
  REVIEW,
  rowsWith,
  sessionsWith,
  state,
  WS1,
} from "./support/window_commands.ts";
import { key } from "./support/workspaces.ts";

function setup(
  opts: {
    /** キーが今向いているタブか、今いるワークスペースの id */
    keysOn?: string;
    granted?: boolean;
    askEach?: boolean;
    down?: string;
    /** 閉じる頼みへの答え */
    close?: "closed" | "running" | "unsaved" | "changed";
    /** まだ実行していない SQL があるか */
    unrun?: boolean;
    workspaces?: typeof state;
  } = {},
) {
  const calls: unknown[][] = [];
  const call = (...c: unknown[]) => void calls.push(c);
  const ask = askerOf(
    createWorkspaceCommands({
      sessions: sessionsWith(opts.down),
      gws: () => opts.workspaces ?? state,
      rows: () => rowsWith(opts.keysOn),
      browser: true,
      granted: () => opts.granted === true,
      anyAskEach: () => opts.askEach === true,
      appStates: {
        lossOf: (k) =>
          opts.unrun && k === key("db:dbmain")
            ? { name: "unexecuted SQL", what: "SQL" }
            : undefined,
      },
      workspaces: {
        closeWorkspaceNow: async (...args) => {
          call("close", ...args);
          return opts.close ?? "closed";
        },
        moveWorkspace: (...args) => {
          call("move", ...args);
          return args[1] === "down";
        },
        renameWorkspace: (...args) => {
          call("rename", ...args);
          return args[1] === "bad" ? "bad name" : undefined;
        },
        createEmptyWorkspace: (name) => {
          call("new", name);
          return name === "bad" ? { error: "bad name" } : { id: "gnew" };
        },
        showGws: (gid) => call("showGws", gid),
        goRow: (r) => call("goRow", r.gws),
      },
      tabs: {
        activateTab: (gid, ref) => call("show", gid, refKey(ref as TabRef)),
      },
    }),
  );
  return { ask, calls };
}

const badArg = (name: string) => ({ error: T("windowRun.err.arg", { name }) });

describe("kisui workspace list", () => {
  const ws1 = { id: WS1, name: "ws1" };
  const review = { id: REVIEW, name: "review" };
  const empty = { id: EMPTY, name: "empty", tabs: 0 };
  const devonly = { id: DEVONLY, name: "devonly", tabs: 1 };
  const HERE = { current: true, self: true };

  it.each<[string, boolean, unknown[]]>([
    [
      LOCAL,
      false,
      [{ ...ws1, tabs: 3, ...HERE }, { ...review, tabs: 2 }, empty, devonly],
    ],
    // 手元の PC のターミナルとページには届かず、build には allow_pane_to で届く
    [
      "dev-vm",
      false,
      [{ ...ws1, tabs: 1, ...HERE }, { ...review, tabs: 1 }, empty, devonly],
    ],
    [
      "dev-vm",
      true,
      [{ ...ws1, tabs: 3, ...HERE }, { ...review, tabs: 2 }, empty, devonly],
    ],
    ["build", false, [{ ...review, tabs: 1 }, empty]],
  ])(
    "%s のペインからは（許している間か：%s）、届くタブを持つものと空のものだけを、届くタブだけ数えて出す",
    async (from, granted, want) => {
      expect(
        await setup({ granted }).ask("workspace.list", {}, from),
      ).toStrictEqual({ result: { workspaces: want } });
    },
  );
});

describe("kisui workspace new・rename・move", () => {
  it("タブの無いワークスペースを作り、id を返す。名前の決まりに合わなければ、その理由で断る", async () => {
    const { ask, calls } = setup();
    expect(await ask("workspace.new", { name: "api" }, "dev-vm")).toStrictEqual(
      { result: { id: "gnew" } },
    );
    expect(calls).toStrictEqual([["new", "api"]]);
    expect(await ask("workspace.new", { name: "bad" })).toStrictEqual({
      error: "bad name",
    });
    expect(await ask("workspace.new")).toStrictEqual(badArg("name"));
  });

  it("名前か id で指して、名前を変える（空の名前も渡す）", async () => {
    const { ask, calls } = setup();
    for (const [workspace, name] of [
      ["review", "pr"],
      [REVIEW, ""],
    ])
      expect(await ask("workspace.rename", { workspace, name })).toStrictEqual({
        result: { id: REVIEW },
      });
    expect(calls).toStrictEqual([
      ["rename", REVIEW, "pr"],
      ["rename", REVIEW, ""],
    ]);
    expect(
      await ask("workspace.rename", { workspace: "review", name: "bad" }),
    ).toStrictEqual({ error: "bad name" });
  });

  it("上下に動かし、動いたかを返す", async () => {
    const { ask } = setup();
    const move = (dir: string) =>
      ask("workspace.move", { workspace: "review", dir });
    expect(await move("down")).toStrictEqual({
      result: { id: REVIEW, moved: true },
    });
    expect(await move("up")).toStrictEqual({
      result: { id: REVIEW, moved: false },
    });
    expect(await move("left")).toStrictEqual(badArg("dir"));
  });
});

describe("kisui workspace の相手を 1 つに決める", () => {
  it.each<[string, Record<string, unknown>]>([
    ["workspace.rename", { name: "x" }],
    ["workspace.close", {}],
    ["workspace.move", { dir: "up" }],
    ["workspace.show", {}],
  ])(
    "%s は、届くタブの無いワークスペースを、無いものと同じ文で断り、何もしない",
    async (command, args) => {
      const { ask, calls } = setup();
      for (const name of ["devonly", "nope"])
        expect(
          await ask(command, { ...args, workspace: name }, "build"),
        ).toStrictEqual({
          error: T("wsCli.err.noWorkspaceReach", { name, from: "build" }),
        });
      expect(await ask(command, { ...args, workspace: "nope" })).toStrictEqual({
        error: T("wsCli.err.noWorkspace", { name: "nope" }),
      });
      expect(calls).toStrictEqual([]);
    },
  );

  it("同じ名前が 2 つあれば、id を並べて断る", async () => {
    const workspaces = {
      list: state.list.map((g) => ({ ...g, name: "dup" })).slice(0, 2),
    };
    expect(
      await setup({ workspaces }).ask("workspace.move", {
        workspace: "dup",
        dir: "up",
      }),
    ).toStrictEqual({
      error: T("wsCli.err.ambiguous", {
        name: "dup",
        count: 2,
        ids: `${WS1}, ${REVIEW}`,
      }),
    });
  });
});

describe("kisui workspace close", () => {
  it("中のタブごと閉じる。--force も渡す", async () => {
    const { ask, calls } = setup();
    await ask("workspace.close", { workspace: "empty" });
    await ask("workspace.close", { workspace: "review", force: true });
    expect(calls).toStrictEqual([
      ["close", EMPTY, false],
      ["close", REVIEW, "unsaved"],
    ]);
  });

  it("失うものがある・待つ間にタブが増えたなら、断る（コマンドが見分ける code は busy）", async () => {
    const sql = setup({ unrun: true });
    expect(
      await sql.ask("workspace.close", { workspace: "review" }),
    ).toStrictEqual({
      error: T("wsCli.err.held", { name: "review", what: "SQL" }),
      code: "busy",
    });
    expect(sql.calls).toStrictEqual([]);
    for (const close of ["running", "unsaved", "changed"] as const)
      expect(
        await setup({ close }).ask("workspace.close", { workspace: "review" }),
      ).toStrictEqual({
        error: T(`wsCli.err.${close}`, { name: "review" }),
        code: "busy",
      });
  });

  it("リモートのマシンは、届かないタブが 1 つでもあれば閉じられない", async () => {
    const { ask, calls } = setup();
    expect(
      await ask("workspace.close", { workspace: "ws1" }, "dev-vm"),
    ).toStrictEqual({
      error: T("wsCli.err.closeReach", { name: "ws1", from: "dev-vm" }),
    });
    await ask("workspace.close", { workspace: "devonly" }, "dev-vm");
    expect(calls).toStrictEqual([["close", DEVONLY, false]]);
  });

  it("「操作のたびに聞く」ペインがあるうちは、リモートのマシンに、手元の PC のターミナルのタブを含むものを閉じさせない", async () => {
    const { ask, calls } = setup({ granted: true, askEach: true });
    const close = (from: string) =>
      ask("workspace.close", { workspace: "ws1" }, from);
    expect(await close("dev-vm")).toStrictEqual({
      error: T("tabCli.err.askEach"),
    });
    expect(await close(LOCAL)).toHaveProperty("result");
    await ask("workspace.close", { workspace: "devonly" }, "dev-vm");
    expect(calls).toStrictEqual([
      ["close", WS1, false],
      ["close", DEVONLY, false],
    ]);
  });

  it("今いるワークスペースを閉じるとキーが隣へ移るので、リモートのマシンは、キーが自分のターミナルのタブに向いているときか、許している間だけ閉じられる", async () => {
    const close = (
      workspace: string,
      opts: Parameters<typeof setup>[0],
      from = "dev-vm",
    ) => setup(opts).ask("workspace.close", { workspace }, from);
    expect(await close("empty", { keysOn: EMPTY })).toStrictEqual({
      error: T("wsCli.err.closeFocus", { from: "dev-vm" }),
    });
    for (const done of [
      close("empty", {}), // 今いないワークスペース
      close("empty", { keysOn: EMPTY, granted: true }),
      close("empty", { keysOn: EMPTY }, LOCAL),
      close("devonly", { keysOn: "dev-vm:wdev2" }),
    ])
      expect(await done).toHaveProperty("result");
  });
});

describe("kisui workspace show", () => {
  it("そのワークスペースが出しているタブを表示する。タブが無ければ、その行へ移る", async () => {
    const { ask, calls } = setup();
    await ask("workspace.show", { workspace: "review" });
    await ask("workspace.show", { workspace: "empty" });
    expect(calls).toStrictEqual([
      ["show", REVIEW, key("build:wbuild")],
      ["goRow", EMPTY],
    ]);
  });

  it("つながっていないマシンのターミナルのタブを出しているなら、断る", async () => {
    const { ask, calls } = setup({ down: "build" });
    expect(await ask("workspace.show", { workspace: "review" })).toStrictEqual({
      error: T("err.session.notConnected", { machine: "build" }),
    });
    expect(calls).toStrictEqual([]);
  });

  it("リモートのマシンは、キーが自分のターミナルのタブに向いていて、行き先も自分のターミナルのタブのときか、許している間だけ通る", async () => {
    const show = (workspace: string, opts: Parameters<typeof setup>[0] = {}) =>
      setup(opts).ask("workspace.show", { workspace }, "dev-vm");
    const keysOn = "dev-vm:wdev";
    for (const refused of [
      show("devonly"),
      show("review", { keysOn }), // 行き先が、ほかのマシンのターミナルのタブ
      show("empty", { keysOn }), // 行き先が、タブの無い画面（手元の PC のもの）
    ])
      expect(await refused).toStrictEqual({
        error: T("wsCli.err.focus", { from: "dev-vm" }),
      });
    for (const done of [
      show("devonly", { keysOn }),
      show("empty", { granted: true }),
    ])
      expect(await done).toHaveProperty("result");
  });
});
