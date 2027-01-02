import { createEffect, onCleanup, type JSX } from "solid-js";

import { fieldParts } from "../features/field-parts.ts";
import type { Field } from "../../schema/wire.ts";
import { inCols } from "./cell_size.ts";
import { useEditorUi } from "./context.ts";
import type { CaretField } from "./create_caret.ts";
import { IS_MAC } from "#desktop/features/commands/gui_keys.ts";
import type { Compose } from "./create_composing.ts";
import { Typing } from "./typing.ts";

/**
 * 入力欄。描くだけで、文字は shj に送り、届いた文章とカーソルを出す（打つ所は、隠れた入力欄（TypingField））。
 *
 * かな漢字変換の打ちかけの字は、打つ所が、この欄に重ねて見せる。ここにも同じ字を、見えないように入れて、場所を空ける。後ろの字は
 * 右へずれ、長ければ欄がスクロールするか折り返す。確定したら、shj が欄に入れて返すまで、ここの字を見せる。
 */
export function FieldView(props: { field: Field }): JSX.Element {
  const ui = useEditorUi();
  let box!: HTMLDivElement;
  let caret!: HTMLSpanElement;
  let before!: HTMLSpanElement;
  let typed!: HTMLSpanElement;
  let after!: HTMLSpanElement;

  /** この欄に打ちかけている字 */
  const typing = () => (props.field.focused ? ui.typed() : undefined);
  const parts = () => fieldParts(props.field, !!typing());
  /** 字を桁にそろえて描くか。shj が桁で折り返す、2 行以上の欄だけ */
  const grid = () => props.field.rows > 1;
  const spot: CaretField = {
    get grid() {
      return grid();
    },
    get box() {
      return box;
    },
    start: () => (typed.hasChildNodes() ? typed : caret),
  };

  createEffect(() => {
    const p = parts();
    const put = (el: HTMLElement, s: string) => {
      el.replaceChildren();
      s.split("\n").forEach((line, i) => {
        if (i > 0) el.append("\n");
        // 1 行の欄は、打つ所と同じく、字を続けて並べる。1 文字ずつ桁の箱に入れると、確定したときに字の間が変わる
        if (grid()) el.append(...ui.spans().all([{ s: line }]));
        else if (line) el.append(line);
      });
    };
    put(before, p.before);
    put(typed, typing()?.text ?? "");
    put(caret, p.here);
    put(after, p.after);
    ui.setCaret(spot, !!props.field.focused);
    // カーソルが欄からはみ出さないようにする
    const [x, y] = [caret.offsetLeft, caret.offsetTop];
    if (x < box.scrollLeft) box.scrollLeft = x;
    else if (x + caret.offsetWidth > box.scrollLeft + box.clientWidth)
      box.scrollLeft = x + caret.offsetWidth - box.clientWidth;
    if (y < box.scrollTop) box.scrollTop = y;
    else if (y + caret.offsetHeight > box.scrollTop + box.clientHeight)
      box.scrollTop = y + caret.offsetHeight - box.clientHeight;
  });
  onCleanup(() => ui.setCaret(spot, false));

  return (
    <div
      class="ed-field"
      ref={box}
      // shj の中でこの欄が選ばれていても、キーが別の Pane にある間は、カーソルを出さない
      data-focused={props.field.focused && ui.hasKeys() ? "" : undefined}
      data-hint={parts().hint ? "" : undefined}
      data-typing={typing() && !typing()!.sent ? "" : undefined}
      data-rows={grid() ? "" : undefined}
      style={{
        "--ed-field-rows": props.field.rows,
        // 終わりのカーソルの分、1 桁広くする
        width: props.field.cols ? inCols(props.field.cols + 1) : undefined,
      }}
    >
      <span ref={before} />
      <span class="ed-typed" ref={typed} />
      <span class="ed-caret" ref={caret} />
      <span ref={after} />
    </div>
  );
}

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
