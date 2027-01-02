import { expect, test } from "vitest";

import {
  ago,
  emptyMessage,
  filterEntries,
  historyKey,
  moveSelection,
  preview,
} from "./history.ts";
import { setLang } from "../../i18n/index.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

test("preview は改行と空白をたたみ、長ければ切る", () => {
  expect(preview("a\n  b\tc ")).toBe("a b c");
  expect(preview("abcdef", 3)).toBe("abc…");
  expect(preview("abc", 3)).toBe("abc");
  expect(preview("あいうえお", 2)).toBe("あい…");
});

test("ago は経った時間を言う", () => {
  const now = 10_000_000;
  expect(ago(now - 5_000, now)).toBe("たった今");
  expect(ago(now + 5_000, now)).toBe("たった今");
  expect(ago(now - 3 * 60_000, now)).toBe("3 分前");
  expect(ago(now - 2 * 3_600_000 - 1000, now)).toBe("2 時間前");
});

test("filterEntries は語がすべて含まれるものを順を変えずに残す", () => {
  const es = [
    { text: "Hello World", copiedAt: 3 },
    { text: "hello", copiedAt: 2 },
    { text: "world", copiedAt: 1 },
  ];
  expect(filterEntries(es, "WORLD hello").map((e) => e.copiedAt)).toStrictEqual(
    [3],
  );
  expect(filterEntries(es, "o").map((e) => e.copiedAt)).toStrictEqual([
    3, 2, 1,
  ]);
  expect(filterEntries(es, "  ").length).toBe(3);
  expect(filterEntries(es, "zzz").length).toBe(0);
});

test("moveSelection は端で止まる", () => {
  expect(moveSelection(0, -1, 3)).toBe(0);
  expect(moveSelection(2, 1, 3)).toBe(2);
  expect(moveSelection(1, 1, 3)).toBe(2);
  expect(moveSelection(5, 0, 0)).toBe(0);
});

test("emptyMessage は空の理由ごとに文を変える", () => {
  const e = [{ text: "a", copiedAt: 1 }];
  expect(emptyMessage(true, undefined)).toBe("履歴を読めませんでした");
  expect(emptyMessage(false, undefined)).toBe("読み込んでいます");
  expect(emptyMessage(false, [])).toBe("履歴はまだありません");
  expect(emptyMessage(false, e)).toBe("当てはまるものがありません");
});

const ev = (key: string, mods: object = {}) => ({
  key,
  ctrlKey: false,
  altKey: false,
  metaKey: false,
  shiftKey: false,
  ...mods,
});

test("historyKey は、↓ ↑ と Ctrl+J / Ctrl+K で選ぶ行を動かす", () => {
  expect(historyKey(ev("ArrowDown"), true)).toStrictEqual({
    kind: "step",
    step: 1,
  });
  expect(historyKey(ev("ArrowUp"), true)).toStrictEqual({
    kind: "step",
    step: -1,
  });
  expect(historyKey(ev("j", { ctrlKey: true }), false)).toStrictEqual({
    kind: "step",
    step: 1,
  });
  expect(historyKey(ev("k", { ctrlKey: true }), false)).toStrictEqual({
    kind: "step",
    step: -1,
  });
});

test("historyKey は、Enter で貼り、Shift+Enter でクリップボードに戻す", () => {
  expect(historyKey(ev("Enter"), false)).toStrictEqual({ kind: "choose" });
  expect(historyKey(ev("Enter", { shiftKey: true }), false)).toStrictEqual({
    kind: "putBack",
  });
});

test("historyKey の ? は、絞り込みが空のときだけキーの一覧。打っている途中の ? は入力欄の字", () => {
  expect(historyKey(ev("?", { shiftKey: true }), true)).toStrictEqual({
    kind: "help",
  });
  expect(historyKey(ev("?", { shiftKey: true }), false)).toBeNull();
  expect(historyKey(ev("?", { ctrlKey: true }), true)).toBeNull();
});

test("historyKey は、字と変換中のキーを入力欄に渡す", () => {
  expect(historyKey(ev("j"), true)).toBeNull();
  expect(historyKey(ev("a"), true)).toBeNull();
  expect(historyKey(ev("Enter", { isComposing: true }), true)).toBeNull();
  expect(historyKey(ev("Enter", { keyCode: 229 }), true)).toBeNull();
  expect(historyKey(ev("?", { isComposing: true }), true)).toBeNull();
});
