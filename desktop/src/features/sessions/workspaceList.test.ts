import { describe, expect, it } from "vitest";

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
    expect(ids(next)).toStrictEqual(["b"]);
    expect(next.focus).toBeNull();
    expect(next.focusKnown).toBe(true);
    expect(next.removed).toStrictEqual(["a"]);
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
    expect(ids(next)).toStrictEqual(["a"]);
    expect(next.focus).toBe("a");
  });

  it("尋ねるのに失敗しても、一覧とフォーカスは変えず、尋ね終えたことにする", () => {
    const s = focused(connected(NO_WORKSPACES, ws("a")), "a");
    const next = listFailed(s);
    expect(ids(next)).toStrictEqual(["a"]);
    expect(next.focus).toBe("a");
    expect(next.focusKnown).toBe(true);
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
    expect(r).toStrictEqual([w("a", "A"), w("c")]);
  });
});
