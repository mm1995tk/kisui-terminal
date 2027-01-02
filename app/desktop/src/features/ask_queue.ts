// 人に 1 つずつ順に聞く列。頼みが重なったら先頭の 1 つだけを画面に出し、答えたら次を出す。答えは覚えない。
// 頼みが画面に出てから少しの間は、許す答えを受け付けない（allow_delay.ts）。
// クリップボードの読み取りの許可（clipboard/clipboard_prompt.ts）と、`kisui workspace context add` の許可
// （workspace_context/add_prompt.ts）と、ファイルの転送の許可（file_transfer/transfer_prompt.ts）が使う。画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

import { createAllowDelay } from "./allow_delay.ts";

/**
 * 答えを待っている頼み。resolve で、許す（true）か断る（false）かを答える。
 * 許す答えは、その頼みを画面に出してから少したつまで効かない（canAllow が true になるまで）。
 */
export type Asking<A> = A & { resolve: (allowed: boolean) => void };

/** 聞いた頼みの答え。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export interface Asked {
  allowed: Promise<boolean>;
  cancel: () => void;
}

/** 列を作る。 */
export function createAskQueue<A extends object>() {
  const [queue, setQueue] = createSignal<Asking<A>[]>([]);
  const delay = createAllowDelay<Asking<A>>();
  const update = (f: (q: Asking<A>[]) => Asking<A>[]) => {
    setQueue(f);
    delay.shown(queue()[0]);
  };
  return {
    /** 頼み what を列の最後に足す */
    ask(what: A): Asked {
      let entry!: Asking<A>;
      const allowed = new Promise<boolean>((resolve) => {
        entry = {
          ...what,
          resolve: (ok) => {
            // 出したばかり（または出していない）頼みを許す答えは受け付けない
            if (ok && !delay.canAllow(entry)) return;
            update((q) => q.filter((e) => e !== entry));
            resolve(ok);
          },
        };
      });
      update((q) => [...q, entry]);
      return { allowed, cancel: () => entry.resolve(false) };
    },
    /** いま画面に出す頼み（先頭 1 つ。残りは順に出す） */
    current: (): Asking<A> | undefined => queue()[0],
    /** いま画面に出している頼みを、許せるようになったか（許すボタンを押せるか） */
    canAllow: (): boolean => {
      const head = queue()[0];
      return head !== undefined && delay.canAllow(head);
    },
    /** 今出している頼みの後ろで待っている数 */
    waiting: (): number => Math.max(0, queue().length - 1),
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;
  const { ALLOW_DELAY_MS } = await import("./allow_delay.ts");

  describe("許すかを人に聞く列", () => {
    beforeEach(() => void vi.useFakeTimers({ toFake: ["setTimeout"] }));
    afterEach(() => void vi.useRealTimers());

    it("重なったら 1 つずつ順に出し、後ろで待っている数を数える。取り下げたものは、断りとして列から外す", async () => {
      const q = createAskQueue<{ name: string }>();
      expect([q.current(), q.waiting()]).toStrictEqual([undefined, 0]);
      const [a, b, c, d] = ["a", "b", "c", "d"].map((name) => q.ask({ name }));
      expect([q.current()?.name, q.waiting()]).toStrictEqual(["a", 3]);
      c!.cancel();
      expect(await c!.allowed).toBe(false);
      expect([q.current()?.name, q.waiting()]).toStrictEqual(["a", 2]);
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      q.current()?.resolve(true);
      expect(await a!.allowed).toBe(true);
      expect([q.current()?.name, q.waiting()]).toStrictEqual(["b", 1]);
      q.current()?.resolve(false);
      expect(await b!.allowed).toBe(false);
      d!.cancel();
      expect(await d!.allowed).toBe(false);
      expect([q.current(), q.waiting()]).toStrictEqual([undefined, 0]);
    });

    it("答えを覚えない（同じ頼みも、毎回聞く）", async () => {
      const q = createAskQueue<{ name: string }>();
      const first = q.ask({ name: "a" });
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      q.current()?.resolve(true);
      await first.allowed;
      q.ask({ name: "a" });
      expect(q.current()?.name).toBe("a");
    });

    it.each([
      { how: "取り下げ", next: false },
      { how: "答え", next: true },
    ])(
      "出したばかり（前の頼みの$how で替わった直後も）の頼みを許す答えは効かない。断る答えは効く",
      async ({ next }) => {
        const q = createAskQueue<{ name: string }>();
        const a = q.ask({ name: "a" });
        const b = q.ask({ name: "b" });
        q.current()?.resolve(true);
        expect([q.current()?.name, q.canAllow()]).toStrictEqual(["a", false]);
        vi.advanceTimersByTime(ALLOW_DELAY_MS);
        expect(q.canAllow()).toBe(true);
        // 人が a を見て押した許すが、替わったばかりの b に届いても効かない
        if (next) q.current()?.resolve(true);
        else a.cancel();
        expect(await a.allowed).toBe(next);
        q.current()?.resolve(true);
        expect([q.current()?.name, q.canAllow()]).toStrictEqual(["b", false]);
        q.current()?.resolve(false);
        expect(await b.allowed).toBe(false);
      },
    );
  });
}
