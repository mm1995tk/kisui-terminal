// `kisui tab`（#511）：ペインの中のコマンドの頼みを Window が受け、届くタブの中から相手を決めて、タブの操作に渡すまで。
// どのタブに届くか・キーの行き先を変えてよいかの決まりは、features/workspaces/tabs/reachable_tabs.ts の単体テスト。
import { describe, expect, it } from "vitest";

import { refKey, type TabRef } from "../src/features/workspaces/refs.ts";
import { createTabCommands } from "../src/features/workspaces/tabs/tab-commands.ts";
import { T } from "../src/i18n/index.ts";
import {
  askerOf,
  REVIEW,
  rowsWith,
  sessionsWith,
  state,
  WS1,
} from "./support/window_commands.ts";
import { key } from "./support/workspaces.ts";

function setup(
  opts: {
    /** キーが今向いているタブ */
    keysOn?: string;
    granted?: boolean;
    askEach?: boolean;
    down?: string;
    /** ターミナルのタブを閉じる頼みへの答え */
    close?: "closed" | "running" | "unsaved";
    /** まだ実行していない SQL があるか */
    unrun?: boolean;
  } = {},
) {
  const calls: unknown[][] = [];
  const call = (...c: unknown[]) => void calls.push(c);
  const ask = askerOf(
    createTabCommands({
      sessions: sessionsWith(opts.down),
      gws: () => state,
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
      tabs: {
        activateTab: (gid, ref) => call("show", gid, refKey(ref as TabRef)),
        closeContent: (ref) => call("close", refKey(ref)),
        closeTermTabNow: async (...args) => {
          call("closeTerm", ...args);
          return opts.close ?? "closed";
        },
        setTabName: async (...args) => call("rename", ...args),
        moveTabByStep: (...args) => {
          call("step", ...args);
          return args[2] === "down";
        },
        moveTabToWorkspace: (...args) => {
          call("moveTo", ...args);
          return true;
        },
      },
    }),
  );
  return { ask, calls };
}

const badArg = (name: string) => ({ error: T("windowRun.err.arg", { name }) });

describe("kisui tab list", () => {
  it("届くタブを、サイドバーの並びの順に出す。頼んだペインのタブには self が付く", async () => {
    const ws1 = { workspace: WS1, workspaceName: "ws1" };
    const review = { workspace: REVIEW, workspaceName: "review" };
    expect(await setup().ask("tab.list", {}, "dev-vm", "wdev2")).toStrictEqual({
      result: {
        tabs: [
          {
            id: "wdev",
            name: "repo",
            kind: "terminal",
            ...ws1,
            machine: "dev",
          },
          {
            id: "wbuild",
            name: "ci",
            kind: "terminal",
            ...review,
            machine: "build",
            shown: true,
          },
          {
            id: "wdev2",
            name: "logs",
            kind: "terminal",
            workspace: "gdddddddddd",
            workspaceName: "devonly",
            machine: "dev",
            shown: true,
            self: true,
          },
        ],
      },
    });
  });

  it("--workspace は、名前か id で 1 つのワークスペースに絞る。無ければ断る", async () => {
    const { ask } = setup();
    for (const workspace of ["review", REVIEW])
      expect(await ask("tab.list", { workspace })).toMatchObject({
        result: {
          tabs: [
            { id: "wbuild", kind: "terminal", machine: "build" },
            { id: "dbmain", kind: "database", machine: "local" },
          ],
        },
      });
    expect(await ask("tab.list", { workspace: "nope" })).toStrictEqual({
      error: T("tabCli.err.noWorkspace", { name: "nope" }),
    });
  });
});

describe("kisui tab rename・move", () => {
  it("名前を確かめてから変える。空の名前は、自動の名前に戻す頼み", async () => {
    const { ask, calls } = setup();
    for (const [tab, name] of [
      ["ci", "build"],
      ["tpage", ""],
    ])
      expect(await ask("tab.rename", { tab, name })).toHaveProperty("result");
    expect(calls).toStrictEqual([
      ["rename", REVIEW, key("build:wbuild"), "build"],
      ["rename", WS1, key("page:tpage"), ""],
    ]);
    expect(await ask("tab.rename", { tab: "ci", name: "a\nb" })).toStrictEqual({
      error: T("rename.err.control"),
    });
    expect(await ask("tab.rename", { tab: "ci" })).toStrictEqual(
      badArg("name"),
    );
    expect(calls.length).toBe(2);
  });

  it("ワークスペースの中で 1 つ動かし、動いたかを返す", async () => {
    const { ask } = setup();
    for (const [dir, moved] of [
      ["down", true],
      ["up", false],
    ])
      expect(await ask("tab.move", { tab: "ci", dir })).toStrictEqual({
        result: { id: "wbuild", moved },
      });
    expect(await ask("tab.move", { tab: "ci", dir: "left" })).toStrictEqual(
      badArg("dir"),
    );
  });
});

