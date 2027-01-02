// Detached Window の画面が、プログラム（ターミナル）を描く部品に渡すもの（ProgramOutside。#609）。
//
// OS のクリップボード・ファイル転送・OS の通知の native 側の命令と、人に聞く Dialog は、Main Window の画面だけのもの
// （docs/design/detached-window.md）。この画面からは使わない：
// - 選んだ文字のコピーと、プログラムからのクリップボードへの書き込み（文字だけ）は、webview の Clipboard API で行う。
// - プログラムからのクリップボードの読み取り・ファイル転送は、聞かずに断る（聞く Dialog は Main Window にしか出せない）。
// - OS の通知は出さない。
// 貼り付け（Cmd+V など）は webview の貼り付けで、ターミナルの部品（coneko-term）が受けるので、ここには無い。
import type { ProgramOutside } from "../modules/apps/program_view.ts";

const no = (): Promise<never> =>
  Promise.reject(new Error("not available in a Detached Window"));
const denied = () => ({ allowed: Promise.resolve(false), cancel: () => {} });

/** Detached Window の画面の ProgramOutside のうち、いつも同じもの（failed は、知らせを出す画面が足す）。 */
export const detachedProgramOutside: Omit<ProgramOutside, "failed"> = {
  clipboard: {
    write: (plan) =>
      plan.kind === "text" ? navigator.clipboard.writeText(plan.text) : no(),
    available: async () => [],
    readFirst: async () => undefined,
  },
  askClipboardRead: denied,
  transfer: {
    dest: no,
    writeBegin: no,
    writeOpen: no,
    writeChunk: no,
    writeEnd: no,
    writeClose: no,
    readList: no,
    readApprove: no,
    readOpen: no,
    readNext: no,
    readClose: no,
  },
  askTransfer: denied,
  notify: no,
  copied: () => {},
  cellWidth: () => {},
};
