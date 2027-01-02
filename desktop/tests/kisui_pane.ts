// `kisui pane focus|swap|zoom|resize`（#513）：ペインの中のコマンドの頼みを Window が受け、届くペインの一覧から相手を決めて、
// ペインの操作に渡すまで。キーの行き先を変えてよいかの決まりは、features/workspaces/tabs/reachable_tabs.ts の単体テスト。
import { describe, expect, it } from "vitest";

import {
  paneRelayAllowed,
  machineTarget,
} from "../src/features/sessions/machine_reach.ts";
import { LOCAL } from "../src/features/sessions/native.ts";
import { paneKey } from "../src/features/workspaces/mixed.ts";
import { createPaneCommands } from "../src/features/workspaces/pane-commands.ts";
import { T } from "../src/i18n/index.ts";
import {
  askerOf,
  labelOf,
  machines,
  rowsWith,
  sessionsWith,
  state,
} from "./support/window_commands.ts";

/** マシンごとの、serve が答えるペインの一覧（届くペインだけ）。 */
const PANES: Record<string, { id: string; name?: string; tab: string }[]> = {
  [LOCAL]: [
    { id: "t1", name: "main", tab: "wlocal" },
    { id: "t2", name: "same", tab: "wlocal" },
    { id: "t3", name: "same", tab: "wlocal" },
    { id: "gone", tab: "wlocal" },
    { id: "t4", tab: "wclosed" },
  ],
  "dev-vm": [
    { id: "t7", name: "worker", tab: "wdev" },
    { id: "t8", tab: "wdev" },
  ],
  build: [{ id: "t9", name: "ci", tab: "wbuild" }],
};

function setup(
  opts: {
    /** キーが今向いているタブ */
    keysOn?: string;
    granted?: boolean;
    down?: string;
    /** 1 つのペインだけを出しているか */
    zoomed?: boolean;
    /** ペインが 1 つだけのタブか */
    onePane?: boolean;
  } = {},
) {
  const calls: unknown[][] = [];
  const call = (...c: unknown[]) => void calls.push(c);
  const ask = askerOf(
    createPaneCommands({
      sessions: sessionsWith(opts.down),
      termGroups: new Map(
        [LOCAL, "dev-vm", "build"].map((t) => [
          t,
          { get: (ws: string) => (ws === "wclosed" ? undefined : {}) } as never,
        ]),
      ),
      gws: () => state,
      rows: () => rowsWith(opts.keysOn),
      showPane: (...args) => {
        call("show", ...args);
        return args[2] !== "gone";
      },
      tabPanes: {
        tabWith: () => undefined,
        swap: (dir, leaf) => {
          call("swap", leaf, dir);
          return dir !== "up";
        },
        resizeToward: (leaf, dir, steps) => {
          call("resize", leaf, dir, steps);
          return dir !== "up";
        },
      },
      terminals: {
        isZoomed: () => opts.zoomed === true,
        canZoomWs: () => opts.onePane !== true,
        zoomWs: (...args) => {
          call("zoom", ...args);
          return !opts.zoomed;
        },
      },
      relay: async (from, machine) => {
        const target = machineTarget(machines, machine);
        return target !== undefined &&
          paneRelayAllowed(machines, from, target, opts.granted === true)
          ? { ok: true, panes: PANES[target] }
          : { error: `refused ${machine}` };
      },
      granted: () => opts.granted === true,
    }),
  );
  return { ask, calls };
}

const noPane = (pane: string) => ({ error: T("paneCli.err.noPane", { pane }) });
const badArg = (name: string) => ({ error: T("windowRun.err.arg", { name }) });

/** キーを動かさない操作。引数は、ペインのほかの分 */
const STILL: [string, Record<string, unknown>][] = [
  ["pane.swap", { dir: "right" }],
  ["pane.zoom", {}],
  ["pane.resize", { dir: "right", steps: 1 }],
];
const EVERY: typeof STILL = [["pane.focus", {}], ...STILL];

describe("相手のペインを 1 つに決める", () => {
  it.each<[Record<string, string>, string, unknown[]]>([
    [{ pane: "main" }, LOCAL, [LOCAL, "wlocal", "t1"]],
    [{ pane: " t2 " }, LOCAL, [LOCAL, "wlocal", "t2"]],
    [{ pane: "worker", machine: "dev" }, LOCAL, ["dev-vm", "wdev", "t7"]],
    // machine を省くと、頼んだペインのマシン
    [{ pane: "worker" }, "dev-vm", ["dev-vm", "wdev", "t7"]],
  ])("名前か id で指す：%j（%s から）", async (args, from, at) => {
    const { ask, calls } = setup({ keysOn: "dev-vm:wdev" });
    expect(await ask("pane.focus", args, from)).toStrictEqual({
      result: { id: at[2] },
    });
    expect(calls).toStrictEqual([["show", ...at]]);
  });

  it.each(EVERY)(
    "%s は、1 つに決まらない・中継が断った・つながっていないペインを断り、何もしない",
    async (command, args) => {
      const { ask, calls } = setup({ down: "build" });
      const on = (more: Record<string, string>, from?: string) =>
        ask(command, { ...args, ...more }, from);
      // 無いペインと、（一覧に無いので）届かないペインは、同じ文
      expect(await on({ pane: "nobody" })).toStrictEqual(noPane("nobody"));
      expect(await on({ pane: "same" })).toStrictEqual({
        error: T("paneCli.err.ambiguous", {
          pane: "same",
          count: 2,
          ids: "t2, t3",
        }),
      });
      expect(
        await on({ pane: "main", machine: "local" }, "dev-vm"),
      ).toStrictEqual({ error: "refused local" });
      expect(await on({ pane: "ci", machine: "build" })).toStrictEqual({
        error: T("err.session.notConnected", { machine: labelOf("build") }),
      });
      expect(calls).toStrictEqual([]);
    },
  );
});

