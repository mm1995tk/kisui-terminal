// ツリーの右クリックのメニュー（項目の出し分け）と、パスの組み立て。
// DOM を使わないので node --test で確かめられる。

import { T } from "../../i18n/index.ts";
import type { TreeRow } from "./model.ts";

/** メニューの項目。 */
export type TreeMenuAction =
  | "copy-name"
  | "copy-relative"
  | "copy-absolute"
  | "new-file"
  | "new-dir"
  | "rename"
  | "delete"
  | "cd";

/** 項目の文言。 */
export const treeMenuLabel = (a: TreeMenuAction): string => T(LABELS[a]);
const LABELS = {
  "copy-name": "treeMenu.copyName",
  "copy-relative": "treeMenu.copyRel",
  "copy-absolute": "treeMenu.copyAbs",
  "new-file": "treeMenu.newFile",
  "new-dir": "treeMenu.newDir",
  rename: "treeMenu.rename",
  delete: "treeMenu.delete",
  cd: "treeMenu.cd",
} as const;

/** 行に出す項目（上から順）。ファイルはパスのコピーと名前の変更・削除、フォルダは新規作成と cd も。 */
export function menuItems(row: Pick<TreeRow, "dir">): TreeMenuAction[] {
  const common: TreeMenuAction[] = [
    "copy-name",
    "copy-relative",
    "copy-absolute",
  ];
  return row.dir
    ? [...common, "new-file", "new-dir", "rename", "delete", "cd"]
    : [...common, "rename", "delete"];
}

/**
 * メニューを閉じたあと、開く前にフォーカスがあった行へフォーカスを戻すか。戻すのは、その行がまだ画面にあり、
 * ツリーの行で、フォーカスがどこにも無い（body）ときだけ。項目の動きで Dialog が出た（フォーカスが Dialog へ移った）ときと、
 * メニューの外を押してほかの所にフォーカスが移ったときは戻さない。
 */
export function shouldRestoreFocus(
  opener: { isConnected: boolean; matches: (s: string) => boolean } | null,
  active: unknown,
  body: unknown,
): boolean {
  return (
    !!opener &&
    opener.isConnected &&
    opener.matches(".tree-row") &&
    (active === body || active === null)
  );
}

/** ルートのフォルダ（絶対パス）と、ルートからの相対パスをつなぐ。 */
export function absolutePath(root: string, rel: string): string {
  if (rel === "") return root;
  return `${root.endsWith("/") ? root : `${root}/`}${rel}`;
}

/** 相対パスの親（ルート直下なら ""）。 */
export function parentPath(rel: string): string {
  const i = rel.lastIndexOf("/");
  return i < 0 ? "" : rel.slice(0, i);
}

/** rel の上のフォルダを、外側から順に並べる（"a/b/c.txt" なら ["a", "a/b"]）。 */
export function ancestorDirs(rel: string): string[] {
  const dirs: string[] = [];
  for (let dir = parentPath(rel); dir !== ""; dir = parentPath(dir))
    dirs.unshift(dir);
  return dirs;
}

/** 新しいものの名前を入れる欄の初期値：フォルダの中を指す "dir/"（ルートなら ""）。 */
export function newEntryDefault(dir: string): string {
  return dir === "" ? "" : `${dir}/`;
}

/**
 * 新しいファイル・フォルダの入力を、ルートからの相対パスにする。名前が無いとき（空、ファイルで "/" 終わり）は null。
 * 先頭の "./" と前後の空白は落とす。フォルダは末尾の "/" も落とす（TUI の A と同じく "src/new/" でも作る）。
 */
export function newEntryPath(
  input: string,
  kind: "file" | "dir",
): string | null {
  let v = input.trim().replace(/^(\.\/)+/, "");
  if (kind === "dir") v = v.replace(/\/+$/, "");
  if (v === "" || v.endsWith("/")) return null;
  return v;
}

/** 名前の変更の入力を、新しい相対パスにする。空・変わっていないときは null。 */
export function renamedPath(old: string, input: string): string | null {
  const v = input.trim().replace(/^(\.\/)+/, "");
  if (v === "" || v === old || v.endsWith("/")) return null;
  return v;
}
