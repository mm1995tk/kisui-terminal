import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

// node では solid-js がサーバー用に解決されるので、ブラウザー用に向け直す（compose.test.ts と同じ。読み込む前に向け直す）
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});

const { createCommandRunner } = await import("./run.ts");

/** どの名前を引いても、何もしない関数を返す偽物（over は、その名前だけ差し替える）。 */
function stub(over: Record<string, unknown> = {}): never {
  return new Proxy(over, {
    get: (t, k) => (k in t ? t[k as string] : () => undefined),
  }) as never;
}

describe("tab.panes（ペインの Dialog。リーダーの p）と app.window（App の Dialog。リーダーの a）", () => {
  /** 出しているタブ（shown）を決めて、コマンドを動かす道具を作る。Dialog があるのは windows の種類だけ。 */
  function setupWindows(shown: {
    browser?: boolean;
    db?: boolean;
    terminal?: boolean;
    detached?: boolean;
  }) {
    const seen: string[] = [];
    const windows = ["browser", "db"];
    const run = createCommandRunner({
      workspaces: stub({
        currentGws: () => ({ id: "g1" }),
        focus: () => (shown.terminal ? { target: "local", id: "w1" } : null),
        shownContent: () =>
          shown.browser
            ? { kind: "browser", id: "b1" }
            : shown.db
              ? { kind: "db", id: "d1" }
              : shown.terminal
                ? { kind: "term", target: "local", ws: "w1" }
                : undefined,
        cannot: (title: string, text: string) =>
          void seen.push(`cannot ${title} / ${text}`),
      }),
      tabs: stub(),
      emptyTabs: stub(),
      tabPanes: stub(),
      beside: stub(),
      detach: stub({
        shown: () =>
          shown.browser || shown.db || shown.terminal ? "tab" : undefined,
        reveal: () => {
          if (shown.detached) seen.push("reveal");
          return !!shown.detached;
        },
      }),
      terminals: stub(),
      shownPages: stub(),
      apps: stub(),
      workspaceContext: stub(),
      downloads: stub(),
      updates: stub(),
      mascot: stub(),
      scale: stub(),
      proxy: stub(),
      showToast: () => undefined,
      focusTerminal: () => undefined,
      ui: stub({
        openPanes: () => void seen.push("open panes"),
        openAppWindow: (kind: string) => {
          if (!windows.includes(kind)) return false;
          seen.push(`open ${kind}`);
          return true;
        },
      }),
    });
    return { seen, runCommand: run.runCommand };
  }

  it("p は、どの種類のペインにキーがあっても、ペインの Dialog を 1 回で開く", () => {
    for (const shown of [
      { terminal: true },
      { browser: true, terminal: true },
      { browser: true },
      { db: true },
    ]) {
      const { seen, runCommand } = setupWindows(shown);
      runCommand({ id: "tab.panes" });
      assert.deepEqual(seen, ["open panes"]);
    }
  });

  it("p は、Detached Window に出しているタブなら、その Window を前に出す。タブを出していなければ、その旨を伝える", () => {
    const out = setupWindows({ browser: true, detached: true });
    out.runCommand({ id: "tab.panes" });
    assert.deepEqual(out.seen, ["reveal"]);
    const none = setupWindows({});
    none.runCommand({ id: "tab.panes" });
    assert.deepEqual(none.seen, [
      "cannot No panes here / " +
        "No tab is shown. Press n after the leader to create one.",
    ]);
  });

  it("a は、裏にほかの種類のタブがあっても、キーを向けている App の Dialog を開く（#458・#459）", () => {
    for (const [shown, kind] of [
      [{ db: true, terminal: true }, "db"],
      [{ db: true }, "db"],
      [{ browser: true, terminal: true }, "browser"],
      [{ browser: true, db: true }, "browser"],
    ] as const) {
      const { seen, runCommand } = setupWindows(shown);
      runCommand({ id: "app.window" });
      assert.deepEqual(seen, [`open ${kind}`]);
    }
  });

  it("a は、Detached Window に出している、並べていないタブなら、状態を持つ Main Window で開く", () => {
    const { seen, runCommand } = setupWindows({ db: true, detached: true });
    runCommand({ id: "app.window" });
    assert.deepEqual(seen, ["open db"]);
  });

  it("a は、Dialog の無い App（ターミナル）と、タブの無い所では、開かずに p を案内する", () => {
    for (const shown of [{ terminal: true }, {}]) {
      const { seen, runCommand } = setupWindows(shown);
      runCommand({ id: "app.window" });
      assert.deepEqual(seen, [
        "cannot This app has no dialog / Press p after the leader for the panes.",
      ]);
    }
  });
});
