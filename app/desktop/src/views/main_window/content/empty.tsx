// 右のペインに出すものが無いときの画面。空のタブ（EmptyTab）と、空のワークスペース（EmptyWorkspace）。
import {
  onCleanup,
  type JSX,
  createSignal,
  For,
  onMount,
  Show,
} from "solid-js";

import { T } from "../../../i18n/index.ts";
import { KeyHints, Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import "../../../panes/pane.css";
import workspaceStyles from "./empty_workspace.module.css";
import { WHAT_KEYS } from "../../../features/serve_panes/pane_map.ts";
import type { PaneView } from "../../../panes/app.ts";
import { moveRow } from "../../../features/sessions/machine_list.ts";
import type {
  MachineChoice,
  NewPaneKind,
} from "../../../features/workspaces/empty_tabs.ts";
import { ICON } from "../sidebar/icons.ts";
import { emptyTabKey } from "./empty_tab-key.ts";
import tabStyles from "./empty_tab.module.css";
import { MachineDot, MachineList } from "./machine_list.tsx";
import { stepMachine } from "../../../features/sessions/machine_step.ts";

// 空のタブ（まだ Pane の無いタブ）を出している間の、右のペインの画面。中に作る Pane の種類とマシンを、ここで選ぶ。
// 種類は一覧で選ぶ（字・j k と Enter・1 回押す）。マシンは Pane ごとに決まるので、つながっているマシンが 2 台以上あるときだけ、下に出して選べる。
// キーはこの画面そのものに置く（リーダーと Shortcut は、いつもどおり Window が先に受ける）。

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
      class={`pane ${tabStyles.tab}`}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      data-place="emptyTab"
      role="region"
      aria-label={T("emptyTab.name")}
      onFocusIn={view.onFocus}
      onMouseDown={(e) => {
        // 画面のどこを押しても、キーは種類の一覧に置く
        // （マシンの一覧と、開け閉めするボタンは、自分で受ける。ほかを押すと一覧は閉じる）
        e.preventDefault();
        if (!(e.target as Element).closest(`.${tabStyles.pick}`)) list.focus();
      }}
    >
      <div class={tabStyles.scroll}>
        <div class={tabStyles.inner}>
          <h1 class={tabStyles.title}>{T("emptyTab.title")}</h1>
          <div
            class={tabStyles.kinds}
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
                  class={tabStyles.kind}
                  role="menuitem"
                  data-selected={at() === i() ? "" : undefined}
                  onPointerEnter={() => setAt(i())}
                  onClick={() => props.onMake(kind)}
                >
                  <span class={`nf ${tabStyles.icon}`} aria-hidden="true">
                    {KIND_ICON[kind]}
                  </span>
                  <span class={tabStyles.name}>
                    {T(`emptyTab.kind.${kind}`)}
                  </span>
                  <Kbd>{WHAT_KEYS[kind]}</Kbd>
                </div>
              )}
            </For>
          </div>
          <MachineField
            machines={props.machines}
            machine={props.machine}
            canPick={canPick()}
            onMachine={props.onMachine}
            focusKinds={() => list.focus()}
          />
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

/** Pane を作るマシンの欄：替える先があるときだけ、マシンの名前（押すと一覧）を出す。選んだマシンが切れていれば、その文も出す。 */
function MachineField(props: {
  machines: readonly MachineChoice[];
  machine: MachineChoice | undefined;
  /** 替える先のマシンがあるか */
  canPick: boolean;
  onMachine: (target: string) => void;
  /** キーを種類の一覧に戻す */
  focusKinds: () => void;
}): JSX.Element {
  /** マシンの一覧を開いているか */
  const [open, setOpen] = createSignal(false);
  return (
    <>
      <Show when={props.canPick && props.machine}>
        {(m) => (
          <div class={tabStyles.machine}>
            <span class={tabStyles.text}>{T("emptyTab.machine")}</span>
            <span class={tabStyles.pick}>
              <button
                type="button"
                tabIndex={-1}
                aria-haspopup="listbox"
                aria-expanded={open() ? "true" : "false"}
                onClick={() => {
                  if (open()) props.focusKinds();
                  else setOpen(true);
                }}
              >
                <MachineDot machine={m()} />
                <span>{m().label}</span>
                <span class={tabStyles.caret} aria-hidden="true">
                  ▾
                </span>
              </button>
              <Show when={open()}>
                <MachineList
                  machines={props.machines}
                  selected={m().target}
                  onChoose={(t) => {
                    props.onMachine(t);
                    props.focusKinds();
                  }}
                  onClose={(byKey) => {
                    setOpen(false);
                    if (byKey) props.focusKinds();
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
          <p class={tabStyles.gone} role="alert">
            {T("emptyTab.machineGone", { machine: m().label })}
          </p>
        )}
      </Show>
    </>
  );
}

// 空のワークスペース（タブが 1 つも無い。#307）を選んでいる間に、右のペインに出す画面。
// タブが無いことと、タブを足す（リーダーの `n`。中に作る Pane の種類は、足した空のタブで選ぶ）・ワークスペースを閉じる（リーダーの `w` で開く
// Dialog の `x`）キーを伝える。
// ほかのワークスペースのターミナルは出さず、キーも送らない。キーはこの画面そのものに置く（リーダーと Shortcut は Dialog が受ける）。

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
      class={`pane ${workspaceStyles.empty}`}
      ref={el}
      tabIndex={-1}
      role="region"
      aria-label={T("emptyWorkspace.title")}
    >
      <div class={workspaceStyles.scroll}>
        <div class={workspaceStyles.inner}>
          <h1 class={workspaceStyles.title}>{T("emptyWorkspace.title")}</h1>
          <p class={workspaceStyles.text}>{T("emptyWorkspace.text")}</p>
          <KeyHints
            items={[
              { keys: keys("n"), label: T("leader.tab.create") },
              {
                keys: keys("w", "x"),
                label: T("emptyWorkspace.closeWorkspace"),
              },
            ]}
          />
          <p class={workspaceStyles.text}>{T("emptyWorkspace.plus")}</p>
        </div>
      </div>
    </div>
  );
}
