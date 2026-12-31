import { createSignal, For, Show, type JSX } from "solid-js";

import { pickOnlyRows } from "../../../../features/commands/placeKeys.ts";
import {
  moveRow,
  pickerKey,
} from "../../../../features/sessions/machineList.ts";
import type { TabItem } from "../../../../features/workspaces/rows.ts";
import { T } from "../../../../i18n/index.ts";
import { CardTitle, ModalCard } from "#ui-kit/components/card/Card.tsx";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import { createScrollSelected } from "#ui-kit/behaviors/scrollSelected.ts";
import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";

const rowId = (i: number) => `beside-row-${i}`;

/**
 * 選んだペインの隣に出すタブを選ぶ Dialog（ペインの Dialog の `s` `m` と向き。#753）。同じワークスペースの、今出していないタブを、
 * サイドバーと同じ並びで出す。j / k で選び、Enter かダブルクリックで onChoose、Esc かボタンで onCancel を呼ぶ。キーは、タブを移す先を
 * 選ぶ Dialog（TabMovePicker.tsx）と同じ（machineList.ts の pickerKey）。
 */
export function BesidePicker(props: {
  tabs: readonly TabItem[];
  /** 決めたタブの key */
  onChoose: (key: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const [index, setIndex] = createSignal(0);
  // 出している間に行が減っても（タブのシェルが終わったなど）、ある行を選ぶ
  const at = () => Math.min(index(), Math.max(0, props.tabs.length - 1));
  const selected = () => (props.tabs.length > 0 ? at() : undefined);
  createScrollSelected(selected, (i) => document.getElementById(rowId(i)));

  function onKeyDown(e: KeyboardEvent) {
    const k = pickerKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "move") setIndex(moveRow(at(), k.to, props.tabs.length));
    else if (k.kind === "help") openKeyList("picker");
    else {
      const t = props.tabs[at()];
      if (t) props.onChoose(t.key);
    }
  }

  return (
    <ModalCard
      label={T("besidePick.label")}
      closeOnOutside
      width={560}
      onCancel={props.onCancel}
      header={<CardTitle>{T("besidePick.title")}</CardTitle>}
      footer={<KeyFooter rows={pickOnlyRows(T("besidePick.foot"))} />}
    >
      <div class="machine-dialog">
        <ul
          class="card-rows"
          tabIndex={0}
          role="listbox"
          aria-label={T("besidePick.label")}
          aria-activedescendant={
            selected() === undefined ? undefined : rowId(at())
          }
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={props.tabs}>
            {(t, i) => (
              <li
                id={rowId(i())}
                class="card-row machine-row"
                role="option"
                aria-selected={at() === i() ? "true" : "false"}
                onClick={() => setIndex(i())}
                onDblClick={() => props.onChoose(t.key)}
              >
                <span class="card-row-name">{t.title}</span>
                <Show when={t.machine}>
                  {(m) => <span class="card-row-state">{m().name}</span>}
                </Show>
              </li>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}
