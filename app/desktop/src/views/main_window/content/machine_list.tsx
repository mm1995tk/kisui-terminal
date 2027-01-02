// 空のタブの画面（empty.tsx の EmptyTab）で、Pane を作るマシンを選ぶ一覧。
import { createSignal, For, untrack, type JSX } from "solid-js";

import type { MachineChoice } from "../../../features/workspaces/empty_tabs.ts";
import { T } from "../../../i18n/index.ts";
import { machineListKey } from "./empty_tab-key.ts";
import styles from "./empty_tab.module.css";
import {
  firstMachine,
  machineIndex,
  stepMachine,
} from "../../../features/sessions/machine_step.ts";

/**
 * マシンの一覧（マシンのボタンの上に開く）。開くと自分にフォーカスを取り、j k（↓ ↑）で選び、Enter か行を押して onChoose、Esc か、一覧の外へ
 * フォーカスが出たら onClose を呼ぶ。選んでいる位置は target で持つ（決めるまでは、呼んだ側の選びを変えない）。
 */
export function MachineList(props: {
  machines: readonly MachineChoice[];
  /** 開いたときに選んでおくマシンの target */
  selected: string | undefined;
  onChoose: (target: string) => void;
  /** byKey は Esc でやめたとき（キーを種類の一覧に戻すかを、呼んだ側が決める） */
  onClose: (byKey: boolean) => void;
}): JSX.Element {
  const targets = () => props.machines.map((m) => m.target);
  // 選んでいたマシンが切れて候補に無ければ、先頭から
  const [cursor, setCursor] = createSignal(
    firstMachine(untrack(targets), props.selected),
  );

  function onKey(e: KeyboardEvent) {
    // 種類の一覧のキーに届かせない
    e.stopPropagation();
    const k = machineListKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "move") setCursor(stepMachine(targets(), cursor(), k.to));
    else if (k.kind === "close") props.onClose(true);
    else {
      const m = props.machines[machineIndex(targets(), cursor())];
      if (m) props.onChoose(m.target);
    }
  }

  return (
    <ul
      class={styles.machines}
      role="listbox"
      tabIndex={0}
      aria-label={T("emptyTab.machine")}
      onKeyDown={onKey}
      onFocusOut={() => props.onClose(false)}
      // 一覧の行を押しても、フォーカスは一覧に置いたまま
      onPointerDown={(e) => e.preventDefault()}
      ref={(el) => queueMicrotask(() => el.focus())}
    >
      <For each={props.machines}>
        {(m) => (
          <li
            role="option"
            aria-selected={cursor() === m.target ? "true" : "false"}
            onPointerEnter={() => setCursor(m.target)}
            onClick={() => props.onChoose(m.target)}
          >
            <MachineDot machine={m} />
            <span>{m.label}</span>
          </li>
        )}
      </For>
    </ul>
  );
}

/** マシンの丸（マシンの色。つながっていなければ、枠だけ）。 */
export function MachineDot(props: { machine: MachineChoice }): JSX.Element {
  return (
    <span
      class={styles.dot}
      data-up={props.machine.up ? "" : undefined}
      style={{ "--machine-color": props.machine.color }}
      aria-hidden="true"
    />
  );
}
