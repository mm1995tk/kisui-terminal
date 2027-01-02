import { describe, expect, it } from "vitest";

import { LOCAL } from "../sessions/native.ts";
import { createAppClipboard, readForApp, refuseClipboard } from "./appRead.ts";

describe("App へのクリップボードの受け渡し", () => {
  const reads: string[][] = [];
  const os = (text?: string) => ({
    readFirst: async (mimes: string[]) => {
      reads.push(mimes);
      return text === undefined
        ? undefined
        : { mime: "text/plain", data: new TextEncoder().encode(text) };
    },
  });

  it("この PC の App には、文字だけを渡す", async () => {
    expect(await readForApp(os("日本\n"), LOCAL)).toBe("日本\n");
    expect(await readForApp(os(), LOCAL)).toBe("");
    expect(reads.splice(0)).toStrictEqual([["text/plain"], ["text/plain"]]);
  });

  it("コピーのすぐ後の貼り付けは、書き終えてから読む", async () => {
    let now = "old";
    const clipboard = createAppClipboard({
      write: async (plan) => {
        await new Promise(setImmediate);
        if (plan.kind === "text") now = plan.text;
      },
      readFirst: async () => ({
        mime: "text/plain",
        data: new TextEncoder().encode(now),
      }),
    });
    clipboard.copy("new");
    expect(await clipboard.read(LOCAL)).toBe("new");
  });

  it("リモートの Machine の App と、Detached Window では、読まずに断る", async () => {
    await expect(readForApp(os("secret"), "dev")).rejects.toThrow(
      /remote|リモート/,
    );
    await expect(refuseClipboard()).rejects.toThrow(/Detached Window/);
    expect(reads).toStrictEqual([]);
  });
});
