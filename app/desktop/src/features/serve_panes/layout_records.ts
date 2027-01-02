// 手元の PC に残す、全部のマシンのペインの並び（分割の木）の記録。木を決めるのは layouts.ts。
import type {
  PaneLayout,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { readLayout } from "../../panes/tree.ts";
import type { KeyValueStore } from "../key_value_store.ts";

/** 記録のキー。値は、マシンのつなぎ先 → kisui serve のワークスペースの id → 木 の JSON オブジェクト。 */
const LAYOUTS_KEY = "kisui-terminal.paneLayouts";

function readRecord(
  store: KeyValueStore | undefined,
): Map<string, Map<WorkspaceId, PaneLayout>> {
  const out = new Map<string, Map<WorkspaceId, PaneLayout>>();
  try {
    const v: unknown = JSON.parse(store?.getItem(LAYOUTS_KEY) ?? "{}");
    if (typeof v !== "object" || v === null) return out;
    for (const [target, tabs] of Object.entries(v)) {
      if (typeof tabs !== "object" || tabs === null) continue;
      const trees = new Map<WorkspaceId, PaneLayout>();
      for (const [id, tree] of Object.entries(tabs as object)) {
        const n = readLayout(tree);
        if (n) trees.set(id, n);
      }
      if (trees.size > 0) out.set(target, trees);
    }
  } catch {
    // 壊れた記録は無いものとする（並びは、kisui serve の渡す木か、自動で作り直す）
  }
  return out;
}

/** 全部のマシンの木の記録。 */
export class LayoutRecords {
  private readonly store: KeyValueStore | undefined;
  private readonly trees: Map<string, Map<WorkspaceId, PaneLayout>>;

  constructor(store: KeyValueStore | undefined) {
    this.store = store;
    this.trees = readRecord(store);
  }

  /** マシン target のタブ id の木。記録が無ければ undefined */
  get(target: string, id: WorkspaceId): PaneLayout | undefined {
    return this.trees.get(target)?.get(id);
  }

  /** マシン target の木を、trees（今あるタブの全部）に置き換えて、記録に書く。変わっていなければ何もしない。 */
  replace(target: string, trees: ReadonlyMap<WorkspaceId, PaneLayout>): void {
    const was = this.trees.get(target);
    if (
      (was?.size ?? 0) === trees.size &&
      [...trees].every(([id, n]) => was?.get(id) === n)
    )
      return;
    if (trees.size > 0) this.trees.set(target, new Map(trees));
    else this.trees.delete(target);
    try {
      this.store?.setItem(
        LAYOUTS_KEY,
        JSON.stringify(
          Object.fromEntries(
            [...this.trees].map(([t, m]) => [t, Object.fromEntries(m)]),
          ),
        ),
      );
    } catch {
      // 書けない環境では、この Window が開いている間だけ覚える
    }
  }
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { leaf, right } = await import("../../../tests/support/layout_tree.ts");
  const { memoryStore } =
    await import("../../../tests/support/memory_store.ts");

  const saved = (v: unknown) =>
    memoryStore({ [LAYOUTS_KEY]: JSON.stringify(v) });

  it("壊れた記録・形の違う木は、無いものとする。同じ記録の、ほかの木は読む", () => {
    const tree = right("t1", "t2", 0.2);
    expect(
      new LayoutRecords(memoryStore({ [LAYOUTS_KEY]: "{" })).get("m", "w"),
    ).toBeUndefined();
    for (const v of [[], null, { m: 1 }, { m: {} }])
      expect(new LayoutRecords(saved(v)).get("m", "w")).toBeUndefined();
    const records = new LayoutRecords(
      saved({
        m: {
          big: { ...tree, ratio: 2 },
          left: { ...tree, dir: "left" },
          w: tree,
        },
      }),
    );
    expect(
      ["big", "left", "w"].map((id) => records.get("m", id)),
    ).toStrictEqual([undefined, undefined, tree]);
  });

  it("マシンの木を、今あるタブの全部に置き換えて書く。ほかのマシンの記録には触らず、変わらなければ書かない", () => {
    const store = saved({
      local: { w1: leaf("t1"), w2: leaf("t2") },
      remote: { w9: leaf("t1") },
    });
    const records = new LayoutRecords(store);
    const trees = new Map([["w2", records.get("local", "w2")!]]);
    records.replace("local", trees);
    const now = () => JSON.parse(store.m.get(LAYOUTS_KEY) ?? "null");
    const left = { local: { w2: leaf("t2") }, remote: { w9: leaf("t1") } };
    expect(now()).toStrictEqual(left);
    store.m.clear();
    records.replace("local", trees);
    expect(now()).toBeNull();
    records.replace("local", new Map());
    expect(now()).toStrictEqual({ remote: left.remote });
  });
}
