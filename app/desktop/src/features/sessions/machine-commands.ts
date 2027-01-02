// `kisui machine`（#514）：Pane の中のコマンドが Window に頼む、Machine の一覧と操作（add・rename・remove・disconnect・reconnect・
// terminal）。commands/window_run.ts の受け持ちの表を作る。行うことは Machines の Dialog（リーダーの m。machine.tsx の MachineDialog）の
// a・n・d・x・r・t と同じで、できるかの決まりも同じ（machine_list.ts の canDo）。違いは、相手の Machine を引数（名前か ssh の行き先）で
// 指すことと、Dialog を出さないこと。書き先も Dialog と同じ config.local.toml（「ローカル」のターミナルの始め方は [server]）。
// 画面にも Tauri にも触らない。
//
// 受けるのは、手元の PC の Pane の頼みだけ（どの受け持ちにも remote を書かない。createWindowRun が、ほかを断る）。
// Machine の設定（接続先・ssh・config.local.toml）を変え、接続を切れるので、リモートの Machine の Pane から頼めると、
// 接続先をすり替える・手元の PC の設定を書き換える抜け道になる。allow_pane_to があっても、許している間（p）でも受けない。
// 一覧も、手元の PC の ssh の行き先を教えるので、同じく手元の PC の Pane だけ。
// Dialog の p・P（手元の PC の Pane の操作を、時間を決めて許す・終える）は CLI にしない。許しは Window の前の人だけが付ける。
import { T } from "../../i18n/index.ts";
import {
  argFlag,
  argOptionalString,
  argString,
  WindowCommandError,
  type WindowCommandTable,
} from "../commands/window_run.ts";
import { canDo, type MachineAction, type MachineRow } from "./machine_list.ts";
import type { Machine } from "./machines.ts";
import { machineCliName, machineTarget } from "./machine_reach.ts";
import { LOCAL } from "./native.ts";
import type { TermDefaults } from "./term_defaults.ts";

/** `kisui machine list --json` の 1 つ（app/cli/machine.go の machineInfo と同じ形）。 */
export interface MachineInfo {
  /** CLI での名前（付けた名前、無ければ ssh の行き先。手元の PC は local） */
  name: string;
  /** ssh の行き先（手元の PC は無い） */
  ssh?: string;
  /** つながっているか */
  connected: boolean;
  /** つながりの状態の 1 行（Dialog の行と同じ言葉） */
  status: string;
  /** その Machine の Terminal tab の数 */
  terminalTabs: number;
  /** config.toml にだけある Machine（Window からは変えられない） */
  fixed?: true;
}

/** `kisui machine terminal` の答え（app/cli/machine.go の terminalInfo と同じ形）。書いていない項目は無い。 */
export interface TerminalInfo {
  startDir?: string;
  shell?: string;
}

/** Machine の操作のうち、ここが使うもの（sessions/controller.ts の createSessions の持ち物）。 */
export interface MachineOps {
  machines(): Machine[];
  addNow(
    target: string,
    name: string,
    signal: AbortSignal,
  ): Promise<{ target: string } | { error: string }>;
  renameNow(target: string, name: string): Promise<string | undefined>;
  removeNow(target: string): Promise<string | undefined>;
  disconnect(target: string): Promise<void>;
  retry(target: string): void;
  readTermDefaults(target: string): Promise<TermDefaults>;
  writeTermDefaults(
    target: string,
    startDir: string,
    shell: string,
  ): Promise<string | undefined>;
}

