import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { TabRef } from "./model.ts";
import {
  DetachedRestorer,
  restoreStep,
  type RestoreView,
  type SavedTab,
} from "./restoreDetached.ts";

const BROWSER: TabRef = { kind: "browser", id: "b1" };
const TERM: TabRef = { kind: "term", target: "@local", ws: "1", title: "t" };
const DB: TabRef = { kind: "db", id: "db1", target: "m", connection: "c" };

const S_BROWSER: SavedTab = { kind: "browser", id: "b1" };
const S_TERM: SavedTab = { kind: "term", machine: "@local", workspace: "1" };
const S_DB: SavedTab = { kind: "db", id: "db1" };

function view(over: Partial<RestoreView> = {}): RestoreView {
  return {
    tabs: () => [BROWSER, TERM, DB],
    members: (t) => [t],
    browser: true,
    browserReady: () => true,
    browserUrl: () => "https://example.com/",
    connected: () => true,
    serveWorkspaces: () => ["1"],
    holder: () => undefined,
    ...over,
  };
}

describe("前の起動で Detached Window にあったタブを開き直す（#616）", () => {
  it("タブが戻っていれば開き直す", () => {
    for (const [saved, tab] of [
      [S_BROWSER, BROWSER],
      [S_TERM, TERM],
      [S_DB, DB],
    ] as const)
      assert.deepEqual(restoreStep(saved, view()), { kind: "open", tab });
  });

  it("Terminal tab は、マシンにつながって、ワークスペースの一覧が届くまで待つ", () => {
    assert.equal(
      restoreStep(S_TERM, view({ connected: () => false })).kind,
      "wait",
    );
    assert.equal(
      restoreStep(S_TERM, view({ serveWorkspaces: () => undefined })).kind,
      "wait",
    );
    // 一覧にあるが、まだ GUI のワークスペースの記録に入っていない（reconcile を待つ）
    assert.equal(restoreStep(S_TERM, view({ tabs: () => [] })).kind, "wait");
  });

  it("Terminal tab のワークスペースが kisui serve の一覧に無ければ捨てる", () => {
    assert.equal(
      restoreStep(S_TERM, view({ serveWorkspaces: () => ["2"] })).kind,
      "drop",
    );
  });

  it("Database tab は、マシンにつながるまで待つ", () => {
    assert.equal(
      restoreStep(S_DB, view({ connected: () => false })).kind,
      "wait",
    );
  });

  it("Browser tab は、覚えていたタブを読み終えるまで待つ。新しいタブのページと、内蔵ブラウザを使わないときは捨てる", () => {
    assert.equal(
      restoreStep(S_BROWSER, view({ browserReady: () => false })).kind,
      "wait",
    );
    assert.equal(
      restoreStep(S_BROWSER, view({ browserUrl: () => "" })).kind,
      "drop",
    );
    assert.equal(
      restoreStep(S_BROWSER, view({ browserUrl: () => undefined })).kind,
      "drop",
    );
    assert.equal(restoreStep(S_BROWSER, view({ browser: false })).kind, "drop");
  });

  it("無くなったタブと、もう Detached Window にあるタブは捨てる", () => {
    assert.equal(restoreStep(S_DB, view({ tabs: () => [] })).kind, "drop");
    assert.equal(restoreStep(S_BROWSER, view({ tabs: () => [] })).kind, "drop");
    assert.equal(
      restoreStep(S_DB, view({ holder: () => "detached-1" })).kind,
      "drop",
    );
  });

  it("タブが戻ったら 1 度だけ移し、無くなったタブ・移せなかったタブは native 側に捨てさせる", async () => {
    const calls: string[] = [];
    let connected = false;
    const r = new DetachedRestorer({
      os: {
        saved: async () => [S_TERM, S_DB, { kind: "browser", id: "gone" }],
        drop: async (t) =>
          void calls.push(`drop ${t.kind === "term" ? t.workspace : t.id}`),
      },
      view: view({ connected: () => connected }),
      open: async (t) => {
        calls.push(`open ${t.kind}`);
        if (t.kind === "db") throw new Error("cannot");
      },
      onChange: () => {},
    });
    await r.load();
    r.run();
    // つながる前：無くなったタブだけ捨てる
    assert.deepEqual(calls, ["drop gone"]);
    connected = true;
    r.run();
    // 移している途中に見直しても、2 度は移さない
    r.run();
    await new Promise((res) => setTimeout(res, 0));
    r.run();
    assert.deepEqual(calls, ["drop gone", "open term", "open db", "drop db1"]);
  });
});

describe("1 つの Tab に並べていた中身を、一緒に開き直す（#753）", () => {
  const members = () => [TERM, BROWSER];

  it("全部が開き直せるようになるまで待ち、1 つでも開き直せなければ、どれも開き直さない", () => {
    const step = (over: Partial<RestoreView>) =>
      restoreStep(S_BROWSER, view({ members, ...over })).kind;
    assert.equal(step({}), "open");
    assert.equal(step({ serveWorkspaces: () => undefined }), "wait");
    assert.equal(step({ serveWorkspaces: () => [] }), "drop");
  });

  it("中身ごとに覚えていても、移すのは 1 回だけ", async () => {
    const opened: TabRef[] = [];
    const dropped: SavedTab[] = [];
    const r = new DetachedRestorer({
      os: {
        saved: async () => [S_TERM, S_BROWSER],
        drop: async (t) => void dropped.push(t),
      },
      view: view({ members }),
      open: async (t) => void opened.push(t),
      onChange: () => r.run(),
    });
    await r.load();
    await new Promise((f) => setTimeout(f, 0));
    r.run();
    assert.deepEqual(opened, [TERM]);
    assert.deepEqual(dropped, []);
  });
});
