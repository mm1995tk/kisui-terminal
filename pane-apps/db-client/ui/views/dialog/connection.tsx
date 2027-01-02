// DB の接続の Dialog：選ぶ Dialog（DbConnectionPicker）と、この PC の接続を足す・直す Dialog（DbConnectionEditor）。
import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import { T } from "../../i18n/index.ts";
import { createEffect, createSignal, For, on, Show, type JSX } from "solid-js";

import {
  localMark,
  rowEditNote,
  rowEditState,
  type DbConnectionFields,
  type LocalDbConnections,
} from "../../features/connection_form.ts";
import type { DbPicker } from "../../features/controller.ts";
import { connectionDetail, type DbChoice } from "../../features/connections.ts";
import { dbPickerFooter, dbPickerKey } from "../../features/picker-keys.ts";
import { dbLabel } from "#desktop/features/workspaces/model.ts";
import { takeConfirmKey } from "#support/ui/components/confirm/confirm-key.ts";
import { confirmFooter } from "#desktop/views/modules/commands/confirm-footer.ts";
import { moveRow } from "#desktop/features/sessions/machine_list.ts";
import {
  CardActions,
  CardBody,
  CardError,
  CardText,
  CardTitle,
  ModalCard,
} from "#support/ui/components/card/card.tsx";
import { ConfirmInline } from "#support/ui/components/confirm/confirm.tsx";
import { KeyFooter } from "#support/ui/components/key_guide/key_guide.tsx";
import { openKeyList } from "#desktop/views/modules/commands/key_list_dialog.tsx";
import { choiceKeyValue } from "#desktop/features/commands/choice_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import type { DbConnForm } from "../../features/connection-controller.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import {
  ChoiceField,
  Field,
  Input,
} from "#support/ui/components/input/input.tsx";

// DB の接続を選ぶ Dialog（空のタブ（リーダーの `n`）の「DB」・ペインの Dialog の「DB」。#347）。
// Window がつないでいる全部のマシンの kisui serve から集めた接続を 1 つの一覧にし、どのマシンの接続かを右に出す。
// 環境の変種のある接続は、変種ごとに 1 行（`接続 (変種)`）：接続と変種を、この一覧で 1 回で選ぶ。
// 選ぶと、その接続の DB のタブを開く。動かす・決めるキーは、ほかの一覧から選ぶ Dialog と同じ（machine_list.ts の pickerKey）。
// a・e・d で、この PC の config.local.toml の接続を足す・直す・消す（#486。pane-apps/db-client/ui/features/picker-keys.ts）。消すのは、その行の中で確かめてから（confirm.tsx）。直せない行では、理由を Key footer に出す。
// config.local.toml で登録している行には印を付ける（上書きを消すと config.toml の接続に戻り、印が外れる）。
// 決まりは docs/key-design.md。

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

// この PC の DB の接続を足す・直す Dialog（接続を選ぶ Dialog の a・e で、その上に出す。#486）。消すのは、接続を選ぶ Dialog の行で確かめる。
// 入力欄は（名前・種類・ホスト・ポート・ユーザー・データベース・TLS・認証局・読み取り専用）。パスワードの欄は無い（つなぐときに聞く）。
// 空の欄は書かない（kisui の既定になる）。「Save」で呼んだ側が config.local.toml に書き、書けたら Dialog を閉じる。
// 書けなければ理由（kisui の確かめと同じキーと理由）を出して、直して保存し直せるようにする。決まりは pane-apps/db-client/ui/features/connection_form.ts。

const TLS_MODES = ["prefer", "disable", "require", "verify"] as const;
const TLS_LABEL = {
  prefer: "dbConn.tls.prefer",
  disable: "dbConn.tls.disable",
  require: "dbConn.tls.require",
  verify: "dbConn.tls.verify",
} as const;

/** Kind の選択肢（値は config.local.toml の kind。名前は製品名なので翻訳しない） */
const KINDS = [
  { value: "postgres", key: "p", label: "PostgreSQL" },
  { value: "mysql", key: "m", label: "MySQL" },
];

