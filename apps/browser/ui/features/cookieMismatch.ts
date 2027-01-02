// 外のブラウザから写した Cookie（パスキー。#206）が、渡したとおりの属性で内蔵ブラウザに入らなかったときに、右下の
// 「できなかったこと」で知らせる（#476）。確かめるのは native 側（apps/browser/native/src/cookie_check.rs）。
import { T } from "../i18n/index.ts";
import { onCleanup, onMount } from "solid-js";

import type { ReportProblem } from "#desktop/features/problem.ts";
import type { BrowserOs } from "./os.ts";
import type { Problem } from "#desktop/features/problem.ts";

/** native 側の知らせを聞き、届いたら食い違いの行を並べて知らせる。 */
export function watchCookieMismatch(deps: {
  os: Pick<BrowserOs, "onCookieMismatch">;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled） */
  browser: boolean;
  setFocusError: ReportProblem;
}) {
  if (!deps.browser) return;
  let off: (() => void) | undefined;
  let gone = false;
  onCleanup(() => {
    gone = true;
    off?.();
  });
  onMount(async () => {
    off = await deps.os.onCookieMismatch((problems) =>
      deps.setFocusError({
        title: T("err.browser.cookieMismatch"),
        error: problems.join("\n"),
      }),
    );
    if (gone) off();
  });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;

  const { createRoot } = await import("solid-js");

  async function settle(): Promise<void> {
    for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
  }

  describe("watchCookieMismatch", () => {
    it("native 側の知らせが届いたら、食い違いを 1 行ずつ並べて知らせ、片付けたら聞くのをやめる", async () => {
      let handler: ((p: string[]) => void) | undefined;
      let off = false;
      const reported: (Problem | null)[] = [];
      const dispose = createRoot((dispose) => {
        watchCookieMismatch({
          os: {
            onCookieMismatch: async (h) => {
              handler = h;
              return () => void (off = true);
            },
          },
          browser: true,
          setFocusError: (p) => reported.push(p),
        });
        return dispose;
      });
      await settle();
      assert(handler);
      handler([
        "a (domain .x.com, path /): HttpOnly: want false, got true",
        "b (domain x.com, path /): not stored",
      ]);
      expect(reported.length).toBe(1);
      expect(reported[0]?.error).toBe(
        "a (domain .x.com, path /): HttpOnly: want false, got true\nb (domain x.com, path /): not stored",
      );
      expect(reported[0]?.title).not.toBe("");
      dispose();
      expect(off).toBe(true);
    });

    it("内蔵ブラウザを使わないときは聞かない", async () => {
      let listened = false;
      createRoot((dispose) => {
        watchCookieMismatch({
          os: {
            onCookieMismatch: async () => {
              listened = true;
              return () => {};
            },
          },
          browser: false,
          setFocusError: () => {},
        });
        return dispose;
      });
      await settle();
      expect(listened).toBe(false);
    });
  });
}
