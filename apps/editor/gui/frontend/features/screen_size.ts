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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const cell = { w: 10, h: 20 };
  /** 幅 1000・高さ 600 の画面。上下の帯が 40px、隣のサイドバーが 200px、区画の中身の上に帯が 20px。 */
  const measured: Measured = {
    all: { width: 1000, height: 600 },
    middle: { width: 1000, height: 560 },
    region: 540,
    sideWidth: 200,
    side: { width: 200, height: 560, row: 18 },
  };

  describe("sizeMsg", () => {
    it("桁と行にして、境目の位置を付ける。境目の線は、文章の幅に数えない", () => {
      expect(sizeMsg(measured, { diff: 0.6 }, cell)).toStrictEqual({
        t: "size",
        cols: 100,
        rows: 30,
        main: { cols: 79, rows: 27 },
        side: { cols: 20, rows: 31 },
        cellW: 10,
        cellH: 20,
        borders: { side: 0.2, tree: 0.7, panes: 0.5, preview: 0.5, diff: 0.6 },
      });
    });

    it("サイドバーを隣に出していなければ、幅を引かず、割合は覚えているものにする", () => {
      const outer = {
        ...measured,
        sideWidth: 0,
        side: { width: 300, height: 220, row: 22 },
      };
      const size = sizeMsg(outer, { side: 0.3 }, cell)!;
      expect(size.main).toStrictEqual({ cols: 100, rows: 27 });
      expect(size.side).toStrictEqual({ cols: 30, rows: 10 });
      expect(size.borders.side).toBe(0.3);
    });

    it("まだ何も出していなければ、帯の分を見積もる。隠れていれば無い", () => {
      expect(sizeMsg({ ...measured, region: 0 }, {}, cell)!.main.rows).toBe(26);
      const all = { width: 0, height: 0 };
      expect(sizeMsg({ ...measured, all }, {}, cell)).toBeUndefined();
    });
  });

  describe("SizeReport", () => {
    const size = (width: number) =>
      sizeMsg({ ...measured, all: { width, height: 600 } }, {}, cell);
    function setup() {
      const said: (number | "attach")[] = [];
      const report = new SizeReport(
        (m: SizeMsg) => said.push(m.cols),
        () => said.push("attach"),
      );
      return { said, report };
    }

    it("変わったときだけ知らせ、最初に知らせた後に attach を頼む", () => {
      const { said, report } = setup();
      report.tell(undefined); // 隠れている
      expect(said).toStrictEqual([]);
      report.tell(size(1000));
      report.tell(size(1000));
      report.tell(undefined);
      report.tell(size(500));
      expect(said).toStrictEqual([100, "attach", 50]);
    });

    it("つなぎ直したら、同じ大きさでも、最初から知らせる", () => {
      const { said, report } = setup();
      report.tell(size(1000));
      report.reset();
      report.tell(size(1000));
      expect(said).toStrictEqual([100, "attach", 100, "attach"]);
    });
  });
}
