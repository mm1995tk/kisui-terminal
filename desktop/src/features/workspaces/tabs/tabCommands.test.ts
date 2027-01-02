import { assert, describe, expect, it } from "vitest";

import {
  WindowCommandError,
  type WindowCaller,
} from "../../commands/windowRun.ts";
import type { Machine } from "../../sessions/machines.ts";
import { LOCAL } from "../../sessions/native.ts";
import { browserKey, dbKey, refKey, termKey, type GwsState } from "../model.ts";
import type { Row } from "../rows.ts";
import { createTabCommands, findTabs, tabEntries } from "./tabCommands.ts";

// Workspace 2 つ：ws1 に手元の PC の Terminal tab・dev の Terminal tab・Browser tab、review に build の Terminal tab・Database tab
const state: GwsState = {
  list: [
    {
      id: "gaaaaaaaaaa",
      name: "",
      num: 1,
      tabs: [
        { kind: "term", target: LOCAL, ws: "wlocal", title: "" },
        { kind: "term", target: "dev-vm", ws: "wdev", title: "" },
        { kind: "browser", id: "tpage" },
      ],
    },
    {
      id: "gbbbbbbbbbb",
      name: "review",
      num: 2,
      tabs: [
        { kind: "term", target: "build", ws: "wbuild", title: "" },
        { kind: "db", id: "dbmain", target: "dev-vm", connection: "main" },
      ],
    },
  ],
};

/** Sidebar の行の、ここで使う分だけ。 */
const row = (
  gws: string,
  shown: string,
  items: [string, string][],
  focused = false,
): Row =>
  ({
    gws,
    tabs: {
      shown,
      active: shown,
      focused,
      items: items.map(([key, title]) => ({ key, title })),
    },
  }) as unknown as Row;

/** 今いるのは ws1 で、表示している（キーが向いている）のは shown1 の Tab。 */
const rowsOn = (shown1: string): Row[] => [
  row(
    "gaaaaaaaaaa",
    shown1,
    [
      [termKey(LOCAL, "wlocal"), "repo"],
      [termKey("dev-vm", "wdev"), "repo"],
      [browserKey("tpage"), "Docs"],
    ],
    true,
  ),
  row("gbbbbbbbbbb", dbKey("dbmain"), [
    [termKey("build", "wbuild"), "ci"],
    [dbKey("dbmain"), "main"],
  ]),
];

const rows: Row[] = rowsOn(termKey(LOCAL, "wlocal"));

const machines: Machine[] = [
  { target: "dev-vm", name: "dev", allowPaneTo: ["build"] },
  { target: "build" },
];

function setup(
  opts: {
    granted?: boolean;
    askEach?: boolean;
    down?: string[];
    close?: "closed" | "running" | "unsaved";
    /** まだ実行していない SQL がある DB のタブの id */
    unrun?: string;
    rows?: Row[];
  } = {},
) {
  const calls: unknown[][] = [];
  const table = createTabCommands({
    sessions: {
      states: () =>
        Object.fromEntries(
          [LOCAL, "dev-vm", "build"].map((t) => [
            t,
            opts.down?.includes(t)
              ? { kind: "disconnected" }
              : { kind: "connected" },
          ]),
        ) as never,
      machines: () => machines,
      labelOf: (t) => (t === LOCAL ? "Local" : t),
    },
    gws: () => state,
    rows: () => opts.rows ?? rows,
    browser: true,
    granted: () => opts.granted === true,
    anyAskEach: () => opts.askEach === true,
    appStates: {
      lossOf: (key) =>
        opts.unrun !== undefined && key === dbKey(opts.unrun)
          ? { name: "unexecuted SQL", what: "SQL" }
          : undefined,
    },
    tabs: {
      activateTab: (gid, ref) => calls.push(["show", gid, ref.kind]),
      closeContent: (ref) => calls.push(["closeContent", refKey(ref)]),
      closeTermTabNow: async (target, ws, force) => {
        calls.push(["closeTerm", target, ws, force]);
        return opts.close ?? "closed";
      },
      setTabName: async (gid, key, name) => {
        calls.push(["rename", gid, key, name]);
      },
      moveTabByStep: (gid, key, dir) => {
        calls.push(["step", gid, key, dir]);
        return dir === "down";
      },
      moveTabToWorkspace: (key, gid) => {
        calls.push(["moveTo", key, gid]);
        return true;
      },
    },
  });
  const caller = (from: string, tab = ""): WindowCaller => ({
    from,
    pane: "t1",
    tab,
    signal: new AbortController().signal,
  });
  const run = (
    command: string,
    args: Record<string, unknown>,
    from = LOCAL,
    tab = "",
  ) => table[command].run(args, caller(from, tab));
  return { calls, run };
}

