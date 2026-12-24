// 行を、かたまり（features/editor/drawPlan.ts）ごとに置き、離れたら外し、変わったところだけを作り直す。
// 行の要素は中身（line）ごとに使い回すので、行を足したり消したりしても、後ろの行は動かすだけで済む。

import { CHUNK, type DrawPlan } from "../../../features/editor/drawPlan.ts";

/** 1 回の更新で、見えていない所に作るかたまりの数の上限（1 回の更新を長くしないため）。 */
const BUILDS_PER_FRAME = 1;

/** 行の出どころと、描き方。T は行、K は要素を使い回す手がかり（同じ K なら、同じ要素でよい）。 */
export interface RowSource<T, K extends object> {
  /** 行 i。まだ持っていなければ undefined */
  row(i: number): T | undefined;
  key(row: T): K;
  build(row: T): HTMLElement;
  /** まだ持っていない行の代わりに置く、空の行 */
  blank(): HTMLElement;
  /** かたまりに添えるもの（行番号・地・インデントの線）を作り直す。返した要素は、かたまりと一緒に外す */
  dress?(first: number, rows: (T | undefined)[]): HTMLElement[];
}

interface Chunk<T, K> {
  el: HTMLElement;
  rows: (T | undefined)[];
  keys: (K | undefined)[];
  els: HTMLElement[];
  dressed: HTMLElement[];
}

export class ChunkRows<T, K extends object> {
  private readonly host: HTMLElement;
  private readonly rowPx: number;
  private readonly source: RowSource<T, K>;
  private readonly drawn = new Map<number, Chunk<T, K>>();
  private total = 0;

  constructor(host: HTMLElement, rowPx: number, source: RowSource<T, K>) {
    this.host = host;
    this.rowPx = rowPx;
    this.source = source;
  }

  /** plan のとおりにそろえる。見えている所は必ず作り、その外は少しずつ作る。まだ作り残しがあれば true。 */
  arrange(plan: DrawPlan): boolean {
    for (const [i, c] of this.drawn)
      if (i < plan.from || i > plan.to) this.drop(i, c);
    for (let i = plan.first; i <= plan.last; i++)
      if (!this.drawn.has(i)) this.add(i);
    const missing = plan.rest.filter((i) => !this.drawn.has(i));
    for (const i of missing.slice(0, BUILDS_PER_FRAME)) this.add(i);
    return missing.length > BUILDS_PER_FRAME;
  }

  /** 行が変わった。total は全部の行の数。変わったかたまりだけを直す。 */
  update(total: number): void {
    this.total = total;
    const changed: [number, Chunk<T, K>, (T | undefined)[]][] = [];
    for (const [i, c] of [...this.drawn].sort((a, b) => a[0] - b[0])) {
      const rows = this.rowsOf(i);
      if (rows.length === 0) this.drop(i, c);
      else if (
        rows.length !== c.rows.length ||
        rows.some((r, j) => r !== c.rows[j])
      )
        changed.push([i, c, rows]);
    }
    // 変わったかたまりが持っていた要素を集め、同じ中身の行で使い回す
    const pool = new Map<K, HTMLElement[]>();
    for (const [, c] of changed)
      c.keys.forEach((k, j) => {
        if (!k) return;
        const els = pool.get(k);
        if (els) els.push(c.els[j]!);
        else pool.set(k, [c.els[j]!]);
      });
    for (const [i, c, rows] of changed) this.fill(i, c, rows, pool);
  }

  /** 添えるものだけを作り直す（行番号の数え方が変わったなど）。 */
  redress(): void {
    for (const [i, c] of this.drawn) this.dress(i, c);
  }

  /** 全部作り直す（色のテーマが替わった・別の文章になった）。 */
  clear(): void {
    for (const [i, c] of [...this.drawn]) this.drop(i, c);
  }

  /** 置いてある行の範囲 [from, to)。 */
  range(): { from: number; to: number } {
    if (this.drawn.size === 0) return { from: 0, to: 0 };
    const at = [...this.drawn.keys()];
    return {
      from: Math.min(...at) * CHUNK,
      to: Math.min(this.total, (Math.max(...at) + 1) * CHUNK),
    };
  }

  private rowsOf(i: number): (T | undefined)[] {
    const first = i * CHUNK;
    const n = Math.max(0, Math.min(CHUNK, this.total - first));
    return Array.from({ length: n }, (_, j) => this.source.row(first + j));
  }

  private add(i: number): void {
    const rows = this.rowsOf(i);
    if (rows.length === 0) return;
    const el = document.createElement("div");
    el.className = "ed-chunk";
    el.style.top = `${i * CHUNK * this.rowPx}px`;
    const c: Chunk<T, K> = { el, rows: [], keys: [], els: [], dressed: [] };
    this.drawn.set(i, c);
    this.fill(i, c, rows, new Map());
    this.host.append(el);
  }

  private drop(i: number, c: Chunk<T, K>): void {
    c.el.remove();
    for (const el of c.dressed) el.remove();
    this.drawn.delete(i);
  }

  private fill(
    i: number,
    c: Chunk<T, K>,
    rows: (T | undefined)[],
    pool: Map<K, HTMLElement[]>,
  ): void {
    const keys = rows.map((r) =>
      r === undefined ? undefined : this.source.key(r),
    );
    const els = rows.map((r, j) => {
      if (r === undefined) return this.source.blank();
      return pool.get(keys[j]!)?.shift() ?? this.source.build(r);
    });
    // 残す要素は動かさず、要らないものを外してから、足りないところに入れる
    const keep = new Set(els);
    for (const el of c.els)
      if (!keep.has(el) && el.parentNode === c.el) el.remove();
    let at = c.el.firstChild;
    for (const el of els) {
      if (el === at) at = at.nextSibling;
      else c.el.insertBefore(el, at);
    }
    Object.assign(c, { rows, keys, els });
    this.dress(i, c);
  }

  private dress(i: number, c: Chunk<T, K>): void {
    if (!this.source.dress) return;
    for (const el of c.dressed) el.remove();
    c.dressed = this.source.dress(i * CHUNK, c.rows);
  }
}
