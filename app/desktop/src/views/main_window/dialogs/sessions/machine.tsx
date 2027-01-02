// マシンの Dialog。一覧と操作（MachineDialog）、ワークスペースを作るマシンを選ぶ（MachinePicker）、リモートを足す（AddMachine）。
import {
  createMemo,
  createSignal,
  For,
  Show,
  type JSX,
  createEffect,
} from "solid-js";

import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import { T } from "../../../../i18n/index.ts";
import type { SessionState } from "../../../../features/sessions/session.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import {
  ModalCard,
  CardBody,
  CardTitle,
  CardText,
  CardError,
  CardActions,
} from "#support/ui/components/card/card.tsx";
import {
  listStep,
  pickOnlyRows,
} from "../../../../features/commands/place_keys.ts";
import { filterCandidates } from "../../../../features/sessions/machines.ts";
import { stateLabel } from "../../../../features/sessions/status.ts";
import {
  Field,
  Input,
  InlineInput,
} from "#support/ui/components/input/input.tsx";
import { confirmFooter } from "../../../modules/commands/confirm-footer.ts";
import { openKeyList } from "../../../modules/commands/key_list_dialog.tsx";
import { KeyFooter } from "#support/ui/components/key_guide/key_guide.tsx";
import { ConfirmInline } from "#support/ui/components/confirm/confirm.tsx";
import { takeConfirmKey } from "#support/ui/components/confirm/confirm-key.ts";
import { machineDialogFooter } from "./machine-footer.ts";
import {
  canDo,
  machineKey,
  type MachineAction,
  type MachineRow,
  pickerKey,
} from "../../../../features/sessions/machine_list.ts";
import { createRowSelection } from "./row_selection.ts";

// マシンのダイアログ（リーダーの `m`）。すべてのマシンを、つながりの状態とワークスペースの数と一緒に並べ、
// マシンを足す・名前を変える・外す・切る・つなぎ直す（今すぐつなぐ）・ターミナルの始め方を変えるを、キーで行う。
// Enter は、選んだマシンを設定したターミナルのタブ作成を、Workspace switcher で始める（#461。Dialog を開くのは呼んだ側）。
// 足す Dialog と、ターミナルの始め方（始めるフォルダとシェル）を変える Dialog は、これを出したまま、その上に出す（呼んだ側。session_dialogs.tsx）。
// 名前は、選んだ行をその場で入力欄にして変える。外すのは、選んだ行の中で確かめてから（confirm.tsx の ConfirmInline）。
// キーの決まりは machine_list.ts と docs/key-design.md。

const rowId = (i: number) => `machine-dialog-row-${i}`;

/** 名前を変えている行と、断られた理由 */
interface MachineRename {
  target: string;
  error?: string;
}

/** 一覧の 1 行（状態の点・名前・設定ファイルの印・状態・ワークスペースの数）。名前を変えている間は、名前の所が入力欄になる。 */
function MachineRowItem(props: {
  row: MachineRow;
  id: string;
  selected: boolean;
  onPick: () => void;
  /** ダブルクリックした（Enter と同じ） */
  onOpen: () => void;
  /** 名前を変えている行なら、断られた理由（無ければ ""）。変えていなければ undefined */
  editError?: string;
  onRenameSubmit: (name: string) => void;
  onRenameCancel: (byKey: boolean) => void;
  /** 外すかを聞いている行か */
  confirming: boolean;
  onConfirm: (yes: boolean) => void;
}): JSX.Element {
  const r = () => props.row;
  return (
    <li
      id={props.id}
      class="card-row machine-row"
      role="option"
      aria-selected={props.selected ? "true" : "false"}
      data-confirming={props.confirming ? "" : undefined}
      title={r().title || undefined}
      onClick={props.onPick}
      onDblClick={props.onOpen}
    >
      <span class="state-dot" data-health={r().health} aria-hidden="true" />
      <Show
        when={props.editError === undefined}
        fallback={
          <InlineInput
            value={r().label}
            label={T("rename.name")}
            placeholder={T("rename.placeholder", { fallback: r().target })}
            error={props.editError || undefined}
            onSubmit={props.onRenameSubmit}
            onCancel={props.onRenameCancel}
          />
        }
      >
        <span class="card-row-name">
          {r().label}
          <Show when={r().fixed}>
            <span class="machine-row-mark">{T("machineDialog.fixed")}</span>
          </Show>
        </span>
      </Show>
      <Show
        when={!props.confirming}
        fallback={
          <ConfirmInline
            ask={T("confirm.remove")}
            label={T("confirm.removeLabel", { name: r().label })}
            yes={T("confirm.keys.remove")}
            no={T("confirm.keys.no")}
            onYes={() => props.onConfirm(true)}
            onNo={() => props.onConfirm(false)}
          />
        }
      >
        <span class="card-row-state">
          <span role="status">{r().status}</span>
          <Show when={r().countdown}>
            {(c) => (
              <span aria-hidden="true">
                {T("machineDialog.countdownSep")}
                {c()}
              </span>
            )}
          </Show>
        </span>
        <Show when={r().grant}>
          {(time) => (
            <span class="card-row-state machine-row-grant" role="status">
              {T("machineDialog.granted", { time: time() })}
            </span>
          )}
        </Show>
        <Show when={r().micAlways}>
          <span class="card-row-state machine-row-grant">
            {T("machineDialog.micAlways")}
          </span>
        </Show>
        <span class="card-row-state machine-row-count">
          {T("machineDialog.terminalTabs", { n: r().terminalTabs })}
        </span>
      </Show>
    </li>
  );
}

