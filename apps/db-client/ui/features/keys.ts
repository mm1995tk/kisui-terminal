// DB のタブ（#347）の場所のキー（docs/key-design.md の 5 章）。SQL の入力欄にキーがあるときだけ効く。
// `?` の一覧の表は features/commands/placeKeys.ts の db。DOM には触らない。
// ターミナルにキーが無い場所なので、シェルや shj のキーとはぶつからない。

import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
import { listStep } from "#desktop/features/commands/placeKeys.ts";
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
 * ほかのキーはエディタ（shj）が受ける。Esc は、エディタに閉じるものもやめるものも無ければ、実行の取り消しになる（DbTabView.tsx）。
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

  const ev = (key: string, extra: object = {}) => ({
    key,
    ctrlKey: false,
    altKey: false,
    metaKey: false,
    shiftKey: false,
    ...extra,
  });

  describe("dbEditorKey（DB のタブの SQL の入力欄のキー）", () => {
    it("macOS は Cmd+Enter、ほかは Ctrl+Enter で実行する", () => {
      expect(dbEditorKey(ev("Enter", { metaKey: true }), true)).toBe("run");
      expect(dbEditorKey(ev("Enter", { ctrlKey: true }), false)).toBe("run");
      expect(dbEditorKey(ev("Enter", { ctrlKey: true }), true)).toBeNull();
      expect(dbEditorKey(ev("Enter", { metaKey: true }), false)).toBeNull();
    });

    it("macOS は Cmd+Option+Enter、ほかは Ctrl+Shift+Enter で、新しい結果のタブに実行する（#404）", () => {
      expect(
        dbEditorKey(ev("Enter", { metaKey: true, altKey: true }), true),
      ).toBe("runNew");
      expect(
        dbEditorKey(ev("Enter", { ctrlKey: true, shiftKey: true }), false),
      ).toBe("runNew");
    });

    it("Enter だけ・ほかの修飾キーを重ねたものは改行のまま", () => {
      expect(dbEditorKey(ev("Enter"), true)).toBeNull();
      expect(dbEditorKey(ev("Enter", { shiftKey: true }), false)).toBeNull();
      expect(dbEditorKey(ev("Enter", { altKey: true }), true)).toBeNull();
      // macOS の Cmd+Shift+Enter は、ペインを隠す Shortcut（Dialog が先に受ける）
      expect(
        dbEditorKey(ev("Enter", { metaKey: true, shiftKey: true }), true),
      ).toBeNull();
      expect(
        dbEditorKey(ev("Enter", { ctrlKey: true, altKey: true }), false),
      ).toBeNull();
      expect(
        dbEditorKey(
          ev("Enter", { metaKey: true, altKey: true, shiftKey: true }),
          true,
        ),
      ).toBeNull();
      expect(
        dbEditorKey(
          ev("Enter", { ctrlKey: true, metaKey: true, shiftKey: true }),
          false,
        ),
      ).toBeNull();
    });

    it("Esc はエディタに渡す", () => {
      expect(dbEditorKey(ev("Escape"), true)).toBeNull();
    });

    it("かな漢字変換の確定・取り消しのキーは受けない", () => {
      expect(
        dbEditorKey(ev("Enter", { metaKey: true, isComposing: true }), true),
      ).toBeNull();
      expect(
        dbEditorKey(ev("Enter", { ctrlKey: true, keyCode: 229 }), false),
      ).toBeNull();
    });
  });

  describe("dbTreeKey（サイドバーの木のキー）", () => {
    it("上下・開け閉め・先頭末尾・Enter・Esc", () => {
      const k = (key: string, extra: object = {}) => dbTreeKey(ev(key, extra));
      expect(k("j")).toBe("next");
      expect(k("ArrowDown")).toBe("next");
      expect(k("k")).toBe("prev");
      expect(k("l")).toBe("expand");
      expect(k("ArrowLeft")).toBe("collapse");
      expect(k("g")).toBe("first");
      expect(k("G", { shiftKey: true })).toBe("last");
      expect(k("Enter")).toBe("enter");
      expect(k("Escape")).toBe("back");
      expect(k("/")).toBe("filter");
    });

    it("s は既定のスキーマを選ぶ一覧を開く（#398）。a は受けない", () => {
      expect(dbTreeKey(ev("s"))).toBe("schema");
      expect(dbTreeKey(ev("a"))).toBeNull();
      expect(dbTreeKey(ev("S", { shiftKey: true }))).toBeNull();
      expect(dbTreeKey(ev("a", { ctrlKey: true }))).toBeNull();
    });

    it("Ctrl・Cmd・Alt を重ねたものは受けない（リーダーなどに残す）", () => {
      for (const key of ["j", "Enter", "Escape"])
        for (const m of ["ctrlKey", "metaKey", "altKey"])
          expect(dbTreeKey(ev(key, { [m]: true }))).toBeNull();
    });

    it("かな漢字変換のキーは受けない", () => {
      expect(dbTreeKey(ev("Enter", { isComposing: true }))).toBeNull();
      expect(dbTreeKey(ev("Enter", { keyCode: 229 }))).toBeNull();
      expect(dbTreeKey(ev("Escape", { isComposing: true }))).toBeNull();
    });
  });

  describe("dbTreeFilterKey（木の絞り込みの入力欄のキー）", () => {
    it("Enter・Esc・↓ で木に戻り、字は入力欄に入る", () => {
      for (const key of ["Enter", "Escape", "ArrowDown"])
        expect(dbTreeFilterKey(ev(key))).toBe("tree");
      for (const key of ["a", "/", "j", " ", "ArrowUp"])
        expect(dbTreeFilterKey(ev(key))).toBeNull();
    });

    it("修飾キーを重ねたものは受けない", () => {
      for (const m of ["ctrlKey", "metaKey", "altKey", "shiftKey"])
        expect(dbTreeFilterKey(ev("Enter", { [m]: true }))).toBeNull();
    });

    it("かな漢字変換のキーは受けない", () => {
      expect(dbTreeFilterKey(ev("Enter", { isComposing: true }))).toBeNull();
      expect(dbTreeFilterKey(ev("Enter", { keyCode: 229 }))).toBeNull();
      expect(dbTreeFilterKey(ev("Escape", { isComposing: true }))).toBeNull();
    });
  });

  describe("dbHistoryKey（履歴の Dialog のキー）", () => {
    it("↓ ↑・Ctrl+J / Ctrl+K で動き、Enter で選ぶ", () => {
      expect(dbHistoryKey(ev("ArrowDown"), true)).toStrictEqual({
        kind: "step",
        step: 1,
      });
      expect(dbHistoryKey(ev("ArrowUp"), true)).toStrictEqual({
        kind: "step",
        step: -1,
      });
      expect(dbHistoryKey(ev("j", { ctrlKey: true }), true)).toStrictEqual({
        kind: "step",
        step: 1,
      });
      expect(dbHistoryKey(ev("k", { ctrlKey: true }), true)).toStrictEqual({
        kind: "step",
        step: -1,
      });
      expect(dbHistoryKey(ev("Enter"), true)).toStrictEqual({ kind: "choose" });
    });

    it("字（j k を含む）は入力欄に入る。Shift+Enter は受けない", () => {
      expect(dbHistoryKey(ev("j"), true)).toBeNull();
      expect(dbHistoryKey(ev("k"), true)).toBeNull();
      expect(dbHistoryKey(ev("a"), true)).toBeNull();
      expect(dbHistoryKey(ev("Enter", { shiftKey: true }), true)).toBeNull();
    });

    it("`?` は、絞り込みが空のときだけキーの一覧", () => {
      expect(dbHistoryKey(ev("?", { shiftKey: true }), true)).toStrictEqual({
        kind: "help",
      });
      expect(dbHistoryKey(ev("?", { shiftKey: true }), false)).toBeNull();
    });

    it("かな漢字変換のキーは受けない", () => {
      expect(dbHistoryKey(ev("Enter", { isComposing: true }), true)).toBeNull();
      expect(
        dbHistoryKey(ev("ArrowDown", { isComposing: true }), true),
      ).toBeNull();
    });
  });

  describe("dbResultKey（DB のタブの結果の表のキー）", () => {
    it("macOS は Cmd+C、ほかは Ctrl+C でコピーする", () => {
      expect(dbResultKey(ev("c", { metaKey: true }), true)).toBe("copy");
      expect(dbResultKey(ev("c", { ctrlKey: true }), false)).toBe("copy");
      expect(dbResultKey(ev("c", { ctrlKey: true }), true)).toBeNull();
      expect(dbResultKey(ev("c", { metaKey: true }), false)).toBeNull();
    });
    it("C だけ・Shift や Alt を重ねたものは受けない", () => {
      expect(dbResultKey(ev("c"), true)).toBeNull();
      expect(
        dbResultKey(ev("C", { ctrlKey: true, shiftKey: true }), false),
      ).toBeNull();
      expect(
        dbResultKey(ev("c", { metaKey: true, altKey: true }), true),
      ).toBeNull();
    });
  });

  describe("dbResultKey の s（並べ替え。#377）", () => {
    it("s だけで並べ替える", () => {
      expect(dbResultKey(ev("s"), true)).toBe("sort");
      expect(dbResultKey(ev("s"), false)).toBe("sort");
    });
    it("修飾キーを重ねたもの（Cmd+S など）は受けない", () => {
      expect(dbResultKey(ev("s", { metaKey: true }), true)).toBeNull();
      expect(dbResultKey(ev("s", { ctrlKey: true }), false)).toBeNull();
      expect(dbResultKey(ev("s", { altKey: true }), false)).toBeNull();
      expect(dbResultKey(ev("S", { shiftKey: true }), false)).toBeNull();
    });
  });

  describe("dbResultTabKey（文ごとの結果のタブを切り替えるキー）", () => {
    it("] は次、[ は前", () => {
      expect(dbResultTabKey(ev("]"), false)).toBe(1);
      expect(dbResultTabKey(ev("["), false)).toBe(-1);
      expect(dbResultTabKey(ev("]", { shiftKey: true }), false)).toBe(1);
    });
    it("→ ← はタブの列にキーがあるときだけ", () => {
      expect(dbResultTabKey(ev("ArrowRight"), true)).toBe(1);
      expect(dbResultTabKey(ev("ArrowLeft"), true)).toBe(-1);
      expect(dbResultTabKey(ev("ArrowRight"), false)).toBe(0);
      expect(dbResultTabKey(ev("ArrowLeft", { shiftKey: true }), true)).toBe(0);
    });
    it("Option・AltGr（Ctrl と Alt が両方）で打った [ ] は受ける", () => {
      expect(dbResultTabKey(ev("[", { altKey: true }), false)).toBe(-1);
      expect(
        dbResultTabKey(ev("]", { ctrlKey: true, altKey: true }), false),
      ).toBe(1);
    });
    it("修飾キーを重ねたもの・ほかのキー・かな漢字変換のキーは受けない", () => {
      expect(dbResultTabKey(ev("]", { ctrlKey: true }), false)).toBe(0);
      expect(dbResultTabKey(ev("[", { metaKey: true }), false)).toBe(0);
      expect(dbResultTabKey(ev("ArrowLeft", { altKey: true }), true)).toBe(0);
      expect(dbResultTabKey(ev("s"), true)).toBe(0);
      expect(dbResultTabKey(ev("]", { isComposing: true }), true)).toBe(0);
    });
  });
}
