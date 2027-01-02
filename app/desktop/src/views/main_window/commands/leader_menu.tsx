// リーダーの案内。リーダー（Mac は Cmd+K、Linux は Ctrl+Shift+K）を押すと、次に押せるキーとその動きを画面の右下に出す（which-key。
// shijimi-editor の Space の案内と同じ考え）。中身は、コマンドの表（commands.ts）の今の段の一覧そのもの。
// 一覧は押せず、フォーカスも取らない。キーは押した瞬間にフォーカスがあったペインに向いたまま。
// 実験的: 設定ファイルの `[gui] mascot` でキャラクターを選び、その `mascot.toml` が読めるときだけ、キャラクターが案内を運んでくる（mascot_carrier.tsx・docs/mascot.md）。
import { T } from "../../../i18n/index.ts";
import { batch, createMemo, createSignal, For, Show, type JSX } from "solid-js";

import {
  LEADER,
  leaderKeyName,
  type Path,
} from "../../../features/commands/commands.ts";
import { menuRows } from "../../../features/commands/guide_rows.ts";
import { IS_MAC } from "../../../features/commands/gui_keys.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import styles from "./leader_menu.module.css";
import { MascotCarrier } from "../mascot/mascot_carrier.tsx";
import type { CloseReason } from "../../../features/mascot/mascot.ts";
import type { MascotStore } from "../../../features/mascot/mascot-store.ts";
import { glass } from "#support/ui/components/glass/glass.tsx";

const [leaderPath, setPath] = createSignal<Path | null>(null);
const [closedBy, setClosedBy] = createSignal<CloseReason>("other");

/**
 * リーダーに入っているときの木の中の位置（入っていなければ null）。キーの処理（views/main_window/keys.ts）が書く。
 * 出るとき（`path` が null）は、`escaped`（Esc で出たか）で閉じ方も伝える（キャラクターが案内を押していくかを決める）。
 */
function setLeaderPath(path: Path | null, escaped = false): void {
  batch(() => {
    setClosedBy(path === null && escaped ? "escape" : "other");
    setPath(path);
  });
}

export { leaderPath, setLeaderPath };

/** リーダーの中のとき、次に押せるキーの一覧を出す。入っていなければ何も出さない。 */
export function LeaderMenu(props: {
  /** 案内を運ぶキャラクターの持ち物 */
  mascot: MascotStore;
  /** キーを向けているペインの App に Dialog があるか（無ければ、案内に `a` を出さない） */
  appWindow: () => boolean;
}): JSX.Element {
  let menuEl: HTMLDivElement | undefined;
  const open = createMemo(() => leaderPath() !== null);
  return (
    <>
      <MascotCarrier
        open={open}
        closedBy={closedBy}
        menu={() => menuEl}
        store={props.mascot}
      />
      <Show when={leaderPath()}>
        {(path) => {
          const rows = () =>
            menuRows(
              path(),
              IS_MAC,
              LEADER,
              (c) => c.id === "app.window" && !props.appWindow(),
            );
          return (
            <div
              ref={(e) => (menuEl = e)}
              class={styles.menu}
              {...glass("float", "small")}
              data-overlay=""
              role="status"
              aria-label={T("leader.label")}
            >
              <p class={styles.path}>
                {[leaderKeyName(IS_MAC), ...path()].join(" ")}
              </p>
              <ul class={styles.rows}>
                <For each={rows()}>
                  {(n) => (
                    <>
                      <Show when={n.heading}>
                        {(h) => <li class={styles.heading}>{h()}</li>}
                      </Show>
                      <li class={styles.row}>
                        <span class={styles.key}>
                          <Kbd>{n.keys}</Kbd>
                        </span>
                        <span classList={{ [styles.group]: n.group }}>
                          {n.label}
                          {n.group ? " ›" : ""}
                        </span>
                      </li>
                    </>
                  )}
                </For>
              </ul>
              <p class={styles.foot}>
                {path().length > 0
                  ? T("leader.foot.escBack")
                  : T("leader.foot.esc")}
              </p>
            </div>
          );
        }}
      </Show>
    </>
  );
}
