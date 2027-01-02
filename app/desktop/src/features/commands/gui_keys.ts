// GUI が受けるキーの土台。キーの割り当て（どのキーで何をするか）は commands.ts の表にある（リーダーと Shortcut。docs/key-design.md）。
// Mac は Cmd を含むキー、Linux と Windows は Ctrl+Shift+字だけを受ける（shj のキーを奪わないため）。
// Option は字を打つキーのまま使うので、アプリの外のキー Option+Space（native 側が OS から取る。clipboard_popup.rs）以外では使わない。
// Cmd+` は macOS が使うので使わない。
// DOM には触らない。

import type { ComposingKeyLike } from "#support/ui/ime.ts";

/** KeyboardEvent のうち、ここで使う項目。 */
export interface KeyLike extends ComposingKeyLike {
  code?: string;
  ctrlKey: boolean;
  shiftKey: boolean;
  altKey: boolean;
  metaKey: boolean;
  repeat?: boolean;
}

/** 動いている OS が macOS か。 */
function isMac(platform: string): boolean {
  return /mac|iphone|ipad/i.test(platform);
}

/** 動いている OS が macOS か。 */
export const IS_MAC =
  typeof navigator !== "undefined" &&
  isMac(navigator.platform || navigator.userAgent || "");
/**
 * キーの向き先がどの欄にも無い（フォーカスが画面全体に落ちている）か。
 * フォーカスがどの要素にも無いときに起こる（Mac の実機では、どの場面で起こるかを確かめていない）。
 * このとき Cmd+W を受けないと、OS のメニューの「閉じる」にまで届いて、アプリの Window が閉じる（#83）。
 */
function isFocusLost(target: unknown, doc: Document = document): boolean {
  return !target || target === doc.body || target === doc.documentElement;
}

/**
 * Mac のメニューの「閉じる」（Cmd+W）が選ばれたとき、閉じるのは今の欄か、アプリの Window か（#111）。
 * キーがターミナルの欄（画像・動画・PDF の欄を含む。PDF は欄の中の iframe にフォーカスがある）に向いているときか、
 * どこにも向いていないときは、今の欄（タブの最後のターミナルなら、タブごと閉じる）。閉じる欄を持つ画面が無い（ワークスペースを選んでいないなど）ときは、Dialog を閉じる。サイドバー・入力欄・Dialog の中などでは、今までどおり Dialog を閉じる。
 * キーが画面に届く場合の判定（views/main_window/keys.ts の `inPane`）と同じにしてある。
 */
export function closeTarget(
  focused: unknown,
  card: { contains(n: Node | null): boolean } | null | undefined,
  hasPane: boolean,
  doc: Document = document,
): "pane" | "window" {
  if (!hasPane) return "window";
  return isFocusLost(focused, doc) || !!card?.contains(focused as Node)
    ? "pane"
    : "window";
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const doc = { body: {}, documentElement: {} } as unknown as Document;
  const inside = {};
  const outside = {};

  it("isFocusLost：body・html・null は、どこにも向いていない", () => {
    for (const target of [doc.body, doc.documentElement, null])
      expect(isFocusLost(target, doc)).toBe(true);
    expect(isFocusLost(inside, doc)).toBe(false);
  });

  describe("closeTarget", () => {
    const card = { contains: (n: unknown) => n === inside };

    it("ターミナルの欄の中（PDF の iframe を含む）か、どこにも向いていないときは欄。欄の外（サイドバー・入力欄など）なら Dialog", () => {
      expect(closeTarget(inside, card, true, doc)).toBe("pane");
      expect(closeTarget(doc.body, card, true, doc)).toBe("pane");
      expect(closeTarget(null, null, true, doc)).toBe("pane");
      expect(closeTarget(outside, card, true, doc)).toBe("window");
      expect(closeTarget(outside, null, true, doc)).toBe("window");
    });

    it("欄を持つ画面が無いときは、どこにも向いていなくても Dialog", () => {
      expect(closeTarget(doc.body, card, false, doc)).toBe("window");
      expect(closeTarget(inside, card, false, doc)).toBe("window");
    });
  });

  it("isMac は、macOS だけ真", () => {
    expect(isMac("MacIntel")).toBe(true);
    for (const other of ["Linux x86_64", "Win32"])
      expect(isMac(other)).toBe(false);
  });
}
