// 画像・動画・PDFの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const media = {
  "file.pdfUnsupported": {
    ja: "この環境の WebView は PDF を表示できません（{path}）",
    en: "This environment's WebView cannot show PDFs ({path})",
  },
  "file.imageUnsupported": {
    ja: "この画像は表示できません（形式に対応していません）",
    en: "This image cannot be shown (the format is not supported)",
  },
  "file.kind.video": { ja: "動画", en: "video" },
  "file.kind.image": { ja: "画像", en: "image" },
  "file.kind.pdf": "PDF",
  "file.kind.text": { ja: "文字", en: "text" },
  "file.kind.other": { ja: "ファイル", en: "file" },
  "file.closePane": {
    ja: "{what}のペインを閉じる",
    en: "Close the {what} pane",
  },
  "file.loading": {
    ja: "{what}を取っています… {percent}%",
    en: "Fetching the {what}… {percent}%",
  },
  "file.tooLarge": {
    ja: "{what}が大きすぎて開けません（{size}。上限は {max}）",
    en: "The {what} is too large to open ({size}; the limit is {max})",
  },
  "file.fetchFailed": {
    ja: "{what}を取れませんでした：{reason}",
    en: "Could not fetch the {what}: {reason}",
  },
  "file.wrongType": {
    ja: "{what}を開けません：このペインが扱う形式のファイルではありません（{path}）",
    en: "Cannot open the {what}: the file is not of a type this pane shows ({path})",
  },
  "video.closePane": { ja: "動画のペインを閉じる", en: "Close the video pane" },
  "video.unsupported": {
    ja: "この動画は再生できません（形式に対応していません）",
    en: "This video cannot be played (the format is not supported)",
  },
  "video.loading": {
    ja: "動画を取っています… {percent}%",
    en: "Fetching the video… {percent}%",
  },
} as const satisfies Entries;
