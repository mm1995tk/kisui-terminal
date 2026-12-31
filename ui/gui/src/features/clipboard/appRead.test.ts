import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.equal(await readForApp(os("日本\n"), LOCAL), "日本\n");
    assert.equal(await readForApp(os(), LOCAL), "");
    assert.deepEqual(reads.splice(0), [["text/plain"], ["text/plain"]]);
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
    assert.equal(await clipboard.read(LOCAL), "new");
  });

  it("リモートの Machine の App と、Detached Window では、読まずに断る", async () => {
    await assert.rejects(readForApp(os("secret"), "dev"), /remote|リモート/);
    await assert.rejects(refuseClipboard(), /Detached Window/);
    assert.deepEqual(reads, []);
  });
});
