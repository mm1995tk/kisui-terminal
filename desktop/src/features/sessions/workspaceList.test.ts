import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  applyWorkspaceChange,
  changed,
  connected,
  focused,
  listed,
  listFailed,
  NO_WORKSPACES,
} from "./workspaceList.ts";

describe("ワークスペースの一覧の更新（workspaceList.ts）", () => {
  const ws = (...ids: string[]) => ids.map((id) => ({ id }) as never);
  const ids = (s: { workspaces: readonly { id: string }[] }) =>
    s.workspaces.map((w) => w.id);

  it("返事を待つ間に消えたワークスペースを、古い返事で戻さない。フォーカスも戻さない", () => {
    const s = changed(connected(NO_WORKSPACES, ws("a", "b")), {
      removed: ["a"],
    });
    const next = listed(s, { workspaces: ws("a", "b"), focus: "a" });
    assert.deepEqual(ids(next), ["b"]);
    assert.equal(next.focus, null);
    assert.equal(next.focusKnown, true);
    assert.deepEqual(next.removed, ["a"]);
  });

  it("待つ間に何も起きなければ、返事のとおりにする。前の接続のことは当て直さない", () => {
    const before = focused(
      changed(connected(NO_WORKSPACES, ws("a")), { removed: ["a"] }),
      "b",
    );
    const next = listed(connected(before, ws("a")), {
      workspaces: ws("a"),
      focus: "a",
    });
    assert.deepEqual(ids(next), ["a"]);
    assert.equal(next.focus, "a");
  });

  it("尋ねるのに失敗しても、一覧とフォーカスは変えず、尋ね終えたことにする", () => {
    const s = focused(connected(NO_WORKSPACES, ws("a")), "a");
    const next = listFailed(s);
    assert.deepEqual(ids(next), ["a"]);
    assert.equal(next.focus, "a");
    assert.equal(next.focusKnown, true);
  });
});

describe("applyWorkspaceChange", () => {
  it("追加・更新・削除を当てる", () => {
    const w = (id: string, name = id) => ({ id, name }) as never;
    const r = applyWorkspaceChange([w("a"), w("b")], {
      added: [w("c")],
      updated: [w("a", "A")],
      removed: ["b"],
    });
    assert.deepEqual(r, [w("a", "A"), w("c")]);
  });
});
