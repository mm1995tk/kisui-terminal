import type { ClipboardItem, Terminal } from "coneko-term";

import {
  planWrite,
  readableMimes,
  supportsLocation,
  type WritePlan,
} from "./clipboard.ts";

/** ターミナルのクリップボードの頼みを受けて答える口（coneko-term の `Terminal` の一部）。 */
export type ClipboardTerm = Pick<
  Terminal,
  | "onClipboardWrite"
  | "onClipboardRead"
  | "replyClipboardWrite"
  | "replyClipboardReadTypes"
  | "replyClipboardReadData"
  | "replyClipboardReadError"
>;

/** OS のクリップボード。本物は infrastructure/tauri/clipboard.ts。テストでは差し替える。 */
export interface ClipboardOs {
  write(plan: WritePlan): Promise<void>;
  available(): Promise<string[]>;
  readFirst(mimes: string[]): Promise<ClipboardItem | undefined>;
}

/** 読み取りを許すかをユーザーに聞く（clipboard_prompt.ts の askClipboardRead）。 */
export type AskClipboardRead = (mimes: string[]) => {
  allowed: Promise<boolean>;
  cancel: () => void;
};

/**
 * ターミナルのクリップボードを OS につなぐ。coneko-term は kitty の OSC 5522 と xterm の OSC 52 の
 * どちらも同じイベントにするので、ここでは区別しない。
 * - 書き込みは聞かずに OS へ書く。primary selection は扱えないので対応しない（ENOSYS）と答える。
 * - 読み取りは、読むたびに許すかを聞く。種類の一覧は中身を渡さないので聞かない（OSC 5522 の仕様）。
 * 返す関数で、聞き手を外し、待っている問いを断りとして取り下げる。
 */
export function connectClipboard(
  term: ClipboardTerm,
  os: ClipboardOs,
  ask: AskClipboardRead,
): () => void {
  const pendingReads = new Set<() => void>();
  const write = term.onClipboardWrite((r) => {
    const plan = supportsLocation(r.location) ? planWrite(r.items) : undefined;
    if (!plan) return term.replyClipboardWrite(r.id, "ENOSYS");
    void os.write(plan).then(
      () => term.replyClipboardWrite(r.id),
      () => term.replyClipboardWrite(r.id, "EIO"),
    );
  });
  const read = term.onClipboardRead((r) => {
    if (!supportsLocation(r.location)) {
      return term.replyClipboardReadError(r.id, "ENOSYS");
    }
    if (r.list) {
      void os.available().then(
        (mimes) => term.replyClipboardReadTypes(r.id, mimes),
        () => term.replyClipboardReadError(r.id, "EBUSY"),
      );
      return;
    }
    const q = ask(r.mimes);
    pendingReads.add(q.cancel);
    void (async () => {
      try {
        if (!(await q.allowed)) {
          return term.replyClipboardReadError(r.id, "EPERM");
        }
        const item = await os.readFirst(readableMimes(r.mimes));
        term.replyClipboardReadData(r.id, item ? [item] : []);
      } catch {
        term.replyClipboardReadError(r.id, "EBUSY");
      } finally {
        pendingReads.delete(q.cancel);
      }
    })();
  });
  return () => {
    write.dispose();
    read.dispose();
    pendingReads.forEach((cancel) => cancel());
  };
}

if (import.meta.vitest) {
  const { beforeAll, expect, it } = import.meta.vitest;
  const { readFileSync } = await import("node:fs");
  const { createRequire } = await import("node:module");
  const { createTerminal, init } = await import("coneko-term");

  // 本物の coneko-term（WASM）にエスケープシーケンスを流し、OS の口まで届くかを見る
  beforeAll(async () => {
    const entry = createRequire(import.meta.url).resolve("coneko-term");
    const wasm = new URL("wasm/coneko_term_wasm_bg.wasm", `file://${entry}`);
    await init(readFileSync(wasm));
  });

  const b64 = (s: string) => Buffer.from(s).toString("base64");

  /** プログラムが send を出したときの、OS に書いたもの・読み取りを聞いた種類・プログラムへの返事。中身は、OS のクリップボードの文字 */
  async function run(send: string, allow: boolean, clipboard = "secret") {
    const term = createTerminal();
    const replies: string[] = [];
    const writes: WritePlan[] = [];
    const asked: string[][] = [];
    term.onData((d) => replies.push(new TextDecoder().decode(d)));
    const dispose = connectClipboard(
      term,
      {
        write: async (plan) => void writes.push(plan),
        available: async () => ["text/plain"],
        readFirst: async (mimes) =>
          mimes.includes("text/plain")
            ? { mime: "text/plain", data: new TextEncoder().encode(clipboard) }
            : undefined,
      },
      (mimes) => {
        asked.push(mimes);
        return { allowed: Promise.resolve(allow), cancel: () => {} };
      },
    );
    await new Promise<void>((r) => term.write(send, r));
    await new Promise((r) => setTimeout(r, 5));
    dispose();
    term.dispose();
    return { writes, asked, replies };
  }

  it.each([
    {
      rule: "OSC 52 の書き込みは、テキストとして OS に書く（返事は無い）",
      send: `\x1b]52;c;${b64("選んだ文字")}\x07`,
      writes: [{ kind: "text", text: "選んだ文字" }],
    },
    {
      rule: "primary selection（p）への書き込みは、OS に書かない",
      send: `\x1b]52;p;${b64("x")}\x1b\\`,
    },
    {
      rule: "読み取りは、許すかを聞き、許されたら中身を返す",
      send: "\x1b]52;c;?\x07",
      allow: true,
      asked: [["text/plain"]],
      replies: [`\x1b]52;c;${b64("secret")}\x07`],
    },
    {
      rule: "読み取りを断ったら、中身の無い返事にする",
      send: "\x1b]52;c;?\x1b\\",
      asked: [["text/plain"]],
      replies: ["\x1b]52;c;\x1b\\"],
    },
    {
      rule: "primary selection の読み取りは、聞かずに中身の無い返事にする",
      send: "\x1b]52;p;?\x07",
      allow: true,
      replies: ["\x1b]52;p;\x07"],
    },
    {
      rule: "OSC 5522 の書き込みは、OS に書いて DONE と答える",
      send:
        `\x1b]5522;type=write:id=w\x1b\\` +
        `\x1b]5522;type=wdata:mime=${b64("text/plain")};${b64("abc")}\x1b\\` +
        `\x1b]5522;type=wdata\x1b\\`,
      writes: [{ kind: "text", text: "abc" }],
      replies: ["\x1b]5522;type=write:status=DONE:id=w\x1b\\"],
    },
  ])(
    "$rule",
    async ({ send, allow = false, writes = [], asked = [], replies = [] }) => {
      expect(await run(send, allow)).toStrictEqual({ writes, asked, replies });
    },
  );
}
