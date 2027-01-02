// エディタの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const editor = {
  "treeMenu.copyName": "Copy the name",
  "treeMenu.copyRel": "Copy the relative path",
  "treeMenu.copyAbs": "Copy the absolute path",
  "treeMenu.newFile": "New file",
  "treeMenu.newDir": "New folder",
  "treeMenu.rename": "Rename",
  "treeMenu.delete": "Delete",
  "treeMenu.cd": "cd here in the terminal",
  "editor.label": { ja: "エディタ", en: "Editor" },
  "editor.popup": { ja: "エディタのポップアップ", en: "Editor popup" },
  "editor.version": {
    ja: "このマシンのエディタの版が、このアプリと違います。マシンの kisui を更新してから、このペインを閉じて開き直してください。",
    en: "The editor on this machine is a different version from this app. Update kisui on the machine, then close this pane and open the file again.",
  },
  "field.failed": {
    ja: "この欄のエディタが止まりました。",
    en: "The editor of this field stopped.",
  },
  "field.keys.insert": "insert",
  "field.keys.select": "select",
  "field.keys.menu": "menu",
  "field.keys.normal": "normal",
  "field.keys.accept": "select",
  "field.keys.close": "close",
  "editor.reconnecting": { ja: "再接続中…", en: "Reconnecting…" },
} as const satisfies Entries;
