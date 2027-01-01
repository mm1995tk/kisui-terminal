// 画像・動画・PDFの App の画面の文（日本語）。en.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
import type { en } from "./en.ts";

/** 画像・動画・PDFの App の文の表（日本語）。 */
export const ja: Record<keyof typeof en, string> = {
  "file.pdfUnsupported": "この環境の WebView は PDF を表示できません（{path}）",
  "file.imageUnsupported": "この画像は表示できません（形式に対応していません）",
  "file.kind.video": "動画",
  "file.kind.image": "画像",
  "file.kind.pdf": "PDF",
  "file.kind.text": "文字",
  "file.kind.other": "ファイル",
  "file.closePane": "{what}のペインを閉じる",
  "file.loading": "{what}を取っています… {percent}%",
  "file.tooLarge": "{what}が大きすぎて開けません（{size}。上限は {max}）",
  "file.fetchFailed": "{what}を取れませんでした：{reason}",
  "file.wrongType":
    "{what}を開けません：このペインが扱う形式のファイルではありません（{path}）",
  "video.closePane": "動画のペインを閉じる",
  "video.unsupported": "この動画は再生できません（形式に対応していません）",
  "video.loading": "動画を取っています… {percent}%",
};
