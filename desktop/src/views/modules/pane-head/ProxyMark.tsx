// 通信を記録している（プロキシに通している）Pane に付ける印。ターミナルの欄の上の帯と、内蔵ブラウザの URL バーに出す。
import type { JSX } from "solid-js";

import { T } from "../../../i18n/index.ts";
import styles from "./ProxyMark.module.css";

/** 通信を記録している印。 */
export function ProxyMark(): JSX.Element {
  return (
    <span class={styles.mark} title={T("proxy.mark.hint")}>
      {T("sidebar.proxied")}
    </span>
  );
}
