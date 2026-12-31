// 設定の行の右に出す、値の部品。形で、変え方が分かるようにする。
// - 2 つから選ぶもの：両方を並べ、今の方を塗る
// - 3 つ以上から選ぶもの・数：‹ 値 ›（端では、その向きの印を薄くする）
// - 字で入れるもの：枠の付いた欄。空なら例を薄く出す。変えている間は入力欄になる
// キーは一覧（SettingsDialog.tsx）が受ける。ここのボタンはマウス用で、フォーカスは動かさない。
import { For, Show, type JSX } from "solid-js";

import {
  inputText,
  sameValue,
  stepValue,
  valueOf,
  type Setting,
  type SettingValue,
  type Written,
} from "../../../../features/settings/settings.ts";
import { T } from "../../../../i18n/index.ts";
import { InlineInput } from "#ui-kit/components/input/InlineInput.tsx";
import styles from "./SettingsDialog.module.css";

const keepFocus = (e: MouseEvent) => e.preventDefault();

/** 設定 1 つの、値の部品。 */
export function SettingControl(props: {
  setting: Setting;
  written: Written;
  /** 入力欄を開いているとき、断られた理由（無ければ空） */
  editing: { error?: string } | undefined;
  onPick: (v: SettingValue) => void;
  onEdit: () => void;
  onSubmit: (typed: string) => void;
  onCancelEdit: (byKey: boolean) => void;
}): JSX.Element {
  const value = () => valueOf(props.setting, props.written);
  const input = () => props.setting.input;
  const pair = () => {
    const i = input();
    return i.type === "choice" && i.values.length === 2 ? i.values : undefined;
  };
  const steps = () => !pair() && ["choice", "number"].includes(input().type);
  const arrow = (by: 1 | -1) => {
    const next = () => stepValue(props.setting, props.written, by);
    return (
      <button
        type="button"
        class={styles.arrow}
        tabIndex={-1}
        aria-hidden="true"
        disabled={next() === undefined}
        onMouseDown={keepFocus}
        onClick={() => {
          const v = next();
          if (v !== undefined) props.onPick(v);
        }}
      >
        {by < 0 ? "‹" : "›"}
      </button>
    );
  };
  return (
    <Show
      when={!props.editing}
      fallback={
        <div class={styles.box} data-editing="">
          <InlineInput
            value={inputText(value())}
            label={T(props.setting.name)}
            placeholder={props.setting.example && T(props.setting.example)}
            error={props.editing?.error}
            onSubmit={props.onSubmit}
            onCancel={props.onCancelEdit}
          />
        </div>
      }
    >
      <Show when={pair()}>
        {(values) => (
          <div class={styles.pair}>
            <For each={values()}>
              {(v) => (
                <button
                  type="button"
                  tabIndex={-1}
                  data-on={sameValue(v, value()) ? "" : undefined}
                  onMouseDown={keepFocus}
                  onClick={() => props.onPick(v)}
                >
                  {props.setting.show(v)}
                </button>
              )}
            </For>
          </div>
        )}
      </Show>
      <Show when={steps()}>
        <div class={styles.stepper}>
          {arrow(-1)}
          <span onClick={() => input().type === "number" && props.onEdit()}>
            {props.setting.show(value())}
          </span>
          {arrow(1)}
        </div>
      </Show>
      <Show when={!pair() && !steps()}>
        <div class={styles.box} onClick={() => props.onEdit()}>
          <Show
            when={props.setting.show(value())}
            fallback={
              <span class={styles.example}>
                {props.setting.example && T(props.setting.example)}
              </span>
            }
          >
            {(v) => <span>{v()}</span>}
          </Show>
        </div>
      </Show>
    </Show>
  );
}
