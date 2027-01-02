// `kisui workspace context add`・`kisui global-context add` の頼みを、許すかを人に聞く列。頼みが重なったら 1 つずつ順に出す（列は askQueue.ts。clipboard/clipboardPrompt.ts と同じ）。
// そのたびに聞き、答えを覚えない（人が中身を見て許したものだけが Workspace context に入るように）。
// 画面に出すのは views/main-window/dialogs/workspace-context/ContextAddDialog.tsx。画面にも Tauri にも触らない。
import { createAskQueue, type Asked, type Asking } from "../askQueue.ts";
import type { ContextInfo } from "./contextCommands.ts";

/** 許すかを聞く頼み 1 つ。どれも画面に省かずに出す。 */
export interface ContextAddAsk {
  /** 頼んだ Machine の、画面に出す名前 */
  machine: string;
  /** 頼んだ Pane の Terminal tab の、Sidebar の名前 */
  tab: string;
  /** 足す先のワークスペースの、画面に出す名前。Global context に足すなら undefined（#736） */
  workspace: string | undefined;
  /** 足すもの（パスの machine は、頼んだ Machine の CLI での名前。パスの Machine は、いつも頼んだ Machine） */
  item: ContextInfo;
}

/** 許可を待っている頼み。resolve で、許す（true）か断る（false）かを答える。 */
export type ContextAddPrompt = Asking<ContextAddAsk>;

/** 許すかを聞く関数の形（本物は askContextAdd）。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export type AskContextAdd = (ask: ContextAddAsk) => Asked;

/** 聞く列を作る（テストで、列を 1 つずつ作れるように）。 */
export const createContextAddPrompts = () => createAskQueue<ContextAddAsk>();

const prompts = createContextAddPrompts();

/** `kisui workspace context add` の頼みを、許すかを人に聞く。 */
export const askContextAdd: AskContextAdd = (a) => prompts.ask(a);
/** いま画面に出す頼み。 */
export const currentContextAdd = prompts.current;
/** いま画面に出している頼みを、許せるようになったか（許すボタンを押せるか）。 */
export const canAllowContextAdd = prompts.canAllow;
/** 今出している頼みの後ろで待っている数。 */
export const waitingContextAdds = prompts.waiting;

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;
  const { ALLOW_DELAY_MS } = await import("../allowDelay.ts");

  // `kisui workspace context add` の頼みを人に聞く列（addPrompt.ts）：1 つずつ順に出し、待っている数を数え、答えを覚えない。
  // 出したばかりの頼みを許す答えは効かない（allowDelay.ts）。

  const ask = (path: string): ContextAddAsk => ({
    machine: "dev",
    tab: "api",
    workspace: "w",
    item: { kind: "path", title: "", machine: "dev", path },
  });

  /** 出している頼みを、許せるようになるまで待つ。 */
  const settle = () => vi.advanceTimersByTime(ALLOW_DELAY_MS);

  describe("Workspace context に足す頼みの列", () => {
    beforeEach(() =>
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
    );
    afterEach(() => vi.useRealTimers());

    it("重なったら 1 つずつ順に出し、後ろで待っている数を数える", async () => {
      const p = createContextAddPrompts();
      expect(p.current()).toBeUndefined();
      expect(p.waiting()).toBe(0);
      const a = p.ask(ask("/a"));
      const b = p.ask(ask("/b"));
      const c = p.ask(ask("/c"));
      expect(p.current()?.item).toStrictEqual(ask("/a").item);
      expect(p.waiting()).toBe(2);
      settle();
      p.current()?.resolve(true);
      expect(await a.allowed).toBe(true);
      expect(p.current()?.item).toStrictEqual(ask("/b").item);
      expect(p.waiting()).toBe(1);
      p.current()?.resolve(false);
      expect(await b.allowed).toBe(false);
      expect(p.waiting()).toBe(0);
      c.cancel();
      expect(await c.allowed).toBe(false);
      expect(p.current()).toBeUndefined();
    });

    it("答えを覚えない（同じ頼みも、毎回聞く）", async () => {
      const p = createContextAddPrompts();
      const first = p.ask(ask("/a"));
      settle();
      p.current()?.resolve(true);
      await first.allowed;
      const again = p.ask(ask("/a"));
      expect(p.current()?.item).toStrictEqual(ask("/a").item);
      p.current()?.resolve(false);
      expect(await again.allowed).toBe(false);
    });

    it("待っている途中の頼みを取り下げると、列から外れ、今出しているものは変わらない", async () => {
      const p = createContextAddPrompts();
      p.ask(ask("/a"));
      const b = p.ask(ask("/b"));
      b.cancel();
      expect(await b.allowed).toBe(false);
      expect(p.current()?.item).toStrictEqual(ask("/a").item);
      expect(p.waiting()).toBe(0);
    });

    it("出したばかりの頼みを許す答えは効かず、少したつと効く", async () => {
      const p = createContextAddPrompts();
      const a = p.ask(ask("/a"));
      expect(p.canAllow()).toBe(false);
      p.current()?.resolve(true);
      expect(p.current()?.item).toStrictEqual(ask("/a").item);
      vi.advanceTimersByTime(ALLOW_DELAY_MS - 1);
      p.current()?.resolve(true);
      expect(p.canAllow()).toBe(false);
      expect(p.current()?.item).toStrictEqual(ask("/a").item);
      vi.advanceTimersByTime(1);
      expect(p.canAllow()).toBe(true);
      p.current()?.resolve(true);
      expect(await a.allowed).toBe(true);
    });

    it("出しているものが取り下げで替わった直後は、次の頼みを許す答えが効かない", async () => {
      const p = createContextAddPrompts();
      const a = p.ask(ask("/a"));
      const b = p.ask(ask("/b"));
      settle();
      expect(p.canAllow()).toBe(true);
      a.cancel();
      expect(await a.allowed).toBe(false);
      // 人が /a を見て押した許すが、替わったばかりの /b に届いても効かない
      const shown = p.current();
      expect(shown?.item).toStrictEqual(ask("/b").item);
      expect(p.canAllow()).toBe(false);
      shown?.resolve(true);
      expect(p.current()).toBe(shown);
      // 断る答えは、すぐに効く
      shown?.resolve(false);
      expect(await b.allowed).toBe(false);
    });

    it("答えて次が出た直後も、次の頼みを許す答えは効かない", async () => {
      const p = createContextAddPrompts();
      const a = p.ask(ask("/a"));
      p.ask(ask("/b"));
      settle();
      p.current()?.resolve(true);
      expect(await a.allowed).toBe(true);
      p.current()?.resolve(true);
      expect(p.current()?.item).toStrictEqual(ask("/b").item);
      settle();
      expect(p.canAllow()).toBe(true);
    });
  });
}
