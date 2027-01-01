import type { JSX } from "solid-js";

import { IS_MAC } from "#desktop/features/commands/guiKeys.ts";
import { useEditorUi } from "./context.ts";
import type { Compose } from "./createComposing.ts";
import { Typing } from "./typing.ts";

/** 打ったものを受ける、隠れた入力欄。 */
export function TypingField(props: {
  label: string;
  ref: (typing: Typing) => void;
  /** 打ったキーを受け始めた（on）か、受けなくなった */
  onFocus: (on: boolean) => void;
  onCompose: (at: Compose, text: string) => void;
}): JSX.Element {
  const { send } = useEditorUi();
  let el!: HTMLTextAreaElement;
  const focused = (on: boolean) => {
    props.onFocus(on);
    send({ t: "focus", on });
  };
  const field = (
    <textarea
      class="ed-typing"
      data-keys-only=""
      data-edit-keys=""
      ref={el}
      aria-label={props.label}
      rows="1"
      autocomplete="off"
      autocapitalize="off"
      spellcheck={false}
      {...{ autocorrect: "off" }}
      onFocus={() => focused(true)}
      onBlur={() => focused(false)}
    />
  );
  props.ref(new Typing(el, IS_MAC, send, props.onCompose));
  return field;
}
