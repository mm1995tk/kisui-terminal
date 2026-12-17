// 今のターミナルのタブが、マシンの側で閉じられた（シェルが終わった：exit・Ctrl+D、`kisui tab close` など）あとに、
// 閉じたあとに出るタブへキーを向け直すかを決める。
// GUI の操作（サイドバーの ✕・コマンド tab.close）で閉じたときは、閉じる手順の本体が向け直す
// （features/workspaces/tabs/controller.ts の closeTermTabNow）。マシンの側で閉じたときは、一覧の知らせで記録から外れるだけで、
// 消えたターミナルの欄が持っていたキーが body に落ちたままになる。
import type { WorkspaceFocus } from "../../features/workspaces/rows.ts";

/** 今のキーの行き先。body（誰も持っていない）・main（右の欄。消えるターミナルの欄も含む）・それ以外（Dialog・サイドバーなど）。 */
export type KeyPlace = "body" | "main" | "other";

/**
 * GUI のフォーカス（今のターミナルのタブ）が prev から next に変わったときに、キーを向け直すか。
 * 向け直すのは、prev のタブがマシンにもう無く（閉じられた）、キーが消えた欄か body にあるときだけ。
 * prev がまだあれば、ユーザーが移った（移る操作が向ける）。キーがほか（Dialog・ファイルツリー）にあれば、横取りしない。
 */
export function refocusAfterGone(
  prev: WorkspaceFocus | null | undefined,
  next: WorkspaceFocus | null,
  stillThere: (f: WorkspaceFocus) => boolean,
  key: KeyPlace,
): boolean {
  if (!prev) return false;
  if (next && next.target === prev.target && next.id === prev.id) return false;
  if (stillThere(prev)) return false;
  return key !== "other";
}
