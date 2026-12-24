// 文字のペイン（試作）の本文に、行のかたまりの DOM を置き、入れ替え、外す。どのかたまりを置くかは
// features/text-view/drawPlan.ts が決め、中身は chunk.ts が作る。

import type { DrawPlan } from "../../../../features/text-view/drawPlan.ts";
import { CHUNK } from "../../../../features/text-view/lineStore.ts";
import type { TextLine } from "../../../../features/text-view/port.ts";
import { buildChunk, SpanMaker } from "./chunk.ts";

/** 1 回の更新で、見えていない所に作るかたまりの数の上限（1 回の更新を長くしないため）。 */
const BUILDS_PER_FRAME = 3;

export class ChunkLayer {
  private readonly body: HTMLElement;
  private readonly total: number;
  private readonly rowPx: number;
  private readonly spans: SpanMaker;
  /** かたまり i の行。まだ届いていなければ undefined */
  private readonly linesOf: (i: number) => readonly TextLine[] | undefined;
  /** 置いてあるかたまり。filled は、行が入っているか */
  private readonly drawn = new Map<
    number,
    { el: HTMLElement; filled: boolean }
  >();

  constructor(
    body: HTMLElement,
    total: number,
    rowPx: number,
    colors: Readonly<Record<string, string>>,
    linesOf: (i: number) => readonly TextLine[] | undefined,
  ) {
    this.body = body;
    this.total = total;
    this.rowPx = rowPx;
    this.spans = new SpanMaker(colors);
    this.linesOf = linesOf;
  }

  /** plan のとおりにそろえる。見えている所は必ず作り、その外は少しずつ作る。まだ作り残しがあれば true。 */
  arrange(plan: DrawPlan): boolean {
    for (const [i, d] of this.drawn) {
      if (i >= plan.from && i <= plan.to) continue;
      d.el.remove();
      this.drawn.delete(i);
    }
    for (let i = plan.first; i <= plan.last; i++)
      if (!this.drawn.has(i)) this.put(i);
    const missing = plan.rest.filter((i) => !this.drawn.has(i));
    for (const i of missing.slice(0, BUILDS_PER_FRAME)) this.put(i);
    return missing.length > BUILDS_PER_FRAME;
  }

  /** 行が届いたかたまりのうち、置いてあるものを作り直す。 */
  refresh(chunks: readonly number[]): void {
    for (const i of chunks) if (this.drawn.has(i)) this.put(i);
  }

  /** 見えている所に、行がまだ届いていないかたまりがあるか。 */
  blank(plan: DrawPlan): boolean {
    for (let i = plan.first; i <= plan.last; i++)
      if (!this.drawn.get(i)?.filled) return true;
    return false;
  }

  /** かたまり i を作って置く（置いてあれば入れ替える）。 */
  private put(i: number): void {
    const lines = this.linesOf(i);
    const first = i * CHUNK;
    const count = Math.min(CHUNK, this.total - first);
    const el = buildChunk(first, count, lines, this.spans, this.rowPx);
    const old = this.drawn.get(i);
    if (old) old.el.replaceWith(el);
    else this.body.append(el);
    this.drawn.set(i, { el, filled: lines !== undefined });
  }
}
