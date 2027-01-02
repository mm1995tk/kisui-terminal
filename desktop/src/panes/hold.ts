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

  const map = (...xs: string[]) => new Map(xs.map((x) => [x, `at-${x}`]));
  const drawnOf =
    (...xs: string[]) =>
    (l: string) =>
      xs.includes(l);

  describe("heldCells", () => {
    it("切り替え先のペインがまだ描けていなければ、前のタブのペインを前の位置のまま残す", () => {
      expect(
        heldCells([], map("a1", "a2"), map("b1"), drawnOf("a1", "a2")),
      ).toStrictEqual([
        { link: "a1", view: "at-a1" },
        { link: "a2", view: "at-a2" },
      ]);
    });

    it("切り替え先のペインが全部描けたら、残していたペインを外す", () => {
      const held = [{ link: "a1", view: "at-a1" }];
      expect(
        heldCells(held, map("b1"), map("b1"), drawnOf("a1", "b1")),
      ).toStrictEqual([]);
    });

    it("描けていなかったペインは残さない。続けて切り替えたら、描けていた最初のペインを残し続ける", () => {
      const held = heldCells([], map("a1"), map("b1"), drawnOf("a1"));
      expect(
        heldCells(held, map("b1"), map("c1"), drawnOf("a1")),
      ).toStrictEqual([{ link: "a1", view: "at-a1" }]);
    });

    it("途中まで描けた分割のタブを挟んで続けて切り替えても、その描けたペイン（まだ見せていない）は足さない", () => {
      // A（a1）→ B（b1・b2。b1 だけ描けた）→ C
      const held = heldCells([], map("a1"), map("b1", "b2"), drawnOf("a1"));
      expect(
        heldCells(held, map("b1", "b2"), map("c1"), drawnOf("a1", "b1")),
      ).toStrictEqual([{ link: "a1", view: "at-a1" }]);
    });

    it("残していたペインのタブに戻ったら、そのペインは残すのをやめる（そのまま今のペインになる）", () => {
      const held = [{ link: "a1", view: "at-a1" }];
      expect(
        heldCells(held, map("b1"), map("a1"), drawnOf("a1")),
      ).toStrictEqual([]);
      expect(
        heldCells(held, map("b1"), map("a1", "c1"), drawnOf("a1")),
      ).toStrictEqual([]);
    });

    it("同じタブでペインを足した（外れたペインが無い）ときは、何も残さない", () => {
      expect(
        heldCells([], map("a1"), map("a1", "a2"), drawnOf("a1")),
      ).toStrictEqual([]);
    });
  });

  describe("heldFrameOf", () => {
    it("残し始めたら前のタブのまわりを固め、残している間は使い続け、やめたら今のものに戻す", () => {
      // 残し始めた
      expect(heldFrameOf([], ["a1"], "frame-A", undefined)).toBe("frame-A");
      // 残している間（前のまわりが別のタブのものに変わっても、固めたものを使う）
      expect(heldFrameOf(["a1"], ["a1"], "frame-C", "frame-A")).toBe("frame-A");
      // 残すのをやめた
      expect(heldFrameOf(["a1"], [], "frame-C", "frame-A")).toBeUndefined();
      // 何も残していない
      expect(heldFrameOf([], [], "frame-A", undefined)).toBeUndefined();
    });
  });
}