describe("kisui pane focus", () => {
  it("一覧を受けたあとに、無くなったペイン・閉じたタブのペインは断る", async () => {
    for (const pane of ["gone", "t4"])
      expect(await setup().ask("pane.focus", { pane })).toStrictEqual(
        noPane(pane),
      );
  });

  it("リモートのマシンは、キーが自分のターミナルのタブに向いていて、行き先も自分のペインのときか、許している間だけ通る", async () => {
    const focus = (
      args: Record<string, string>,
      opts: Parameters<typeof setup>[0] = {},
    ) => setup(opts).ask("pane.focus", args, "dev-vm");
    const keysOn = "dev-vm:wdev";
    for (const refused of [
      focus({ pane: "t8" }),
      focus({ pane: "ci", machine: "build" }, { keysOn }),
    ])
      expect(await refused).toStrictEqual({
        error: T("paneCli.err.focus", { from: "dev-vm" }),
      });
    for (const done of [
      focus({ pane: "t8" }, { keysOn }),
      focus({ pane: "main", machine: "local" }, { granted: true }),
    ])
      expect(await done).toHaveProperty("result");
  });
});

describe("キーを動かさない操作", () => {
  it.each(STILL)(
    "%s は、キーがどこに向いていても、届くマシンのペインに効く。キーは動かさない",
    async (command, args) => {
      for (const keysOn of [`${LOCAL}:wlocal`, "build:wbuild"]) {
        const { ask, calls } = setup({ keysOn });
        expect(
          await ask(
            command,
            { ...args, pane: "ci", machine: "build" },
            "dev-vm",
          ),
        ).toMatchObject({ result: { id: "t9" } });
        expect(calls.map((c) => c[0])).toStrictEqual([command.split(".")[1]]);
      }
    },
  );

  const MAIN = paneKey(LOCAL, "wlocal", "t1");

  it("swap：指したペインと、その向きの隣を入れ替え、動いたかを返す", async () => {
    const { ask, calls } = setup();
    const swap = (dir?: string) => ask("pane.swap", { pane: "main", dir });
    expect(await swap("left")).toStrictEqual({
      result: { id: "t1", moved: true },
    });
    expect(await swap("up")).toStrictEqual({
      result: { id: "t1", moved: false },
    });
    expect(calls[0]).toStrictEqual(["swap", MAIN, "left"]);
    for (const dir of ["sideways", undefined])
      expect(await swap(dir)).toStrictEqual(badArg("dir"));
  });

  it("resize：指したペインの境目を、その向きへ steps 回分動かす。回数は、1 から 50（分割の全体）までの整数だけ", async () => {
    const { ask, calls } = setup();
    const resize = (dir: string, steps: unknown) =>
      ask("pane.resize", { pane: "main", dir, steps });
    expect(await resize("right", 50)).toStrictEqual({
      result: { id: "t1", moved: true },
    });
    expect(await resize("up", 1)).toStrictEqual({
      result: { id: "t1", moved: false },
    });
    expect(calls[0]).toStrictEqual(["resize", MAIN, "right", 50]);
    for (const steps of [0, -1, 1.5, 51, "3", undefined])
      expect(await resize("right", steps), String(steps)).toStrictEqual(
        badArg("steps"),
      );
  });

  it("zoom：キーを向けているペインだけを出すかを切り替え、今の状態を返す。ペインが 1 つだけのタブは断る", async () => {
    for (const zoomed of [false, true]) {
      const { ask, calls } = setup({ zoomed });
      expect(await ask("pane.zoom", { pane: "main" })).toStrictEqual({
        result: { id: "t1", zoomed: !zoomed },
      });
      expect(calls).toStrictEqual([["zoom", LOCAL, "wlocal", "toggle"]]);
    }
    const one = setup({ onePane: true });
    expect(await one.ask("pane.zoom", { pane: "main" })).toStrictEqual({
      error: T("paneCli.err.noZoom", { pane: "main" }),
    });
    expect(one.calls).toStrictEqual([]);
  });

  it("1 つのペインだけを出している間は、入れ替えと大きさの変更を断る（隠れたペインは見えない）", async () => {
    for (const [command, args] of [STILL[0], STILL[2]])
      expect(
        await setup({ zoomed: true }).ask(command, { ...args, pane: "main" }),
      ).toStrictEqual({ error: T("paneCli.err.zoomed", { pane: "main" }) });
  });
});
