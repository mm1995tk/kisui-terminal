import { describe, expect, it } from "vitest";

import type { WindowRunReport } from "../../infrastructure/rpc/protocol.ts";

import { createWindowRun } from "../commands/windowRun.ts";
import { LOCAL } from "../sessions/native.ts";
import { createClipboardCommands } from "./historyCommand.ts";

/** 答えの、断りの理由（行えたなら undefined）。 */
const errorOf = (r: WindowRunReport) => ("error" in r ? r.error : undefined);

const rq = (id = "x1") => ({
  id,
  pane: "t1",
  tab: "w1",
  command: "clipboard.history",
  args: {},
});

/** 答えを、テストが決める聞き手。 */
function asker() {
  const asked: {
    tab: string;
    answer: (ok: boolean) => void;
    cancelled: boolean;
  }[] = [];
  const ask = (tab: string) => {
    let answer!: (ok: boolean) => void;
    const allowed = new Promise<boolean>((r) => (answer = r));
    const q = { tab, answer, cancelled: false };
    asked.push(q);
    return {
      allowed,
      cancel: () => {
        q.cancelled = true;
        answer(false);
      },
    };
  };
  return { asked, ask };
}

const tick = () => new Promise((r) => setTimeout(r, 0));

describe("kisui clipboard history（#517）", () => {
  const entries = [
    { text: "new", copiedAt: 2 },
    { text: "old", copiedAt: 1 },
  ];

  it("読むたびに人に聞き、許したときだけ履歴を返す（答えは覚えない）", async () => {
    const { asked, ask } = asker();
    let listed = 0;
    const w = createWindowRun([
      createClipboardCommands({
        list: async () => {
          listed++;
          return entries;
        },
        ask,
        tabName: (c) => (c.tab === "w1" ? "repo" : undefined),
      }),
    ]);
    const first = w.run(LOCAL, rq("a"));
    await tick();
    expect(asked.length).toBe(1);
    expect(asked[0]!.tab, "頼んだ Pane の Tab の名前を見せる").toBe("repo");
    expect(listed).toBe(0);
    asked[0]!.answer(true);
    expect(await first).toStrictEqual({ result: { entries } });
    const second = w.run(LOCAL, rq("b"));
    await tick();
    expect(asked.length, "2 回目も聞く").toBe(2);
    asked[1]!.answer(false);
    const r = await second;
    expect(errorOf(r)).toBeTruthy();
    expect(listed).toBe(1);
  });

  it("serve が待つのをやめたら、聞くのをやめる", async () => {
    const { asked, ask } = asker();
    const w = createWindowRun([
      createClipboardCommands({
        list: async () => entries,
        ask,
        tabName: () => undefined,
      }),
    ]);
    const p = w.run(LOCAL, rq("a"));
    await tick();
    w.cancel(LOCAL, "a");
    expect(errorOf(await p)).toBeTruthy();
    expect(asked[0]!.cancelled).toBe(true);
  });

  it("リモートの Machine の Pane の頼みは、聞かずに断る", async () => {
    const { asked, ask } = asker();
    const w = createWindowRun([
      createClipboardCommands({
        list: async () => entries,
        ask,
        tabName: () => undefined,
      }),
    ]);
    expect(errorOf(await w.run("dev-vm", rq()))).toBeTruthy();
    expect(asked.length).toBe(0);
  });
});
