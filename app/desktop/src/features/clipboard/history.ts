// クリップボードの履歴の Dialog（ClipboardHistoryDialog）の、DOM に触らない部分。
// 履歴を持つのは Tauri の側（clipboard_history.rs）。ここは一覧の見せ方を決める。

import type { KeyLike } from "../commands/gui_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import { listStep } from "../commands/place_keys.ts";
import { T } from "../../i18n/index.ts";

/** kisui-terminal の外から開く履歴の Window のラベル（clipboard_popup.rs の LABEL と同じ）。 */
export const POPUP_LABEL = "clipboard-history";

/** 履歴の 1 件（clipboard_history.rs の Entry）。 */
export interface HistoryEntry {
  text: string;
  /** コピーした時刻（UNIX 時刻のミリ秒） */
  copiedAt: number;
}

/** 履歴を読む（新しいものが先頭）。本物は infrastructure/tauri/clipboard_history.ts。 */
export type ListClipboardHistory = () => Promise<HistoryEntry[]>;

/**
 * kisui-terminal の外から開く履歴の Window（views/clipboard-window）が、外（Tauri の native 側。clipboard_popup.rs）に頼むこと。
 * 本物は infrastructure/tauri/clipboard_history.ts。
 */
export interface ClipboardPopupOs {
  /** Dialog が出し直された。返す関数で聞くのをやめる */
  onShown(h: () => void): Promise<() => void>;
  /** Dialog を隠して、前のアプリに戻る */
  dismiss(): Promise<void>;
  /** クリップボードに書くだけ（Dialog は隠さない） */
  copy(text: string): Promise<void>;
}

/** 一覧の 1 行に出す文字の最大の長さ。 */
const PREVIEW_MAX = 120;

/** 1 行の見出し。空白と改行を 1 つの空白にたたみ、長ければ切って … を付ける。 */
export function preview(text: string, max = PREVIEW_MAX): string {
  const one = text.replace(/\s+/g, " ").trim();
  const chars = Array.from(one);
  if (chars.length <= max) return one;
  return chars.slice(0, max).join("") + "…";
}

/** コピーしてからの時間の見せ方（たとえば「3 分前」）。 */
export function ago(copiedAt: number, now: number): string {
  const s = Math.max(0, Math.floor((now - copiedAt) / 1000));
  if (s < 60) return T("history.ago.now");
  const m = Math.floor(s / 60);
  if (m < 60) return T("history.ago.minutes", { n: m });
  return T("history.ago.hours", { n: Math.floor(m / 60) });
}

/** 打った文字で絞り込む（大文字小文字を区別せず、空白で区切った語がすべて含まれるもの）。順は変えない。 */
export function filterEntries(
  entries: readonly HistoryEntry[],
  query: string,
): HistoryEntry[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [...entries];
  return entries.filter((e) => {
    const t = e.text.toLowerCase();
    return words.every((w) => t.includes(w));
  });
}

/** 選んでいる行を step だけ動かす（端で止まる）。行が無ければ 0。 */
export function moveSelection(cur: number, step: number, len: number): number {
  if (len <= 0) return 0;
  return Math.min(len - 1, Math.max(0, cur + step));
}

/** 履歴の Dialog で押したキーの動き。 */
export type HistoryKey =
  | { kind: "step"; step: 1 | -1 }
  /** 貼る（貼る先が無ければ、クリップボードに戻す） */
  | { kind: "choose" }
  /** OS のクリップボードに戻す */
  | { kind: "putBack" }
  | { kind: "help" };

/**
 * 履歴の Dialog（絞り込みの入力欄にキーがある）のキー。当たらなければ null（入力欄に字を打つ）。
 * ↓ ↑・Ctrl+J / Ctrl+K で選ぶ行を動かし（入力欄に字を打つので、j k は使えない）、Enter で貼り、Shift+Enter でクリップボードに戻す。
 * `?` は、helpOn（キーの一覧を出せる Dialog で、絞り込みが空）のときだけキーの一覧を出す（打っている途中の `?` は、探す字として入力欄に入れる。ブックマークの一覧と同じ）。
 * Esc は Dialog が受ける。
 */
export function historyKey(e: KeyLike, helpOn: boolean): HistoryKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "ArrowDown") return { kind: "step", step: 1 };
  if (e.key === "ArrowUp") return { kind: "step", step: -1 };
  const step = listStep(e);
  if (step !== 0) return { kind: "step", step };
  if (e.key === "Enter") return { kind: e.shiftKey ? "putBack" : "choose" };
  if (e.key === "?" && !e.ctrlKey && !e.metaKey && !e.altKey && helpOn)
    return { kind: "help" };
  return null;
}

/** 一覧が空のときに出す文。entries は履歴（読み込み中は undefined）、failed は読めなかったか。 */
export function emptyMessage(
  failed: boolean,
  entries: readonly HistoryEntry[] | undefined,
): string {
  if (failed) return T("history.empty.failed");
  if (entries === undefined) return T("history.empty.loading");
  if (entries.length === 0) return T("history.empty.none");
  return T("history.empty.noMatch");
}

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");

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
    expect(
      filterEntries(es, "WORLD hello").map((e) => e.copiedAt),
    ).toStrictEqual([3]);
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
}
