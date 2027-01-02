// DB の接続を選ぶ Dialog（空のタブ（リーダーの `n`）の「DB」・ペインの Dialog の「DB」。#347）。
// Window がつないでいる全部のマシンの kisui serve から集めた接続を 1 つの一覧にし、どのマシンの接続かを右に出す。
// 環境の変種のある接続は、変種ごとに 1 行（`接続 (変種)`）：接続と変種を、この一覧で 1 回で選ぶ。
// 選ぶと、その接続の DB のタブを開く。動かす・決めるキーは、ほかの一覧から選ぶ Dialog と同じ（machineList.ts の pickerKey）。
// a・e・d で、この PC の config.local.toml の接続を足す・直す・消す（#486。apps/db-client/ui/features/pickerKeys.ts）。消すのは、その行の中で確かめてから（ConfirmInline.tsx）。直せない行では、理由を Key footer に出す。
// config.local.toml で登録している行には印を付ける（上書きを消すと config.toml の接続に戻り、印が外れる）。
// 決まりは docs/key-design.md。
import { createScrollSelected } from "#ui-kit/behaviors/scrollSelected.ts";
import { T } from "../i18n/index.ts";
import { createEffect, createSignal, For, on, Show, type JSX } from "solid-js";

import {
  localMark,
  rowEditNote,
  rowEditState,
  type LocalDbConnections,
} from "../features/connectionForm.ts";
import type { DbPicker } from "../features/controller.ts";
import { connectionDetail, type DbChoice } from "../features/connections.ts";
import { dbPickerFooter, dbPickerKey } from "../features/pickerKeys.ts";
import { dbLabel } from "#desktop/features/workspaces/model.ts";
import { takeConfirmKey } from "#ui-kit/components/confirm/confirmKey.ts";
import { confirmFooter } from "#desktop/views/modules/commands/confirmFooter.ts";
import { moveRow } from "#desktop/features/sessions/machineList.ts";
import {
  CardBody,
  CardError,
  CardText,
  CardTitle,
  ModalCard,
} from "#ui-kit/components/card/Card.tsx";
import { ConfirmInline } from "#ui-kit/components/confirm/ConfirmInline.tsx";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import { openKeyList } from "#desktop/views/modules/commands/KeyListDialog.tsx";

const rowId = (i: number) => `db-picker-row-${i}`;

/**
 * 接続を選ぶ Dialog。j / k で選び、Enter かダブルクリックで onChoose、Esc かボタンで onCancel を呼ぶ。
 * a は onAdd、e は選んでいる行で onEdit を呼ぶ（直せない行では呼ばない）。d は、消せる行なら、その行で確かめてから onRemove を呼ぶ（消せなければ理由が返る）。local は手元の PC の設定（読めていなければ undefined）、
 * localError はそれを読めなかった理由。editing の間（足す・直す Dialog を上に出している間）はキーを受けず、閉じたら一覧にキーを戻す。
 */
