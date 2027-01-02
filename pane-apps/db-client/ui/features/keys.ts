// DB のタブ（#347）の場所のキー（docs/key-design.md の 5 章）。SQL の入力欄にキーがあるときだけ効く。
// `?` の一覧の表は features/commands/place_keys.ts の db。DOM には触らない。
// ターミナルにキーが無い場所なので、シェルや shj のキーとはぶつからない。

import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import { listStep } from "#desktop/features/commands/place_keys.ts";
import type { DbTreeAction } from "./tree.ts";

/**
 * SQL の入力欄が、エディタより先に受けるキーで行うこと。run：入力欄の SQL を実行して、出している結果のタブに上書きする、
 * runNew：実行して、新しい結果のタブに出す（#404）。
 */
export type DbEditorAction = "run" | "runNew";

/**
 * SQL の入力欄で押したキー e の動き（無ければ null。入力欄にそのまま字が入る）。
 * - Cmd+Enter（macOS）・Ctrl+Enter（ほか）：実行する（ほかのクライアントと同じ。Enter だけは改行）
 * - Cmd+Option+Enter（macOS）・Ctrl+Shift+Enter（ほか）：実行して、新しい結果のタブに出す（#404）。macOS で Shift でないのは、
 *   Cmd+Shift+Enter が、フォーカスしているペインだけを出す Shortcut で、入力欄に届く前に Dialog が受けるため
 * ほかのキーはエディタ（shj）が受ける。Esc は、エディタに閉じるものもやめるものも無ければ、実行の取り消しになる（db_tab_view.tsx）。
 * かな漢字変換の確定・取り消しのキーは受けない。
 */
export function dbEditorKey(e: KeyLike, mac: boolean): DbEditorAction | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter") {
    const mod = mac ? e.metaKey : e.ctrlKey;
    const other = mac ? e.ctrlKey : e.metaKey;
    if (!mod || other) return null;
    if (!e.altKey && !e.shiftKey) return "run";
    return (mac ? e.altKey && !e.shiftKey : e.shiftKey && !e.altKey)
      ? "runNew"
      : null;
  }
  return null;
}

/** 結果の表のキーで行うこと。copy：選んだセルをコピーする、sort：選んだセルの列で並べ替える（昇順 → 降順 → なし）。 */
export type DbResultAction = "copy" | "sort";

/**
 * 結果の表（#372）にキーがあるときに押したキー e の動き（無ければ null）。
 * - Cmd+C（macOS）・Ctrl+C（ほか）：選んだセルをコピーする
 * Shift・Alt、ほかの修飾キーを重ねたものと、かな漢字変換のキーは受けない。
 */
export function dbResultKey(e: KeyLike, mac: boolean): DbResultAction | null {
  if (isComposingKey(e)) return null;
  if (e.key === "s" && !e.ctrlKey && !e.metaKey && !e.altKey && !e.shiftKey)
    return "sort";
  const mod = mac ? e.metaKey : e.ctrlKey;
  const other = mac ? e.ctrlKey : e.metaKey;
  return e.key.toLowerCase() === "c" &&
    mod &&
    !other &&
    !e.altKey &&
    !e.shiftKey
    ? "copy"
    : null;
}

/**
 * 結果のタブ（#404）を切り替えるキー e の向き（1 は次、-1 は前。当たらなければ 0）。
 * - `]`：次の結果のタブ、`[`：前の結果のタブ（結果の表か、結果のタブの列にキーがあるとき）
 * - `→` `←`：onTabs（結果のタブの列にキーがある）ときだけ（表の中では、ほかの動きに残す）
 * かな漢字変換のキーは受けない。`[` `]` は、Shift・Option（macOS）・AltGr（ほかでは Ctrl と Alt が両方立つ）で打つ配列が
 * あるので、Cmd と、Alt を伴わない Ctrl だけを断る。`←` `→` は修飾キーを重ねたものを受けない。
 */
export function dbResultTabKey(e: KeyLike, onTabs: boolean): 1 | -1 | 0 {
  if (isComposingKey(e)) return 0;
  if (e.key === "]" || e.key === "[") {
    if (e.metaKey || (e.ctrlKey && !e.altKey)) return 0;
    return e.key === "]" ? 1 : -1;
  }
  if (e.ctrlKey || e.metaKey || e.altKey) return 0;
  if (onTabs && !e.shiftKey) {
    if (e.key === "ArrowRight") return 1;
    if (e.key === "ArrowLeft") return -1;
  }
  return 0;
}

/**
 * 木のペインで押したキー e の動き（無ければ null）。
 * - j k / ↓ ↑：行を動く、g G / Home End：先頭・末尾
 * - l / →：開ける（開いていれば中へ）、h / ←：閉じる（閉じていれば上へ）
 * - Enter：スキーマは開け閉め、テーブルはその中身を見る
 * - /：テーブル名で絞り込む入力欄に移る
 * - s：既定のスキーマを選ぶ一覧を開く（#398）
 * - Esc：SQL の入力欄に戻る
 * 修飾キーを重ねたものは受けない（リーダーなど、ほかのキーに残す）。かな漢字変換のキーは受けない。
 */
