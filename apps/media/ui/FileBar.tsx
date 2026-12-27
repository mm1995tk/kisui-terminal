import type { JSX } from "solid-js";
import { Portal } from "solid-js/web";

import { T } from "#gui/i18n/index.ts";
import { baseName } from "../features/media.ts";
import styles from "./media.module.css";

/** 帯の、App の部分に出すもの：ファイルの名前と、ペインを閉じる ×。動画・画像・PDF で同じ。 */
export function FileBar(props: {
  /** 帯の、App の部分の要素 */
  bar: HTMLElement;
  path: string;
  /** × の読み上げの名前 */
  closeLabel: string;
  onClose: () => void;
}): JSX.Element {
  return (
    <Portal mount={props.bar}>
      <span class={styles.name} title={props.path}>
        {baseName(props.path)}
      </span>
      <button
        type="button"
        class={styles.close}
        aria-label={props.closeLabel}
        title={T("button.close")}
        onClick={() => props.onClose()}
      >
        ×
      </button>
    </Portal>
  );
}