/** TLS の選択肢（枠の中は値そのまま。選んでいる間、枠の下に出す文は表から引く） */
const tlsOptions = () =>
  TLS_MODES.map((m) => ({
    value: m,
    key: m[0]!,
    label: m,
    description: T(TLS_LABEL[m]),
  }));

/** 入力欄 1 つの名前（i18n のキーの末尾と、DbConnectionFields のキー）。 */
type TextKey = "name" | "host" | "port" | "user" | "database" | "tlsCa";

/**
 * 足す・直す Dialog。onSubmit は「Save」と Enter で呼ぶ（入れた字をそのまま渡す。確かめるのは native 側）。
 * busy の間（書いている最中）は入力とボタンを止める。onCancel は「Cancel」と Esc で呼ぶ。
 */
export function DbConnectionEditor(props: {
  form: DbConnForm;
  onSubmit: (fields: DbConnectionFields) => void;
  onCancel: () => void;
}): JSX.Element {
  // Dialog は開くたびに作り直すので、初めの値は 1 回だけ読む
  const [fields, setFields] = createSignal<DbConnectionFields>({
    ...props.form.fields,
  });
  const set = <K extends keyof DbConnectionFields>(
    k: K,
    v: DbConnectionFields[K],
  ) => setFields((f) => ({ ...f, [k]: v }));
  const title = () =>
    T(props.form.mode === "add" ? "dbConn.title.add" : "dbConn.title.edit");

  function submit() {
    if (props.form.busy) return;
    props.onSubmit(fields());
  }
  function onKeyDown(e: KeyboardEvent) {
    if (isComposingKey(e)) return;
    if (e.key === "Enter") {
      e.preventDefault();
      submit();
    }
  }

  const text = (k: TextKey, placeholder?: string, first = false) => (
    <Field>
      {T(`dbConn.field.${k}`)}
      <Input
        type="text"
        inputMode={k === "port" ? "numeric" : undefined}
        placeholder={placeholder}
        value={fields()[k]}
        disabled={props.form.busy}
        autocomplete="off"
        spellcheck={false}
        onInput={(e) => set(k, e.currentTarget.value)}
        onKeyDown={onKeyDown}
        autofocus={first}
      />
    </Field>
  );

  return (
    <ModalCard
      label={title()}
      onCancel={props.onCancel}
      header={<CardTitle>{title()}</CardTitle>}
      status={
        <Show when={props.form.errors.length > 0}>
          <CardError role="alert">
            <For each={props.form.errors}>{(line) => <div>{line}</div>}</For>
          </CardError>
        </Show>
      }
      footer={
        <CardActions>
          <Button onClick={props.onCancel}>{T("button.cancel")}</Button>
          <Button variant="primary" busy={props.form.busy} onClick={submit}>
            {T("dbConn.save")}
          </Button>
        </CardActions>
      }
    >
      <CardBody>
        <CardText>{T("dbConn.lead")}</CardText>
        {text("name", undefined, true)}
        <ChoiceField
          label={T("dbConn.field.kind")}
          options={KINDS}
          value={fields().kind}
          pickKey={(e, cur) => choiceKeyValue(e, KINDS, cur)}
          disabled={props.form.busy}
          onChange={(v) => set("kind", v)}
          onEnter={submit}
        />
        {text("host", T("dbConn.placeholder.host"))}
        {text("port", T("dbConn.placeholder.port"))}
        {text("user")}
        {text("database", T("dbConn.placeholder.database"))}
        <ChoiceField
          label={T("dbConn.field.tls")}
          options={tlsOptions()}
          value={fields().tls}
          pickKey={(e, cur) => choiceKeyValue(e, tlsOptions(), cur)}
          disabled={props.form.busy}
          onChange={(v) => set("tls", v)}
          onEnter={submit}
        />
        <Show when={fields().tls === "verify" || fields().tlsCa !== ""}>
          {text("tlsCa", T("dbConn.placeholder.tlsCa"))}
        </Show>
        <label class="card-check">
          <input
            type="checkbox"
            checked={fields().readOnly}
            disabled={props.form.busy}
            onChange={(e) => set("readOnly", e.currentTarget.checked)}
          />
          {T("dbConn.field.readOnly")}
        </label>
      </CardBody>
    </ModalCard>
  );
}
