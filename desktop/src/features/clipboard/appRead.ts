// App（shijimi-editor）が、貼り付けるために、この PC のクリップボードの文字を頼んだときの答え。
//
// App の処理は、Pane のマシンで動く。この PC で動く App には、聞かずに渡す：この PC のプログラムは、もともと自分でクリップボードを
// 読める。リモートの Machine の App には渡さない：頼みが人の押したキーによるものかを、Window は確かめられず、そのマシンの
// プログラムが、この PC でコピーしたもの（パスワードなど）を読めてしまう。どのマシンの App かは、App の言うことではなく、Window が
// つないだ相手（target）で決める。
import { T } from "../../i18n/index.ts";
import { IS_MAC } from "../commands/guiKeys.ts";
import { LOCAL } from "../sessions/native.ts";
import { READ_TEXT } from "./clipboard.ts";
import type { ClipboardOs } from "./clipboardBridge.ts";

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
