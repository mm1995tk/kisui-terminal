import { createScrollSelected } from "#ui-kit/behaviors/scrollSelected.ts";
import { T } from "../../../../i18n/index.ts";
import { For, type JSX } from "solid-js";

import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import { ModalCard, CardTitle } from "#ui-kit/components/card/Card.tsx";
import { pickOnlyRows } from "../../../../features/commands/placeKeys.ts";
import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";
import {
  pickerKey,
  type MachineRow,
} from "../../../../features/sessions/machineList.ts";
import { createRowSelection } from "./rowSelection.ts";

const rowId = (i: number) => `machine-picker-row-${i}`;

/**
 * ワークスペースを作るマシンを選ぶ Dialog（リーダーの `w n`）。rows のマシンを並べ、j / k で選び、Enter かダブルクリックで
 * onChoose、Esc かボタンで onCancel を呼ぶ。並べるのはつながっているマシンだけで、それを選ぶのは呼んだ側。
 * マシンが 1 つしか無ければ、呼んだ側がこの Dialog を出さずに作る。Dialog のキーは machineList.ts の pickerKey、決まりは docs/key-design.md。
 */
export function MachinePicker(props: {
  rows: MachineRow[];
  /** 開いたときに選んでおくマシン（今のマシン） */
  initial?: string;
  onChoose: (target: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const sel = createRowSelection(() => props.rows, props.initial);
  createScrollSelected(
    () => (sel.selected() ? sel.index() : undefined),
    (i) => document.getElementById(rowId(i)),
  );

  function onKeyDown(e: KeyboardEvent) {
    const k = pickerKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "move") sel.move(k.to);
    else if (k.kind === "help") openKeyList("picker");
    else {
      const r = sel.selected();
      if (r) props.onChoose(r.target);
    }
  }

  return (
    <ModalCard
      label={T("picker.label")}
      closeOnOutside
      width={560}
      onCancel={props.onCancel}
      footer={<KeyFooter rows={pickOnlyRows(T("picker.foot.machine"))} />}
      header={<CardTitle>{T("picker.title")}</CardTitle>}
    >
      <div class="machine-dialog">
        <ul
          class="card-rows"
          tabIndex={0}
          role="listbox"
          aria-label={T("machineDialog.list")}
          aria-activedescendant={
            sel.selected() ? rowId(sel.index()) : undefined
          }
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={props.rows}>
            {(r, i) => (
              <li
                id={rowId(i())}
                class="card-row machine-row"
                role="option"
                aria-selected={sel.index() === i() ? "true" : "false"}
                onClick={() => sel.pick(i())}
                onDblClick={() => props.onChoose(r.target)}
              >
                <span
                  class="state-dot"
                  data-health={r.health}
                  aria-hidden="true"
                />
                <span class="card-row-name">{r.label}</span>
              </li>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}
