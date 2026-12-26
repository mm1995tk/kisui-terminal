// リーダーの案内。リーダー（Mac は Cmd+K、Linux は Ctrl+Shift+K）を押すと、次に押せるキーとその動きを画面の右下に出す（which-key。
// shijimi-editor の Space の案内と同じ考え）。中身は、コマンドの表（commands.ts）の今の段の一覧そのもの。
// 一覧は押せず、フォーカスも取らない。キーは押した瞬間にフォーカスがあったペインに向いたまま。
// 実験的: 設定ファイルの `[gui] mascot` でキャラクターを選び、その `mascot.toml` が読めるときだけ、キャラクターが案内を運んでくる（MascotCarrier.tsx・docs/mascot.md）。
import { T } from "../../../i18n/index.ts";
import {
  batch,
  createMemo,
  createSignal,
  For,
  Show,
  untrack,
  type JSX,
} from "solid-js";

import {
  LEADER,
  leaderKeyName,
  menuRows,
  type Path,
} from "../../../features/commands/commands.ts";
import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import { Kbd } from "../../components/KeyHints.tsx";
import styles from "./LeaderMenu.module.css";
import { MascotCarrier } from "../mascot/MascotCarrier.tsx";
import {
  mascotSpace,
  type CloseReason,
} from "../../../features/mascot/mascot.ts";
import type { MascotStore } from "../../../features/mascot/mascotStore.ts";
import { glass } from "../../components/Glass.tsx";

const [leaderPath, setPath] = createSignal<Path | null>(null);
const [closedBy, setClosedBy] = createSignal<CloseReason>("other");

/**
 * リーダーに入っているときの木の中の位置（入っていなければ null）。キーの処理（ui/main-window/keys.ts）が書く。
 * 出るとき（`path` が null）は、`escaped`（Esc で出たか）で閉じ方も伝える（キャラクターが案内を画面の外へ持っていくかを決める）。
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
          // キャラクターがいれば、立つ所を右に空ける。開いている間に絵を読み終えても、案内は動かさない
          const mascot = untrack(props.mascot.mascot);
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
              style={{
                "--leader-menu-mascot": mascot
                  ? `${mascotSpace(mascot.aspect)}px`
                  : undefined,
              }}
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