/** 断りの文。断らなければ落ちる。 */
async function refusal(p: () => unknown): Promise<WindowCommandError> {
  try {
    await p();
  } catch (e) {
    assert(e instanceof WindowCommandError, String(e));
    return e;
  }
  expect.unreachable("not refused");
}

const ids = (r: unknown) =>
  (r as { tabs: { id: string }[] }).tabs.map((t) => t.id);

describe("kisui tab の、指せる Tab", () => {
  it("Sidebar の行から、id・名前・Machine を並びの順に作る（Browser tab と Database tab は手元の PC の Tab）", () => {
    expect(
      tabEntries(state, rows).map((e) => [
        e.id,
        e.name,
        e.target,
        e.shown,
        e.focused,
      ]),
    ).toStrictEqual([
      ["wlocal", "repo", LOCAL, true, true],
      ["wdev", "repo", "dev-vm", false, false],
      ["tpage", "Docs", LOCAL, false, false],
      ["wbuild", "ci", "build", false, false],
      ["dbmain", "main", LOCAL, true, false],
    ]);
  });

  it("id で探し、無ければ名前で探す。同じ名前が 2 つあれば、どちらも返す", () => {
    const list = tabEntries(state, rows);
    expect(findTabs(list, " wdev ").map((e) => e.id)).toStrictEqual(["wdev"]);
    expect(findTabs(list, "ci").map((e) => e.id)).toStrictEqual(["wbuild"]);
    expect(findTabs(list, "repo").map((e) => e.id)).toStrictEqual([
      "wlocal",
      "wdev",
    ]);
    expect(findTabs(list, "nope")).toStrictEqual([]);
    expect(findTabs(list, "")).toStrictEqual([]);
  });
});

describe("kisui tab list", () => {
  it("手元の PC の Pane からは、どの Machine・どの Workspace の Tab も出る", async () => {
    const { run } = setup();
    const r = (await run("tab.list", {}, LOCAL, "wlocal")) as {
      tabs: Record<string, unknown>[];
    };
    expect(r.tabs).toStrictEqual([
      {
        id: "wlocal",
        name: "repo",
        kind: "terminal",
        workspace: "gaaaaaaaaaa",
        workspaceName: "ws1",
        machine: "local",
        shown: true,
        self: true,
      },
      {
        id: "wdev",
        name: "repo",
        kind: "terminal",
        workspace: "gaaaaaaaaaa",
        workspaceName: "ws1",
        machine: "dev",
      },
      {
        id: "tpage",
        name: "Docs",
        kind: "browser",
        workspace: "gaaaaaaaaaa",
        workspaceName: "ws1",
        machine: "local",
      },
      {
        id: "wbuild",
        name: "ci",
        kind: "terminal",
        workspace: "gbbbbbbbbbb",
        workspaceName: "review",
        machine: "build",
      },
      {
        id: "dbmain",
        name: "main",
        kind: "database",
        workspace: "gbbbbbbbbbb",
        workspaceName: "review",
        machine: "local",
        shown: true,
      },
    ]);
  });

  it("--workspace は、名前か id で 1 つの Workspace に絞る。無ければ断る", async () => {
    const { run } = setup();
    expect(ids(await run("tab.list", { workspace: "review" }))).toStrictEqual([
      "wbuild",
      "dbmain",
    ]);
    expect(
      ids(await run("tab.list", { workspace: "gaaaaaaaaaa" })),
    ).toStrictEqual(["wlocal", "wdev", "tpage"]);
    await refusal(() => run("tab.list", { workspace: "nope" }));
  });

  it("リモートの Machine の Pane からは、その Machine の Tab と、allow_pane_to で許した Machine の Tab だけ", async () => {
    const { run } = setup();
    // dev は build を許している。手元の PC の Tab（Browser tab・Database tab も）は出ない
    expect(ids(await run("tab.list", {}, "dev-vm"))).toStrictEqual([
      "wdev",
      "wbuild",
    ]);
    // build は何も許していない
    expect(ids(await run("tab.list", {}, "build"))).toStrictEqual(["wbuild"]);
  });

  it("手元の PC の Tab は、Window の前の人が時間を決めて許している間だけ、リモートの Pane から届く", async () => {
    const { run } = setup({ granted: true });
    expect(ids(await run("tab.list", {}, "build"))).toStrictEqual([
      "wlocal",
      "tpage",
      "wbuild",
      "dbmain",
    ]);
  });
});

