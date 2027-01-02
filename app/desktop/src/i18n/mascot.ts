// キャラクターの文。
import type { Entries } from "./entry.ts";

export const mascot = {
  "mascot.unusable": {
    ja: "{name} は使えません。{error}",
    en: "{name} cannot be used. {error}",
  },
  "mascot.label": { ja: "キャラクター", en: "Character" },
  "mascot.title": "Choose a character",
  "mascot.loading": { ja: "読んでいます", en: "Loading" },
  "mascot.none": {
    ja: "キャラクターがありません。{root} の中に、キャラクターごとのフォルダ（mascot.toml と画像）を置いてください。",
    en: "There are no characters. Put a folder for each character (mascot.toml and images) in {root}.",
  },
  "mascot.listLabel": { ja: "キャラクターの一覧", en: "Characters" },
  "mascot.current": { ja: "（使用中）", en: "(in use)" },
  "mascot.rowUnusable": { ja: "使えません", en: "Cannot be used" },
  "mascot.foot.mascot": { ja: "キャラクター", en: "Mascot" },
  "mascot.err.noneTitle": {
    ja: "キャラクターを選んでいません",
    en: "No character is chosen",
  },
  "mascot.err.noneText": {
    ja: "リーダーの c → s で、使うキャラクターを選んでください。",
    en: "Choose the character to use with c → s in the leader.",
  },
  "mascot.err.reload": {
    ja: "キャラクターを読み直せません",
    en: "Could not reload the character",
  },
  "mascot.err.choose": {
    ja: "キャラクターを選べません",
    en: "Could not choose the character",
  },
  "mascot.err.image": {
    ja: "画像を読み込めませんでした",
    en: "Could not load the image",
  },
} as const satisfies Entries;
