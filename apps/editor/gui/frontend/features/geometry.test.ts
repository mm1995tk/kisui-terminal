import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  columnOf,
  barMarks,
  caretSpot,
  fieldSpot,
  guideOn,
  gutterCols,
  hit,
  numberOf,
  onRightHalf,
  placeAt,
  selectionStrips,
  spot,
  thumb,
} from "./geometry.ts";
import type { Edit } from "../../schema/wire.ts";

const edit: Edit = {
  row: 5,
  no: 5,
  lit: true,
  focused: true,
  numbers: 1200,
  color: "mode.normal",
  cursors: [],
};
const cell = { w: 7, h: 14 };
const port = { top: 140, left: 21, height: 700, width: 700, gutter: 6 };

describe("行・桁と px", () => {
  it("行番号の幅は、一番大きい番号の桁数 + 5", () => {
    assert.equal(gutterCols(edit), 9);
    assert.equal(gutterCols(undefined), 0);
  });

  it("行番号の上は負の桁、文字の上は横のスクロールを足した桁。外も指せる", () => {
    assert.deepEqual(hit(0, 0, port, cell), { row: 10, col: -6 });
    assert.deepEqual(hit(41, 14, port, cell), { row: 11, col: -1 });
    assert.deepEqual(hit(42, 14, port, cell), { row: 11, col: 3 });
    assert.deepEqual(hit(50, -150, port, cell), { row: -1, col: 4 });
  });

  it("桁の左半分か右半分か。横にスクロールしていても、その桁の中で分ける", () => {
    const half = (x: number, left: number) =>
      onRightHalf(x, { ...port, left }, cell);
    assert.deepEqual(
      [42, 45, 46, 48, 49].map((x) => half(x, 21)),
      [false, false, true, true, false],
    );
    assert.deepEqual(
      [42, 43, 46, 47].map((x) => half(x, 24)),
      [false, true, false, false],
    );
    assert.deepEqual(
      [35, 39].map((x) => half(x, 24)),
      [false, true],
    );
  });

  it("spot は hit の逆", () => {
    const { x, y } = spot(12, 9, port, cell);
    assert.deepEqual(hit(x, y, port, cell), { row: 12, col: 9 });
  });
});

it("行番号：相対のときは、カーソルの行だけ番号そのもの。番号の無い行と印の一言の行には出さない", () => {
  const row = (no: number, note?: string) => ({ no, line: { no, w: 0, note } });
  assert.equal(numberOf(row(7), 7, edit), "8");
  const rel = { ...edit, relative: true };
  assert.equal(numberOf(row(2), 2, rel), "3");
  assert.equal(numberOf(row(5), 5, rel), "6");
  assert.equal(numberOf(row(-1), 6, rel), "");
  assert.equal(numberOf(row(5, "後で"), 6, rel), "");
});

it("選んだ範囲を、行ごとの四角にする。改行の分も塗り、範囲の外の行は出さない", () => {
  const areas = [
    { from: { row: 1, col: 2 }, to: { row: 4, col: 3 } },
    { from: { row: 8, col: 0 }, to: { row: 8, col: 0 } },
  ];
  assert.deepEqual(
    selectionStrips(areas, 2, 20, (r) => (r === 3 ? undefined : 10)),
    [
      { row: 2, from: 0, to: 11 },
      { row: 4, from: 0, to: 3 },
    ],
  );
});

describe("スクロールバー", () => {
  it("行が少なければ、行の高さのとおり。続いた印はまとめる", () => {
    assert.deepEqual(
      barMarks([{ from: 1, to: 3, kind: "added" }], 10, 700, 14),
      [{ top: 14, height: 28, kind: "added" }],
    );
  });

  it("1 目盛りに 2 つの種類があれば modified。小さい変更も 1 目盛りは出す", () => {
    assert.deepEqual(
      barMarks(
        [
          { from: 0, to: 1, kind: "added" },
          { from: 2, to: 3, kind: "deleted" },
          { from: 99_999, to: 100_000, kind: "added" },
        ],
        100_000,
        100,
        14,
      ),
      [
        { top: 0, height: 2, kind: "modified" },
        { top: 98, height: 2, kind: "added" },
      ],
    );
  });

  it("つまみは、端まで動き、小さくなりすぎない。全部見えていれば無い", () => {
    assert.deepEqual(thumb(0, 100, 1000, 200), { at: 0, size: 24 });
    assert.deepEqual(thumb(900, 100, 1000, 200), { at: 176, size: 24 });
    assert.equal(thumb(0, 100, 100, 200), undefined);
  });
});