describe("kisui tab の操作", () => {
  it("rename：名前を確かめて、その Tab の名前を変える（空なら自動の名前に戻す）", async () => {
    const { run, calls } = setup();
    expect(await run("tab.rename", { tab: "ci", name: "build" })).toStrictEqual(
      {
        id: "wbuild",
      },
    );
    await run("tab.rename", { tab: "tpage", name: "" });
    expect(calls).toStrictEqual([
      ["rename", "gbbbbbbbbbb", termKey("build", "wbuild"), "build"],
      ["rename", "gaaaaaaaaaa", browserKey("tpage"), ""],
    ]);
    await refusal(() => run("tab.rename", { tab: "ci", name: "a\nb" }));
    await refusal(() => run("tab.rename", { tab: "ci" }));
    expect(calls.length).toBe(2);
  });

  it("rename・show：つながっていない Machine の Terminal tab は断る", async () => {
    const { run, calls } = setup({ down: ["build"] });
    await refusal(() => run("tab.rename", { tab: "ci", name: "x" }));
    await refusal(() => run("tab.show", { tab: "ci" }));
    expect(calls).toStrictEqual([]);
  });

  it("名前が 2 つ以上の Tab に当たるときは断り、id を並べる", async () => {
    const { run, calls } = setup();
    const e = await refusal(() => run("tab.show", { tab: "repo" }));
    expect(
      e.message.includes("wlocal") && e.message.includes("wdev"),
    ).toBeTruthy();
    expect(calls).toStrictEqual([]);
    // id なら 1 つに決まる
    await run("tab.show", { tab: "wdev" });
    expect(calls).toStrictEqual([["show", "gaaaaaaaaaa", "term"]]);
  });

  it("届かない Tab は、無い Tab と同じ文で断る（リモートの Machine に、あるかを教えない）", async () => {
    const { run, calls } = setup();
    const hidden = await refusal(() =>
      run("tab.close", { tab: "tpage" }, "dev-vm"),
    );
    const none = await refusal(() =>
      run("tab.close", { tab: "nope" }, "dev-vm"),
    );
    expect(hidden.message.replace("tpage", "X")).toBe(
      none.message.replace("nope", "X"),
    );
    expect(hidden.message.includes("allow_pane_to")).toBeTruthy();
    await refusal(() => run("tab.rename", { tab: "wdev", name: "x" }, "build"));
    expect(calls).toStrictEqual([]);
  });

  it("close：Browser tab と Database tab はそのまま閉じ、Terminal tab は Dialog を出さずに閉じる", async () => {
    const { run, calls } = setup();
    await run("tab.close", { tab: "Docs" });
    await run("tab.close", { tab: "dbmain" });
    await run("tab.close", { tab: "wbuild", force: true });
    expect(calls).toStrictEqual([
      ["closeContent", browserKey("tpage")],
      ["closeContent", dbKey("dbmain")],
      ["closeTerm", "build", "wbuild", "unsaved"],
    ]);
  });

  it("close：まだ実行していない SQL がある Database tab は、--force を案内して断る", async () => {
    const { run, calls } = setup({ unrun: "dbmain" });
    const e = await refusal(() => run("tab.close", { tab: "dbmain" }));
    expect(e.code).toBe("busy");
    expect(e.message.includes("--force")).toBeTruthy();
    expect(calls).toStrictEqual([]);
    await run("tab.close", { tab: "dbmain", force: true });
    expect(calls).toStrictEqual([["closeContent", dbKey("dbmain")]]);
  });

  it("close：プログラムが動いている・保存していない App のある Terminal tab は、--force を案内して断る（code は busy）", async () => {
    for (const close of ["running", "unsaved"] as const) {
      const { run, calls } = setup({ close });
      const e = await refusal(() => run("tab.close", { tab: "ci" }));
      expect(e.code).toBe("busy");
      expect(e.message.includes("--force")).toBeTruthy();
      expect(calls).toStrictEqual([["closeTerm", "build", "wbuild", false]]);
    }
  });

  it("close：「操作のたびに聞く」Pane があるうちは、リモートの Machine に手元の PC の Terminal tab を閉じさせない", async () => {
    const { run, calls } = setup({ granted: true, askEach: true });
    await refusal(() => run("tab.close", { tab: "wlocal" }, "build"));
    expect(calls).toStrictEqual([]);
    // 手元の PC の Pane からは閉じられる。リモートの Machine も、自分の Tab は閉じられる
    await run("tab.close", { tab: "wlocal" });
    await run("tab.close", { tab: "wbuild" }, "build");
    expect(calls.length).toBe(2);
  });

  it("move：Workspace の中で 1 つ動かす。端で動かなければ moved は false", async () => {
    const { run, calls } = setup();
    expect(await run("tab.move", { tab: "ci", dir: "down" })).toStrictEqual({
      id: "wbuild",
      moved: true,
    });
    expect(await run("tab.move", { tab: "ci", dir: "up" })).toStrictEqual({
      id: "wbuild",
      moved: false,
    });
    await refusal(() => run("tab.move", { tab: "ci", dir: "left" }));
    expect(calls.length).toBe(2);
  });

  it("moveTo：名前か id で指した Workspace へ移す。今の Workspace・無い Workspace は断る", async () => {
    const { run, calls } = setup();
    expect(
      await run("tab.moveTo", { tab: "ci", workspace: "ws1" }),
    ).toStrictEqual({
      id: "wbuild",
      workspace: "gaaaaaaaaaa",
    });
    expect(calls).toStrictEqual([
      ["moveTo", termKey("build", "wbuild"), "gaaaaaaaaaa"],
    ]);
    await refusal(() => run("tab.moveTo", { tab: "ci", workspace: "review" }));
    await refusal(() => run("tab.moveTo", { tab: "ci", workspace: "nope" }));
    expect(calls.length).toBe(1);
  });

  it("show：その Tab を表示する", async () => {
    const { run, calls } = setup();
    expect(await run("tab.show", { tab: "main" })).toStrictEqual({
      id: "dbmain",
    });
    expect(calls).toStrictEqual([["show", "gbbbbbbbbbb", "db"]]);
  });

  it("show・moveTo：リモートの Machine の Pane は、許可なしでは、キーが今その Machine の Terminal tab に向いているときだけ", async () => {
    // キーは手元の PC の Terminal tab に向いている。dev の Pane は、自分の Tab でも表示・移動できない
    const onLocal = setup();
    const e1 = await refusal(() =>
      onLocal.run("tab.show", { tab: "wdev" }, "dev-vm"),
    );
    expect(e1.message).toMatch(/dev-vm/);
    await refusal(() =>
      onLocal.run("tab.moveTo", { tab: "wdev", workspace: "review" }, "dev-vm"),
    );
    // キーが別の Machine（build）の Terminal tab や、Browser tab に向いていても同じ
    const onBuild = setup({
      rows: [
        row("gaaaaaaaaaa", termKey(LOCAL, "wlocal"), [
          [termKey(LOCAL, "wlocal"), "repo"],
          [termKey("dev-vm", "wdev"), "repo"],
          [browserKey("tpage"), "Docs"],
        ]),
        row(
          "gbbbbbbbbbb",
          termKey("build", "wbuild"),
          [
            [termKey("build", "wbuild"), "ci"],
            [dbKey("dbmain"), "main"],
          ],
          true,
        ),
      ],
    });
    await refusal(() => onBuild.run("tab.show", { tab: "wdev" }, "dev-vm"));
    const onPage = setup({ rows: rowsOn(browserKey("tpage")) });
    await refusal(() => onPage.run("tab.show", { tab: "wdev" }, "dev-vm"));
    expect(
      [...onLocal.calls, ...onBuild.calls, ...onPage.calls],
      "nothing was shown or moved",
    ).toStrictEqual([]);

    // キーが dev の Terminal tab に向いていれば、dev の Pane は、届く Tab を表示・移動できる
    const onDev = setup({ rows: rowsOn(termKey("dev-vm", "wdev")) });
    expect(await onDev.run("tab.show", { tab: "ci" }, "dev-vm")).toStrictEqual({
      id: "wbuild",
    });
    expect(
      await onDev.run(
        "tab.moveTo",
        { tab: "wdev", workspace: "review" },
        "dev-vm",
      ),
    ).toStrictEqual({ id: "wdev", workspace: "gbbbbbbbbbb" });

    // Window の前の人が dev に許している間は、キーがどこに向いていてもよい
    const granted = setup({ granted: true });
    expect(
      await granted.run("tab.show", { tab: "wdev" }, "dev-vm"),
    ).toStrictEqual({
      id: "wdev",
    });
    // 名前を変える・並べ替えるのは、キーの行き先を変えないので、キーがどこに向いていてもよい
    expect(
      await onLocal.run("tab.rename", { tab: "wdev", name: "x" }, "dev-vm"),
    ).toStrictEqual({ id: "wdev" });
  });
});
