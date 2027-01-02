// ボタン・基本のキーの案内・確かめる問いの文。
import type { Entries } from "./entry.ts";

export const button = {
  "basic.select": "select",
  "basic.decide": "confirm",
  "basic.help": "key list",
  "basic.cancel": "cancel",
  "basic.close": "close",
  "button.close": "Close",
  "button.hideFloat": "Hide",
  "button.disconnect": "Disconnect",
  "button.reconnect": "Reconnect",
  "confirm.no": "Cancel",
  "confirm.deny": "Do not allow",
  "confirm.close": { ja: "閉じますか？", en: "Close?" },
  "confirm.closeLabel": {
    ja: "{name} を閉じますか。y：閉じる、n：やめる",
    en: "Close {name}? y: close, n: keep",
  },
  "confirm.delete": { ja: "消しますか？", en: "Delete?" },
  "confirm.deleteLabel": {
    ja: "{name} を消しますか。y：消す、n：やめる",
    en: "Delete {name}? y: delete, n: keep",
  },
  "confirm.remove": { ja: "外しますか？", en: "Remove?" },
  "confirm.removeLabel": {
    ja: "{name} を一覧から外しますか。y：外す、n：やめる",
    en: "Remove {name} from the list? y: remove, n: keep",
  },
  "confirm.keys.close": "close",
  "confirm.keys.delete": "delete",
  "confirm.keys.remove": "remove",
  "confirm.keys.no": "keep",
  "confirm.foot.asking": { ja: "確認中", en: "Asking" },
  "button.cancel": "Cancel",
  "button.restartApp": "Restart",
} as const satisfies Entries;
