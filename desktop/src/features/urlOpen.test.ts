import { describe, expect, it } from "vitest";

import { isOpenableUrl, urlClickAction } from "./urlOpen.ts";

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
    expect(urlClickAction(click({ metaKey: true, shiftKey: true }), true)).toBe(
      "open",
    );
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
    expect(urlClickAction(click({ ctrlKey: true, altKey: true }), false)).toBe(
      "external",
    );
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
