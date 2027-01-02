import { describe, expect, it } from "vitest";

import {
  argFlag,
  argOptionalString,
  argString,
  createWindowRun,
  WindowCommandError,
} from "./windowRun.ts";
import { LOCAL } from "../sessions/native.ts";

const rq = (
  command: string,
  args: Record<string, unknown> = {},
  id = "x1",
) => ({
  id,
  pane: "t1",
  tab: "w1",
  command,
  args,
});

describe("window.run の受け口", () => {
  it("名前の受け持ちに、引数と頼んだ側を渡し、返した値を result にする", async () => {
    const seen: unknown[] = [];
    const w = createWindowRun([
      {
        "tab.rename": {
          remote: true,
          run: (args, c) => {
            seen.push([args, c.from, c.pane, c.tab]);
            return { id: "w9" };
          },
        },
      },
      { "workspace.list": { remote: true, run: async () => undefined } },
    ]);
    expect(await w.run("dev", rq("tab.rename", { tab: "a" }))).toStrictEqual({
      result: { id: "w9" },
    });
    expect(seen).toStrictEqual([[{ tab: "a" }, "dev", "t1", "w1"]]);
    // 何も返さない受け持ちの result は、空のオブジェクト
    expect(await w.run("dev", rq("workspace.list"))).toStrictEqual({
      result: {},
    });
  });

  it("知らない名前・受け持ちの断りは、理由（と code）にして返す（投げない）", async () => {
    const w = createWindowRun([
      {
        "tab.close": {
          remote: true,
          run: () => {
            throw new WindowCommandError("running", "busy");
          },
        },
        "tab.show": {
          remote: true,
          run: () => {
            throw new WindowCommandError("no tab");
          },
        },
        "tab.move": {
          remote: true,
          run: () => Promise.reject(new Error("boom")),
        },
      },
    ]);
    const unknown = await w.run("dev", rq("tab.nope"));
    expect(
      "error" in unknown && unknown.error.includes("tab.nope"),
    ).toBeTruthy();
    expect(await w.run("dev", rq("tab.close"))).toStrictEqual({
      error: "running",
      code: "busy",
    });
    expect(await w.run("dev", rq("tab.show"))).toStrictEqual({
      error: "no tab",
    });
    expect(await w.run("dev", rq("tab.move"))).toStrictEqual({ error: "boom" });
  });

  it("remote を書いていない受け持ちは、リモートの Machine の Pane の頼みを渡されない（既定で閉じる）", async () => {
    const seen: string[] = [];
    const w = createWindowRun([
      {
        "workspace.close": {
          run: (_, c) => {
            seen.push(c.from);
            return { ok: true };
          },
        },
      },
    ]);
    const r = await w.run("dev", rq("workspace.close"));
    expect("error" in r && r.error.includes("workspace.close")).toBeTruthy();
    expect(seen).toStrictEqual([]);
    // 手元の PC の Pane の頼みは渡す
    expect(await w.run(LOCAL, rq("workspace.close"))).toStrictEqual({
      result: { ok: true },
    });
    expect(seen).toStrictEqual([LOCAL]);
  });

  it("同じ名前の受け持ちが 2 つあれば、作るときに投げる", () => {
    expect(() =>
      createWindowRun([
        { "tab.list": { run: () => 1 } },
        { "tab.list": { run: () => 2 } },
      ]),
    ).toThrow();
  });

  it("取り下げは、その Machine のその頼みの signal だけを終わらせる", async () => {
    const signals: AbortSignal[] = [];
    let release!: () => void;
    const held = new Promise<void>((r) => (release = r));
    const w = createWindowRun([
      {
        "clipboard.history": {
          remote: true,
          run: async (_, c) => {
            signals.push(c.signal);
            await held;
          },
        },
      },
    ]);
    const a = w.run("dev", rq("clipboard.history", {}, "x1"));
    const b = w.run("build", rq("clipboard.history", {}, "x1"));
    w.cancel("dev", "x1");
    expect(signals.map((s) => s.aborted)).toStrictEqual([true, false]);
    release();
    await Promise.all([a, b]);
    // 終わった頼みの取り下げは、何もしない
    w.cancel("build", "x1");
    expect(signals[1].aborted).toBe(false);
  });

  it("引数は、型を確かめてから使う", () => {
    expect(argString({ tab: "a" }, "tab")).toBe("a");
    expect(() => argString({ tab: 1 }, "tab")).toThrow(WindowCommandError);
    expect(() => argString({}, "tab")).toThrow(WindowCommandError);
    expect(argOptionalString({}, "workspace")).toBeUndefined();
    expect(() => argOptionalString({ workspace: [] }, "workspace")).toThrow(
      WindowCommandError,
    );
    expect(argFlag({}, "force")).toBe(false);
    expect(argFlag({ force: true }, "force")).toBe(true);
    expect(() => argFlag({ force: "yes" }, "force")).toThrow(
      WindowCommandError,
    );
  });
});
