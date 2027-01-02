// タブを切り替えたとき、前のタブのペインを、新しいタブのペインが描けるまで残す（PaneGrid）。
// 新しいペインの coneko-term は、kisui serve から画面の状態（term.attach）が届いて書き終えるまで空（カーソルだけ）なので、
// その間は新しいペインを見せず、前のペインを前の位置のまま見せておく。新しいペインが全部描けたら、前のペインを外す。

/** 残しているペイン。外れたときの見た目（位置など）をそのまま持つ。 */
export interface Held<L, V> {
  link: L;
  view: V;
}

/**
 * 並びが prev から next に変わった（または、ペインが描けた）ときに、残しておくペインを決める。
 * - next のペインが全部描けていれば、何も残さない。
 * - もう残しているペインがあれば、それ（next に戻ってきたものは除く）をそのまま残す。残している間に見えているのは
 *   残しているペインで、prev のペイン（まだ見せていない）ではないので、prev のペインは足さない。
 * - 何も残していなければ、prev から外れて描けていたペインを残す。描けていなかったペインは、残しても空なので足さない。
 * prev・next は、ペインからその見た目への表（並びの順）。
 */
export function heldCells<L, V>(
  held: readonly Held<L, V>[],
  prev: ReadonlyMap<L, V>,
  next: ReadonlyMap<L, V>,
  drawn: (link: L) => boolean,
): Held<L, V>[] {
  if ([...next.keys()].every(drawn)) return [];
  if (held.length > 0) return held.filter((h) => !next.has(h.link));
  const keep: Held<L, V>[] = [];
  for (const [link, view] of prev) {
    if (next.has(link) || !drawn(link)) continue;
    keep.push({ link, view });
  }
  return keep;
}

/**
 * 残している間に使う、ペインのまわり（Pane border のつまみ・並べているか）を決める。
 * - 残すのをやめた（held が空）なら undefined（今のタブのまわりに戻す）。
 * - 残し始めた（前は空だった）なら、前のタブのまわり prevFrame を固める。
 * - 残している間は、固めたまわり prevHeldFrame を使い続ける。
 */
export function heldFrameOf<F>(
  prevHeld: readonly unknown[],
  held: readonly unknown[],
  prevFrame: F | undefined,
  prevHeldFrame: F | undefined,
): F | undefined {
  if (held.length === 0) return undefined;
  return prevHeld.length === 0 ? prevFrame : prevHeldFrame;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** "a b" のペインの並びと、それぞれの見た目 */
  const panes = (ids: string) =>
    new Map(
      ids
        .split(" ")
        .filter(Boolean)
        .map((id) => [id, `at-${id}`]),
    );
  /** held を残しているときに、並びが prev から next に変わった後の、残すペイン。drawn は、描けたペイン */
  const held = (
    was: Held<string, string>[],
    prev: string,
    next: string,
    drawn: string,
  ) => heldCells(was, panes(prev), panes(next), (l) => panes(drawn).has(l));
  const at = (ids: string) =>
    [...panes(ids)].map(([link, view]) => ({ link, view }));

  describe("heldCells", () => {
    it("切り替え先が全部描けるまで、前のタブの描けていたペインを、前の位置のまま残す", () => {
      expect(held([], "a1 a2", "b1", "a1 a2")).toStrictEqual(at("a1 a2"));
      expect(held(at("a1"), "b1", "b1", "a1 b1")).toStrictEqual([]);
      // 同じタブでペインを足したときは、外れたペインが無い
      expect(held([], "a1", "a1 a2", "a1")).toStrictEqual([]);
    });

    it("続けて切り替えたら、最初に残したペインを残し続ける。間のタブのペイン（まだ見せていない）は、描けていても足さない", () => {
      const first = held([], "a1", "b1 b2", "a1");
      expect(held(first, "b1 b2", "c1", "a1")).toStrictEqual(at("a1"));
      expect(held(first, "b1 b2", "c1", "a1 b1")).toStrictEqual(at("a1"));
    });

    it("残していたペインのタブに戻ったら、そのまま今のペインになる", () => {
      expect(held(at("a1"), "b1", "a1", "a1")).toStrictEqual([]);
      expect(held(at("a1"), "b1", "a1 c1", "a1")).toStrictEqual([]);
    });
  });

  it("heldFrameOf は、残し始めたときの前のタブのまわりを使い続け、残すのをやめたら今のものに戻す", () => {
    expect(heldFrameOf([], ["a1"], "A", undefined)).toBe("A");
    // 残している間に、前のまわりが別のタブのものに変わっても、固めたものを使う
    expect(heldFrameOf(["a1"], ["a1"], "C", "A")).toBe("A");
    expect(heldFrameOf(["a1"], [], "C", "A")).toBeUndefined();
  });
}
