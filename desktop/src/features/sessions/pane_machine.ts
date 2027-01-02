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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const sessions = (targets: string[]) => ({
    targets: () => targets,
    labelOf: (t: string) => (t === LOCAL ? "ローカル" : `${t} の名前`),
    colors: () => Object.fromEntries(targets.map((t, i) => [t, `#00000${i}`])),
  });

  describe("Pane の上の端の帯に出すマシン", () => {
    it("マシンが「ローカル」だけなら、出さない", () => {
      expect(paneMachine(sessions([LOCAL]), LOCAL)).toBeUndefined();
    });

    it("ほかのマシンがあれば、「ローカル」にも、名前と色を出す", () => {
      const s = sessions([LOCAL, "dev"]);
      expect(paneMachine(s, LOCAL)).toStrictEqual({
        label: "ローカル",
        color: "#000000",
      });
      expect(paneMachine(s, "dev")).toStrictEqual({
        label: "dev の名前",
        color: "#000001",
      });
    });

    it("一覧から外したマシンの Pane は、色が無くても名前を出す", () => {
      expect(paneMachine(sessions([LOCAL]), "old")).toStrictEqual({
        label: "old の名前",
        color: "",
      });
    });
  });
}
