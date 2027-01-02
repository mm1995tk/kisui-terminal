// `kisui clipboard history`（#517）：Pane の中のコマンドが Window に頼む、クリップボードの履歴（clipboard.history）。
// commands/window_run.ts の受け持ちの表を作る。キー操作の clipboard.history は履歴の Dialog を開くが、CLI は履歴をそのまま返す。
// 画面にも Tauri にも触らない。
//
// 履歴には、前にコピーしたもの（パスワードなど）が残っているので、`kisui clipboard paste` と同じく、読むたびに Window で人に聞き、
// 答えを覚えない（clipboard_prompt.ts の askClipboardHistory）。そのうえ remote を書かず、手元の PC の Pane の頼みだけを受ける：
// 今のクリップボード 1 つ（paste）より多くのものが出るので、リモートの Machine の Pane には、聞いたうえでも読ませない。
import { T } from "../../i18n/index.ts";
import {
  WindowCommandError,
  type WindowCaller,
  type WindowCommandTable,
} from "../commands/window_run.ts";
import type { HistoryEntry, ListClipboardHistory } from "./history.ts";

/** 読むたびに、読ませてよいかを人に聞く（本物は clipboard_prompt.ts の askClipboardHistory）。tab は頼んだ Pane の Terminal tab の名前。 */
export type AskClipboardHistory = (tab: string) => {
  allowed: Promise<boolean>;
  cancel: () => void;
};

/** `kisui clipboard history` の受け持ちの表を作る。 */
export function createClipboardCommands(deps: {
  list: ListClipboardHistory;
  ask: AskClipboardHistory;
  /** 頼んだ Pane の Terminal tab の、Sidebar の名前（見つからなければ undefined） */
  tabName(c: WindowCaller): string | undefined;
}): WindowCommandTable {
  return {
    "clipboard.history": {
      run: async (_args, c): Promise<{ entries: HistoryEntry[] }> => {
        // どの Tab の Pane が頼んだかを見せる（エージェントを何人か動かしていても、頼んだ覚えがあるかを確かめられるように）
        const q = deps.ask(deps.tabName(c) ?? c.tab);
        // serve が待つのをやめたら、聞くのをやめる（断りとして取り下げる）
        const stop = () => q.cancel();
        c.signal.addEventListener("abort", stop);
        let allowed: boolean;
        try {
          allowed = await q.allowed;
        } finally {
          c.signal.removeEventListener("abort", stop);
        }
        if (!allowed)
          throw new WindowCommandError(T("clipboardCli.err.denied"));
        const entries = await deps.list();
        return {
          entries: entries.map((e) => ({ text: e.text, copiedAt: e.copiedAt })),
        };
      },
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createWindowRun } = await import("../commands/window_run.ts");
  const { LOCAL } = await import("../sessions/native.ts");

  describe("kisui clipboard history（#517）", () => {
    const entries = [
      { text: "new", copiedAt: 2 },
      { text: "old", copiedAt: 1 },
    ];

    /** Window と、答えをテストが決める聞き手。 */
    function setup() {
      const asked: {
        tab: string;
        answer: (ok: boolean) => void;
        cancelled: boolean;
      }[] = [];
      let listed = 0;
      const w = createWindowRun([
        createClipboardCommands({
          list: async () => {
            listed++;
            return entries;
          },
          ask: (tab) => {
            let answer!: (ok: boolean) => void;
            const allowed = new Promise<boolean>((r) => (answer = r));
            const q = { tab, answer, cancelled: false };
            asked.push(q);
            const cancel = () => {
              q.cancelled = true;
              answer(false);
            };
            return { allowed, cancel };
          },
          tabName: (c) => (c.tab === "w1" ? "repo" : undefined),
        }),
      ]);
      const run = (target: string, id: string, tab = "w1") =>
        w.run(target, {
          id,
          pane: "t1",
          tab,
          command: "clipboard.history",
          args: {},
        });
      return { asked, run, cancel: w.cancel, listed: () => listed };
    }
    const tick = () => new Promise((r) => setTimeout(r, 0));
    const denied = { error: expect.stringMatching(/./) };

    it("読むたびに人に聞き、許したときだけ履歴を返す（答えは覚えない）", async () => {
      const s = setup();
      const first = s.run(LOCAL, "a");
      await tick();
      expect(s.asked.length).toBe(1);
      expect(s.asked[0]!.tab, "頼んだ Pane の Tab の名前を見せる").toBe("repo");
      expect(s.listed()).toBe(0);
      s.asked[0]!.answer(true);
      expect(await first).toStrictEqual({ result: { entries } });
      const second = s.run(LOCAL, "b", "w2");
      await tick();
      expect(s.asked.length, "2 回目も聞く").toBe(2);
      expect(s.asked[1]!.tab, "名前が分からなければ id を見せる").toBe("w2");
      s.asked[1]!.answer(false);
      expect(await second).toMatchObject(denied);
      expect(s.listed()).toBe(1);
    });

    it("serve が待つのをやめたら、聞くのをやめる", async () => {
      const s = setup();
      const p = s.run(LOCAL, "a");
      await tick();
      s.cancel(LOCAL, "a");
      expect(await p).toMatchObject(denied);
      expect(s.asked[0]!.cancelled).toBe(true);
    });

    it("リモートの Machine の Pane の頼みは、聞かずに断る", async () => {
      const s = setup();
      expect(await s.run("dev-vm", "x1")).toMatchObject(denied);
      expect(s.asked.length).toBe(0);
    });
  });
}
