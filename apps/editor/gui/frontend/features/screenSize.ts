// 画面の大きさを、桁と行にして shj に知らせる。

import { DEFAULT_SHARE, type Shares } from "./borders.ts";
import type { Cell } from "./geometry.ts";
import type { Border, ToEditor } from "../../schema/wire.ts";

export type SizeMsg = Extract<ToEditor, { t: "size" }>;

interface Px {
  width: number;
  height: number;
}

/** 測った大きさ（px）。 */
export interface Measured {
  all: Px;
  /** 上下の帯を除いた場所 */
  middle: Px;
  /** 今いる区画の中身の高さ。まだ何も出していなければ 0 */
  region: number;
  /** 編集の場所の隣に出したサイドバーの幅。出していなければ 0 */
  sideWidth: number;
  /** サイドバーの中身を描く場所と、その 1 行の高さ */
  side: Px & { row: number };
}

/** 測った大きさ m と、境目の位置 shares から、知らせる大きさを作る。隠れている間は undefined。 */
export function sizeMsg(
  m: Measured,
  shares: Shares,
  cell: Cell,
): SizeMsg | undefined {
  if (m.all.width === 0 || m.all.height === 0) return undefined;
  const cols = (px: number) => Math.floor(px / cell.w + 0.01);
  const part = (b: Border) => shares[b] ?? DEFAULT_SHARE[b];
  return {
    t: "size",
    cols: cols(m.all.width),
    rows: Math.floor(m.all.height / cell.h),
    main: {
      // 境目の線（1px）は数えない
      cols: cols(m.middle.width - (m.sideWidth && m.sideWidth + 1)),
      // まだ何も出していなければ、見出しの帯 1 つ分を引いて見積もる
      rows: Math.floor((m.region || m.middle.height - cell.h * 1.5) / cell.h),
    },
    side: {
      cols: cols(m.side.width),
      rows: Math.floor(m.side.height / m.side.row),
    },
    cellW: cell.w,
    cellH: cell.h,
    borders: {
      side: m.sideWidth ? m.sideWidth / m.middle.width : part("side"),
      tree: part("tree"),
      panes: part("panes"),
      preview: part("preview"),
      diff: part("diff"),
    },
  };
}

/** 大きさを、変わったときだけ知らせる。つながって最初に知らせたら、続けて、始まりを頼む（attach）。 */
export class SizeReport {
  private readonly send: (m: SizeMsg) => void;
  private readonly attach: () => void;
  /** 最後に知らせた大きさ。つながってから、まだ知らせていなければ空 */
  private sent = "";

  constructor(send: (m: SizeMsg) => void, attach: () => void) {
    this.send = send;
    this.attach = attach;
  }

  /** つながった。次は、大きさが変わっていなくても知らせる。 */
  reset(): void {
    this.sent = "";
  }

  /** 今の大きさは size（隠れていれば undefined）。 */
  tell(size: SizeMsg | undefined): void {
    const key = JSON.stringify(size);
    if (!size || key === this.sent) return;
    const first = this.sent === "";
    this.sent = key;
    this.send(size);
    if (first) this.attach();
  }
}
