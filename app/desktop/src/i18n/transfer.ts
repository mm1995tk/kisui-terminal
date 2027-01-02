// ファイルの転送の文。
import type { Entries } from "./entry.ts";

export const transfer = {
  "transfer.kind.regular": { ja: "ファイル", en: "file" },
  "transfer.kind.directory": { ja: "ディレクトリ", en: "directory" },
  "transfer.kind.symlink": { ja: "リンク", en: "link" },
  "transfer.label": { ja: "ファイルの転送", en: "File transfer" },
  "transfer.write.title": "Receive files?",
  "transfer.write.direction": {
    ja: "向き：ターミナルのプログラム → 手元（手元に書く）",
    en: "Direction: a program in the terminal → this machine (written here)",
  },
  "transfer.write.ask": {
    ja: "ターミナルの中のプログラムが、手元の次のディレクトリにファイルを書こうとしています。ssh 先のプログラムでも同じ頼みができます。心当たりがなければ許さないでください。",
    en: "A program in the terminal is trying to write files to the following directory on this machine. A program on an ssh host can make the same request. If you do not recognize it, do not allow it.",
  },
  "transfer.write.destination": {
    ja: "書き込み先：{path}",
    en: "Destination: {path}",
  },
  "transfer.write.note": {
    ja: "どのファイルが来るかは、許したあとに分かります。ここより外には書きません。同じ名前のファイルは上書きせず、リンクも作りません。",
    en: "Which files arrive is known only after you allow it. Nothing is written outside this directory. A file with the same name is not overwritten, and no links are created.",
  },
  "transfer.read.title": "Send files from this machine?",
  "transfer.read.direction": {
    ja: "向き：手元 → ターミナルのプログラム（手元から読む）",
    en: "Direction: this machine → a program in the terminal (read from here)",
  },
  "transfer.read.ask": {
    ja: "ターミナルの中のプログラムが、手元の次のファイルを読もうとしています。ssh 先のプログラムでも同じ頼みができます。心当たりがなければ許さないでください。",
    en: "A program in the terminal is trying to read the following files on this machine. A program on an ssh host can make the same request. If you do not recognize it, do not allow it.",
  },
  "transfer.read.item": { ja: "{path}（{kind}）", en: "{path} ({kind})" },
  "transfer.read.itemSize": {
    ja: "{path}（{kind}、{size}）",
    en: "{path} ({kind}, {size})",
  },
  "transfer.read.list": { ja: "送るファイルの一覧", en: "Files to send" },
  "transfer.read.total": {
    ja: "ファイル {files} 件、合計 {size}",
    en: "{files} files, {size} in total",
  },
  "transfer.allow": "Allow",
} as const satisfies Entries;
