import { describe, expect, it } from "vitest";

import { FrameBatch } from "./frameBatch.ts";

function setup() {
  const taken: unknown[][] = [];
  let next: (() => void) | undefined;
  const batch = new FrameBatch(
    (ms) => taken.push([...ms]),
    (f) => {
      next = f;
      return () => (next = undefined);
    },
  );
  return {
    batch,
    taken,
    /** 画面が描かれる。 */
    paint: () => {
      const f = next;
      next = undefined;
      f?.();
    },
  };
}

describe("FrameBatch", () => {
  it("すぐに当て、描かれるまでに届いたものは、次の描画でまとめて当てる", () => {
    const { batch, taken, paint } = setup();
    batch.put([1]);
    expect(taken).toStrictEqual([[1]]);
    batch.put([2, 3]);
    batch.put([4]);
    expect(taken).toStrictEqual([[1]]);
    paint();
    expect(taken).toStrictEqual([[1], [2, 3, 4]]);
    // まとめて当てた後も、その描画までは待つ
    batch.put([5]);
    expect(taken.length).toBe(2);
    paint();
    expect(taken[2]).toStrictEqual([5]);
  });

  it("届かないまま描かれたら、次のものはすぐに当てる", () => {
    const { batch, taken, paint } = setup();
    batch.put([1]);
    paint();
    batch.put([2]);
    expect(taken).toStrictEqual([[1], [2]]);
  });

  it("止めたら、待っていたものを当てない", () => {
    const { batch, taken, paint } = setup();
    batch.put([1]);
    batch.put([2]);
    batch.stop();
    paint();
    expect(taken).toStrictEqual([[1]]);
  });
});
