// プロキシのパネル（#409）にキーがあるときのキーの判定（場所のキー。docs/key-design.md の 5 章）。
// `?` の一覧に出す表は features/commands/placeKeys.ts の proxy。DOM には触らない。
import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "../commands/guiKeys.ts";

/**
 * パネルのキーの動き。next・prev・first・last：一覧で選ぶ通信を動かす。side：中身の「要求」と「応答」を切り替える。
 * back：キーを Pane（ターミナル・ページ）に戻す（パネルは出したまま）。close：パネルを閉じる。
 * edit：選んでいる通信の要求を書き換える欄を開く（#410。止めている要求なら、書き換えて流す）。
 * hold：要求を行き先に送る前に止めるのを切り替える（#411）。forward・drop：選んでいる、止めている要求を、そのまま流す・捨てる。
 * http：この Pane の HTTP・HTTPS を記録するのを切り替える（層 "http"）。
 */
export type ProxyPanelKey =
  | "next"
  | "prev"
  | "first"
  | "last"
  | "side"
  | "back"
  | "close"
  | "edit"
  | "hold"
  | "forward"
  | "drop"
  | "http";

/** パネルで押したキー e の動き（当たらなければ null）。修飾キー（Shift 以外）を押していれば受けない。 */
export function proxyPanelKey(e: KeyLike): ProxyPanelKey | null {
  if (e.ctrlKey || e.metaKey || e.altKey || isComposingKey(e)) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return e.shiftKey ? null : "next";
    case "k":
    case "ArrowUp":
      return e.shiftKey ? null : "prev";
    case "g":
    case "Home":
      return e.shiftKey ? null : "first";
    case "G":
    case "End":
      return "last";
    case "Tab":
    case "h":
    case "l":
    case "ArrowLeft":
    case "ArrowRight":
      return e.shiftKey && e.key !== "Tab" ? null : "side";
    case "Escape":
      return "back";
    case "q":
      return e.shiftKey ? null : "close";
    case "e":
      return e.shiftKey ? null : "edit";
    case "i":
      return e.shiftKey ? null : "hold";
    case "f":
      return e.shiftKey ? null : "forward";
    case "d":
      return e.shiftKey ? null : "drop";
    case "t":
      return e.shiftKey ? null : "http";
  }
  return null;
}

/** 要求を書き換える欄（#410）のキーの動き。send：送り直す。cancel：書き換えをやめて、中身に戻る。 */
export type ProxyEditKey = "send" | "cancel";

/**
 * 要求を書き換える欄で押したキー e の動き（当たらなければ null。欄にそのまま字が入る）。
 * - Cmd+Enter（macOS）・Ctrl+Enter（ほか）：送り直す（DB のタブの SQL の実行と同じ。Enter だけは改行）
 * - Esc：書き換えをやめる
 * かな漢字変換の確定・取り消しのキーは受けない。
 */
export function proxyEditKey(e: KeyLike, mac: boolean): ProxyEditKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter") {
    const mod = mac ? e.metaKey : e.ctrlKey;
    const other = mac ? e.ctrlKey : e.metaKey;
    return mod && !other && !e.altKey && !e.shiftKey ? "send" : null;
  }
  if (
    e.key === "Escape" &&
    !e.ctrlKey &&
    !e.metaKey &&
    !e.altKey &&
    !e.shiftKey
  )
    return "cancel";
  return null;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const key = (key: string, mods: Partial<KeyboardEventInit> = {}) => ({
    key,
    ctrlKey: false,
    metaKey: false,
    altKey: false,
    shiftKey: false,
    ...mods,
  });

  describe("プロキシのパネルのキー", () => {
    it("一覧を動かす・中身を切り替える・戻る・閉じる", () => {
      expect(proxyPanelKey(key("j"))).toBe("next");
      expect(proxyPanelKey(key("ArrowUp"))).toBe("prev");
      expect(proxyPanelKey(key("g"))).toBe("first");
      expect(proxyPanelKey(key("G", { shiftKey: true }))).toBe("last");
      expect(proxyPanelKey(key("Tab"))).toBe("side");
      expect(proxyPanelKey(key("Tab", { shiftKey: true }))).toBe("side");
      expect(proxyPanelKey(key("l"))).toBe("side");
      expect(proxyPanelKey(key("Escape"))).toBe("back");
      expect(proxyPanelKey(key("q"))).toBe("close");
      expect(proxyPanelKey(key("e"))).toBe("edit");
      expect(proxyPanelKey(key("i"))).toBe("hold");
      expect(proxyPanelKey(key("f"))).toBe("forward");
      expect(proxyPanelKey(key("d"))).toBe("drop");
    });

    it("修飾キーつき・ほかのキーは受けない（リーダーや Shortcut に残す）", () => {
      expect(proxyPanelKey(key("j", { ctrlKey: true }))).toBeNull();
      expect(proxyPanelKey(key("k", { metaKey: true }))).toBeNull();
      expect(proxyPanelKey(key("x"))).toBeNull();
      expect(proxyPanelKey(key("?", { shiftKey: true }))).toBeNull();
    });
  });

  describe("要求を書き換える欄のキー（#410）", () => {
    it("Cmd+Enter（macOS）・Ctrl+Enter（ほか）で送り、Esc でやめる", () => {
      expect(proxyEditKey(key("Enter", { metaKey: true }), true)).toBe("send");
      expect(proxyEditKey(key("Enter", { ctrlKey: true }), false)).toBe("send");
      expect(proxyEditKey(key("Escape"), true)).toBe("cancel");
    });

    it("Enter だけ・ほかの修飾キー・字は欄に残す", () => {
      expect(proxyEditKey(key("Enter"), true)).toBeNull();
      expect(proxyEditKey(key("Enter", { ctrlKey: true }), true)).toBeNull();
      expect(proxyEditKey(key("Enter", { metaKey: true }), false)).toBeNull();
      expect(
        proxyEditKey(key("Enter", { metaKey: true, shiftKey: true }), true),
      ).toBeNull();
      expect(proxyEditKey(key("e"), true)).toBeNull();
      expect(proxyEditKey(key("q"), true)).toBeNull();
    });

    it("かな漢字変換の確定は受けない", () => {
      expect(
        proxyEditKey(key("Enter", { metaKey: true, isComposing: true }), true),
      ).toBeNull();
    });
  });
}
