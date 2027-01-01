// ファイルツリーの項目のメニュー（右クリック）に出すもの。
import type { NodeAct, TreeNode } from "../../schema/wire.ts";

/** 項目に出すもの（上から順）。ファイルにはパスのコピーと名前の変更・削除、フォルダには中に作るものと cd も。 */
export function nodeMenu(node: TreeNode): NodeAct[] {
  const copy: NodeAct[] = ["copyName", "copyRel", "copyAbs"];
  return node.fold
    ? [...copy, "newFile", "newDir", "rename", "delete", "cd"]
    : [...copy, "rename", "delete"];
}
