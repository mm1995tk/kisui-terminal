// 画像・動画・PDFの App の画面の文（English）。ja.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
/** 画像・動画・PDFの App の文の表（英語）。 */
export const en = {
  "file.pdfUnsupported": "This environment's WebView cannot show PDFs ({path})",
  "file.imageUnsupported":
    "This image cannot be shown (the format is not supported)",
  "file.kind.video": "video",
  "file.kind.image": "image",
  "file.kind.pdf": "PDF",
  "file.kind.text": "text",
  "file.kind.other": "file",
  "file.closePane": "Close the {what} pane",
  "file.loading": "Fetching the {what}… {percent}%",
  "file.tooLarge":
    "The {what} is too large to open ({size}; the limit is {max})",
  "file.fetchFailed": "Could not fetch the {what}: {reason}",
  "file.wrongType":
    "Cannot open the {what}: the file is not of a type this pane shows ({path})",
  "video.closePane": "Close the video pane",
  "video.unsupported":
    "This video cannot be played (the format is not supported)",
  "video.loading": "Fetching the video… {percent}%",
} as const satisfies Record<string, string>;
