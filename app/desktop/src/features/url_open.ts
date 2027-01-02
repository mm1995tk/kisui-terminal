// ターミナルに出た URL のクリック（#47）で、どこで開くかを決める。DOM も Tauri も使わない。

import type { UrlClick } from "coneko-term";

export type { UrlClick };

/**
 * URL を、手元の OS 既定のブラウザで開く。`target` はその URL が見えているマシン（「ローカル」の `@local` か ssh の宛先）。
 * リモートのマシンの localhost 系の URL は、native 側が `kisui relay` の中継を用意し、手元の待ち受けの URL で開く（#127）。
 * 本物は infrastructure/tauri/open_url.ts。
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

  const MODS = { cmd: "metaKey", ctrl: "ctrlKey", alt: "altKey" } as const;
  type Mod = keyof typeof MODS;
  const click = (held: readonly Mod[]) => ({
    altKey: held.includes("alt"),
    ctrlKey: held.includes("ctrl"),
    metaKey: held.includes("cmd"),
  });

  describe("URL のクリック", () => {
    it.each<{ mac: boolean; held: Mod[]; action: "open" | "external" | null }>([
      { mac: true, held: ["cmd"], action: "open" },
      { mac: true, held: ["cmd", "alt"], action: "external" },
      // macOS の ctrl + クリックは右クリック
      { mac: true, held: ["ctrl"], action: null },
      { mac: true, held: ["cmd", "ctrl"], action: null },
      { mac: false, held: ["ctrl"], action: "open" },
      { mac: false, held: ["ctrl", "alt"], action: "external" },
      // Windows キー
      { mac: false, held: ["cmd"], action: null },
      { mac: true, held: [], action: null },
      { mac: true, held: ["alt"], action: null },
      { mac: false, held: ["alt"], action: null },
    ])(
      "macOS：$mac で $held を押していれば $action",
      ({ mac, held, action }) => {
        expect(urlClickAction(click(held), mac)).toBe(action);
      },
    );
  });

  it("開ける URL は、http と https だけ", () => {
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
}
