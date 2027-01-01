// 空のワークスペース（タブが 1 つも無い。#307）を選んでいる間に、右のペインに出す画面。
// タブが無いことと、タブを足す（リーダーの `n`。中に作る Pane の種類は、足した空のタブで選ぶ）・ワークスペースを閉じる（リーダーの `w` で開く
// Dialog の `x`）キーを伝える。
// ほかのワークスペースのターミナルは出さず、キーも送らない。キーはこの画面そのものに置く（リーダーと Shortcut は Dialog が受ける）。
import { T } from "../../../i18n/index.ts";
import { onCleanup, type JSX } from "solid-js";

import { KeyHints } from "#ui-kit/components/key-guide/KeyHints.tsx";
import "../../../panes/pane.css";
import styles from "./EmptyWorkspace.module.css";

/** 空のワークスペースの画面。leader はリーダーのキー（この OS の書き方）。 */
export function EmptyWorkspace(props: {
  leader: string;
  /** この画面にキーを向ける関数を受け取る（消えるときは undefined） */
  focusRef?: (f: (() => void) | undefined) => void;
}): JSX.Element {
  let el!: HTMLDivElement;
  props.focusRef?.(() => el.focus());
  onCleanup(() => props.focusRef?.(undefined));
  const keys = (...k: string[]) => [props.leader, ...k];
  return (
    <div
      class={`pane ${styles.empty}`}
      ref={el}
      tabIndex={-1}
      role="region"
      aria-label={T("emptyWorkspace.title")}
    >
      <div class={styles.scroll}>
        <div class={styles.inner}>
          <h1 class={styles.title}>{T("emptyWorkspace.title")}</h1>
          <p class={styles.text}>{T("emptyWorkspace.text")}</p>
          <KeyHints
            items={[
              { keys: keys("n"), label: T("leader.tab.create") },
              {
                keys: keys("w", "x"),
                label: T("emptyWorkspace.closeWorkspace"),
              },
            ]}
          />
          <p class={styles.text}>{T("emptyWorkspace.plus")}</p>
        </div>
      </div>
    </div>
  );
}
