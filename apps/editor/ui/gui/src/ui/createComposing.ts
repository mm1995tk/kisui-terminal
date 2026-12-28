import { createSignal, type Accessor } from "solid-js";

import type { Typed } from "../features/fieldParts.ts";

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
