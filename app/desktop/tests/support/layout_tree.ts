// ペインの並び（分割の木）を短く書く。枝には、木か、ペインの id を渡す。
import type { PaneLayout } from "../../src/infrastructure/rpc/protocol.ts";

type Side = PaneLayout | string;

export const leaf = (pane: string): PaneLayout => ({ pane });
const side = (s: Side): PaneLayout => (typeof s === "string" ? leaf(s) : s);

/** a の右に b */
export const right = (a: Side, b: Side, ratio = 0.5): PaneLayout => ({
  dir: "right",
  ratio,
  a: side(a),
  b: side(b),
});
/** a の下に b */
export const down = (a: Side, b: Side, ratio = 0.5): PaneLayout => ({
  dir: "down",
  ratio,
  a: side(a),
  b: side(b),
});