export function dbTreeKey(e: KeyLike): DbTreeAction | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return e.shiftKey ? null : "next";
    case "k":
    case "ArrowUp":
      return e.shiftKey ? null : "prev";
    case "l":
    case "ArrowRight":
      return e.shiftKey ? null : "expand";
    case "h":
    case "ArrowLeft":
      return e.shiftKey ? null : "collapse";
    case "g":
    case "Home":
      return e.shiftKey ? null : "first";
    case "G":
    case "End":
      return "last";
    case "Enter":
      return e.shiftKey ? null : "enter";
    case "/":
      // 配列によっては Shift で打つので、Shift は見ない
      return "filter";
    case "s":
      return e.shiftKey ? null : "schema";
    case "Escape":
      return "back";
  }
  return null;
}

/**
 * 木の上の、テーブル名で絞り込む入力欄で押したキー e の動き（無ければ null。入力欄にそのまま字が入る）。
 * Enter・Esc・↓：キーを木に戻す（絞り込みは残す）。かな漢字変換の確定・取り消しのキーは受けない。
 */
export function dbTreeFilterKey(e: KeyLike): "tree" | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Escape" || e.key === "Enter" || e.key === "ArrowDown")
    return e.ctrlKey || e.metaKey || e.altKey || e.shiftKey ? null : "tree";
  return null;
}

/** 履歴の Dialog（#349）のキーの動き。 */
export type DbHistoryKey =
  | { kind: "step"; step: 1 | -1 }
  | { kind: "choose" }
  | { kind: "help" };

/**
 * 履歴の Dialog（絞り込みの入力欄にキーがある）で押したキー e の動き（当たらなければ null。入力欄に字を打つ）。
 * ↓ ↑・Ctrl+J / Ctrl+K で選ぶ行を動かし（入力欄に字を打つので、j k は使えない）、Enter で選んだ SQL を入力欄に入れる。
 * `?` は、helpOn（絞り込みが空）のときだけキーの一覧を出す（打っている途中の `?` は、探す字として入力欄に入れる）。Esc は Dialog が受ける。
 */
export function dbHistoryKey(e: KeyLike, helpOn: boolean): DbHistoryKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "ArrowDown") return { kind: "step", step: 1 };
  if (e.key === "ArrowUp") return { kind: "step", step: -1 };
  const step = listStep(e);
  if (step !== 0) return { kind: "step", step };
  if (e.key === "Enter") return e.shiftKey ? null : { kind: "choose" };
  if (e.key === "?" && !e.ctrlKey && !e.metaKey && !e.altKey && helpOn)
    return { kind: "help" };
  return null;
}

/**
 * 権限を強める Dialog（#383。時間の入力欄にキーがある）で押したキー e の動き（当たらなければ null。入力欄に字を打つ）。
 * ↓ ↑・Ctrl+J / Ctrl+K で強める権限を選び（入力欄に字を打つので、j k は使えない）、Enter で強める。Esc は Dialog が受ける。
 * 入力欄にはいつも時間が入っているので、`?` の一覧は無い（キーは Dialog の Key footer に全部出ている）。
 */