it("カーソルの場所は、文章の場所からはみ出さない", () => {
  const box = { left: 100, top: 50, right: 200, bottom: 150 };
  const seen = { top: 140, left: 0, height: 100, width: 100, gutter: 3 };
  const at = (row: number, col: number) =>
    caretSpot({ row, col }, box, seen, { w: 10, h: 20 });
  assert.deepEqual(at(8, 2), { x: 150, y: 70 });
  assert.deepEqual(at(0, 0), { x: 130, y: 50 });
  assert.deepEqual(at(99, 99), { x: 190, y: 130 });
});

describe("placeAt", () => {
  const room = { left: 0, top: 0, right: 400, bottom: 300 };
  const at = { x: 50, top: 100, bottom: 114 };
  it("入る側に置き、入らなければ反対側に置く", () => {
    const size = { width: 100, height: 90 };
    assert.deepEqual(placeAt(at, size, room, false), {
      x: 50,
      y: 114,
      height: 90,
      above: false,
    });
    assert.deepEqual(placeAt(at, size, room, true).y, 10);
    const low = { x: 50, top: 250, bottom: 264 };
    assert.deepEqual(placeAt(low, size, room, false).y, 160);
  });

  it("どちらにも入らなければ、広い側に入るだけ出し、行に重ねない", () => {
    assert.deepEqual(placeAt(at, { width: 100, height: 500 }, room, true), {
      x: 50,
      y: 114,
      height: 186,
      above: false,
    });
  });

  it("右端からはみ出さず、広すぎるものは左端にそろえる", () => {
    assert.equal(
      placeAt({ ...at, x: 350 }, { width: 100, height: 10 }, room, false).x,
      300,
    );
    assert.equal(placeAt(at, { width: 900, height: 10 }, room, false).x, 0);
  });
});

it("色の付いた行のインデントの線は、地からの離れ方を保つ", () => {
  const editor = { bg: "#000000", fg: "#ffffff" };
  assert.equal(guideOn("#333333", "#000000", editor), "#333333");
  assert.equal(guideOn("#333333", "#005500", editor), "#337733");
});

it("検索の箱は、検索している文章の上に置く。文章の上に空けた所も使う", () => {
  const region = { left: 200, top: 40, right: 1000, bottom: 700 };
  const left = { left: 200, top: 106, right: 600, bottom: 700 };
  assert.deepEqual(columnOf(region, left), { ...region, right: 600 });
  assert.equal(columnOf(region, undefined), region);
});

describe("fieldSpot", () => {
  const box = { left: 100, top: 40, right: 300, bottom: 60 };

  it("字の高さによらず、欄の行に重ね、字の始まる所まで字下げする", () => {
    const want = {
      x: 100,
      y: 40,
      width: 200,
      height: 20,
      indent: 14,
      above: 0,
    };
    // 字の要素は、行の高さ（20）より低いことも高いこともある
    const low = { left: 114, top: 43, right: 136, bottom: 57 };
    const high = { left: 114, top: 38.5, right: 136, bottom: 61.5 };
    assert.deepEqual(fieldSpot(box, low, 0, 20), want);
    assert.deepEqual(fieldSpot(box, high, 0, 20), want);
  });

  it("何行もある欄では、字の始まる行から欄の下までに重ねる。欄を動かしていても同じ", () => {
    const rows = { ...box, bottom: 100 };
    const at = { left: 121, top: 63, right: 200, bottom: 77 };
    assert.deepEqual(fieldSpot(rows, at, 0, 20), {
      x: 100,
      y: 60,
      width: 200,
      height: 40,
      indent: 21,
      above: 0,
    });
    assert.equal(fieldSpot(rows, { ...at, top: 58, bottom: 72 }, 5, 20).y, 55);
  });

  it("字の始まる行が、欄のスクロールで上に隠れていたら、欄からはみ出す高さを返す", () => {
    const rows = { ...box, bottom: 100 };
    const at = { left: 121, top: -17, right: 200, bottom: -3 };
    const spot = fieldSpot(rows, at, 80, 20);
    assert.deepEqual([spot.y, spot.height, spot.above], [-20, 120, 60]);
  });
});
