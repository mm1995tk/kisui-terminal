// 入力欄。ラベル付きの欄（Field・Input）、選択肢の欄（ChoiceField）、一覧の行の中の欄（InlineInput）。
import { splitProps, type JSX, For, Show } from "solid-js";

import "../card/card.css";
import { isComposingKey } from "../../ime.ts";
import { Kbd } from "../key_guide/key_guide.tsx";
import { focusLeft } from "../../behaviors/focus_left.ts";
import { inlineKeyAction } from "./inline_input-keys.ts";
import "./inline_input.css";

// 入力欄（ラベル付き）。Dialog の本文（CardBody）の中に置く。見た目は card.css の .card-field・.card-input。
// 入力に失敗したときの伝え方は未確定（docs/design/design-system.md の「後に回したもの」）なので、今の見た目のまま形だけを部品にした。
// 失敗の理由は、入力欄の下に CardError（card.tsx）で出す。

/** ラベルと、その中の入力欄（Input）。ラベルの字を先に、入力欄を children に渡す。 */
export function Field(
  props: JSX.LabelHTMLAttributes<HTMLLabelElement>,
): JSX.Element {
  const [own, rest] = splitProps(props, ["class"]);
  return (
    <label
      {...rest}
      class={own.class ? `card-field ${own.class}` : "card-field"}
    />
  );
}

/** 1 行の入力欄。属性（value・placeholder・onInput・onKeyDown など）はそのまま input に渡す。 */
export function Input(
  props: JSX.InputHTMLAttributes<HTMLInputElement>,
): JSX.Element {
  const [own, rest] = splitProps(props, ["class"]);
  return (
    <input
      {...rest}
      class={own.class ? `card-input ${own.class}` : "card-input"}
    />
  );
}

// 選択肢の欄（ラベル付き）。選択肢の数が決まっていて少ないとき、OS の <select> の代わりに使う（DB の接続の Kind・TLS など）。
// 選択肢を横に並べた 1 つの枠にし、各選択肢の右にそのキーを Kbd で出す。選んでいる選択肢は塗りと青い縁、欄にキーがあるときは枠に青い縁。
// 欄にキーがあるとき、選択肢の字か h・l で選ぶ（キーと値の対応 pickKey は呼んだ側が渡す。決まりは features/commands/choice_keys.ts の choiceKeyValue。components/ は features/ を読まない）。Tab・Shift+Tab で前後の欄へ移り、クリックでも選べる。
// Enter は onEnter（Dialog の保存など）を呼ぶ。選択肢の数が変わる・多くなりうるものは、この部品でなく <select> のままにする。
// 見た目は card.css の .card-choice-*。Dialog の本文（CardBody）の中に置く。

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
  /** キー e で選ばれる値（当たらなければ null）。features/commands/choice_keys.ts の choiceKeyValue を包んで渡す */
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

// その場の入力欄。一覧の行の名前を、Dialog を出さずにその行の中で入力欄にして変える（ワークスペース・タブ・マシンの名前）。
// Enter で onSubmit、Esc で onCancel(true)、フォーカスが外れたら onCancel(false)。断られたら、呼んだ側が error を渡し、入力欄は開けたままにする。
// キーは入力欄の外に伝えない（一覧のキー j・k などが、打った字で動かないように）。リーダーのキーは window で先に受けるので、そのまま効く。

/**
 * その場の入力欄 1 つと、断られた理由。開くと 1 拍置いてフォーカスを取り、selection の範囲（省けば全部）を選ぶ。
 * 値は開いたときの value から始まり、打った字は入力欄の中だけに持つ（決めたときに onSubmit に渡す）。
 */
export function InlineInput(props: {
  /** 入力欄の初めの値 */
  value: string;
  /** 読み上げの名前 */
  label: string;
  /** 空のときに出す字（空にして決めたときに戻る名前など） */
  placeholder?: string;
  /** 断られた理由。あれば入力欄の下に出す */
  error?: string;
  /** 理由を別の所に出すとき、縁だけを断られた色にする */
  invalid?: boolean;
  /** 開いたときに選んでおく範囲を返す。省くと全部を選ぶ */
  selection?: (value: string) => [number, number];
  onSubmit: (value: string) => void;
  /** byKey は Esc で閉じたとき（キーを元の所へ戻すかを、呼んだ側が決める） */
  onCancel: (byKey: boolean) => void;
}): JSX.Element {
  return (
    <div class="inline-edit">
      <input
        class="inline-input"
        type="text"
        aria-label={props.label}
        aria-invalid={props.error || props.invalid ? "true" : undefined}
        placeholder={props.placeholder}
        value={props.value}
        onClick={(e) => e.stopPropagation()}
        onDblClick={(e) => e.stopPropagation()}
        onPointerDown={(e) => e.stopPropagation()}
        onKeyDown={(e) => {
          e.stopPropagation();
          const a = inlineKeyAction(e);
          if (!a) return;
          e.preventDefault();
          if (a === "submit") props.onSubmit(e.currentTarget.value);
          else props.onCancel(true);
        }}
        onBlur={(e) => {
          // ほかのアプリに切り替えただけでは、打ちかけの名前を消さない（フォーカスは欄に残っていて、戻ると続きを打てる）。
          // 内蔵ブラウザのページを押したときは、ほかの所を押したときと同じく閉じる
          if (focusLeft(e.currentTarget)) props.onCancel(false);
        }}
        ref={(el) =>
          // リーダーの後でターミナルにフォーカスが戻るのと競らないよう、1 拍置いて取る
          setTimeout(() => {
            el.focus();
            const [from, to] = props.selection?.(el.value) ?? [
              0,
              el.value.length,
            ];
            el.setSelectionRange(from, to);
          })
        }
      />
      <Show when={props.error}>
        {(e) => (
          <span class="inline-error" role="alert">
            {e()}
          </span>
        )}
      </Show>
    </div>
  );
}
