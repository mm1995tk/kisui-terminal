// マイクの文。
import type { Entries } from "./entry.ts";

export const mic = {
  "mic.label": "Microphone",
  "mic.title": "Use the microphone?",
  "mic.ask": {
    ja: "マシン {machine} のタブ「{tab}」で動いているプログラム{program}が、このコンピュータのマイクで録音しようとしています。",
    en: 'A program{program} in the tab "{tab}" of the machine {machine} wants to record with the microphone of this computer.',
  },
  "mic.program": { ja: "（{name}）", en: " ({name})" },
  "mic.send": {
    ja: "許すと、録音している間だけマイクの音を {machine} に送ります。録っている間は、タブに MIC の印が出ます。",
    en: "If you allow it, the sound of the microphone goes to {machine} only while it records. While it records, the tab shows MIC.",
  },
  "mic.alwaysNote": {
    ja: "「Always allow on {machine}」を選ぶと、次からは {machine} では聞きません。Machine Dialog で取り消せます。",
    en: 'With "Always allow on {machine}", you are not asked again on {machine}. Undo it in the Machine Dialog.',
  },
  "mic.once": "Allow once",
  "mic.always": "Always allow on {machine}",
  "mic.err.unavailable": {
    ja: "この Window はマイクで録れません",
    en: "this window cannot record from a microphone",
  },
  "mic.err.declined": {
    ja: "ユーザーがマイクを許しませんでした",
    en: "the user did not allow the microphone",
  },
  "mic.err.open": {
    ja: "マイクを開けませんでした: {reason}",
    en: "the microphone could not be opened: {reason}",
  },
} as const satisfies Entries;
