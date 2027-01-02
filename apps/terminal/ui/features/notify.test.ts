import { describe, expect, it } from "vitest";

import type { TerminalNotification } from "coneko-term";

import {
  notificationSupportFor,
  shouldNotify,
  toOsNotification,
} from "./notify.ts";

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
    const s = notificationSupportFor("Mozilla/5.0 (Macintosh; Intel Mac OS X)");
    expect(s.actions).toStrictEqual(["focus", "report"]);
    expect(s.closeReport).toBe(false);
  });
  it("音は既定と鳴らさないだけに対応する", () => {
    const s = notificationSupportFor("Mozilla/5.0 (Macintosh; Intel Mac OS X)");
    expect(s.sounds).toStrictEqual(["system", "silent"]);
  });
});
