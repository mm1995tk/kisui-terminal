import { createEffect, onCleanup, Show, type JSX } from "solid-js";

import type { Field } from "../features/wire.ts";
import { inCols } from "./cellSize.ts";
import { useEditorUi } from "./context.ts";

/**
 * 入力欄。描くだけで、文字は shj に送り、届いた文章とカーソルを出す（打つ所は、隠れた入力欄（TypingField.tsx））。
 */
export function FieldView(props: { field: Field }): JSX.Element {
  const ui = useEditorUi();
  let box!: HTMLDivElement;
  let caret!: HTMLSpanElement;
  let before!: HTMLSpanElement;
  let after!: HTMLSpanElement;

  /** 文章を、カーソルの前・カーソルの文字・後に分ける。空なら、薄い文言の上にカーソルを出す。 */
  const parts = () => {
    const f = props.field;
    const hint = f.text === "" && !!f.placeholder;
    const chars = [...(hint ? f.placeholder! : f.text)];
    const at = hint ? 0 : f.cursor;
    const here = chars[at];
    // 改行の上では、行の終わりに空白のカーソルを出す
    const line = here === "\n";
    return {
      hint,
      before: chars.slice(0, at).join(""),
      here: here === undefined || line ? " " : here,
      after: (line ? "\n" : "") + chars.slice(at + 1).join(""),
    };
  };

  createEffect(() => {
    const p = parts();
    const put = (el: HTMLElement, s: string) => {
      el.replaceChildren();
      s.split("\n").forEach((line, i) => {
        if (i > 0) el.append("\n");
        el.append(...ui.spans().all([{ s: line }]));
      });
    };
    put(before, p.before);
    put(caret, p.here);
    put(after, p.after);
    ui.setCaret(caret, !!props.field.focused);
    // カーソルが欄からはみ出さないようにする
    const [x, y] = [caret.offsetLeft, caret.offsetTop];
    if (x < box.scrollLeft) box.scrollLeft = x;
    else if (x + caret.offsetWidth > box.scrollLeft + box.clientWidth)
      box.scrollLeft = x + caret.offsetWidth - box.clientWidth;
    if (y < box.scrollTop) box.scrollTop = y;
    else if (y + caret.offsetHeight > box.scrollTop + box.clientHeight)
      box.scrollTop = y + caret.offsetHeight - box.clientHeight;
  });
  onCleanup(() => ui.setCaret(caret, false));

  return (
    <div
      class="ed-field"
      ref={box}
      data-focused={props.field.focused ? "" : undefined}
      data-hint={parts().hint ? "" : undefined}
      data-rows={props.field.rows > 1 ? "" : undefined}
      style={{
        height: `${props.field.rows * ui.cell.h}px`,
        // 終わりのカーソルの分、1 桁広くする
        width: props.field.cols ? inCols(props.field.cols + 1) : undefined,
      }}
    >
      <span ref={before} />
      <span class="ed-caret" ref={caret} />
      <span ref={after} />
    </div>
  );
}

/** 名前の付いた入力欄。 */
export function LabeledField(props: {
  field: Field;
  class?: string;
}): JSX.Element {
  return (
    <div class={`ed-labeled ${props.class ?? ""}`}>
      <Show when={props.field.label}>
        <span class="ed-field-label">{props.field.label}</span>
      </Show>
      <FieldView field={props.field} />
    </div>
  );
}
