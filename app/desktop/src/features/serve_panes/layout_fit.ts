// ペインの並び（分割の木）を、いまあるペインに合わせる。消えたペインを外して隣で埋め、増えたペインを、頼まれた場所
// （Workspace.places）に足す。場所が分からなければ、自動の場所に足す。木の持ち主は layouts.ts。
import type {
  PaneLayout,
  PanePlace,
} from "../../infrastructure/rpc/protocol.ts";
import {
  besidePanes,
  layoutPanes,
  reconcileLayout,
  replacePane,
  splitPanes,
} from "../../panes/tree.ts";

/** 増えたペインの場所を決める手がかり。 */
export interface Clues {
  /** 頼まれた場所（Workspace.places） */
  places: Readonly<Record<string, PanePlace>>;
  /** kisui serve の今の木と、前に届いた木（#747 より前の版は、places を送らず、木を自分で変える） */
  now: PaneLayout | undefined;
  before: PaneLayout | undefined;
  /** ターミナルの大きさ（自動の場所を、分けられる大きさのペインから選ぶ） */
  sizeOf(id: string): { cols: number; rows: number } | undefined;
}

/** 木 from を、いまあるペイン ids に合わせる。合っていれば同じ木。 */
export function fitLayout(
  from: PaneLayout,
  ids: readonly string[],
  clues: Clues,
): PaneLayout | undefined {
  let tree = from;
  // 分ける相手も増えたペインなら、相手を先に置く
  let rest = ids.filter((id) => !layoutPanes(tree).includes(id));
  while (rest.length > 0) {
    const id =
      rest.find((x) => !rest.includes(clues.places[x]?.target ?? "")) ??
      rest[0]!;
    tree = place(tree, id, ids, clues);
    rest = rest.filter((x) => x !== id);
  }
  return reconcileLayout(tree, ids);
}

/** 木に無いペイン id を足す。頼まれた場所が分からない・その相手がもう木に無いなら、自動の場所に足す（app/desktop/src/panes/tree.ts の reconcileLayout）。 */
function place(
  tree: PaneLayout,
  id: string,
  ids: readonly string[],
  clues: Clues,
): PaneLayout {
  const p = clues.places[id];
  let next: PaneLayout;
  if (!p) next = oldPlace(tree, id, ids, clues);
  else if (p.replaces !== undefined) next = replacePane(tree, p.replaces, id);
  else if (p.target !== undefined && p.dir !== undefined)
    next = splitPanes(tree, [p.target], id, p.dir);
  else next = tree;
  const placed = layoutPanes(next);
  if (placed.includes(id)) return next;
  const live = placed.filter((x) => ids.includes(x));
  return reconcileLayout(next, [...live, id], clues.sizeOf) ?? next;
}

/**
 * 並びを kisui serve が持っている版（#747 より前。Workspace.places を送らない）が置いた場所に、足したペイン id を入れる。
 * 場所が分からなければ同じ木を返す。kisui serve の木は、手元の木とは、入れ替えた・割合を変えた分が違う。
 */
