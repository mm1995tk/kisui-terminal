// 内蔵ブラウザのページの問い（`alert()`・`confirm()`・`prompt()`）を出す帯。問いを出したページの Pane の中の、ページのすぐ上に置き、
// ページはその下まで下がる（data-overlay-top）。画面の真ん中の Dialog にはしない：ページの問いで、ほかの Pane やタブを
// 触れなくしないためと、どのページの問いかが場所で分かるため。決まりは docs/design/browser-and-proxy.md の「ページの問い」。
//
// 答えるキーは、ほかの確かめる問いと同じ（ui/components/confirmKey.ts）：y で OK、n と Esc で Cancel、Enter では何も起きない。
// 字を入れる問い（prompt）は、入力欄の Enter で OK、Esc で Cancel。
// 帯は、キーを自分から取らない。ページがキーを持っていたときと、この Pane にキーが向いたときに、呼んだ側が focusRef で向ける。
import { createSignal, onCleanup, onMount, Show, type JSX } from "solid-js";

import { createAllowDelay } from "#gui/features/allowDelay.ts";
import { isComposingKey } from "#gui/features/commands/ime.ts";
import { T } from "#gui/i18n/index.ts";
import { Button } from "#gui/ui/components/Button.tsx";
import { isCancelKey } from "#gui/ui/components/cancelKey.ts";
import {
  confirmKey,
  createTypingPause,
} from "#gui/ui/components/confirmKey.ts";
import { Kbd } from "#gui/ui/components/KeyHints.tsx";
import { askedBy, type PageAnswer, type PageAsk } from "../features/pageAsk.ts";
import "./page-ask.css";

/** ページの問い 1 つの帯。問いが替わったら、作り直す（`<Show keyed>` で囲む）。 */
export function PageAskBar(props: {
  ask: PageAsk;
  /** 上に URL バーがあるか（Main Window）。無ければ、Pane の上の端に出す */
  bar?: boolean;
  /** 答えた（片付けて、キーを Pane に戻すのは呼んだ側） */
  onAnswer: (answer: PageAnswer) => void;
  /** キーを持ったまま、答える前に帯が無くなった（ページが替わったなど。呼んだ側が、キーを Pane に戻す） */
  onGone: () => void;
  /** 帯にキーを向ける関数を受け取る（無くなったら undefined） */
  focusRef: (focus: (() => void) | undefined) => void;
}): JSX.Element {
  // 帯がある間、問いは同じ
  const { ask } = props;
  const messageId = `page-ask-${ask.id}`;
  let el!: HTMLDivElement;
  let input: HTMLInputElement | undefined;
  const [text, setText] = createSignal(ask.text);
  const pause = createTypingPause(() => performance.now());
  // 押しかけていたクリックやキーで、出たばかりの問いに OK と答えないように、少しの間、OK を受けない
  const delay = createAllowDelay<PageAsk>();
  delay.shown(ask);
  const canOk = () => delay.canAllow(ask);

  const answer = (ok: boolean, block = false) =>
    props.onAnswer({ ok, text: ok ? text() : "", block });
  const ok = () => {
    if (canOk()) answer(true);
  };

  onMount(() => {
    props.focusRef(() => {
      if (input) {
        input.focus();
        input.select();
      } else el.focus({ preventScroll: true });
    });
    onCleanup(() => {
      props.focusRef(undefined);
      if (!el.contains(document.activeElement)) return;
      const { onGone } = props;
      queueMicrotask(() => {
        const at = document.activeElement;
        if (at === null || at === document.body) onGone();
      });
    });
  });

  const onKeyDown = (e: KeyboardEvent) => {
    if (e.defaultPrevented || isComposingKey(e)) return;
    if (isCancelKey(e)) {
      e.preventDefault();
      answer(false);
      return;
    }
    if (input !== undefined && e.target === input) {
      if (e.key !== "Enter" || e.repeat || e.ctrlKey || e.metaKey || e.altKey)
        return;
      e.preventDefault();
      ok();
      return;
    }
    const paused = pause.keyPressed(e.key);
    const k = confirmKey(e);
    if (k === null) return;
    e.preventDefault();
    if (k === "no") answer(false);
    else if (paused) ok();
  };

  return (
    <div
      class="page-ask"
      ref={el}
      data-overlay-top
      data-bar={props.bar ? "" : undefined}
      role="alertdialog"
      aria-label={askedBy(ask)}
      aria-describedby={ask.message ? messageId : undefined}
      tabIndex={-1}
      onKeyDown={onKeyDown}
    >
      <p class="page-ask-from">{askedBy(ask)}</p>
      <Show when={ask.message}>
        {/* ページが選んだ字。字のまま出し、kisui-terminal の文と混ざらないように、囲んで分ける */}
        <p id={messageId} class="page-ask-message" dir="auto">
          {ask.message}
        </p>
      </Show>
      <Show when={ask.kind === "prompt"}>
        <input
          ref={(i) => (input = i)}
          class="page-ask-input"
          type="text"
          spellcheck={false}
          autocomplete="off"
          aria-label={T("pageAsk.input")}
          value={text()}
          onInput={(e) => setText(e.currentTarget.value)}
        />
      </Show>
      <div class="page-ask-actions">
        <Show when={ask.again}>
          <Button onClick={() => answer(false, true)}>
            {T("pageAsk.block")}
          </Button>
        </Show>
        <Show when={ask.kind !== "alert"}>
          <Button onClick={() => answer(false)}>
            <Kbd>{ask.kind === "prompt" ? "Esc" : "n"}</Kbd>
            {T("button.cancel")}
          </Button>
        </Show>
        <Button variant="primary" disabled={!canOk()} onClick={ok}>
          <Kbd>{ask.kind === "prompt" ? "Enter" : "y"}</Kbd>
          {T("pageAsk.ok")}
        </Button>
      </div>
    </div>
  );
}
