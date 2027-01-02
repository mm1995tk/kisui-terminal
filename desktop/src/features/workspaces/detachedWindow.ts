// Detached Window（Main Window から移したタブを 1 つ表示する、別の Window。#606）の、画面にも Tauri にも触らない部分。
// 設計は docs/design/detached-window.md。Window を作る・閉じる・前に出すのは Tauri の側（detached_window.rs）。
// 今あるのは、起動した画面がどの Window の画面かの見分けだけ。タブを移す操作は、タブの種類ごとの変更で足す。

/** Detached Window のラベルの始まり（detached_window.rs の LABEL_PREFIX と同じ）。続きは native 側が付ける番号。 */
export const DETACHED_WINDOW_LABEL_PREFIX = "detached-";

/**
 * Window のラベルが Detached Window のものか。起動のときに、出す画面を選ぶのに使う。
 * 命令を呼んでよいかは、これではなく native 側が確かめる（native 側が作って覚えているラベルの集合。caller.rs）。
 */
export function isDetachedWindowLabel(label: string | undefined): boolean {
  if (label === undefined) return false;
  if (!label.startsWith(DETACHED_WINDOW_LABEL_PREFIX)) return false;
  return /^[1-9][0-9]*$/.test(label.slice(DETACHED_WINDOW_LABEL_PREFIX.length));
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("Detached Window のラベルの見分け", () => {
    it("native 側が作るラベル（detached-<番号>）だけを Detached Window とみなす", () => {
      expect(isDetachedWindowLabel("detached-1")).toBe(true);
      expect(isDetachedWindowLabel("detached-27")).toBe(true);
    });

    it("Main Window・履歴の Window・内蔵ブラウザのタブ・Tauri の外は Detached Window ではない", () => {
      for (const label of [
        "main",
        "clipboard-history",
        "browser-detached-1",
        "detached-",
        "detached-0",
        "detached-1x",
        "",
        undefined,
      ])
        expect(isDetachedWindowLabel(label), String(label)).toBe(false);
    });
  });
}