function oldPlace(
  tree: PaneLayout,
  id: string,
  ids: readonly string[],
  { now, before }: Clues,
): PaneLayout {
  // 木が前と変わらないなら、kisui serve は木を持っていない（前の版が残した木を渡し続けているだけ）
  if (before && JSON.stringify(before) === JSON.stringify(now)) return tree;
  // 同じ場所で開き直して、id だけが替わった（動画のペインなど）
  const gone =
    before &&
    layoutPanes(tree).find(
      (x) =>
        !ids.includes(x) &&
        JSON.stringify(replacePane(before, x, id)) === JSON.stringify(now),
    );
  if (gone !== undefined) return replacePane(tree, gone, id);
  // 分けて足した：木でのきょうだいが、分けた相手。一度に 2 つ以上増えていることがあるので、
  // まだ手元の木に無いほかのペインは、無いものとして見る
  const known = layoutPanes(tree).filter((x) => ids.includes(x));
  const kept = reconcileLayout(tree, known) ?? tree;
  const at = besidePanes(
    reconcileLayout(
      now,
      layoutPanes(now).filter((x) => x === id || known.includes(x)),
    ),
    id,
  );
  return at ? splitPanes(kept, at.panes, id, at.dir) : tree;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { down, leaf, right } =
    await import("../../../tests/support/layout_tree.ts");

  /** tree を ids に合わせた木。ids は、空白で区切ったペインの id。 */
  const fit = (tree: PaneLayout, ids: string, clues: Partial<Clues> = {}) =>
    fitLayout(tree, ids.split(" "), {
      places: {},
      now: undefined,
      before: undefined,
      sizeOf: () => undefined,
      ...clues,
    });
  const two = right("t1", "t2", 0.3);

  it("合っていれば同じ木。消えたペインは外れ、隣が場所を埋める", () => {
    expect(fit(two, "t1 t2")).toBe(two);
    expect(fit(right("t1", down("t2", "t3"), 0.3), "t1 t3")).toStrictEqual(
      right("t1", "t3", 0.3),
    );
  });

  describe("頼まれた場所（places）", () => {
    it.each([
      [
        "分けた相手の、その向きに入る。相手も増えたペインなら、相手を先に置く。場所の無いペインは、最後のペインを分ける",
        right("t2", "t1", 0.3),
        "t1 t2 t3 t4 t5",
        {
          t3: { target: "t1", dir: "up" },
          t4: { target: "t3", dir: "right" },
        },
        right("t2", down(right("t3", "t4"), right("t1", "t5")), 0.3),
      ],
      [
        "並びの順で、相手が後ろでも同じ",
        leaf("t1"),
        "t1 t2 x1",
        { t2: { target: "x1", dir: "up" } },
        right("t1", down("t2", "x1")),
      ],
      [
        "同じ場所で入れ替える",
        right("x1", "t1", 0.3),
        "t1 x2",
        { x2: { replaces: "x1" } },
        right("x2", "t1", 0.3),
      ],
      [
        "相手がもう木に無ければ、自動の場所に入れる",
        leaf("t1"),
        "t1 x4",
        { x4: { replaces: "x3" } },
        right("t1", "x4"),
      ],
    ] as [string, PaneLayout, string, Clues["places"], PaneLayout][])(
      "%s",
      (_, tree, ids, places, want) => {
        expect(fit(tree, ids, { places })).toStrictEqual(want);
      },
    );
  });

  it.each([
    [[100, 40], [30, 9], right(right("t1", "t3"), "t2")],
    [[30, 24], [30, 9], right(down("t1", "t3"), "t2")],
    // どれも分けられなければ、最後のペイン
    [[30, 9], [30, 9], right("t1", down("t2", "t3"))],
  ])(
    "自動の場所：t1 が %j・t2 が %j なら、分けられるペインのうち一番大きいものを分ける",
    (t1, t2, want) => {
      const sizes: Record<string, number[]> = { t1, t2 };
      const sizeOf = (id: string) =>
        sizes[id] && { cols: sizes[id][0]!, rows: sizes[id][1]! };
      expect(fit(right("t1", "t2"), "t1 t2 t3", { sizeOf })).toStrictEqual(
        want,
      );
    },
  );

  describe("places を送らない、前の版の kisui serve（#747 より前）", () => {
    // kisui serve の木（before から now）で、どこに足したかを見て、手元の木の同じ場所に入れる
    const big = right(right(right("t4", "t2"), down("t0", "t3")), "t1");
    it.each([
      [
        "左に分けて足した",
        two,
        "t1 t2 t3",
        two,
        right("t1", right("t3", "t2"), 0.3),
      ],
      [
        "上に分けて足した",
        two,
        "t1 t2 t3",
        two,
        right("t1", down("t3", "t2"), 0.3),
      ],
      [
        "t1 を分けて t3、t3 を分けて t4",
        two,
        "t1 t2 t3 t4",
        two,
        right(down("t1", right("t3", "t4")), "t2", 0.3),
      ],
      [
        "t1 を分けて t3、もう一度 t1 を分けて t4",
        two,
        "t1 t2 t3 t4",
        two,
        right(down(right("t1", "t4"), "t3"), "t2", 0.3),
      ],
      [
        "x1 が先で、t3・t4 があと",
        two,
        "t1 t2 t3 t4 x1",
        two,
        right(right(down("t1", "t3"), "x1"), down("t4", "t2"), 0.3),
      ],
      [
        "まとめて閉じて、さらに増えた",
        big,
        "t3 t4 t5",
        big,
        right(right("t4", "t3"), "t5"),
      ],
      [
        "動画などのペインを、同じ場所で開き直した（id が替わる）",
        right("x1", "t1", 0.3),
        "t1 x2",
        right("x1", "t1", 0.3),
        right("x2", "t1", 0.3),
      ],
    ] as [string, PaneLayout, string, PaneLayout, PaneLayout][])(
      "%s",
      (_, tree, ids, before, now) => {
        expect(fit(tree, ids, { before, now })).toStrictEqual(now);
      },
    );

    it("手元で入れ替えてあっても、分けた相手の同じ向きに入る", () => {
      const now = right(down("t1", "t3"), "t2", 0.3);
      expect(
        fit(right("t2", "t1", 0.3), "t1 t2 t3", { before: two, now }),
      ).toStrictEqual(right("t2", down("t1", "t3"), 0.3));
    });

    it("木が変わっていなければ（前の版が残した木を渡し続けているだけ）、同じ id があっても見ない", () => {
      const old = right("t1", "x1");
      expect(
        fit(right("t1", "t2"), "t1 t2 x1", { before: old, now: old }),
      ).toStrictEqual(right("t1", down("t2", "x1")));
    });
  });
}
