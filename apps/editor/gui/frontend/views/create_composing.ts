import { createSignal, type Accessor } from "solid-js";

import type { Typed } from "../features/field-parts.ts";

/** かな漢字変換の様子：変換している、確定した字を shj に送った、終わった（字を入れずにやめたときも）。 */
export type Compose = "on" | "sent" | "off";

/**
 * 打ちかけの字。変換していなければ undefined。確定した字を送っても、shj から返事（came）が来るまでは、欄にはまだ入っていないので、
 * あるものとする。
 */
export function createComposing(): {
  typed: Accessor<Typed | undefined>;
  setCompose(at: Compose, text: string): void;
  came(): void;
} {
  const [typed, setTyped] = createSignal<Typed>();
  return {
    typed,
    setCompose: (at, text) =>
      setTyped(at === "off" ? undefined : { text, sent: at === "sent" }),
    came: () => {
      if (typed()?.sent) setTyped(undefined);
    },
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("確定した字を送っても、shj の返事が来るまでは、打ちかけの字があるものとする", () => {
    const { typed, setCompose, came } = createComposing();
    expect(typed()).toBeUndefined();
    setCompose("on", "せかい");
    came();
    expect(typed(), "変換の途中に来た返事では終わらない").toStrictEqual({
      text: "せかい",
      sent: false,
    });
    setCompose("sent", "世界");
    expect(typed()).toStrictEqual({ text: "世界", sent: true });
    came();
    expect(typed()).toBeUndefined();
    setCompose("on", "せ");
    setCompose("off", "");
    expect(typed(), "字を入れずにやめた").toBeUndefined();
  });
}
