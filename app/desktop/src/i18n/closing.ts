// 閉じる前の確かめと、失うものの文。
import type { Entries } from "./entry.ts";

export const closing = {
  "closeCard.workspace": "Close the workspace?",
  "closeCard.tab": "Close the tab?",
  "closeCard.pane": "Close the pane?",
  "closeCard.running": "End the running programs?",
  "closeCard.unsaved": "Discard unsaved changes?",
  "closeCard.held": "Discard the {what}?",
  "closeCard.yes": "Close",
  "closeCard.yes.end": "End them and close",
  "closeCard.yes.discard": "Discard and close",
  "closeCard.text": {
    ja: "{name} の中のタブを全部閉じ、ターミナルも終わらせます。",
    en: "Closing {name} closes all its tabs and ends their terminals.",
  },
  "closeCard.running.unnamed": {
    ja: "このペインでプログラムが動いています。閉じると、プログラムも終わります。",
    en: "A program is running in this pane. Closing it ends the program.",
  },
  "closeCard.running.text": {
    ja: "{name} でプログラムが動いています。閉じると、プログラムも終わります。",
    en: "A program is running in {name}. Closing it ends the program.",
  },
  "closeCard.unsaved.text": {
    ja: "{name} のアプリに、保存していない変更があります。閉じると変更は消え、動いているプログラムも終わります。",
    en: "An app in {name} has unsaved changes. Closing it loses them, and ends any running programs.",
  },
  "closeCard.held.text": {
    ja: "{name} に、{what} があります。閉じると消えます。",
    en: "{name} has {what}. It is lost when you close.",
  },
  "closeLoss.running": {
    ja: "動いているプログラムも終わります",
    en: "This also ends the running programs",
  },
  "closeLoss.unsaved": {
    ja: "保存していない変更が消えます",
    en: "Unsaved changes will be lost",
  },
  "closeLoss.held": { ja: "{what} が消えます", en: "{what} will be lost" },
} as const satisfies Entries;