/**
 * マシンのダイアログ。rows のマシンを並べ、選んだマシンへの操作のキー（足す・名前を変える・外す・切る・つなぎ直す）を受ける。
 * 操作そのものと、足す Dialog を出すのは呼んだ側（onAdd・onAct）。名前を変える（onAct の "rename"）と、呼んだ側が renaming を渡し、その行が入力欄になる。
 * 閉じるのも呼んだ側で、このダイアログは Esc と「閉じる」で onCancel を呼ぶだけ（出すのをやめるのは呼んだ側）。
 */
export function MachineDialog(props: {
  rows: MachineRow[];
  /** 開いたときに選んでおくマシン（今のマシン） */
  initial?: string;
  /** 足す（Dialog は呼んだ側が出す） */
  onAdd: () => void;
  /** 今のワークスペースがあるか（無ければ Enter のタブ作成は始めず、理由を出す） */
  hasWorkspace: boolean;
  /** 選んだマシンへの操作。できると確かめたあとで呼ぶ（外すは、人に確かめたあと） */
  onAct: (action: Exclude<MachineAction, "add">, row: MachineRow) => void;
  /** 名前を変えている行（無ければ null か undefined） */
  renaming?: MachineRename | null;
  /** 入力欄で Enter を押した（断るなら、呼んだ側が renaming の error を渡す） */
  onRenameSubmit?: (target: string, name: string) => void;
  /** 入力欄で Esc を押した・フォーカスが外れた */
  onRenameCancel?: () => void;
  onCancel: () => void;
}): JSX.Element {
  const sel = createRowSelection(() => props.rows, props.initial);
  const [note, setNote] = createSignal<string | undefined>();
  let list: HTMLUListElement | undefined;
  /** 外すかを聞いているマシン（一覧から消えたら、聞くのをやめる） */
  const [asking, setAsking] = createSignal<string | undefined>();
  const removing = () => props.rows.find((r) => r.target === asking());
  /** 外すかの問いに答えた（キーでも、行のボタンでも） */
  function answerRemove(r: MachineRow, yes: boolean) {
    setAsking(undefined);
    list?.focus();
    if (yes) props.onAct("remove", r);
  }

  createScrollSelected(
    () => sel.index(),
    (i) => list?.children[i],
  );

  // 名前を決めて入力欄が消えたら、キーを一覧に戻す
  let wasRenaming = false;
  createEffect(() => {
    const now = !!props.renaming;
    if (wasRenaming && !now) queueMicrotask(() => list?.focus());
    wasRenaming = now;
  });

  /** 選んでいるマシンへの操作。始めた（呼んだ側に渡した）ら true。できなければ理由を出し、外すのは先に聞く */
  function act(action: Exclude<MachineAction, "add">): boolean {
    const r = sel.selected();
    if (!r) return false;
    const why = canDo(r, action, props.hasWorkspace);
    if (why) {
      setNote(why);
      return false;
    }
    if (action === "remove") {
      setAsking(r.target);
      return false;
    }
    props.onAct(action, r);
    return true;
  }

  function onKeyDown(e: KeyboardEvent) {
    // 名前の入力欄の中のキーは、入力欄が受ける
    if (e.target instanceof HTMLInputElement) return;
    const asked = removing();
    if (asked) {
      takeConfirmKey(e, {
        yes: () => answerRemove(asked, true),
        no: () => answerRemove(asked, false),
      });
      return;
    }
    const k = machineKey(e);
    if (!k) return;
    e.preventDefault();
    setNote(undefined);
    if (k.kind === "move") {
      sel.move(k.to);
    } else if (k.kind === "help") {
      openKeyList("machines");
    } else if (k.action === "add") {
      props.onAdd();
    } else {
      // Workspace switcher を開く Enter を、ほかのキーの受け手に届かせない（開いた Dialog の作成の確定まで伝わらないように）
      if (act(k.action) && k.action === "newTab") e.stopPropagation();
    }
  }

  return (
    <ModalCard
      label={T("machineDialog.label")}
      width={640}
      closeOnOutside={!props.renaming}
      onCancel={props.onCancel}
      footer={
        // 今効く操作（Enter a r d x c t のうち、選んでいるマシンにできるもの。machine-footer.ts）
        <KeyFooter
          note={
            <Show when={note()}>
              {(n) => <CardText role="alert">{n()}</CardText>}
            </Show>
          }
          rows={
            removing()
              ? confirmFooter(T("confirm.keys.remove"))
              : machineDialogFooter({
                  renaming: !!props.renaming,
                  selected: sel.selected(),
                  hasWorkspace: props.hasWorkspace,
                })
          }
        />
      }
      header={<CardTitle>{T("machineDialog.label")}</CardTitle>}
    >
      <div class="machine-dialog">
        <ul
          class="card-rows"
          data-place="machines"
          tabIndex={0}
          role="listbox"
          aria-label={T("machineDialog.list")}
          aria-activedescendant={
            sel.selected() ? rowId(sel.index()) : undefined
          }
          onKeyDown={onKeyDown}
          ref={(el) => {
            list = el;
            queueMicrotask(() => el.focus());
          }}
        >
          {/* 行は ssh の行き先で対応づける。行のデータは状態の文が変わるたびに作り直されるので、
              データのオブジェクトで対応づけると、名前を打っている入力欄ごと作り直されてしまう */}
          <For each={props.rows.map((r) => r.target)}>
            {(target, i) => (
              <Show when={props.rows.find((r) => r.target === target)}>
                {(r) => (
                  <MachineRowItem
                    row={r()}
                    id={rowId(i())}
                    selected={sel.index() === i()}
                    onPick={() => {
                      // 聞いている間に別の行を押したら、問いをやめてその行を選ぶ
                      if (asking() !== target) setAsking(undefined);
                      sel.pick(i());
                    }}
                    onOpen={() => {
                      if (props.renaming?.target === target || removing())
                        return;
                      setNote(undefined);
                      act("newTab");
                    }}
                    confirming={removing()?.target === target}
                    onConfirm={(yes) => answerRemove(r(), yes)}
                    editError={
                      props.renaming?.target === target
                        ? (props.renaming.error ?? "")
                        : undefined
                    }
                    onRenameSubmit={(name) =>
                      props.onRenameSubmit?.(target, name)
                    }
                    onRenameCancel={() => props.onRenameCancel?.()}
                  />
                )}
              </Show>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}

const pickerRowId = (i: number) => `machine-picker-row-${i}`;

/**
 * ワークスペースを作るマシンを選ぶ Dialog（リーダーの `w n`）。rows のマシンを並べ、j / k で選び、Enter かダブルクリックで
 * onChoose、Esc かボタンで onCancel を呼ぶ。並べるのはつながっているマシンだけで、それを選ぶのは呼んだ側。
 * マシンが 1 つしか無ければ、呼んだ側がこの Dialog を出さずに作る。Dialog のキーは machine_list.ts の pickerKey、決まりは docs/key-design.md。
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
    (i) => document.getElementById(pickerRowId(i)),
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
            sel.selected() ? pickerRowId(sel.index()) : undefined
          }
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        >
          <For each={props.rows}>
            {(r, i) => (
              <li
                id={pickerRowId(i())}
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

// リモートを足す Dialog（左の一覧の一番下の「+ リモートを足す」と、マシンのダイアログ（リーダーの m）の a で出す）。
// ssh の行き先は、~/.ssh/config のホストの候補から選ぶか、打って入れる（打った文字で候補を絞る）。
// 名前は空なら ssh の行き先を使う。「足す」で ssh につなぎ、つながったら呼んだ側がマシンを保存して Dialog を閉じる。
// つないでいる最中は入力を止めて状態を出し、つなげなければ理由を出して、直して足し直せるようにする。

/** 行の id（入力欄の aria-activedescendant で、選んでいる行を読み上げに伝える）。 */
const optionId = (i: number) => `add-machine-option-${i}`;

/**
 * リモートを足す Dialog。candidates は ~/.ssh/config のホストのうち、まだ足していないもの。
 * onSubmit は「足す」で呼ぶ（入れた行き先と名前をそのまま渡す。確かめるのは呼んだ側）。
 * busy の間（つないでいる最中）は入力と「足す」を止める。state はそのときの接続の状態。
 * error は直前に足せなかった理由。onEdit は、行き先か名前を直したときに呼ぶ（呼んだ側が error を消す）。
 * onCancel は「キャンセル」と Esc で呼ぶ。
 */
export function AddMachine(props: {
  candidates: string[];
  busy: boolean;
  state?: SessionState;
  error?: string;
  onEdit: () => void;
  onSubmit: (target: string, name: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const [target, setTarget] = createSignal("");
  const [name, setName] = createSignal("");
  const [active, setActive] = createSignal<number | undefined>();
  const shown = createMemo(() => filterCandidates(props.candidates, target()));

  createScrollSelected(active, (i) => document.getElementById(optionId(i)));

  function editTarget(t: string) {
    setTarget(t);
    setActive(undefined);
    props.onEdit();
  }
  function move(step: number) {
    const n = shown().length;
    if (n === 0) return;
    const cur = active();
    setActive(
      cur === undefined ? (step > 0 ? 0 : n - 1) : (cur + step + n) % n,
    );
  }
  function submit() {
    if (props.busy) return;
    props.onSubmit(target(), name());
  }

  return (
    <ModalCard
      label={T("addMachine.title")}
      onCancel={props.onCancel}
      header={<CardTitle>{T("addMachine.title")}</CardTitle>}
      status={
        <>
          <Show when={props.busy}>
            <CardText role="status">
              {T("addMachine.busy", {
                state: stateLabel(props.state) || T("addMachine.connecting"),
              })}
            </CardText>
          </Show>
          <Show when={props.error}>
            {(e) => <CardError role="alert">{e()}</CardError>}
          </Show>
        </>
      }
      footer={
        <CardActions>
          <Button onClick={props.onCancel}>{T("button.cancel")}</Button>
          <Button variant="primary" busy={props.busy} onClick={submit}>
            {T("addMachine.add")}
          </Button>
        </CardActions>
      }
    >
      <CardBody>
        <Field>
          {T("addMachine.target")}
          <Input
            type="text"
            role="combobox"
            aria-expanded={shown().length > 0 ? "true" : "false"}
            aria-autocomplete="list"
            aria-controls="add-machine-options"
            aria-activedescendant={
              active() !== undefined ? optionId(active()!) : undefined
            }
            placeholder={T("addMachine.targetPlaceholder")}
            value={target()}
            disabled={props.busy}
            spellcheck={false}
            autocapitalize="off"
            onInput={(e) => editTarget(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (isComposingKey(e)) return;
              // ↓ ↑ か Ctrl+J / Ctrl+K で候補を動かす（入力欄に字を打つので、j k は使えない）
              const step =
                e.key === "ArrowDown"
                  ? 1
                  : e.key === "ArrowUp"
                    ? -1
                    : listStep(e);
              if (step !== 0) {
                e.preventDefault();
                move(step);
              } else if (e.key === "Enter") {
                e.preventDefault();
                const i = active();
                if (i !== undefined && shown()[i] !== undefined)
                  editTarget(shown()[i]);
                else submit();
              }
            }}
            autofocus
          />
        </Field>
      </CardBody>
      <Show when={shown().length > 0}>
        <div class="card-section" id="add-machine-list">
          {T("addMachine.candidates")}
        </div>
        <ul
          id="add-machine-options"
          class="card-rows add-machine-rows"
          role="listbox"
          aria-labelledby="add-machine-list"
        >
          <For each={shown()}>
            {(t, i) => (
              <li role="presentation">
                <button
                  type="button"
                  id={optionId(i())}
                  class="card-row"
                  role="option"
                  disabled={props.busy}
                  aria-selected={active() === i() ? "true" : "false"}
                  onClick={() => editTarget(t)}
                >
                  <span class="card-row-name">{t}</span>
                </button>
              </li>
            )}
          </For>
        </ul>
      </Show>
      <CardBody>
        <Field>
          {T("addMachine.name")}
          <Input
            type="text"
            placeholder={T("addMachine.namePlaceholder")}
            value={name()}
            disabled={props.busy}
            onInput={(e) => {
              setName(e.currentTarget.value);
              props.onEdit();
            }}
            onKeyDown={(e) => {
              if (isComposingKey(e)) return;
              if (e.key === "Enter") {
                e.preventDefault();
                submit();
              }
            }}
          />
        </Field>
      </CardBody>
    </ModalCard>
  );
}
