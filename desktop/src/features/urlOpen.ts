// ターミナルに出た URL のクリック（#47）で、どこで開くかを決める。DOM も Tauri も使わない。

import type { UrlClick } from "coneko-term";

export type { UrlClick };

/**
 * URL を、手元の OS 既定のブラウザで開く。`target` はその URL が見えているマシン（「ローカル」の `@local` か ssh の宛先）。
 * リモートのマシンの localhost 系の URL は、native 側が `kisui relay` の中継を用意し、手元の待ち受けの URL で開く（#127）。
 * 本物は infrastructure/tauri/openUrl.ts。
 */
export type OpenUrlExternally = (target: string, url: string) => Promise<void>;

/**
 * URL のクリックで、どう開くか。修飾キーは macOS では cmd、それ以外では ctrl（`cmd -` などと同じ扱い）。
 * - `"open"`：cmd + クリック。内蔵ブラウザを有効にしていれば今のワークスペースの新しいタブ、無効なら外のブラウザで開く（#203）。
 * - `"external"`：cmd + option + クリック（macOS 以外は ctrl + alt）。いつも外のブラウザ（OS 既定のブラウザ）で開く。
 * - `null`：開かない。
 *
 * shift は付けても付けなくても同じ。アプリがマウスの報告を有効にしている間は、shift なしのクリックはアプリに届き、
 * shift 付きだけが届く（coneko-term の onUrlClick）。
 */
export function urlClickAction(
  click: Pick<UrlClick, "altKey" | "ctrlKey" | "metaKey">,
  mac: boolean,
): "open" | "external" | null {
  const mod = mac
    ? click.metaKey && !click.ctrlKey
    : click.ctrlKey && !click.metaKey;
  if (!mod) return null;
  return click.altKey ? "external" : "open";
}

/** 開いてよい URL か。scheme（http と https）と host だけを見る。ユーザー名・パスワード入りや制御文字・長すぎる URL は、native 側と serve が断る。 */
export function isOpenableUrl(s: string): boolean {
  try {
    const u = new URL(s);
    return (u.protocol === "http:" || u.protocol === "https:") && !!u.hostname;
  } catch {
    return false;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const click = (
    o: Partial<Record<"shiftKey" | "altKey" | "ctrlKey" | "metaKey", boolean>>,
  ) => ({
    shiftKey: false,
    altKey: false,
    ctrlKey: false,
    metaKey: false,
    ...o,
  });

  describe("urlClickAction", () => {
    it("macOS では cmd+クリックと cmd+shift+クリックで開く", () => {
      expect(urlClickAction(click({ metaKey: true }), true)).toBe("open");
      expect(
        urlClickAction(click({ metaKey: true, shiftKey: true }), true),
      ).toBe("open");
    });
    it("macOS 以外では ctrl を使う。cmd（Windows キー）では開かない", () => {
      expect(urlClickAction(click({ ctrlKey: true }), false)).toBe("open");
      expect(
        urlClickAction(click({ ctrlKey: true, shiftKey: true }), false),
      ).toBe("open");
      expect(urlClickAction(click({ metaKey: true }), false)).toBeNull();
    });
    it("option（alt）を足すと、外のブラウザで開く。shift は付けても同じ", () => {
      expect(urlClickAction(click({ metaKey: true, altKey: true }), true)).toBe(
        "external",
      );
      expect(
        urlClickAction(
          click({ metaKey: true, altKey: true, shiftKey: true }),
          true,
        ),
      ).toBe("external");
      expect(
        urlClickAction(click({ ctrlKey: true, altKey: true }), false),
      ).toBe("external");
    });
    it("macOS で ctrl だけでは開かない（ctrl+クリックは右クリック）", () => {
      expect(urlClickAction(click({ ctrlKey: true }), true)).toBeNull();
    });
    it("修飾キーなし・shift だけ・alt だけのときは開かない", () => {
      expect(urlClickAction(click({}), true)).toBeNull();
      expect(urlClickAction(click({ shiftKey: true }), true)).toBeNull();
      expect(urlClickAction(click({ altKey: true }), true)).toBeNull();
      expect(urlClickAction(click({ altKey: true }), false)).toBeNull();
    });
  });

  describe("isOpenableUrl", () => {
    it("http と https だけ", () => {
      expect(isOpenableUrl("https://example.com/a?b=1")).toBe(true);
      expect(isOpenableUrl("http://localhost:3000")).toBe(true);
      for (const s of [
        "file:///etc/passwd",
        "javascript:alert(1)",
        "ftp://x.com",
        "tauri://x",
        "",
        "example.com",
      ])
        expect(isOpenableUrl(s), s).toBe(false);
    });
  });
}
