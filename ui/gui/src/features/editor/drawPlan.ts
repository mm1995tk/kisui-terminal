// 画面に置く行のかたまりの計算。スクロールの位置と向きから、見えている範囲、残しておく範囲、
// 見えていない所を作る順番を決める。DOM を使わないので node --test で確かめられる。

/** かたまりの行の数。DOM は、このかたまりごとに置いたり外したりする。 */
export const CHUNK = 50;

/** 見えている所の外に、進む向きに作っておく高さと、戻る向きに残す高さ（px）。 */
export const DRAWN_AHEAD_PX = 2100;
export const DRAWN_BEHIND_PX = 700;

/** 本文の今の様子。 */
export interface Viewport {
  /** 本文の上端から、見えている所の上端まで（px） */
  top: number;
  /** 見えている高さ（px）。0 より大きい */
  height: number;
  /** 下へ進んでいるか */
  down: boolean;
}

/** 置くかたまりの番号。範囲はどれも両端を含む。 */
export interface DrawPlan {
  /** 見えている範囲 */
  first: number;
  last: number;
  /** 残しておく範囲（この外のものは外す） */
  from: number;
  to: number;
  /** 見えていないかたまりを作る順番。進む先を近い方から、次に戻る先を近い方から */
  rest: number[];
}

/** 今の様子 v のときに置くかたまり。total は全体の行の数、rowPx は行の高さ。 */
export function planDraw(v: Viewport, total: number, rowPx: number): DrawPlan {
  const max = Math.ceil(total / CHUNK) - 1;
  const at = (px: number) =>
    Math.max(0, Math.min(max, Math.floor(px / (CHUNK * rowPx))));
  const first = at(v.top);
  const last = at(v.top + v.height - 1);
  const from = at(v.top - (v.down ? DRAWN_BEHIND_PX : DRAWN_AHEAD_PX));
  const to = at(v.top + v.height + (v.down ? DRAWN_AHEAD_PX : DRAWN_BEHIND_PX));
  const below = range(last + 1, to);
  const above = range(from, first - 1).reverse();
  const rest = v.down ? [...below, ...above] : [...above, ...below];
  return { first, last, from, to, rest };
}

/** from から to まで（to を含む）の番号の並び。 */
function range(from: number, to: number): number[] {
  const out: number[] = [];
  for (let i = from; i <= to; i++) out.push(i);
  return out;
}
