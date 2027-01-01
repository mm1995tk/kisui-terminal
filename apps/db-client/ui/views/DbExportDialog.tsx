// DB のタブの結果の書き出しの Dialog（DB のタブの Dialog（リーダーの `a`）の `e`。#349・#458）。形（CSV・TSV・JSON）と書き出し先（クリップボード・ファイル）の組を、
// 1 つの一覧から選ぶ。Dialog のキーは、ほかの一覧から選ぶ Dialog と同じ（machineList.ts の pickerKey）。決まりは docs/key-design.md。
import { T } from "../i18n/index.ts";
import { createSignal, For, type JSX } from "solid-js";

import { pickOnlyRows } from "#desktop/features/commands/placeKeys.ts";
import type { DbExportAsk } from "../features/exportController.ts";
import {
  EXPORT_CHOICES,
  exportNoteKeys,
  type ExportChoice,
} from "../features/export.ts";
import { moveRow, pickerKey } from "#desktop/features/sessions/machineList.ts";
import {
  CardText,
  CardTitle,
  ModalCard,
} from "#ui-kit/components/card/Card.tsx";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import { openKeyList } from "#desktop/views/modules/commands/KeyListDialog.tsx";

const rowId = (i: number) => `db-export-row-${i}`;

/** 書き出しの Dialog。j / k で選び、Enter かダブルクリックで onChoose、Esc かボタンで onCancel を呼ぶ。 */
export function DbExportDialog(props: {
  ask: DbExportAsk;
  onChoose: (c: ExportChoice) => void;
  onCancel: () => void;
}): JSX.Element {
  const [index, setIndex] = createSignal(0);

  function onKeyDown(e: KeyboardEvent) {
    const k = pickerKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "move")
      setIndex(moveRow(index(), k.to, EXPORT_CHOICES.length));
    else if (k.kind === "help") openKeyList("picker");
    else props.onChoose(EXPORT_CHOICES[index()]!);
  }

  return (
    <ModalCard
      label={T("db.export.label")}
      closeOnOutside
      onCancel={props.onCancel}
      header={
        <CardTitle>{T("db.export.title", { n: props.ask.rows })}</CardTitle>
      }
      footer={<KeyFooter rows={pickOnlyRows(T("db.export.foot.format"))} />}
    >
      <div class="machine-dialog">
        <For each={exportNoteKeys(props.ask)}>
          {(k) => <CardText role="note">{T(k)}</CardText>}
        </For>
        <ul
          class="card-rows"
          tabIndex={0}
          role="listbox"
          aria-label={T("db.export.label")}
          aria-activedescendant={rowId(index())}
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={EXPORT_CHOICES}>
            {(c, i) => (
              <li
                id={rowId(i())}
                class="card-row machine-row"
                role="option"
                aria-selected={index() === i() ? "true" : "false"}
                onClick={() => setIndex(i())}
                onDblClick={() => props.onChoose(c)}
              >
                <span class="card-row-name">{c.format.toUpperCase()}</span>
                <span class="card-row-state">
                  {c.target === "clipboard"
                    ? T("db.export.clipboard")
                    : T("db.export.file")}
                </span>
              </li>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}
