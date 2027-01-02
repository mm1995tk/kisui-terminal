import { describe, expect, it } from "vitest";

import {
  createWindowRun,
  WindowCommandError,
  type WindowCaller,
} from "../commands/windowRun.ts";
import { createMachineCommands, type MachineOps } from "./machineCommands.ts";
import type { MachineRow } from "./machineList.ts";
import type { Machine } from "./machines.ts";
import { LOCAL } from "./native.ts";
import type { TermDefaults } from "./termDefaults.ts";

const row = (target: string, over: Partial<MachineRow> = {}): MachineRow => ({
  target,
  label: target,
  health: "up",
  status: "Connected",
  title: "",
  terminalTabs: 1,
  removable: target !== LOCAL,
  fixed: false,
  hasSession: true,
  ...over,
});

/** 手元の PC・dev-vm（名前 dev）・build（config.toml にだけある。切れている）。 */
function setup() {
  const machines: Machine[] = [
    { target: "dev-vm", name: "dev" },
    { target: "build", fixed: true },
  ];
  const rows: MachineRow[] = [
    row(LOCAL, { label: "Local", terminalTabs: 2 }),
    row("dev-vm", { label: "dev" }),
    row("build", {
      fixed: true,
      health: "down",
      status: "Not connected",
      hasSession: false,
      retry: "again",
      terminalTabs: 0,
    }),
  ];
  const calls: unknown[][] = [];
  const term: Record<string, TermDefaults> = {
    [LOCAL]: { shell: "/bin/zsh" },
    "dev-vm": { startDir: "~/work" },
  };
  const ops: MachineOps = {
    machines: () => machines,
    async addNow(target, name) {
      calls.push(["add", target, name]);
      return target === "bad" ? { error: "no" } : { target };
    },
    async renameNow(target, name) {
      calls.push(["rename", target, name]);
      return undefined;
    },
    async removeNow(target) {
      calls.push(["remove", target]);
      return undefined;
    },
    async disconnect(target) {
      calls.push(["disconnect", target]);
    },
    retry(target) {
      calls.push(["retry", target]);
    },
    async readTermDefaults(target) {
      return term[target] ?? {};
    },
    async writeTermDefaults(target, startDir, shell) {
      calls.push(["terminal", target, startDir, shell]);
      term[target] = {
        ...(startDir ? { startDir } : {}),
        ...(shell ? { shell } : {}),
      };
      return undefined;
    },
  };
  const table = createMachineCommands({
    sessions: ops,
    machineList: () => rows,
  });
  const caller = (from = LOCAL): WindowCaller => ({
    from,
    pane: "p1",
    tab: "w1",
    signal: new AbortController().signal,
  });
  const run = async (name: string, args: Record<string, unknown>) =>
    table[name].run(args, caller());
  return { table, calls, run, caller };
}

describe("kisui machine", () => {
  it("only a pane of the computer of the window may ask", async () => {
    const { table, calls } = setup();
    for (const [name, h] of Object.entries(table))
      expect(h.remote, name).toBeUndefined();
    // p・P（許す）は CLI にしない
    expect(Object.keys(table).sort()).toStrictEqual([
      "machine.add",
      "machine.disconnect",
      "machine.list",
      "machine.reconnect",
      "machine.remove",
      "machine.rename",
      "machine.terminal",
    ]);
    const wr = createWindowRun([table]);
    const r = await wr.run("dev-vm", {
      id: "1",
      pane: "p",
      tab: "w",
      command: "machine.remove",
      args: { machine: "dev" },
    });
    expect("error" in r).toBeTruthy();
    expect(calls).toStrictEqual([]);
    // 手元の PC の Pane からの同じ頼みは行う（calls が、この table の呼び出しを数えている）
    await wr.run(LOCAL, {
      id: "2",
      pane: "p",
      tab: "w",
      command: "machine.remove",
      args: { machine: "dev" },
    });
    expect(calls).toStrictEqual([["remove", "dev-vm"]]);
  });

  it("lists the machines as the dialog does", async () => {
    const { run } = setup();
    expect(await run("machine.list", {})).toStrictEqual({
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

  it("points at a machine by its name or its ssh destination", async () => {
    const { run, calls } = setup();
    await run("machine.disconnect", { machine: "dev" });
    await run("machine.disconnect", { machine: "dev-vm" });
    expect(calls).toStrictEqual([
      ["disconnect", "dev-vm"],
      ["disconnect", "dev-vm"],
    ]);
    await expect(
      run("machine.disconnect", { machine: "nope" }),
    ).rejects.toThrow(WindowCommandError);
  });

  it("refuses what the dialog refuses", async () => {
    const { run, calls } = setup();
    for (const [name, machine] of [
      ["machine.rename", "local"],
      ["machine.rename", "build"],
      ["machine.remove", "local"],
      ["machine.remove", "build"],
      ["machine.disconnect", "local"],
      ["machine.disconnect", "build"],
      ["machine.reconnect", "dev"],
    ])
      await expect(
        run(name, { machine, name: "x" }),
        `${name} ${machine}`,
      ).rejects.toThrow(WindowCommandError);
    await run("machine.reconnect", { machine: "build" });
    await run("machine.rename", { machine: "dev", name: "d2" });
    await run("machine.remove", { machine: "dev" });
    expect(calls).toStrictEqual([
      ["retry", "build"],
      ["rename", "dev-vm", "d2"],
      ["remove", "dev-vm"],
    ]);
  });

  it("adds a machine and answers its name", async () => {
    const { run, calls } = setup();
    expect(await run("machine.add", { ssh: "dev-vm" })).toStrictEqual({
      name: "dev",
    });
    await expect(run("machine.add", { ssh: "bad" })).rejects.toThrow(/no/);
    expect(calls[0]).toStrictEqual(["add", "dev-vm", ""]);
  });

  it("prints and changes the terminal settings", async () => {
    const { run, calls } = setup();
    expect(await run("machine.terminal", { machine: "dev" })).toStrictEqual({
      startDir: "~/work",
    });
    // config.toml にだけある Machine は、見られるが、変えられない
    expect(await run("machine.terminal", { machine: "build" })).toStrictEqual(
      {},
    );
    await expect(
      run("machine.terminal", { machine: "build", shell: "/bin/sh" }),
    ).rejects.toThrow(WindowCommandError);
    // 付けなかった項目は今のまま
    expect(
      await run("machine.terminal", { machine: "dev", shell: "/usr/bin/fish" }),
    ).toStrictEqual({ startDir: "~/work", shell: "/usr/bin/fish" });
    expect(
      await run("machine.terminal", { machine: "local", unsetShell: true }),
    ).toStrictEqual({});
    await expect(
      run("machine.terminal", {
        machine: "dev",
        shell: "/bin/sh",
        unsetShell: true,
      }),
    ).rejects.toThrow(WindowCommandError);
    expect(calls).toStrictEqual([
      ["terminal", "dev-vm", "~/work", "/usr/bin/fish"],
      ["terminal", LOCAL, "", ""],
    ]);
  });
});
