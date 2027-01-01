// DB の App の文のうち、日本語の画面でも英語のままにする操作の名前のキー。何が操作の名前かと、キーの名前で決まるものは、
// desktop/src/i18n/operationNames.ts にある。
import type { en } from "./en.ts";

export const OPERATION_NAME_KEYS: readonly (keyof typeof en)[] = [
  "db.tree.reload",
  "db.picker.title",
  "dbConn.title.add",
  "dbConn.title.edit",
  "dbConn.save",
  "db.unrun.name",
  "db.view.run",
  "db.view.cancel",
  "db.view.prevPage",
  "db.view.nextPage",
  "db.view.data",
  "db.view.structure",
  "db.complete.kind.table",
  "db.complete.kind.column",
  "db.complete.kind.keyword",
  "db.password.label",
  "db.password.ok",
  "db.propose.title",
  "db.propose.yes",
  "db.elevate.title",
  "db.elevate.do",
  "db.export.title",
  "db.export.clipboard",
  "db.export.file",
  "db.history.title",
  "db.history.use",
];
