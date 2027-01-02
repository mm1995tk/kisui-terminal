// App（shijimi-editor）が、貼り付けるために、この PC のクリップボードの文字を頼んだときの答え。
//
// App の処理は、Pane のマシンで動く。この PC で動く App には、聞かずに渡す：この PC のプログラムは、もともと自分でクリップボードを
// 読める。リモートの Machine の App には渡さない：頼みが人の押したキーによるものかを、Window は確かめられず、そのマシンの
// プログラムが、この PC でコピーしたもの（パスワードなど）を読めてしまう。どのマシンの App かは、App の言うことではなく、Window が
// つないだ相手（target）で決める。
import { T } from "../../i18n/index.ts";
import { IS_MAC } from "../commands/gui_keys.ts";
import { LOCAL } from "../sessions/native.ts";
import { READ_TEXT } from "./clipboard.ts";
import type { ClipboardOs } from "./clipboard_bridge.ts";

/**
 * 断るときの案内に書く、代わりに押すキー。エディタの状態行は、収まらない文の後ろを切るので、案内はこのキーから始める。
 */
const PASTE_KEY = IS_MAC ? "Cmd+V" : "Ctrl+Shift+V";

/** マシン target の App に渡す、クリップボードの文字（文字が無ければ空）。渡さないなら、人に見せる理由を持って失敗する。 */
export async function readForApp(
  os: Pick<ClipboardOs, "readFirst">,
  target: string,
): Promise<string> {
  if (target !== LOCAL)
    throw new Error(T("clipboardApp.err.remote", { key: PASTE_KEY }));
  const item = await os.readFirst([READ_TEXT]);
  return item ? new TextDecoder().decode(item.data) : "";
}

/**
 * App のコピーと貼り付け。コピーのすぐ後に貼り付けても、いまコピーした文字になるように、OS に書き終えてから読む。
 */
export function createAppClipboard(
  os: Pick<ClipboardOs, "readFirst" | "write">,
): {
  copy(text: string): void;
  read(target: string): Promise<string>;
} {
  let written = Promise.resolve();
  return {
    copy(text) {
      written = os.write({ kind: "text", text }).catch(() => {});
    },
    async read(target) {
      await written;
      return readForApp(os, target);
    },
  };
}

/** Detached Window の画面の答え。クリップボードを読む native 側の命令は Main Window の画面だけのものなので、いつも断る。 */
export const refuseClipboard = (): Promise<string> =>
  Promise.reject(new Error(T("clipboardApp.err.detached", { key: PASTE_KEY })));

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
