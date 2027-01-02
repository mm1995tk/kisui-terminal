import { describe, expect, it } from "vitest";

import { T } from "../i18n/index.ts";
import {
  atText,
  filterHistory,
  historyEmptyText,
  sqlPreview,
} from "./history.ts";

const e = (sql: string, ok = true) => ({
  sql,
  ok,
  at: "2026-01-02T03:04:05.678Z",
});

describe("sqlPreview", () => {
  it("空白と改行を 1 つの空白にたたむ", () => {
    expect(sqlPreview("SELECT *\n  FROM  t\n")).toBe("SELECT * FROM t");
  });

  it("長ければ切って … を付ける（字数で数える）", () => {
    expect(sqlPreview("あいうえお", 3)).toBe("あいう…");
    expect(sqlPreview("あいう", 3)).toBe("あいう");
  });
});

describe("filterHistory", () => {
  const all = [
    e("SELECT * FROM users"),
    e("delete from Orders"),
    e("SELECT 1"),
  ];

  it("空なら全部、順は変えない", () => {
    expect(filterHistory(all, "  ")).toStrictEqual(all);
  });

  it("大文字小文字を区別せず、空白で区切った語がすべて含まれるものだけ", () => {
    expect(filterHistory(all, "select")).toStrictEqual([all[0], all[2]]);
    expect(filterHistory(all, "ORDERS delete")).toStrictEqual([all[1]]);
    expect(filterHistory(all, "select orders")).toStrictEqual([]);
  });
});

describe("atText", () => {
  it("この端末の時刻の 年-月-日 時:分", () => {
    const d = new Date(2026, 0, 2, 3, 4, 5);
    expect(atText(d.toISOString())).toBe("2026-01-02 03:04");
  });

  it("読めない時刻はそのまま", () => {
    expect(atText("not a time")).toBe("not a time");
  });
});

describe("historyEmptyText", () => {
  it("聞けなかった理由があればそれ。無ければ、読み込み中・まだ無い・当たらない を分ける", () => {
    const x = e("select 1");
    expect(historyEmptyText({ error: "boom", entries: [x] })).toBe("boom");
    expect(historyEmptyText({})).toBe(T("db.history.empty.loading"));
    expect(historyEmptyText({ entries: [] })).toBe(T("db.history.empty.none"));
    expect(historyEmptyText({ entries: [x] })).toBe(
      T("db.history.empty.noMatch"),
    );
  });
});
