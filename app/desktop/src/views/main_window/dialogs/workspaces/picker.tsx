// 一覧から 1 つを選ぶ Dialog。作るワークスペースの種類（WorkspaceKindPicker）と、タブを移す先（TabMovePicker）。
import { createSignal, For, type JSX } from "solid-js";

import { T } from "../../../../i18n/index.ts";
import { KeyFooter } from "#support/ui/components/key_guide/key_guide.tsx";
import { ModalCard, CardTitle } from "#support/ui/components/card/card.tsx";
import { pickOnlyRows } from "../../../../features/commands/place_keys.ts";
import { openKeyList } from "../../../modules/commands/key_list_dialog.tsx";
import {
  moveRow,
  pickerKey,
} from "../../../../features/sessions/machine_list.ts";
import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import type { Row } from "../../../../features/workspaces/rows.ts";

/** 作るワークスペースの種類。 */
type WorkspaceKind = "terminal" | "browser";

const KINDS: readonly WorkspaceKind[] = ["terminal", "browser"];

const kindRowId = (i: number) => `kind-picker-row-${i}`;

/**
 * ワークスペースの種類（ターミナルかブラウザか）を選ぶ Dialog（リーダーの `w n`。内蔵ブラウザを有効にしているとき。#257）。
 * j / k で選び、Enter かダブルクリックで onChoose、Esc かボタンで onCancel を呼ぶ。
 * Dialog のキーは、マシンを選ぶ Dialog（machine.tsx の MachinePicker）と同じ（machine_list.ts の pickerKey）。決まりは docs/key-design.md。
 */
export function WorkspaceKindPicker(props: {
  onChoose: (kind: WorkspaceKind) => void;
  onCancel: () => void;
}): JSX.Element {
  const [index, setIndex] = createSignal(0);
  const label = (k: WorkspaceKind) => T(`kindPicker.${k}`);

  function onKeyDown(e: KeyboardEvent) {
    const k = pickerKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "move") setIndex((i) => moveRow(i, k.to, KINDS.length));
    else if (k.kind === "help") openKeyList("picker");
    else props.onChoose(KINDS[index()]);
  }

  return (
    <ModalCard
      label={T("kindPicker.label")}
      closeOnOutside
      width={560}
      onCancel={props.onCancel}
      footer={<KeyFooter rows={pickOnlyRows(T("kindPicker.foot.kind"))} />}
      header={<CardTitle>{T("kindPicker.title")}</CardTitle>}
    >
      <div class="machine-dialog">
        <ul
          class="card-rows"
          tabIndex={0}
          role="listbox"
          aria-label={T("kindPicker.label")}
          aria-activedescendant={kindRowId(index())}
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={KINDS}>
            {(k, i) => (
              <li
                id={kindRowId(i())}
                class="card-row machine-row"
                role="option"
                aria-selected={index() === i() ? "true" : "false"}
                onClick={() => setIndex(i())}
                onDblClick={() => props.onChoose(k)}
              >
                <span class="card-row-name">{label(k)}</span>
              </li>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}

const moveRowId = (i: number) => `tab-move-row-${i}`;

/**
 * タブを移す先のワークスペースを選ぶ Dialog（リーダーの `t m`。#308）。rows のワークスペース（今のワークスペースを除いたもの。
 * 除くのは呼んだ側）を、サイドバーと同じ並びで出す。空のワークスペースも並ぶ。j / k で選び、Enter かダブルクリックで onChoose、
 * Esc かボタンで onCancel を呼ぶ。Dialog のキーは、マシンを選ぶ Dialog（machine.tsx の MachinePicker）と同じ（machine_list.ts の pickerKey）。決まりは docs/key-design.md。
 */
export function TabMovePicker(props: {
  /** 移すタブの名前 */
  title: string;
  /** 移す先に選べるワークスペース */
  rows: readonly Row[];
  onChoose: (gws: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const [index, setIndex] = createSignal(0);
  // 出している間に行が減っても（ほかの GUI がワークスペースを閉じたなど）、ある行を選ぶ
  const at = () => Math.min(index(), Math.max(0, props.rows.length - 1));
  createScrollSelected(
    () => (props.rows.length > 0 ? at() : undefined),
    (i) => document.getElementById(moveRowId(i)),
  );

  function onKeyDown(e: KeyboardEvent) {
    const k = pickerKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "move") setIndex(moveRow(at(), k.to, props.rows.length));
    else if (k.kind === "help") openKeyList("picker");
    else {
      const r = props.rows[at()];
      if (r) props.onChoose(r.gws);
    }
  }

  return (
    <ModalCard
      label={T("tabMove.label")}
      closeOnOutside
      width={560}
      onCancel={props.onCancel}
      header={
        <CardTitle>{T("tabMove.title", { title: props.title })}</CardTitle>
      }
      footer={<KeyFooter rows={pickOnlyRows(T("tabMove.foot.to"))} />}
    >
      <div class="machine-dialog">
        <ul
          class="card-rows"
          tabIndex={0}
          role="listbox"
          aria-label={T("tabMove.label")}
          aria-activedescendant={
            props.rows.length > 0 ? moveRowId(at()) : undefined
          }
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={props.rows}>
            {(r, i) => (
              <li
                id={moveRowId(i())}
                class="card-row machine-row"
                role="option"
                aria-selected={at() === i() ? "true" : "false"}
                onClick={() => setIndex(i())}
                onDblClick={() => props.onChoose(r.gws)}
              >
                <span class="card-row-name">{r.band.title}</span>
                <span
                  class="card-row-state"
                  title={T("switcher.tabCount", { n: r.tabs.items.length })}
                >
                  {r.tabs.items.length}
                </span>
              </li>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}
