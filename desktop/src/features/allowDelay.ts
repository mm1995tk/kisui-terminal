// 許すかを聞く Dialog の、許すボタンを効かせるまでの間。頼みが画面に出てから（出す頼みが替わってから）ALLOW_DELAY_MS の間は、
// 許す答えを受け付けない。人が前の頼みを見て押しかけていたクリックやキーが、替わったばかりの別の頼みを許してしまわないように。
// 断る答え（Deny・Esc・取り下げ）はいつでも受け付ける。
// 使うのは askQueue.ts（クリップボードの読み取り・Workspace context に足す頼み）、file-transfer/transferPrompt.ts と
// sessions/paneApproval.ts。画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

/** 頼みが出てから、許す答えを受け付けるまでの間（ミリ秒）。押しかけていた手が止まるには足り、ふつうに読んで押す人は待たされない長さ。 */
export const ALLOW_DELAY_MS = 500;

/**
 * 出している頼みが、許す答えを受け付けるようになったかを覚える。
 * 列は、先頭（画面に出す頼み）が変わりうる所で shown を呼ぶ。先頭が替わっていなければ何もしない。
 */
export function createAllowDelay<T extends object>(delayMs = ALLOW_DELAY_MS) {
  // 許す答えを受け付けるようになった頼み（出してから delayMs たった先頭）
  const [ready, setReady] = createSignal<T | undefined>(undefined);
  let head: T | undefined;
  return {
    /** 画面に出す頼みが head になった（無ければ undefined）。 */
    shown(next: T | undefined): void {
      if (next === head) return;
      head = next;
      setReady(undefined);
      if (next === undefined) return;
      // テストで node:test の mock.timers が効くように、呼ぶときに setTimeout を引く
      setTimeout(() => {
        if (head === next) setReady(() => next);
      }, delayMs);
    },
    /**
     * 頼み what を、いま許してよいか（画面に出していて、出してから delayMs たったか）。
     * ready をいつも読む（先に head で決めて読まずに返すと、画面が ready を購読せず、たっても描き直されない）。
     */
    canAllow(what: T): boolean {
      const r = ready();
      return r === what && what === head;
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  // 許すボタンを押せるか（askQueue.ts と sessions/paneApproval.ts の canAllow）を、画面と同じく購読を通して読む。
  // 出してから ALLOW_DELAY_MS たつと、描いた側の値も true に替わる（先頭が替わったあとも同じ）。

  const { createRoot, createRenderEffect } = await import("solid-js");

  const { createAskQueue } = await import("./askQueue.ts");
  const { askPaneOpen, canAllowPaneApproval, resetPaneApprovals } =
    await import("./sessions/paneApproval.ts");

  /** read を画面と同じく購読して読み、最後に描いた値を返す関数を作る。 */
  function watch(read: () => boolean): {
    shown: () => boolean;
    dispose: () => void;
  } {
    let last = false;
    const dispose = createRoot((dispose) => {
      createRenderEffect(() => {
        last = read();
      });
      return dispose;
    });
    return { shown: () => last, dispose };
  }

  describe("許すボタンを押せるかを、購読を通して読む", () => {
    beforeEach(() =>
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
    );
    afterEach(() => {
      resetPaneApprovals();
      vi.useRealTimers();
    });

    it("askQueue：出してからたつと押せるようになり、先頭が替わると押せなくなって、またたつと押せる", () => {
      const q = createAskQueue<{ name: string }>();
      const w = watch(q.canAllow);
      const a = q.ask({ name: "a" });
      q.ask({ name: "b" });
      expect(w.shown()).toBe(false);
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      expect(w.shown()).toBe(true);
      a.cancel();
      expect(q.current()?.name).toBe("b");
      expect(w.shown()).toBe(false);
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      expect(w.shown()).toBe(true);
      w.dispose();
    });

    it("paneApproval：出してからたつと押せるようになる", () => {
      const w = watch(canAllowPaneApproval);
      void askPaneOpen({
        kind: "open",
        id: "r1",
        from: "dev",
        workspace: "w",
        isNew: false,
        name: "a",
        cwd: "",
        argv: [],
      });
      expect(w.shown()).toBe(false);
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      expect(w.shown()).toBe(true);
      w.dispose();
    });
  });
}
