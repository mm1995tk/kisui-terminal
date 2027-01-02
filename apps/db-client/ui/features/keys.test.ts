import { describe, expect, it } from "vitest";

import {
  dbEditorKey,
  dbHistoryKey,
  dbResultKey,
  dbResultTabKey,
  dbTreeFilterKey,
  dbTreeKey,
} from "./keys.ts";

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
