// 選択肢の欄（ラベル付き）。選択肢の数が決まっていて少ないとき、OS の <select> の代わりに使う（DB の接続の Kind・TLS など）。
// 選択肢を横に並べた 1 つの枠にし、各選択肢の右にそのキーを Kbd で出す。選んでいる選択肢は塗りと青い縁、欄にキーがあるときは枠に青い縁。
// 欄にキーがあるとき、選択肢の字か h・l で選ぶ（キーと値の対応 pickKey は呼んだ側が渡す。決まりは features/commands/choiceKeys.ts の choiceKeyValue。components/ は features/ を読まない）。Tab・Shift+Tab で前後の欄へ移り、クリックでも選べる。
// Enter は onEnter（Dialog の保存など）を呼ぶ。選択肢の数が変わる・多くなりうるものは、この部品でなく <select> のままにする。
// 見た目は card.css の .card-choice-*。Dialog の本文（CardBody）の中に置く。
import { For, Show, type JSX } from "solid-js";

import { isComposingKey } from "../../features/commands/ime.ts";
import { Kbd } from "./KeyHints.tsx";
import "./card.css";

/** 選択肢 1 つ。key は選ぶ字（1 字）、label は枠の中の字、description は選んでいる間、枠の下に小さく出す文（無くてもよい）。 */
export interface ChoiceFieldOption {
  value: string;
  key: string;
  label: string;
  description?: string;
}

/**
 * 選択肢を横に並べた欄。欄にキーがあるとき、選択肢の字か h・l で選び（pickKey）、Enter で onEnter を呼ぶ。
 * 選択肢の数が決まっていて少ないものだけに使う（数が変わる・多くなりうるものは <select> のまま）。
 */
export function ChoiceField(props: {
  /** 欄の名前（枠の上に出す） */
  label: string;
  options: readonly ChoiceFieldOption[];
  value: string;
  /** キー e で選ばれる値（当たらなければ null）。features/commands/choiceKeys.ts の choiceKeyValue を包んで渡す */
  pickKey: (e: KeyboardEvent, current: string) => string | null;
  onChange: (value: string) => void;
  /** Enter を押したとき（Dialog の保存など） */
  onEnter?: () => void;
  disabled?: boolean;
}): JSX.Element {
  let group!: HTMLDivElement;
  const current = () => props.options.find((o) => o.value === props.value);

  function onKeyDown(e: KeyboardEvent) {
    if (props.disabled || isComposingKey(e)) return;
    if (e.key === "Enter" && props.onEnter) {
      e.preventDefault();
      props.onEnter();
      return;
    }
    const v = props.pickKey(e, props.value);
    if (v === null) return;
    e.preventDefault();
    props.onChange(v);
  }

  return (
    <div class="card-field">
      <span>{props.label}</span>
      <div
        ref={group}
        class="card-choice"
        role="radiogroup"
        aria-label={props.label}
        aria-disabled={props.disabled}
        tabIndex={props.disabled ? -1 : 0}
        onKeyDown={onKeyDown}
      >
        <For each={props.options}>
          {(o) => (
            <button
              type="button"
              class="card-choice-option"
              role="radio"
              aria-checked={o.value === props.value}
              tabIndex={-1}
              disabled={props.disabled}
              onClick={() => {
                props.onChange(o.value);
                group.focus();
              }}
            >
              {o.label}
              <Kbd>{o.key}</Kbd>
            </button>
          )}
        </For>
      </div>
      <Show when={current()?.description}>
        {(d) => <span class="card-choice-description">{d()}</span>}
      </Show>
    </div>
  );
}
