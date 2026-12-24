import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  SizeReport,
  sizeMsg,
  type Measured,
  type SizeMsg,
} from "./screenSize.ts";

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
    assert.deepEqual(sizeMsg(measured, { diff: 0.6 }, cell), {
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
    assert.deepEqual(size.main, { cols: 100, rows: 27 });
    assert.deepEqual(size.side, { cols: 30, rows: 10 });
    assert.equal(size.borders.side, 0.3);
  });

  it("まだ何も出していなければ、帯の分を見積もる。隠れていれば無い", () => {
    assert.equal(sizeMsg({ ...measured, region: 0 }, {}, cell)!.main.rows, 26);
    const all = { width: 0, height: 0 };
    assert.equal(sizeMsg({ ...measured, all }, {}, cell), undefined);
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
    assert.deepEqual(said, []);
    report.tell(size(1000));
    report.tell(size(1000));
    report.tell(undefined);
    report.tell(size(500));
    assert.deepEqual(said, [100, "attach", 50]);
  });

  it("つなぎ直したら、同じ大きさでも、最初から知らせる", () => {
    const { said, report } = setup();
    report.tell(size(1000));
    report.reset();
    report.tell(size(1000));
    assert.deepEqual(said, [100, "attach", 100, "attach"]);
  });
});
