// Pane の上の端の帯に出す、その Pane のマシン（名前と色）。どのマシンにつながっているかを、打つ前に見分けるためのもの。
// 画面にも Tauri にも触らない。
import type { Sessions } from "./controller.ts";
import { LOCAL } from "./native.ts";

/** 帯に出すマシン。 */
export interface PaneMachine {
  /** マシンの名前 */
  label: string;
  /** マシンの色（colors.ts） */
  color: string;
}

/** マシン target を帯に出す形。マシンが「ローカル」だけなら、見分ける相手がいないので undefined（出さない）。 */
export function paneMachine(
  sessions: Pick<Sessions, "targets" | "labelOf" | "colors">,
  target: string,
): PaneMachine | undefined {
  if (target === LOCAL && sessions.targets().every((t) => t === LOCAL))
    return undefined;
  return {
    label: sessions.labelOf(target),
    color: sessions.colors()[target] ?? "",
  };
}
