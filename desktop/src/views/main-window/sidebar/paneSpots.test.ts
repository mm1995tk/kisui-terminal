import { expect, test } from "vitest";

import { layoutRects, type PaneLayout } from "../../../panes/tree.ts";
import { paneSpots, SPOTS } from "./paneSpots.ts";

const spots = (tree: PaneLayout) => paneSpots(layoutRects(tree));

test("左右に分けた Pane は、間を空けた 2 つの四角になる", () => {
  expect(
    spots({ dir: "right", ratio: 0.5, a: { pane: "a" }, b: { pane: "b" } }),
  ).toStrictEqual([
    { id: "a", x: 0.5, y: 0.5, w: 10, h: 15 },
    { id: "b", x: 13.5, y: 0.5, w: 10, h: 15 },
  ]);
});

test("どんなに細い Pane も、図の中に収まる四角になる", () => {
  const thin = { ratio: 0.01, a: { pane: "a" }, b: { pane: "b" } };
  for (const dir of ["right", "down"] as const)
    for (const s of spots({ dir, ...thin })) {
      expect(s.w > 0 && s.h > 0, s.id).toBeTruthy();
      expect(
        s.x + s.w <= SPOTS.width && s.y + s.h <= SPOTS.height,
        s.id,
      ).toBeTruthy();
    }
});
