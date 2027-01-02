// 1 つのマシンのワークスペースの一覧と、kisui serve のフォーカスを、届いた知らせと返事からどう更新するかの決まり。
// 接続も購読も持たない（それは serveWorkspaces.ts）。どの関数も、前の状態を書き換えずに次の状態を返す。
import type {
  HelloResult,
  Notifications,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";

type Workspaces = HelloResult["workspaces"];
type Change = Notifications["workspace.changed"];

export interface WorkspaceList {
  readonly workspaces: Workspaces;
  /** kisui serve がフォーカスしているワークスペース。知らないうちは null */
  readonly focus: WorkspaceId | null;
  /** この接続で、フォーカスを尋ね終えたか（kisui serve が起動時に戻したワークスペースには、フォーカスが無い） */
  readonly focusKnown: boolean;
  /**
   * 消えたと知らされたワークスペースの id（新しいものを後ろに、64 個まで）。workspace.create の返事より先に、作ったワークスペースが
   * 消えた知らせまで届くことがある（終われば閉じるコマンドがすぐ終わった）ので、作った側が確かめる
   */
  readonly removed: readonly WorkspaceId[];
  /**
   * workspace.list の返事を待つ間に起きたこと（待っていなければ undefined）。kisui serve は要求を並行に処理するので、返事の一覧は、
   * 先に届いた知らせより古いことがある。返事を受けたら、その上にこれを当て直す
   */
  readonly waiting?: {
    readonly changes: readonly Change[];
    /** 待つ間に、この Window がフォーカスを移した */
    readonly focused: boolean;
  };
}

/** まだ一度もつながっていない。 */
export const NO_WORKSPACES: WorkspaceList = {
  workspaces: [],
  focus: null,
  focusKnown: false,
  removed: [],
};

/** つながった。一覧は session.hello の返事から取り、フォーカスは workspace.list で尋ねる（返事は listed か listFailed に渡す）。 */
export const connected = (
  s: WorkspaceList,
  workspaces: Workspaces,
): WorkspaceList => ({
  ...s,
  workspaces,
  focusKnown: false,
  waiting: { changes: [], focused: false },
});

/** workspace.changed が届いた。フォーカスしているワークスペースが消えたら、フォーカスは無くなる。 */
export const changed = (s: WorkspaceList, c: Change): WorkspaceList => ({
  ...s,
  workspaces: applyWorkspaceChange(s.workspaces, c),
  focus: s.focus !== null && c.removed?.includes(s.focus) ? null : s.focus,
  removed: c.removed?.length
    ? [...s.removed, ...c.removed].slice(-64)
    : s.removed,
  ...(s.waiting
    ? { waiting: { ...s.waiting, changes: [...s.waiting.changes, c] } }
    : {}),
});

/** この Window が、フォーカスを id に移した（workspace.focus が済んだ）。 */
export const focused = (s: WorkspaceList, id: WorkspaceId): WorkspaceList => ({
  ...s,
  focus: id,
  ...(s.waiting ? { waiting: { ...s.waiting, focused: true } } : {}),
});

/** workspace.list の返事が届いた。待つ間に起きたことを、その上に当て直す。 */
export function listed(
  s: WorkspaceList,
  r: { workspaces: Workspaces; focus: WorkspaceId | null },
): WorkspaceList {
  const { waiting, ...rest } = s;
  const changes = waiting?.changes ?? [];
  const gone = changes.some(
    (c) => r.focus !== null && c.removed?.includes(r.focus),
  );
  return {
    ...rest,
    workspaces: changes.reduce(applyWorkspaceChange, r.workspaces),
    focus: waiting?.focused ? s.focus : gone ? null : r.focus,
    focusKnown: true,
  };
}

/** workspace.list が失敗した。一覧とフォーカスはそのままで、尋ね終えたことにする（ほかのマシンの行に入れるように）。 */
export function listFailed(s: WorkspaceList): WorkspaceList {
  const { waiting: _, ...rest } = s;
  return { ...rest, focusKnown: true };
}

/** workspace.changed を一覧に当てる。 */
export function applyWorkspaceChange(
  workspaces: Workspaces,
  change: Change,
): Workspaces {
  const ws = new Map(workspaces.map((w) => [w.id, w]));
  for (const w of change.added ?? []) ws.set(w.id, w);
  for (const w of change.updated ?? []) ws.set(w.id, w);
  for (const id of change.removed ?? []) ws.delete(id);
  return [...ws.values()];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