/** `kisui machine` の受け持ちの表を作る。 */
export function createMachineCommands(deps: {
  sessions: MachineOps;
  /** Machines の Dialog の行（workspaces/controller.ts の machineList） */
  machineList(): MachineRow[];
}): WindowCommandTable {
  const ops = deps.sessions;

  /** 引数 machine（CLI での名前か ssh の行き先）が指す行。無ければ断る。 */
  function resolve(args: Record<string, unknown>): MachineRow {
    const ref = argString(args, "machine").trim();
    const rows = deps.machineList();
    const list = ops.machines();
    // 名前（`--machine` と同じ）で探し、無ければ ssh の行き先で探す
    const target =
      machineTarget(list, ref) ??
      (ref !== "" && ref !== LOCAL
        ? rows.find((r) => r.target === ref)?.target
        : undefined);
    const row = rows.find((r) => r.target === target);
    if (row) return row;
    throw new WindowCommandError(
      T("machineCli.err.noMachine", {
        machine: ref,
        names: rows.map((r) => machineCliName(list, r.target)).join(", "),
      }),
    );
  }

  /** Dialog と同じ決まりで、行 row に action ができるかを確かめる。できなければ断る。 */
  function check(
    row: MachineRow,
    action: Exclude<
      MachineAction,
      "add" | "newTab" | "grant" | "grantEnd" | "micForget"
    >,
  ): void {
    // hasWorkspace は newTab だけが見る
    const why = canDo(row, action, true);
    if (why) throw new WindowCommandError(why);
  }

  /** 書けなかった理由があれば断る。 */
  function fail(err: string | undefined): void {
    if (err !== undefined) throw new WindowCommandError(err);
  }

  return {
    "machine.list": {
      run() {
        const list = ops.machines();
        const machines: MachineInfo[] = deps.machineList().map((r) => ({
          name: machineCliName(list, r.target),
          ...(r.target === LOCAL ? {} : { ssh: r.target }),
          connected: r.health === "up",
          status: r.status,
          terminalTabs: r.terminalTabs,
          ...(r.fixed ? { fixed: true as const } : {}),
        }));
        return { machines };
      },
    },
    "machine.add": {
      async run(args, caller) {
        const ssh = argString(args, "ssh");
        const name = argOptionalString(args, "name") ?? "";
        const r = await ops.addNow(ssh, name, caller.signal);
        if ("error" in r) throw new WindowCommandError(r.error);
        return { name: machineCliName(ops.machines(), r.target) };
      },
    },
    "machine.rename": {
      async run(args) {
        const row = resolve(args);
        const name = argString(args, "name");
        check(row, "rename");
        fail(await ops.renameNow(row.target, name));
        return { name: machineCliName(ops.machines(), row.target) };
      },
    },
    "machine.remove": {
      async run(args) {
        const row = resolve(args);
        check(row, "remove");
        fail(await ops.removeNow(row.target));
        return {};
      },
    },
    "machine.disconnect": {
      async run(args) {
        const row = resolve(args);
        check(row, "disconnect");
        await ops.disconnect(row.target);
        return {};
      },
    },
    "machine.reconnect": {
      run(args) {
        const row = resolve(args);
        check(row, "reconnect");
        ops.retry(row.target);
        return {};
      },
    },
    "machine.terminal": {
      async run(args) {
        const row = resolve(args);
        const startDir = argOptionalString(args, "startDir");
        const shell = argOptionalString(args, "shell");
        const unsetStartDir = argFlag(args, "unsetStartDir");
        const unsetShell = argFlag(args, "unsetShell");
        const now = await ops.readTermDefaults(row.target);
        const change =
          startDir !== undefined ||
          shell !== undefined ||
          unsetStartDir ||
          unsetShell;
        if (change) {
          if (
            (startDir !== undefined && unsetStartDir) ||
            (shell !== undefined && unsetShell)
          )
            throw new WindowCommandError(T("machineCli.err.setAndUnset"));
          check(row, "terminal");
          // 付けなかった項目は、今の値のまま
          fail(
            await ops.writeTermDefaults(
              row.target,
              unsetStartDir ? "" : (startDir ?? now.startDir ?? ""),
              unsetShell ? "" : (shell ?? now.shell ?? ""),
            ),
          );
        }
        const d = change ? await ops.readTermDefaults(row.target) : now;
        const out: TerminalInfo = {};
        if (d.startDir) out.startDir = d.startDir;
        if (d.shell) out.shell = d.shell;
        return out;
      },
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createWindowRun } = await import("../commands/window_run.ts");

  /** 手元の PC・dev-vm（名前 dev）・build（config.toml にだけある。切れている）。 */
  function setup() {
    const machines: Machine[] = [
      { target: "dev-vm", name: "dev" },
      { target: "build", fixed: true },
    ];
    const row = (
      target: string,
      terminalTabs: number,
      over: Partial<MachineRow> = {},
    ): MachineRow => ({
      target,
      label: target,
      health: "up",
      status: "Connected",
      title: "",
      terminalTabs,
      removable: target !== LOCAL,
      fixed: false,
      hasSession: true,
      ...over,
    });
    const rows: MachineRow[] = [
      row(LOCAL, 2),
      row("dev-vm", 1),
      row("build", 0, {
        fixed: true,
        health: "down",
        status: "Not connected",
        hasSession: false,
        retry: "again",
      }),
    ];
    const calls: unknown[][] = [];
    const log =
      (name: string) =>
      async (...args: unknown[]) => {
        calls.push([name, ...args]);
        return undefined;
      };
    const term: Record<string, TermDefaults> = {
      [LOCAL]: { shell: "/bin/zsh" },
      "dev-vm": { startDir: "~/work" },
    };
    const table = createMachineCommands({
      sessions: {
        machines: () => machines,
        async addNow(target, name) {
          calls.push(["add", target, name]);
          return target === "bad" ? { error: "no" } : { target };
        },
        renameNow: log("rename"),
        removeNow: log("remove"),
        disconnect: log("disconnect"),
        retry: log("retry"),
        readTermDefaults: async (target) => term[target] ?? {},
        async writeTermDefaults(target, startDir, shell) {
          calls.push(["terminal", target, startDir, shell]);
          term[target] = { startDir, shell };
          return undefined;
        },
      },
      machineList: () => rows,
    });
    const wr = createWindowRun([table]);
    /** マシン from のペインから頼む。断られたら "refused" */
    const ask = async (
      command: string,
      args: Record<string, unknown>,
      from = LOCAL,
    ) => {
      const r = await wr.run(from, {
        id: "1",
        pane: "p",
        tab: "w",
        command: `machine.${command}`,
        args,
      });
      return "error" in r ? "refused" : r;
    };
    /** 手元の PC から頼んだ結果。断られたら投げる */
    const run = (command: string, args: Record<string, unknown>) =>
      table[`machine.${command}`]!.run(args, {
        from: LOCAL,
        pane: "p",
        tab: "w",
        signal: new AbortController().signal,
      });
    return { table, calls, ask, run };
  }

  describe("kisui machine", () => {
    it("手元の PC のペインの頼みだけを行う。手元の PC の操作を許す p・P は無い", async () => {
      const { table, calls, ask } = setup();
      expect(Object.keys(table).sort()).toStrictEqual([
        "machine.add",
        "machine.disconnect",
        "machine.list",
        "machine.reconnect",
        "machine.remove",
        "machine.rename",
        "machine.terminal",
      ]);
      for (const name of Object.keys(table))
        expect(
          await ask(name.slice(8), { machine: "dev", ssh: "x" }, "dev-vm"),
          name,
        ).toBe("refused");
      expect(calls).toStrictEqual([]);
      await ask("remove", { machine: "dev" });
      expect(calls).toStrictEqual([["remove", "dev-vm"]]);
    });

    it("一覧は、Dialog の行と同じ状態を、CLI での名前で返す", async () => {
      expect(await setup().run("list", {})).toStrictEqual({
        machines: [
          {
            name: "local",
            connected: true,
            status: "Connected",
            terminalTabs: 2,
          },
          {
            name: "dev",
            ssh: "dev-vm",
            connected: true,
            status: "Connected",
            terminalTabs: 1,
          },
          {
            name: "build",
            ssh: "build",
            connected: false,
            status: "Not connected",
            terminalTabs: 0,
            fixed: true,
          },
        ],
      });
    });

    it("マシンは、名前か ssh の行き先で指す", async () => {
      const { run, calls } = setup();
      await run("disconnect", { machine: "dev" });
      await run("disconnect", { machine: "dev-vm" });
      expect(calls).toStrictEqual([
        ["disconnect", "dev-vm"],
        ["disconnect", "dev-vm"],
      ]);
      await expect(
        (async () => run("disconnect", { machine: "nope" }))(),
      ).rejects.toThrow(WindowCommandError);
    });

    it("Dialog でできない操作は断る", async () => {
      const { ask, calls } = setup();
      for (const [name, machine] of [
        ["rename", "local"],
        ["rename", "build"],
        ["remove", "local"],
        ["remove", "build"],
        ["disconnect", "local"],
        ["disconnect", "build"],
        ["reconnect", "dev"],
        ["terminal", "build"],
      ] as const)
        expect(
          await ask(name, { machine, name: "x", shell: "/bin/sh" }),
          `${name} ${machine}`,
        ).toBe("refused");
      expect(calls).toStrictEqual([]);
      await ask("reconnect", { machine: "build" });
      await ask("rename", { machine: "dev", name: "d2" });
      expect(calls).toStrictEqual([
        ["retry", "build"],
        ["rename", "dev-vm", "d2"],
      ]);
    });

    it("足したら、名前を答える。足せなければ、その理由で断る", async () => {
      const { run, calls } = setup();
      expect(await run("add", { ssh: "dev-vm" })).toStrictEqual({
        name: "dev",
      });
      expect(calls).toStrictEqual([["add", "dev-vm", ""]]);
      await expect(run("add", { ssh: "bad" })).rejects.toThrow(/^no$/);
    });

    it("ターミナルの始め方は、付けた項目だけを変え、変えたあとの値を答える。付けるのと外すのを一緒には頼めない", async () => {
      const { run, ask, calls } = setup();
      const dev = { machine: "dev" };
      expect(await run("terminal", dev)).toStrictEqual({ startDir: "~/work" });
      expect(await run("terminal", { machine: "build" })).toStrictEqual({});
      expect(
        await run("terminal", { ...dev, shell: "/usr/bin/fish" }),
      ).toStrictEqual({ startDir: "~/work", shell: "/usr/bin/fish" });
      expect(
        await run("terminal", { machine: "local", unsetShell: true }),
      ).toStrictEqual({});
      expect(
        await ask("terminal", { ...dev, shell: "/bin/sh", unsetShell: true }),
      ).toBe("refused");
      expect(calls).toStrictEqual([
        ["terminal", "dev-vm", "~/work", "/usr/bin/fish"],
        ["terminal", LOCAL, "", ""],
      ]);
    });
  });
}
