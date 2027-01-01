// マシンのダイアログ（リーダーの `m`）。すべてのマシンを、つながりの状態とワークスペースの数と一緒に並べ、
// マシンを足す・名前を変える・外す・切る・つなぎ直す（今すぐつなぐ）・ターミナルの始め方を変えるを、キーで行う。
// Enter は、選んだマシンを設定したターミナルのタブ作成を、Workspace switcher で始める（#461。Dialog を開くのは呼んだ側）。
// 足す Dialog と、ターミナルの始め方（始めるフォルダとシェル）を変える Dialog は、これを出したまま、その上に出す（呼んだ側。SessionDialogs.tsx）。
// 名前は、選んだ行をその場で入力欄にして変える。外すのは、選んだ行の中で確かめてから（ConfirmInline.tsx）。
// キーの決まりは machineList.ts と docs/key-design.md。
import { createScrollSelected } from "#ui-kit/behaviors/scrollSelected.ts";
import { T } from "../../../../i18n/index.ts";
import { createEffect, createSignal, For, Show, type JSX } from "solid-js";

import { confirmFooter } from "../../../modules/commands/confirmFooter.ts";
import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import {
  ModalCard,
  CardTitle,
  CardText,
} from "#ui-kit/components/card/Card.tsx";
import { ConfirmInline } from "#ui-kit/components/confirm/ConfirmInline.tsx";
import { takeConfirmKey } from "#ui-kit/components/confirm/confirmKey.ts";
import { machineDialogFooter } from "./machineFooter.ts";
import {
  canDo,
  machineKey,
  type MachineAction,
  type MachineRow,
} from "../../../../features/sessions/machineList.ts";
import { InlineInput } from "#ui-kit/components/input/InlineInput.tsx";
import { createRowSelection } from "./rowSelection.ts";

const rowId = (i: number) => `machine-dialog-row-${i}`;

/** 名前を変えている行と、断られた理由 */
export interface MachineRename {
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
        // 今効く操作（Enter a r d x c t のうち、選んでいるマシンにできるもの。machineFooter.ts）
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