export function DbConnectionPicker(props: {
  picker: DbPicker;
  local: LocalDbConnections | undefined;
  localError?: string | undefined;
  editing: boolean;
  onChoose: (c: DbChoice) => void;
  onAdd: () => void;
  onEdit: (c: DbChoice | undefined) => void;
  onRemove: (c: DbChoice) => Promise<string[]>;
  onCancel: () => void;
}): JSX.Element {
  const [index, setIndex] = createSignal(0);
  const choices = () => props.picker.choices;
  // 答えたマシンの分が後から足されても、ある行を選ぶ
  const at = () => Math.min(index(), Math.max(0, choices().length - 1));
  const editState = () => rowEditState(choices()[at()], props.local);
  /** 聞いている行 c と一緒に消える行か（変種のある接続は、設定の同じ項目なので、変種の行が全部消える） */
  const goesWith = (x: DbChoice) => {
    const c = removing();
    return (
      !!c && x.target === c.target && x.connection.name === c.connection.name
    );
  };
  const removable = () =>
    editState().kind === "edit" || editState().kind === "removeOnly";
  /** 消すかを聞いている行（一覧から消えたら、聞くのをやめる） */
  const [asking, setAsking] = createSignal<DbChoice | undefined>();
  const removing = () => {
    const c = asking();
    return c && choices().includes(c) ? c : undefined;
  };
  /** 消せなかった理由 */
  const [errors, setErrors] = createSignal<string[]>([]);
  /** 消すかの問いに答えた（キーでも、行のボタンでも） */
  async function answerRemove(c: DbChoice, yes: boolean) {
    setAsking(undefined);
    list?.focus();
    if (yes) setErrors(await props.onRemove(c));
  }
  createScrollSelected(
    () => (choices().length > 0 ? at() : undefined),
    (i) => document.getElementById(rowId(i)),
  );
  let list: HTMLUListElement | undefined;
  createEffect(
    on(
      () => props.editing,
      (now, before) => {
        if (before && !now) list?.focus();
      },
    ),
  );

  function onKeyDown(e: KeyboardEvent) {
    if (props.editing) return;
    const c = removing();
    if (c) {
      takeConfirmKey(e, {
        yes: () => void answerRemove(c, true),
        no: () => void answerRemove(c, false),
      });
      return;
    }
    const k = dbPickerKey(e);
    if (!k) return;
    e.preventDefault();
    setErrors([]);
    if (k.kind === "move") setIndex(moveRow(at(), k.to, choices().length));
    else if (k.kind === "help") openKeyList("dbPicker");
    else if (k.kind === "add") props.onAdd();
    else if (k.kind === "edit") props.onEdit(choices()[at()]);
    else if (k.kind === "remove") {
      if (removable()) setAsking(choices()[at()]);
    } else {
      const c = choices()[at()];
      if (c) props.onChoose(c);
    }
  }

  /** 選んでいる行を直せない理由（行が無い・直せるなら無し） */
  const note = () =>
    choices().length === 0 ? undefined : rowEditNote(editState());

  /** 消すと起きること。上書きを消すと、接続は消えずに config.toml の接続に戻る */
  const removeNote = (c: DbChoice) => {
    const s = rowEditState(c, props.local);
    const overrides =
      (s.kind === "edit" || s.kind === "removeOnly") && s.entry.overrides;
    return [
      choices().filter(goesWith).length > 1
        ? T("dbConn.removeVariants", { name: c.connection.name })
        : "",
      T(overrides ? "dbConn.removeLeadOverride" : "dbConn.removeLead"),
    ].join("");
  };

  return (
    <ModalCard
      label={T("db.picker.label")}
      closeOnOutside
      width={640}
      onCancel={props.onCancel}
      header={<CardTitle>{T("db.picker.title")}</CardTitle>}
      status={
        <Show when={errors().length > 0}>
          <CardError role="alert">
            <For each={errors()}>{(line) => <div>{line}</div>}</For>
          </CardError>
        </Show>
      }
      footer={
        <KeyFooter
          note={
            <Show
              when={removing()}
              fallback={
                <Show when={note()}>{(n) => <CardText>{n()}</CardText>}</Show>
              }
            >
              {(c) => (
                <CardText role="alert" class="confirm-note">
                  {removeNote(c())}
                </CardText>
              )}
            </Show>
          }
          rows={
            removing()
              ? confirmFooter(T("confirm.keys.delete"))
              : dbPickerFooter({
                  editable: editState().kind === "edit",
                  removable: removable(),
                })
          }
        />
      }
    >
      <div class="machine-dialog">
        <ul
          class="card-rows"
          tabIndex={0}
          role="listbox"
          aria-label={T("db.picker.label")}
          aria-busy={props.picker.loading ? "true" : undefined}
          aria-activedescendant={choices().length > 0 ? rowId(at()) : undefined}
          onKeyDown={onKeyDown}
          ref={(el) => {
            list = el;
            queueMicrotask(() => el.focus());
          }}
        >
          <For each={choices()}>
            {(c, i) => (
              <li
                id={rowId(i())}
                class="card-row machine-row"
                role="option"
                aria-selected={at() === i() ? "true" : "false"}
                data-confirming={goesWith(c) ? "" : undefined}
                title={connectionDetail(c.connection)}
                onClick={() => {
                  // 聞いている間に別の行を押したら、問いをやめてその行を選ぶ
                  if (removing() !== c) setAsking(undefined);
                  setErrors([]);
                  setIndex(i());
                }}
                onDblClick={() => {
                  if (!removing()) props.onChoose(c);
                }}
              >
                <span class="card-row-name">
                  {dbLabel(c.connection.name, c.connection.variant)}
                  <span class="machine-row-mark">
                    {connectionDetail(c.connection)}
                  </span>
                  <Show when={localMark(c, props.local)}>
                    <span class="machine-row-mark">
                      {T("dbConn.mark.local")}
                    </span>
                  </Show>
                  <Show when={c.connection.readOnly}>
                    <span class="machine-row-mark">
                      {T("db.picker.readOnly")}
                    </span>
                  </Show>
                </span>
                <Show
                  when={removing() === c}
                  fallback={
                    <span
                      class="card-row-state"
                      style={{
                        "--machine-color": c.color,
                        color: "var(--machine-ink)",
                      }}
                    >
                      {c.machine}
                    </span>
                  }
                >
                  <ConfirmInline
                    ask={T("confirm.delete")}
                    label={T("confirm.deleteLabel", {
                      name: c.connection.name,
                    })}
                    yes={T("confirm.keys.delete")}
                    no={T("confirm.keys.no")}
                    onYes={() => void answerRemove(c, true)}
                    onNo={() => void answerRemove(c, false)}
                  />
                </Show>
              </li>
            )}
          </For>
          <Show when={choices().length === 0}>
            <li class="card-empty" role="presentation">
              {props.picker.loading
                ? T("db.picker.loading")
                : T("db.picker.empty")}
            </li>
          </Show>
        </ul>
        <Show
          when={
            (!props.picker.loading && choices().length === 0) ||
            props.picker.notes.length > 0 ||
            props.localError
          }
        >
          <CardBody>
            <Show when={!props.picker.loading && choices().length === 0}>
              <p class="card-text">{T("db.picker.emptyHint")}</p>
            </Show>
            <For each={props.picker.notes}>
              {(n) => <p class="card-text">{n}</p>}
            </For>
            <Show when={props.localError}>
              {(e) => <p class="card-text">{e()}</p>}
            </Show>
          </CardBody>
        </Show>
      </div>
    </ModalCard>
  );
}
