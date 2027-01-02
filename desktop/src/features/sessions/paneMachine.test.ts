import { describe, expect, it } from "vitest";

import { paneMachine } from "./paneMachine.ts";
import { LOCAL } from "./native.ts";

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
