import type { JSX } from "solid-js";

import { IS_MAC } from "#gui/features/commands/guiKeys.ts";
import { T } from "#gui/i18n/index.ts";
import { useEditorUi } from "./context.ts";
import type { Compose } from "./createComposing.ts";
import { Typing } from "./typing.ts";

/** 打ったものを受ける、隠れた入力欄。 */
export function TypingField(props: {
  ref: (typing: Typing) => void;
  onCompose: (at: Compose, text: string) => void;
}): JSX.Element {
  const { send } = useEditorUi();
  let el!: HTMLTextAreaElement;
  const field = (
    <textarea
      class="ed-typing"
      data-keys-only=""
      ref={el}
      aria-label={T("editor.label")}
      rows="1"
      autocomplete="off"
      autocapitalize="off"
      spellcheck={false}
      {...{ autocorrect: "off" }}
      onFocus={() => send({ t: "focus", on: true })}
      onBlur={() => send({ t: "focus", on: false })}
    />
  );
  props.ref(new Typing(el, IS_MAC, send, props.onCompose));
  return field;
}
