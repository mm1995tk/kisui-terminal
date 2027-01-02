import { assert, describe, expect, it } from "vitest";

import type { Problem } from "#desktop/features/problem.ts";

const { createRoot } = await import("solid-js");
const { watchCookieMismatch } = await import("./cookieMismatch.ts");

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
