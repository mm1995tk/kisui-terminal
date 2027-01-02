// 許すボタンを押せるか（askQueue.ts と sessions/paneApproval.ts の canAllow）を、画面と同じく購読を通して読む。
// 出してから ALLOW_DELAY_MS たつと、描いた側の値も true に替わる（先頭が替わったあとも同じ）。
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

const { createRoot, createRenderEffect } = await import("solid-js");
const { ALLOW_DELAY_MS } = await import("./allowDelay.ts");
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