describe("kisui tab close", () => {
  it("ページと DB のタブはそのまま閉じ、ターミナルのタブは Dialog を出さずに閉じる", async () => {
    const { ask, calls } = setup();
    await ask("tab.close", { tab: "Docs" });
    await ask("tab.close", { tab: "dbmain" });
    await ask("tab.close", { tab: "ci" });
    await ask("tab.close", { tab: "ci", force: true });
    expect(calls).toStrictEqual([
      ["close", key("page:tpage")],
      ["close", key("db:dbmain")],
      ["closeTerm", "build", "wbuild", false],
      ["closeTerm", "build", "wbuild", "unsaved"],
    ]);
  });

  it("失うものがあれば、--force を案内して断る（コマンドが見分ける code は busy）", async () => {
    const sql = setup({ unrun: true });
    expect(await sql.ask("tab.close", { tab: "dbmain" })).toStrictEqual({
      error: T("tabCli.err.held", { tab: "main", what: "SQL" }),
      code: "busy",
    });
    expect(sql.calls).toStrictEqual([]);
    await sql.ask("tab.close", { tab: "dbmain", force: true });
    expect(sql.calls.length).toBe(1);

    for (const close of ["running", "unsaved"] as const)
      expect(
        await setup({ close }).ask("tab.close", { tab: "ci" }),
      ).toStrictEqual({
        error: T(`tabCli.err.${close}`, { tab: "ci" }),
        code: "busy",
      });
  });

  it("「操作のたびに聞く」ペインがあるうちは、リモートのマシンに、手元の PC のターミナルのタブを閉じさせない", async () => {
    const { ask, calls } = setup({ granted: true, askEach: true });
    expect(await ask("tab.close", { tab: "wlocal" }, "dev-vm")).toStrictEqual({
      error: T("tabCli.err.askEach"),
    });
    expect(calls).toStrictEqual([]);
    await ask("tab.close", { tab: "wdev" }, "dev-vm");
    await ask("tab.close", { tab: "wlocal" });
    expect(calls.length).toBe(2);
  });
});

describe("kisui tab show・move --to（キーの行き先を変える）", () => {
  it("そのタブを表示する", async () => {
    const { ask, calls } = setup();
    expect(await ask("tab.show", { tab: "main" })).toStrictEqual({
      result: { id: "dbmain" },
    });
    expect(calls).toStrictEqual([["show", REVIEW, key("db:dbmain")]]);
  });

  it("名前か id で指したワークスペースへ移す。今のワークスペースと、無いワークスペースは断る", async () => {
    const { ask, calls } = setup();
    expect(
      await ask("tab.moveTo", { tab: "ci", workspace: "ws1" }),
    ).toStrictEqual({ result: { id: "wbuild", workspace: WS1 } });
    expect(calls).toStrictEqual([["moveTo", key("build:wbuild"), WS1]]);
    expect(
      await ask("tab.moveTo", { tab: "ci", workspace: "review" }),
    ).toStrictEqual({
      error: T("tabCli.err.sameWorkspace", { tab: "ci", workspace: "review" }),
    });
    expect(
      await ask("tab.moveTo", { tab: "ci", workspace: "nope" }),
    ).toStrictEqual({ error: T("tabCli.err.noWorkspace", { name: "nope" }) });
  });

  it.each([
    ["tab.show", { tab: "wdev" }],
    ["tab.moveTo", { tab: "wdev", workspace: "review" }],
  ])(
    "%s は、リモートのマシンからは、キーがそのマシンのターミナルのタブに向いているときか、許している間だけ通る",
    async (command, args) => {
      const no = setup();
      expect(await no.ask(command, args, "dev-vm")).toStrictEqual({
        error: T("tabCli.err.focus", { from: "dev-vm" }),
      });
      expect(no.calls).toStrictEqual([]);
      for (const opts of [{ keysOn: "dev-vm:wdev" }, { granted: true }])
        expect(await setup(opts).ask(command, args, "dev-vm")).toMatchObject({
          result: { id: "wdev" },
        });
    },
  );
});

describe("どの操作にも共通の断り", () => {
  it.each<[string, Record<string, unknown>]>([
    ["tab.rename", { name: "x" }],
    ["tab.close", {}],
    ["tab.move", { dir: "up" }],
    ["tab.moveTo", { workspace: "review" }],
    ["tab.show", {}],
  ])(
    "%s は、届かないタブを、無いタブと同じ文で断り、何もしない",
    async (command, args) => {
      const { ask, calls } = setup();
      for (const tab of ["tpage", "nope"])
        expect(await ask(command, { ...args, tab }, "dev-vm")).toStrictEqual({
          error: T("tabCli.err.noTabReach", { tab, from: "dev-vm" }),
        });
      expect(calls).toStrictEqual([]);
    },
  );

  it.each([
    ["tab.rename", { tab: "ci", name: "x" }],
    ["tab.show", { tab: "ci" }],
  ])(
    "%s は、つながっていないマシンのターミナルのタブを断る",
    async (command, args) => {
      const { ask, calls } = setup({ down: "build" });
      expect(await ask(command, args)).toStrictEqual({
        error: T("err.session.notConnected", { machine: "build" }),
      });
      expect(calls).toStrictEqual([]);
    },
  );
});
