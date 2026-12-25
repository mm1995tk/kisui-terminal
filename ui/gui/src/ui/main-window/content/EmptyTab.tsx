// 空のタブ（まだ Pane の無いタブ）を出している間の、右のペインの画面。中に作る Pane の種類とマシンを、ここで選ぶ。
// 種類は一覧で選ぶ（字・j k と Enter・1 回押す）。マシンは Pane ごとに決まるので、つながっているマシンが 2 台以上あるときだけ、下に出して選べる。
// キーはこの画面そのものに置く（リーダーと Shortcut は、いつもどおり Window が先に受ける）。
import {
  createSignal,
  For,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { WHAT_KEYS } from "#apps/terminal/features/paneMap.ts";
import type { PaneView } from "#base/panes/app.ts";
import "#base/panes/pane.css";
import { moveRow } from "../../../features/sessions/machineList.ts";
import type {
  MachineChoice,
  NewPaneKind,
} from "../../../features/workspaces/emptyTabs.ts";
import { T } from "../../../i18n/index.ts";
import { Kbd, KeyHints } from "../../components/KeyHints.tsx";
import { ICON } from "../sidebar/icons.ts";
import { emptyTabKey } from "./emptyTabKey.ts";
import styles from "./EmptyTab.module.css";
import { MachineDot, MachineList } from "./MachineList.tsx";
import { stepMachine } from "./machineStep.ts";

const KIND_ICON: Readonly<Record<NewPaneKind, string>> = {
  terminal: ICON.terminal,
  browser: ICON.globe,
  incognito: ICON.globe,
  db: ICON.database,
};
const rowId = (kind: NewPaneKind) => `empty-tab-${kind}`;

/** 空のタブの画面。 */
export function EmptyTab(props: {
  view: PaneView;
  /** 作れる種類（上から） */
  kinds: readonly NewPaneKind[];
  /** Pane を作れるマシン（つながっているもの） */
  machines: readonly MachineChoice[];
  /** 今選んでいるマシン。つながっているマシンが 1 つも無ければ undefined */
  machine: MachineChoice | undefined;
  onMachine: (target: string) => void;
  /** 種類を決めた */
  onMake: (kind: NewPaneKind) => void;
  /** このタブを閉じる */
  onClose: () => void;
  /** キーの一覧を出す */
  onHelp: () => void;
}): JSX.Element {
  const { view } = props;
  let list!: HTMLDivElement;
  const [at, setAt] = createSignal(0);
  const [listOpen, setListOpen] = createSignal(false);
  onMount(() => view.focusRef(() => list.focus()));
  onCleanup(() => view.focusRef(undefined));

  /** マシンを選べるか：替える先がある（2 台以上つながっている・選んだマシンが切れて、ほかがつながっている） */
  const canPick = () =>
    props.machines.some((m) => m.target !== props.machine?.target);

  function onKeyDown(e: KeyboardEvent) {
    const k = emptyTabKey(e, props.kinds);
    if (!k) return;
    // 替える先のマシンが無ければ、Tab は受けない
    if (k.kind === "machine" && !canPick()) return;
    e.preventDefault();
    switch (k.kind) {
      case "move":
        setAt(moveRow(at(), k.to, props.kinds.length));
        break;
      case "choose":
        props.onMake(props.kinds[at()]!);
        break;
      case "make":
        props.onMake(k.what);
        break;
      case "machine": {
        const to = stepMachine(
          props.machines.map((m) => m.target),
          props.machine?.target,
          k.to,
        );
        if (to !== undefined) props.onMachine(to);
        break;
      }
      case "close":
        props.onClose();
        break;
      case "help":
        props.onHelp();
        break;
    }
  }

  return (
    <div
      class={`pane ${styles.tab}`}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      data-place="emptyTab"
      role="region"
      aria-label={T("emptyTab.name")}
      onFocusIn={view.onFocus}
      onMouseDown={(e) => {
        // 画面のどこを押しても、キーは種類の一覧に置く
        e.preventDefault();
        if (!listOpen()) list.focus();
      }}
    >
      <div class={styles.scroll}>
        <div class={styles.inner}>
          <h1 class={styles.title}>{T("emptyTab.title")}</h1>
          <div
            class={styles.kinds}
            role="menu"
            aria-label={T("emptyTab.title")}
            aria-activedescendant={rowId(props.kinds[at()]!)}
            tabIndex={0}
            onKeyDown={onKeyDown}
            ref={list}
          >
            <For each={props.kinds}>
              {(kind, i) => (
                <div
                  id={rowId(kind)}
                  class={styles.kind}
                  role="menuitem"
                  data-selected={at() === i() ? "" : undefined}
                  onPointerEnter={() => setAt(i())}
                  onClick={() => props.onMake(kind)}
                >
                  <span class={`nf ${styles.icon}`} aria-hidden="true">
                    {KIND_ICON[kind]}
                  </span>
                  <span class={styles.name}>{T(`emptyTab.kind.${kind}`)}</span>
                  <Kbd>{WHAT_KEYS[kind]}</Kbd>
                </div>
              )}
            </For>
          </div>
          <Show when={canPick() && props.machine}>
            {(m) => (
              <div class={styles.machine}>
                <span class={styles.text}>{T("emptyTab.machine")}</span>
                <span class={styles.pick}>
                  <button
                    type="button"
                    tabIndex={-1}
                    aria-haspopup="listbox"
                    aria-expanded={listOpen() ? "true" : "false"}
                    onClick={() => {
                      const open = !listOpen();
                      setListOpen(open);
                      if (!open) list.focus();
                    }}
                  >
                    <MachineDot machine={m()} />
                    <span>{m().label}</span>
                    <span class={styles.caret} aria-hidden="true">
                      ▾
                    </span>
                  </button>
                  <Show when={listOpen()}>
                    <MachineList
                      machines={props.machines}
                      selected={m().target}
                      onChoose={(t) => {
                        props.onMachine(t);
                        list.focus();
                      }}
                      onClose={(byKey) => {
                        setListOpen(false);
                        if (byKey) list.focus();
                      }}
                    />
                  </Show>
                </span>
                <Kbd>Tab</Kbd>
              </div>
            )}
          </Show>
          <Show when={props.machine && !props.machine.up && props.machine}>
            {(m) => (
              <p class={styles.gone} role="alert">
                {T("emptyTab.machineGone", { machine: m().label })}
              </p>
            )}
          </Show>
          <KeyHints
            items={[
              { keys: ["x"], label: T("emptyTab.keys.close") },
              { keys: ["?"], label: T("emptyTab.keys.help") },
            ]}
          />
        </div>
      </div>
    </div>
  );
}