export function dbElevateKey(
  e: KeyLike,
): Exclude<DbHistoryKey, { kind: "help" }> | null {
  const k = dbHistoryKey(e, false);
  return k?.kind === "help" ? null : k;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { keyEvent } = await import("../tests/support/key_event.ts");

  describe("dbEditorKey（DB のタブの SQL の入力欄のキー）", () => {
    it.each([
      // 実行する
      ["Cmd+Enter", "run", null],
      ["Ctrl+Enter", null, "run"],
      // 新しい結果のタブに実行する（#404）
      ["Cmd+Alt+Enter", "runNew", null],
      ["Ctrl+Shift+Enter", null, "runNew"],
      // macOS の Cmd+Shift+Enter は、ペインを隠す Shortcut（Window が先に受ける）
      ["Cmd+Shift+Enter", null, null],
      // 改行のまま
      ["Enter", null, null],
      ["Shift+Enter", null, null],
      ["Alt+Enter", null, null],
      ["Ctrl+Alt+Enter", null, null],
      ["Cmd+Alt+Shift+Enter", null, null],
      ["Ctrl+Cmd+Shift+Enter", null, null],
      // エディタに渡す
      ["Escape", null, null],
    ])("%s は、macOS で %s、ほかで %s", (keys, mac, other) => {
      expect(dbEditorKey(keyEvent(keys), true)).toBe(mac);
      expect(dbEditorKey(keyEvent(keys), false)).toBe(other);
    });
  });

  describe("dbTreeKey（サイドバーの木のキー）", () => {
    it.each([
      ["j", "next"],
      ["ArrowDown", "next"],
      ["k", "prev"],
      ["l", "expand"],
      ["ArrowLeft", "collapse"],
      ["g", "first"],
      ["Shift+G", "last"],
      ["Enter", "enter"],
      ["Escape", "back"],
      ["/", "filter"],
      ["s", "schema"], // #398
      ["Shift+S", null],
      ["a", null],
    ])("%s は %s", (keys, want) => {
      expect(dbTreeKey(keyEvent(keys))).toBe(want);
    });

    it("Ctrl・Cmd・Alt を重ねたものは受けない（リーダーなどに残す）", () => {
      for (const key of ["j", "Enter", "Escape"])
        for (const mod of ["Ctrl", "Cmd", "Alt"])
          expect(dbTreeKey(keyEvent(`${mod}+${key}`)), key).toBeNull();
    });
  });

  describe("dbTreeFilterKey（木の絞り込みの入力欄のキー）", () => {
    it("Enter・Esc・↓ で木に戻る。字と、修飾キーを重ねたものは入力欄に入る", () => {
      for (const key of ["Enter", "Escape", "ArrowDown"])
        expect(dbTreeFilterKey(keyEvent(key)), key).toBe("tree");
      for (const key of ["a", "/", "j", " ", "ArrowUp"])
        expect(dbTreeFilterKey(keyEvent(key)), key).toBeNull();
      for (const mod of ["Ctrl", "Cmd", "Alt", "Shift"])
        expect(dbTreeFilterKey(keyEvent(`${mod}+Enter`)), mod).toBeNull();
    });
  });

  describe("dbHistoryKey・dbElevateKey（履歴の Dialog・権限を強める Dialog のキー）", () => {
    const next = { kind: "step", step: 1 };
    const prev = { kind: "step", step: -1 };

    it.each([
      ["ArrowDown", next],
      ["ArrowUp", prev],
      ["Ctrl+j", next],
      ["Ctrl+k", prev],
      ["Enter", { kind: "choose" }],
      ["Shift+Enter", null],
      // 字は入力欄に入る
      ["j", null],
      ["k", null],
      ["a", null],
    ])("%s は %j", (keys, want) => {
      expect(dbHistoryKey(keyEvent(keys), true)).toStrictEqual(want);
      expect(dbElevateKey(keyEvent(keys))).toStrictEqual(want);
    });

    it("`?` は、履歴の絞り込みが空のときだけキーの一覧。強める Dialog では入力欄に入る", () => {
      const help = keyEvent("Shift+?");
      expect(dbHistoryKey(help, true)).toStrictEqual({ kind: "help" });
      expect(dbHistoryKey(help, false)).toBeNull();
      expect(dbElevateKey(help)).toBeNull();
    });
  });

  describe("dbResultKey（DB のタブの結果の表のキー）", () => {
    it.each([
      ["Cmd+c", "copy", null],
      ["Ctrl+c", null, "copy"],
      ["c", null, null],
      ["Ctrl+Shift+C", null, null],
      ["Cmd+Alt+c", null, null],
      // 並べ替え（#377）
      ["s", "sort", "sort"],
      ["Cmd+s", null, null],
      ["Ctrl+s", null, null],
      ["Alt+s", null, null],
      ["Shift+S", null, null],
    ])("%s は、macOS で %s、ほかで %s", (keys, mac, other) => {
      expect(dbResultKey(keyEvent(keys), true)).toBe(mac);
      expect(dbResultKey(keyEvent(keys), false)).toBe(other);
    });
  });

  describe("dbResultTabKey（文ごとの結果のタブを切り替えるキー）", () => {
    it.each([
      ["]", 1, 1],
      ["[", -1, -1],
      // [ ] を Shift・Option・AltGr（Ctrl と Alt が両方）で打つ配列もある
      ["Shift+]", 1, 1],
      ["Alt+[", -1, -1],
      ["Ctrl+Alt+]", 1, 1],
      ["Ctrl+]", 0, 0],
      ["Cmd+[", 0, 0],
      // → ← はタブの列にキーがあるときだけ
      ["ArrowRight", 1, 0],
      ["ArrowLeft", -1, 0],
      ["Shift+ArrowLeft", 0, 0],
      ["Alt+ArrowLeft", 0, 0],
      ["s", 0, 0],
    ])("%s は、タブの列で %d、表で %d", (keys, onTabs, inTable) => {
      expect(dbResultTabKey(keyEvent(keys), true)).toBe(onTabs);
      expect(dbResultTabKey(keyEvent(keys), false)).toBe(inTable);
    });
  });

  it("かな漢字変換の確定・取り消しのキーは、どこでも受けない", () => {
    for (const over of [{ isComposing: true }, { keyCode: 229 }]) {
      const ev = (keys: string) => keyEvent(keys, over);
      expect(dbEditorKey(ev("Cmd+Enter"), true)).toBeNull();
      expect(dbTreeKey(ev("Enter"))).toBeNull();
      expect(dbTreeKey(ev("Escape"))).toBeNull();
      expect(dbTreeFilterKey(ev("Enter"))).toBeNull();
      expect(dbTreeFilterKey(ev("Escape"))).toBeNull();
      expect(dbHistoryKey(ev("Enter"), true)).toBeNull();
      expect(dbHistoryKey(ev("ArrowDown"), true)).toBeNull();
      expect(dbElevateKey(ev("Enter"))).toBeNull();
      expect(dbResultKey(ev("s"), true)).toBeNull();
      expect(dbResultTabKey(ev("]"), true)).toBe(0);
    }
  });
}
