// 文字のペイン（試作）の、手元に持つ行。画面（TextView）はここにある行だけで動き、足りなくなる前に、ここが続きを頼む。
//
// 行は CHUNK 行ずつのかたまりで持つ。見えている範囲より前後に広く（AHEAD・BEHIND）取っておくので、往復に時間がかかっても、
// 続きが届くまでの間、手元の行でスクロールできる。
// DOM を使わないので node --test で確かめられる。

import { CHUNK } from "../editor/drawPlan.ts";
import type { TextLine, TextPort } from "./port.ts";

export { CHUNK };
/** 進む向きに先に持っておく行の数。1 秒に 640 行（14px の行で 9000px）進んでも、2 秒分ある。 */
export const AHEAD = 1500;
/** 戻る向きに持っておく行の数。 */
export const BEHIND = 500;
/** 1 回に頼むかたまりの数の上限。大きいと 1 回の返事が遅くなり、見えている所が待つ。 */
const PER_REQUEST = 8;
/** 同時に頼む数。 */
const IN_FLIGHT = 4;
/** 持っておくかたまりの数の上限。超えたら、見ている所から遠いものから捨てる。 */
const MAX_CHUNKS = 400;

interface Chunk {
  lines: readonly TextLine[];
  /** 頼み直すまで出しておく、古い行（色が付く前の行） */
  stale: boolean;
}

export class LineStore {
  private readonly port: TextPort;
  private readonly total: number;
  private readonly onLoad: (chunks: readonly number[]) => void;
  private readonly onError: (e: unknown) => void;
  private readonly chunks = new Map<number, Chunk>();
  private readonly asked = new Set<number>();
  private inFlight = 0;
  private generation = 0;
  private view = { first: 0, last: 0, down: true };
  /** 最後の要求にかかった時間（ms） */
  lastFetchMs = 0;

  constructor(
    port: TextPort,
    total: number,
    onLoad: (chunks: readonly number[]) => void,
    onError: (e: unknown) => void,
  ) {
    this.port = port;
    this.total = total;
    this.onLoad = onLoad;
    this.onError = onError;
  }

  /** かたまり i の行。まだ無ければ undefined。 */
  get(i: number): readonly TextLine[] | undefined {
    return this.chunks.get(i)?.lines;
  }

  /** 見えている行 [first, last] を知らせる。down は進む向き。足りない分を頼む。 */
  look(first: number, last: number, down: boolean): void {
    this.view = { first, last, down };
    this.pump();
  }

  /** 渡された行が古くなった。今の行は、新しい行が届くまで出しておく。 */
  invalidate(): void {
    this.generation++;
    this.asked.clear();
    for (const c of this.chunks.values()) c.stale = true;
    this.pump();
  }

  /** 次に頼むかたまりの並び（続いた番号）。見えている所、進む先、戻る先の順。無ければ undefined。 */
  private next(): { from: number; to: number } | undefined {
    const { first, last, down } = this.view;
    const max = Math.ceil(this.total / CHUNK) - 1;
    const at = (line: number) =>
      Math.max(0, Math.min(max, Math.floor(line / CHUNK)));
    const need = (i: number) => {
      if (this.asked.has(i)) return false;
      const c = this.chunks.get(i);
      return !c || c.stale;
    };
    const seek = (from: number, to: number) => {
      for (let i = from; i <= to; i++) {
        if (!need(i)) continue;
        let end = i + 1;
        while (end <= to && end - i < PER_REQUEST && need(end)) end++;
        return { from: i, to: end };
      }
      return undefined;
    };
    // 上へ進むときは、近い方（番号の大きい方）から頼む
    const seekUp = (from: number, to: number) => {
      for (let i = to; i >= from; i--) {
        if (!need(i)) continue;
        let start = i;
        while (start > from && i + 1 - start < PER_REQUEST && need(start - 1))
          start--;
        return { from: start, to: i + 1 };
      }
      return undefined;
    };
    if (max < 0) return undefined;
    const below = () => seek(at(last), at(last + (down ? AHEAD : BEHIND)));
    const above = () => seekUp(at(first - (down ? BEHIND : AHEAD)), at(first));
    return (
      seek(at(first), at(last)) ??
      (down ? (below() ?? above()) : (above() ?? below()))
    );
  }

  private pump(): void {
    while (this.inFlight < IN_FLIGHT) {
      const r = this.next();
      if (!r) return;
      void this.fetch(r.from, r.to);
    }
  }

  private async fetch(from: number, to: number): Promise<void> {
    const generation = this.generation;
    for (let i = from; i < to; i++) this.asked.add(i);
    this.inFlight++;
    const t0 = performance.now();
    try {
      const r = await this.port.lines(
        from * CHUNK,
        Math.min(this.total, to * CHUNK),
      );
      this.lastFetchMs = performance.now() - t0;
      const loaded: number[] = [];
      for (let i = from; i < to; i++) {
        const lines = r.lines.slice((i - from) * CHUNK, (i - from + 1) * CHUNK);
        // 頼んだより少なく届いたかたまりは、持たずに頼み直す
        if (lines.length < Math.min(CHUNK, this.total - i * CHUNK)) break;
        this.chunks.set(i, { lines, stale: generation !== this.generation });
        loaded.push(i);
      }
      this.settle(from, to, generation);
      if (loaded.length === 0) throw new Error("no lines");
      this.evict();
      this.onLoad(loaded);
      this.pump();
    } catch (e) {
      this.settle(from, to, generation);
      this.onError(e);
    }
  }

  private settle(from: number, to: number, generation: number): void {
    this.inFlight = Math.max(0, this.inFlight - 1);
    // 古くなる前に頼んだ分の印は、invalidate がもう消している。そのあとに頼み直した印を消さない
    if (generation !== this.generation) return;
    for (let i = from; i < to; i++) this.asked.delete(i);
  }

  private evict(): void {
    if (this.chunks.size <= MAX_CHUNKS) return;
    const mid = (this.view.first + this.view.last) / 2 / CHUNK;
    const far = [...this.chunks.keys()].sort(
      (a, b) => Math.abs(b - mid) - Math.abs(a - mid),
    );
    for (const i of far.slice(0, this.chunks.size - MAX_CHUNKS))
      this.chunks.delete(i);
  }
}
