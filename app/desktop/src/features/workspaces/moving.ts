// ターミナルのタブへ移っている途中の状態と、その変わり方。移るには、マシンの kisui serve の返事を待つ（頼むのは switching.ts）。
// 「どこへ移っているか」「キーは行き先のものか」「移れなければ何に戻すか」を 1 つの値に持ち、できごとごとに、次の値と、するべきことを返す。
// 待っている移動は 1 つだけで、後から頼んだものが前のものに代わる。純粋な関数だけで、実際にするのは switching.ts。
import type { PageRef } from "./model.ts";
import type { WorkspaceFocus } from "./rows.ts";

/** 移っている間だけ隠しているページのタブ（ワークスペース gid で出していたもの）。 */
export interface HiddenPage {
  readonly gid: string;
  readonly page: PageRef;
}

/** 返事を待っている移動。 */
export interface Move {
  /** 行き先のターミナルのタブ */
  readonly to: WorkspaceFocus;
  /** 着いたら、そこにキーを向けるか（待つ間に打ったキーは、行き先のもの） */
  readonly takesKeys: boolean;
  /** 隠しているページ。移れなければ、また出す */
  readonly hidden: readonly HiddenPage[];
}

/** 待っている移動。移っていなければ null */
export type Moving = Move | null;

/** 移動に起きたこと。of は、返事が来た移動（代わられていたら、今の値と違う）。 */
export type MoveEvent =
  /** 移ると頼んだ */
  | { readonly kind: "asked"; readonly move: Move }
  /** kisui serve に受け付けられた */
  | { readonly kind: "accepted"; readonly of: Move }
  /** 移れなかった（断られた・着く前に行き先のタブが無くなった） */
  | { readonly kind: "failed"; readonly of: Move }
  /** 人が別の所を選んだ・行き先のタブが閉じたので、やめた */
  | { readonly kind: "canceled" };

/** 次の値と、するべきこと。 */
export interface MoveStep {
  readonly now: Moving;
  /** 待つ間に打たれたキーを捨てる */
  readonly dropKeys: boolean;
  /** また出すページ */
  readonly showAgain: readonly HiddenPage[];
  /** できごとが、待っている移動のものだったか（代わられた移動の返事なら false で、何もしない） */
  readonly mine: boolean;
}

/** できごと e のあとの値と、するべきこと。 */
export function stepMoving(now: Moving, e: MoveEvent): MoveStep {
  switch (e.kind) {
    case "asked":
      return {
        now: {
          ...e.move,
          // 前の移動が隠したページは、まだどこにも着いていないので、引き継ぐ
          hidden: [...(now?.hidden ?? []), ...e.move.hidden],
        },
        dropKeys: !e.move.takesKeys,
        showAgain: [],
        mine: true,
      };
    case "accepted":
      return now === e.of ? { ...NOTHING, mine: true } : { ...NOTHING, now };
    case "failed":
      return now === e.of
        ? { now: null, dropKeys: true, showAgain: now.hidden, mine: true }
        : { ...NOTHING, now };
    case "canceled":
      // 代わりに出すものは、やめさせた側が決める
      return { ...NOTHING, dropKeys: now !== null, mine: now !== null };
  }
}

const NOTHING: MoveStep = {
  now: null,
  dropKeys: false,
  showAgain: [],
  mine: false,
};

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  // 移っている途中の状態の変わり方（moving.ts）のテスト

  const move = (id: string, over: Partial<Move> = {}): Move => ({
    to: { target: "local", id },
    takesKeys: true,
    hidden: [],
    ...over,
  });
  /** 移ると頼んだあとの、待っている移動 */
  const asked = (now: Moving, m: Move): Move =>
    stepMoving(now, { kind: "asked", move: m }).now!;
  const hiddenIn = (gid: string): Move["hidden"][number] => ({
    gid,
    page: { kind: "browser", id: `b-${gid}` },
  });

  describe("stepMoving", () => {
    it("待っている移動は 1 つだけで、後から頼んだものが代わる。代わられた移動の返事は、何も起こさない", () => {
      const b = asked(null, move("b"));
      const c = asked(b, move("c"));
      expect(c.to.id).toBe("c");
      for (const kind of ["accepted", "failed"] as const)
        expect(stepMoving(c, { kind, of: b })).toStrictEqual({
          now: c,
          dropKeys: false,
          showAgain: [],
          mine: false,
        });
      expect(stepMoving(c, { kind: "accepted", of: c }).now).toBeNull();
    });

    it("同じ所へ頼み直しても、前に頼んだ分の返事とは見分ける", () => {
      const first = asked(null, move("b"));
      const again = asked(first, move("b"));
      expect(stepMoving(again, { kind: "accepted", of: first }).mine).toBe(
        false,
      );
    });

    it("打たれたキーは、移れなかった・やめた・キーを向けない移動に代わられたときに捨てる", () => {
      const b = asked(null, move("b"));
      const drops = (e: Parameters<typeof stepMoving>[1]) =>
        stepMoving(b, e).dropKeys;
      expect(drops({ kind: "accepted", of: b })).toBe(false);
      expect(drops({ kind: "asked", move: move("c") })).toBe(false);
      expect(
        drops({ kind: "asked", move: move("c", { takesKeys: false }) }),
      ).toBe(true);
      expect(drops({ kind: "failed", of: b })).toBe(true);
      expect(drops({ kind: "canceled" })).toBe(true);
      expect(stepMoving(null, { kind: "canceled" }).dropKeys).toBe(false);
    });

    it("隠したページは、移れなかったときだけまた出す。代わりの移動は、前の移動が隠した分も引き継ぐ", () => {
      const b = asked(null, move("b", { hidden: [hiddenIn("g1")] }));
      const c = asked(b, move("c", { hidden: [hiddenIn("g2")] }));
      const again = (e: Parameters<typeof stepMoving>[1]) =>
        stepMoving(c, e).showAgain.map((h) => h.gid);
      expect(again({ kind: "failed", of: c })).toStrictEqual(["g1", "g2"]);
      expect(again({ kind: "accepted", of: c })).toStrictEqual([]);
      expect(again({ kind: "canceled" })).toStrictEqual([]);
    });
  });
}
