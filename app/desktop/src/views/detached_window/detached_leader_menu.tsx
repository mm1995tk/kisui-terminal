// Detached Window のリーダーの案内（#614）。リーダーを押すと、次に押せるキーとその動きを、Window の下に 1 行で出す。
// 内蔵ブラウザのページは画面の上に重なる子の webview なので、案内が隠れる。macOS は、ページを縮めずに、画面をページより前に出して
// 案内を重ねる（native 側の detached_browser_layer）。重ねられない OS は、Main Window と同じく、ページの下の端をこの行の分だけ上げる
// （page.tsx。行の高さは DETACHED_MENU_HEIGHT）。
import { For, Show, type JSX } from "solid-js";

import {
  leaderKeyName,
  type Node,
  type Path,
} from "../../features/commands/commands.ts";
import { menuRows } from "../../features/commands/guide_rows.ts";
import { IS_MAC } from "../../features/commands/gui_keys.ts";
import { T } from "../../i18n/index.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import { glass } from "#support/ui/components/glass/glass.tsx";
import "./detached_menu.css";

/** 案内の行の高さ（px。detached_menu.css の height と同じ） */
export const DETACHED_MENU_HEIGHT = 36 + 8;

/** リーダーの中のとき、次に押せるキーの一覧を出す。入っていなければ何も出さない。 */
export function DetachedLeaderMenu(props: {
  path: Path | null;
  tree: Node[];
}): JSX.Element {
  return (
    <Show when={props.path}>
      {(path) => (
        <div
          class="detached-menu"
          {...glass("float", "small")}
          data-overlay=""
          role="status"
          aria-label={T("leader.label")}
        >
          <Kbd>{leaderKeyName(IS_MAC)}</Kbd>
          <For each={menuRows(path(), IS_MAC, props.tree)}>
            {(r) => (
              <span class="detached-menu-row">
                <Kbd>{r.keys}</Kbd>
                {r.label}
                {r.group ? " ›" : ""}
              </span>
            )}
          </For>
          <span class="detached-menu-foot">{T("leader.foot.esc")}</span>
        </div>
      )}
    </Show>
  );
}
