// エディタの App の画面の文（日本語）。en.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
import type { en } from "./en.ts";

/** エディタの App の文の表（日本語）。 */
export const ja: Record<keyof typeof en, string> = {
  "treeMenu.copyName": "Copy the name",
  "treeMenu.copyRel": "Copy the relative path",
  "treeMenu.copyAbs": "Copy the absolute path",
  "treeMenu.newFile": "New file",
  "treeMenu.newDir": "New folder",
  "treeMenu.rename": "Rename",
  "treeMenu.delete": "Delete",
  "treeMenu.cd": "cd here in the terminal",
  "editor.label": "エディタ",
  "editor.popup": "エディタのポップアップ",
  "editor.version":
    "このマシンのエディタの版が、このアプリと違います。マシンの kisui を更新してから、このペインを閉じて開き直してください。",
  "field.failed": "この欄のエディタが止まりました。",
  "field.keys.insert": "insert",
  "field.keys.select": "select",
  "field.keys.menu": "menu",
  "field.keys.normal": "normal",
  "field.keys.accept": "select",
  "field.keys.close": "close",
  "editor.reconnecting": "再接続中…",
};
