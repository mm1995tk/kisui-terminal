import type { JSX } from "solid-js";

import { glass } from "#support/ui/components/glass/glass.tsx";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import { leaderKeyName } from "../../../features/commands/commands.ts";
import { IS_MAC } from "../../../features/commands/gui_keys.ts";
import { T } from "../../../i18n/index.ts";
import type { Rect } from "../../../panes/tree.ts";
import styles from "./float_tab.module.css";

/** 隠した Floating Pane のつまみ。Pane の並びの右の端に、名前と、出すキーを縦に並べて出す。押しても出せる。 */
export function FloatTab(props: {
  /** 隠した Pane の名前 */
  name: string;
  /** 隠した Pane の場所。その高さの真ん中に出す */
  rect: Rect;
  onShow: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      class={styles.tab}
      style={{ top: `${(props.rect.y + props.rect.h / 2) * 100}%` }}
      tabIndex={-1}
      title={T("terminal.showFloat")}
      aria-label={`${T("terminal.showFloat")}: ${props.name}`}
      data-overlay-right=""
      {...glass("float", "small")}
      // キーは、出した Pane に向く
      onMouseDown={(e) => {
        e.preventDefault();
        e.stopPropagation();
      }}
      onClick={() => props.onShow()}
    >
      <span class={styles.chevron}>‹</span>
      <span class={styles.name}>{props.name}</span>
      <span class={styles.leader}>
        <Kbd>{leaderKeyName(IS_MAC)}</Kbd>
      </span>
      <Kbd>f</Kbd>
    </button>
  );
}
