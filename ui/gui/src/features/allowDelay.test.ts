// 許すボタンを押せるか（askQueue.ts と sessions/paneApproval.ts の canAllow）を、画面と同じく購読を通して読む。
// 出してから ALLOW_DELAY_MS たつと、描いた側の値も true に替わる（先頭が替わったあとも同じ）。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { afterEach, beforeEach, describe, it, mock } from "node:test";

// node では solid-js がサーバー用（購読しない作り）に解決されるので、ブラウザー用に向け直す（compose.test.ts と同じ）
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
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
  beforeEach(() => mock.timers.enable({ apis: ["setTimeout"] }));
  afterEach(() => {
    resetPaneApprovals();
    mock.timers.reset();
  });

  it("askQueue：出してからたつと押せるようになり、先頭が替わると押せなくなって、またたつと押せる", () => {
    const q = createAskQueue<{ name: string }>();
    const w = watch(q.canAllow);
    const a = q.ask({ name: "a" });
    q.ask({ name: "b" });
    assert.equal(w.shown(), false);
    mock.timers.tick(ALLOW_DELAY_MS);
    assert.equal(w.shown(), true);
    a.cancel();
    assert.equal(q.current()?.name, "b");
    assert.equal(w.shown(), false);
    mock.timers.tick(ALLOW_DELAY_MS);
    assert.equal(w.shown(), true);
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
    assert.equal(w.shown(), false);
    mock.timers.tick(ALLOW_DELAY_MS);
    assert.equal(w.shown(), true);
    w.dispose();
  });
});
