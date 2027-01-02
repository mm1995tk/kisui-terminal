// 外のブラウザから写した Cookie（パスキー。#206）が、渡したとおりの属性で内蔵ブラウザに入らなかったときに、右下の
// 「できなかったこと」で知らせる（#476）。確かめるのは native 側（pane-apps/browser/native/src/cookie_check.rs）。
import { T } from "../i18n/index.ts";
import { onCleanup, onMount } from "solid-js";

import type { ReportProblem, Problem } from "#desktop/features/problem.ts";
import type { BrowserOs } from "./os.ts";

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
  const { createRoot } = await import("solid-js");

  /** 聞き始めた所から。listening は、native 側の知らせを聞いているか。 */
  async function setup(browser: boolean) {
    const reported: Problem[] = [];
    let tell: ((problems: string[]) => void) | undefined;
    const dispose = createRoot((dispose) => {
      watchCookieMismatch({
        os: {
          onCookieMismatch: async (h) => {
            tell = h;
            return () => void (tell = undefined);
          },
        },
        browser,
        setFocusError: (p) => void (p && reported.push(p)),
      });
      return dispose;
    });
    await new Promise((r) => setTimeout(r, 0));
    return {
      reported,
      tell: (...problems: string[]) => tell?.(problems),
      listening: () => tell !== undefined,
      dispose,
    };
  }

  describe("watchCookieMismatch", () => {
    it("native 側の知らせが届いたら、食い違いを 1 行ずつ並べて知らせ、片付けたら聞くのをやめる", async () => {
      const s = await setup(true);
      s.tell("a: HttpOnly: want false, got true", "b: not stored");
      expect(s.reported).toStrictEqual([
        {
          title: T("err.browser.cookieMismatch"),
          error: "a: HttpOnly: want false, got true\nb: not stored",
        },
      ]);
      s.dispose();
      expect(s.listening()).toBe(false);
    });

    it("内蔵ブラウザを使わないときは聞かない", async () => {
      const s = await setup(false);
      expect(s.listening()).toBe(false);
      s.dispose();
    });
  });
}
