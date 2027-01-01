// エディタの App の画面の文（English）。ja.ts とキーをそろえる（tools/checks/window/sentences.test.ts が見張る）。
/** エディタの App の文の表（英語）。 */
export const en = {
  "treeMenu.copyName": "Copy the name",
  "treeMenu.copyRel": "Copy the relative path",
  "treeMenu.copyAbs": "Copy the absolute path",
  "treeMenu.newFile": "New file",
  "treeMenu.newDir": "New folder",
  "treeMenu.rename": "Rename",
  "treeMenu.delete": "Delete",
  "treeMenu.cd": "cd here in the terminal",
  "editor.label": "Editor",
  "editor.popup": "Editor popup",
  "editor.version":
    "The editor on this machine is a different version from this app. Update kisui on the machine, then close this pane and open the file again.",
  "field.failed": "The editor of this field stopped.",
  "field.keys.insert": "insert",
  "field.keys.select": "select",
  "field.keys.menu": "menu",
  "field.keys.normal": "normal",
  "field.keys.accept": "select",
  "field.keys.close": "close",
  "editor.reconnecting": "Reconnecting…",
} as const satisfies Record<string, string>;
