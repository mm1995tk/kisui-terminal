import type { NotificationSupport, TerminalNotification } from "coneko-term";

import type { OsNotification } from "#desktop/features/os_notify.ts";

/**
 * `p=?` への返事。押されたとき欄を前に出す（a=focus）と、押されたの返事（a=report）は 3 つの OS とも対応する。
 * 閉じられたの返事（c=1）は macOS だけ対応しない（NSUserNotification は閉じられたと期限切れを区別できず取れない）。
 * p=alive と p=close は、通知を後から調べる・閉じる口が無いので対応しないと答え、緊急度（u）も渡せないので対応しないと答える。
 * 音（s）は、OS の既定の音（system）と鳴らさない（silent）だけに対応する。ほかの名前は kitty の決まりどおり system として扱う。
 * ここで省いた項目は coneko-term の既定（対応する）になる。
 * `userAgent` は navigator.userAgent。
 */
export function notificationSupportFor(userAgent: string): NotificationSupport {
  const mac = /Mac/i.test(userAgent);
  return {
    actions: ["focus", "report"],
    payloads: ["title", "body", "?"],
    urgencies: [],
    closeReport: !mac,
    sounds: ["system", "silent"],
  };
}

/**
 * 通知を出すかどうか（`o`）。kitty の決まりの window は、kisui では Pane に当たる。
 * - always：常に出す
 * - unfocused：この欄にキーが向いていないとき（Window が前に出ていても、別の Pane やタブ、サイドバーにキーがあれば出す）
 * - invisible：欄が見えていないとき（別のタブを出している、Window が隠れている）
 */
export function shouldNotify(
  when: TerminalNotification["when"],
  state: { cellFocused: boolean; cellVisible: boolean; pageVisible: boolean },
): boolean {
  switch (when) {
    case "always":
      return true;
    case "unfocused":
      return !state.cellFocused;
    case "invisible":
      return !state.cellVisible || !state.pageVisible;
  }
}

/**
 * OS の通知に渡す題名と本文。公式プラグインのデスクトップ版には緊急度（u）を渡す口が無いので渡せない。
 * 題名が空なら本文を題名にする。音は `s=silent` のときだけ鳴らさない。
 */
export function toOsNotification(n: TerminalNotification): OsNotification {
  const title = n.title || n.body || n.appName || "shijimi-editor";
  const body = n.title && n.body ? n.body : undefined;
  return { title, body, silent: n.sound === "silent" };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const base = { cellFocused: true, cellVisible: true, pageVisible: true };

  describe("shouldNotify", () => {
    it("always は常に出す", () => {
      expect(shouldNotify("always", base)).toBe(true);
    });
    it("unfocused は欄にキーが向いていないときだけ", () => {
      expect(shouldNotify("unfocused", base)).toBe(false);
      expect(shouldNotify("unfocused", { ...base, cellFocused: false })).toBe(
        true,
      );
    });
    it("invisible は欄か Dialog が見えていないときだけ", () => {
      expect(shouldNotify("invisible", base)).toBe(false);
      expect(shouldNotify("invisible", { ...base, cellVisible: false })).toBe(
        true,
      );
      expect(shouldNotify("invisible", { ...base, pageVisible: false })).toBe(
        true,
      );
    });
  });

  describe("toOsNotification", () => {
    const n = (title: string, body: string, sound?: string) =>
      ({ title, body, sound }) as TerminalNotification;
    it("題名と本文を渡す", () => {
      expect(toOsNotification(n("a", "b"))).toStrictEqual({
        title: "a",
        body: "b",
        silent: false,
      });
    });
    it("本文だけなら題名にする", () => {
      expect(toOsNotification(n("", "Hello"))).toStrictEqual({
        title: "Hello",
        body: undefined,
        silent: false,
      });
    });
    it("s=silent のときだけ音を鳴らさない", () => {
      expect(toOsNotification(n("a", "", "silent")).silent).toBe(true);
      expect(toOsNotification(n("a", "", "system")).silent).toBe(false);
      expect(toOsNotification(n("a", "", "error")).silent).toBe(false);
    });
  });

  describe("notificationSupportFor", () => {
    it("Linux と Windows は押された・閉じられたを返せる", () => {
      for (const ua of [
        "Mozilla/5.0 (X11; Linux x86_64)",
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
      ]) {
        const s = notificationSupportFor(ua);
        expect(s.actions).toStrictEqual(["focus", "report"]);
        expect(s.closeReport).toBe(true);
      }
    });
    it("macOS は閉じられたを返せない", () => {
      const s = notificationSupportFor(
        "Mozilla/5.0 (Macintosh; Intel Mac OS X)",
      );
      expect(s.actions).toStrictEqual(["focus", "report"]);
      expect(s.closeReport).toBe(false);
    });
    it("音は既定と鳴らさないだけに対応する", () => {
      const s = notificationSupportFor(
        "Mozilla/5.0 (Macintosh; Intel Mac OS X)",
      );
      expect(s.sounds).toStrictEqual(["system", "silent"]);
    });
  });
}
