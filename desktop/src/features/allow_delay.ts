// 許すかを聞く Dialog の、許すボタンを効かせるまでの間。頼みが画面に出てから（出す頼みが替わってから）ALLOW_DELAY_MS の間は、
// 許す答えを受け付けない。人が前の頼みを見て押しかけていたクリックやキーが、替わったばかりの別の頼みを許してしまわないように。
// 断る答え（Deny・Esc・取り下げ）はいつでも受け付ける。
// 使うのは ask_queue.ts（クリップボードの読み取り・Workspace context に足す頼み）、file_transfer/transfer_prompt.ts と
// sessions/pane_approval.ts。画面にも Tauri にも触らない。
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
  const { afterEach, beforeEach, expect, it, vi } = import.meta.vitest;
  const { createRenderEffect, createRoot } = await import("solid-js");

  beforeEach(() => void vi.useFakeTimers({ toFake: ["setTimeout"] }));
  afterEach(() => void vi.useRealTimers());

  it("出してから少したつと許せるようになり、先頭が替わると、またたつまで許せない。画面の描いた値も替わる", () => {
    const delay = createAllowDelay<object>();
    const [a, b] = [{}, {}];
    /** 画面と同じく購読して、最後に描いた値 */
    let shown = { a: false, b: false };
    const stop = createRoot((dispose) => {
      createRenderEffect(() => {
        shown = { a: delay.canAllow(a), b: delay.canAllow(b) };
      });
      return dispose;
    });
    delay.shown(a);
    vi.advanceTimersByTime(ALLOW_DELAY_MS - 1);
    delay.shown(a);
    expect(shown).toStrictEqual({ a: false, b: false });
    vi.advanceTimersByTime(1);
    expect(shown).toStrictEqual({ a: true, b: false });
    delay.shown(b);
    expect(shown).toStrictEqual({ a: false, b: false });
    vi.advanceTimersByTime(ALLOW_DELAY_MS);
    expect(shown).toStrictEqual({ a: false, b: true });
    stop();
  });

  it("たつ前に替わった頼みは、前の頼みを出してからの時間では許せるようにならない", () => {
    const delay = createAllowDelay<object>();
    const [a, b] = [{}, {}];
    delay.shown(a);
    vi.advanceTimersByTime(ALLOW_DELAY_MS - 1);
    delay.shown(b);
    vi.advanceTimersByTime(1);
    expect(delay.canAllow(a)).toBe(false);
    expect(delay.canAllow(b)).toBe(false);
  });
}
