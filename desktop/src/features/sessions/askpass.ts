// ssh の質問の Dialog（views/main-window/dialogs/sessions/AskpassDialog.tsx）に出す、質問を出した接続の行き先のマシン。
// 質問の文（prompt）は、つなぎ先のサーバーが決められる。別のマシンの質問と取り違えないよう、Dialog は
// どのマシンへの接続の質問かを、質問の文とは別の所に出す。その中身（名前・ssh の行き先・色）をここで決める。
// 行き先は、native 側が ssh を起こすときに決めた値（AskpassRequest の target）で、つなぎ先のサーバーは変えられない。

import { labelOf, type Machine } from "./machines.ts";
import { LOCAL } from "./native.ts";

/** ssh の質問の Dialog に出すマシン。 */
export interface AskpassMachine {
  /** サイドバーに出る名前（付けた名前。付けていなければ ssh の行き先） */
  label: string;
  /** ssh の行き先。名前を付けたマシンのときだけ（名前と並べて出す。label と同じになるときは無い） */
  target?: string;
  /** マシンの色（サイドバーと同じ）。サイドバーにまだ無いマシン（足すためにつないでいる最中）には無い */
  color?: string;
}

/**
 * 行き先 target のマシンの、Dialog に出す中身。machines は Dialog のマシンの一覧、colors はマシンごとの色（colors.ts）。
 * 一覧に無い行き先（足すためにつないでいる最中のマシン）は、行き先をそのまま名前にする。
 */
export function askpassMachine(
  machines: Machine[],
  colors: Record<string, string>,
  target: string,
): AskpassMachine {
  const label = labelOf(machines, target);
  const color = colors[target];
  return {
    label,
    ...(target !== LOCAL && label !== target ? { target } : {}),
    ...(color !== undefined ? { color } : {}),
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const machines: Machine[] = [
    { target: "user@web1.example", name: "本番" },
    { target: "build" },
  ];
  const colors = { "user@web1.example": "#8fb4ff", build: "#e5b567" };

  describe("ssh の質問の Dialog に出すマシン（askpass.ts）", () => {
    it("名前を付けたマシンは、サイドバーに出る名前と ssh の行き先の両方を出す", () => {
      expect(
        askpassMachine(machines, colors, "user@web1.example"),
      ).toStrictEqual({
        label: "本番",
        target: "user@web1.example",
        color: "#8fb4ff",
      });
    });

    it("名前を付けていないマシンは、ssh の行き先を名前として 1 回だけ出す", () => {
      expect(askpassMachine(machines, colors, "build")).toStrictEqual({
        label: "build",
        color: "#e5b567",
      });
    });

    it("一覧に無い行き先（足すためにつないでいる最中のマシン）は、行き先を名前にし、色は付けない", () => {
      expect(askpassMachine(machines, colors, "new-host")).toStrictEqual({
        label: "new-host",
      });
    });

    it("質問ごとに、その質問の行き先のマシンを出す（ほかのマシンの名前にならない）", () => {
      expect(askpassMachine(machines, colors, "build").label).toBe("build");
      expect(askpassMachine(machines, colors, "user@web1.example").label).toBe(
        "本番",
      );
    });
  });
}
