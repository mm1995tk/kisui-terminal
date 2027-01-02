import { afterEach, beforeAll, describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";

import { createTerminal, init } from "coneko-term";

import type { WritePlan } from "./clipboard.ts";
import {
  connectClipboard,
  type AskClipboardRead,
  type ClipboardOs,
} from "./clipboardBridge.ts";

// 本物の coneko-term（WASM）にエスケープシーケンスを流し、OS の口まで届くかを見る
beforeAll(async () => {
  const entry = createRequire(import.meta.url).resolve("coneko-term");
  const wasm = new URL("wasm/coneko_term_wasm_bg.wasm", `file://${entry}`);
  await init(readFileSync(wasm));
});

const enc = (s: string) => new TextEncoder().encode(s);
const dec = new TextDecoder();
const b64 = (s: string) => Buffer.from(s).toString("base64");
const tick = () => new Promise((r) => setTimeout(r, 5));

// setup で作った端末の片付け。assert が落ちたケースでも、afterEach で必ず片付ける
const cleanups: (() => void)[] = [];
afterEach(() => {
  for (const c of cleanups.splice(0)) c();
});

function setup(opts: { allow?: boolean; clipboard?: string } = {}) {
  const term = createTerminal();
  const out: string[] = [];
  term.onData((d) => out.push(dec.decode(d)));
  const writes: WritePlan[] = [];
  const asked: string[][] = [];
  const os: ClipboardOs = {
    write: async (plan) => void writes.push(plan),
    available: async () => ["text/plain"],
    readFirst: async (mimes) =>
      opts.clipboard !== undefined && mimes.includes("text/plain")
        ? { mime: "text/plain", data: enc(opts.clipboard) }
        : undefined,
  };
  const ask: AskClipboardRead = (mimes) => {
    asked.push(mimes);
    return { allowed: Promise.resolve(opts.allow ?? false), cancel: () => {} };
  };
  const dispose = connectClipboard(term, os, ask);
  cleanups.push(() => {
    dispose();
    term.dispose();
  });
  const write = async (s: string) => {
    await new Promise<void>((r) => term.write(s, r));
    await tick();
  };
  return { out, writes, asked, write };
}

describe("connectClipboard と OSC 52", () => {
  it("OSC 52 の書き込みは、テキストとして OS のクリップボードに書く", async () => {
    const s = setup();
    await s.write(`\x1b]52;c;${b64("選んだ文字")}\x07`);
    expect(s.writes).toStrictEqual([{ kind: "text", text: "選んだ文字" }]);
    // OSC 52 には書き込みの返事が無い
    expect(s.out).toStrictEqual([]);
  });

  it("primary selection（p）への OSC 52 の書き込みは、OS に書かない", async () => {
    const s = setup();
    await s.write(`\x1b]52;p;${b64("x")}\x1b\\`);
    expect(s.writes).toStrictEqual([]);
    expect(s.out).toStrictEqual([]);
  });

  it("OSC 52 の読み取りは、許すかを聞き、許されたら OSC 52 の形で中身を返す", async () => {
    const s = setup({ allow: true, clipboard: "hi" });
    await s.write("\x1b]52;c;?\x07");
    expect(s.asked).toStrictEqual([["text/plain"]]);
    expect(s.out).toStrictEqual([`\x1b]52;c;${b64("hi")}\x07`]);
  });

  it("OSC 52 の読み取りを断ったら、中身の無い返事にする", async () => {
    const s = setup({ allow: false, clipboard: "secret" });
    await s.write("\x1b]52;c;?\x1b\\");
    expect(s.asked).toStrictEqual([["text/plain"]]);
    expect(s.out).toStrictEqual(["\x1b]52;c;\x1b\\"]);
  });

  it("primary selection の OSC 52 の読み取りは、聞かずに中身の無い返事にする", async () => {
    const s = setup({ allow: true, clipboard: "secret" });
    await s.write("\x1b]52;p;?\x07");
    expect(s.asked).toStrictEqual([]);
    expect(s.out).toStrictEqual(["\x1b]52;p;\x07"]);
  });
});

describe("connectClipboard と OSC 5522", () => {
  it("OSC 5522 の書き込みも、今までどおり OS に書いて DONE と答える", async () => {
    const s = setup();
    await s.write(
      `\x1b]5522;type=write:id=w\x1b\\` +
        `\x1b]5522;type=wdata:mime=${b64("text/plain")};${b64("abc")}\x1b\\` +
        `\x1b]5522;type=wdata\x1b\\`,
    );
    expect(s.writes).toStrictEqual([{ kind: "text", text: "abc" }]);
    expect(s.out).toStrictEqual([
      "\x1b]5522;type=write:status=DONE:id=w\x1b\\",
    ]);
  });
});
