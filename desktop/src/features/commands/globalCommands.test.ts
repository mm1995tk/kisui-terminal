import { describe, expect, it } from "vitest";

import type { WindowRunReport } from "../../infrastructure/rpc/protocol.ts";
import { LOCAL } from "../sessions/native.ts";
import type { Command } from "./commands.ts";
import { createMascotCommands } from "../mascot/mascotCommands.ts";
import { createGlobalCommands } from "./globalCommands.ts";
import { createNoticeCommands } from "./noticeCommands.ts";
import { createWindowRun, type WindowCaller } from "./windowRun.ts";

/** 答えの、断りの理由（行えたなら undefined）。 */
const errorOf = (r: WindowRunReport) => ("error" in r ? r.error : undefined);

const caller: WindowCaller = {
  from: LOCAL,
  pane: "t1",
  tab: "w1",
  signal: new AbortController().signal,
};

function setup(
  opts: {
    /** 調べ直すと新しい版がある */
    update?: boolean;
    download?: boolean;
    /** 開く・フォルダを出すのに失敗する */
    useFails?: boolean;
    notified?: boolean;
    fail?: boolean;
  } = {},
) {
  const ran: Command[] = [];
  const calls: unknown[][] = [];
  const failure = opts.fail ? { title: "Cannot", error: "broken" } : undefined;
  const runCommand = (c: Command) => void ran.push(c);
  // Window 全体に効く 3 つの表（見た目・Notice・キャラクター）をまとめて確かめる
  const table = {
    ...createGlobalCommands({ runCommand }),
    ...createNoticeCommands({
      runCommand,
      updates: {
        checkNow: async () => {
          calls.push(["checkNow"]);
          return opts.update
            ? { status: "available", current: "1", version: "2" }
            : { status: "latest", current: "1" };
        },
        install: async () => void calls.push(["install"]),
      },
      downloads: {
        lastDownload: () =>
          opts.download
            ? { id: 7, name: "report.pdf", dir: "/d", ok: true }
            : undefined,
        useDownload: async (d, how) => {
          calls.push([how, d.name]);
          return !opts.useFails;
        },
      },
      focusLastNotified: () => {
        calls.push(["focusNotified"]);
        return opts.notified === true;
      },
    }),
    ...createMascotCommands({
      mascot: {
        choose: async (name) => {
          calls.push(["choose", name]);
          return failure;
        },
        reloadCurrent: async () => {
          calls.push(["reload"]);
          return failure;
        },
        list: async () => ({
          root: "/home/u/.config/kisui-terminal/mascot",
          current: "cat",
          entries: [
            { name: "cat", error: null },
            { name: "dog", error: "no mascot.toml" },
          ],
        }),
      },
    }),
  };
  const run = async (name: string, args: Record<string, unknown> = {}) =>
    table[name]!.run(args, caller);
  return { table, ran, calls, run };
}

describe("Window 全体の Command の CLI（#517）", () => {
  it("sidebar.toggle・scale・notice.dismiss は、キー操作と同じ Command を動かす", async () => {
    const { ran, run } = setup();
    await run("sidebar.toggle");
    await run("scale", { action: "in" });
    await run("scale", { action: "reset" });
    await run("notice.dismiss");
    expect(ran).toStrictEqual([
      { id: "sidebar.toggle" },
      { id: "scale", arg: "in" },
      { id: "scale", arg: "reset" },
      { id: "notice.dismiss" },
    ]);
  });

  it("scale は、in・out・reset のほかを断る", async () => {
    const { ran, run } = setup();
    await expect(run("scale", { action: "huge" })).rejects.toThrow();
    await expect(run("scale", {})).rejects.toThrow();
    expect(ran).toStrictEqual([]);
  });

  it("notice.update・notice.openDownload・notice.revealDownload は、相手が無ければ何もせずに断る", async () => {
    const none = setup();
    await expect(none.run("notice.update")).rejects.toThrow();
    await expect(
      none.run("notice.openDownload", { name: "report.pdf" }),
    ).rejects.toThrow();
    await expect(none.run("notice.revealDownload")).rejects.toThrow();
    expect(none.ran).toStrictEqual([]);
    // 新しい版は、`kisui update` と同じく調べ直してから断る
    expect(none.calls).toStrictEqual([["checkNow"]]);
    const some = setup({ update: true, download: true });
    await some.run("notice.update");
    expect(some.calls).toStrictEqual([["checkNow"], ["install"]]);
  });

  it("notice.openDownload は、名前が最後のダウンロードと同じときだけ開き、開いた名前を返す", async () => {
    const s = setup({ download: true });
    await expect(
      s.run("notice.openDownload", { name: "evil.command" }),
    ).rejects.toThrow(/report\.pdf/);
    await expect(s.run("notice.openDownload", {})).rejects.toThrow();
    expect(s.calls).toStrictEqual([]);
    expect(
      await s.run("notice.openDownload", { name: "report.pdf" }),
    ).toStrictEqual({ name: "report.pdf" });
    expect(await s.run("notice.revealDownload")).toStrictEqual({
      name: "report.pdf",
    });
    expect(s.calls).toStrictEqual([
      ["open", "report.pdf"],
      ["reveal", "report.pdf"],
    ]);
  });

  it("notice.openDownload・notice.revealDownload は、開けなかったら失敗を返す", async () => {
    const s = setup({ download: true, useFails: true });
    await expect(
      s.run("notice.openDownload", { name: "report.pdf" }),
    ).rejects.toThrow();
    await expect(s.run("notice.revealDownload")).rejects.toThrow();
  });

  it("notice.focusNotified は、通知を出した Pane が無ければ断る", async () => {
    await expect(setup().run("notice.focusNotified")).rejects.toThrow();
    await setup({ notified: true }).run("notice.focusNotified");
  });

  it("mascot.select は名前で選び（Dialog は開かない）、できなければ理由で断る。mascot.list は名前と理由だけを返す", async () => {
    const ok = setup();
    expect(await ok.run("mascot.select", { name: " cat " })).toStrictEqual({
      name: "cat",
    });
    await ok.run("mascot.reload");
    expect(ok.calls).toStrictEqual([["choose", "cat"], ["reload"]]);
    expect(ok.ran).toStrictEqual([]);
    await expect(ok.run("mascot.select", { name: " " })).rejects.toThrow();
    await expect(ok.run("mascot.select", {})).rejects.toThrow();
    expect(await ok.run("mascot.list")).toStrictEqual({
      current: "cat",
      entries: [
        { name: "cat", error: null },
        { name: "dog", error: "no mascot.toml" },
      ],
    });
    const bad = setup({ fail: true });
    await expect(bad.run("mascot.select", { name: "cat" })).rejects.toThrow(
      /broken/,
    );
    await expect(bad.run("mascot.reload")).rejects.toThrow(/broken/);
  });

  it("どれも、リモートの Machine の Pane の頼みは断る", async () => {
    const { table, ran, calls } = setup({
      update: true,
      download: true,
      notified: true,
    });
    const w = createWindowRun([table]);
    for (const name of Object.keys(table)) {
      const r = await w.run("dev-vm", {
        id: name,
        pane: "t1",
        tab: "w1",
        command: name,
        args: { action: "in", name: "cat" },
      });
      expect(errorOf(r), `${name} を通した`).toBeTruthy();
    }
    expect(ran).toStrictEqual([]);
    expect(calls).toStrictEqual([]);
  });
});
