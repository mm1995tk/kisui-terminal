import { createSignal, type Accessor } from "solid-js";

/** かな漢字変換の様子：変換している、確定した字を shj に送った、終わった（字を入れずにやめたときも）。 */
export type Compose = "on" | "sent" | "off";

/**
 * 打ちかけの字を出しているか。打ちかけの字は入力欄に重ねて出すので、その間は、空の入力欄の薄い文言を出さない。
 * 確定した字を送っても、shj から返事（came）が来るまでは、欄はまだ空なので、出しているものとする。
 */
export function createComposing(): {
  composing: Accessor<boolean>;
  setCompose(at: Compose): void;
  came(): void;
} {
  const [at, setCompose] = createSignal<Compose>("off");
  return {
    composing: () => at() !== "off",
    setCompose: (to) => setCompose(to),
    came: () => {
      if (at() === "sent") setCompose("off");
    },
  };
}
