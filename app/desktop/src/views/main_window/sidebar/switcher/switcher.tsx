// Workspace switcher の、ワークスペースの列（WorkspaceColumn）と、その下の Key footer（SwitcherFooter）。
import { Show, type JSX, For, onCleanup } from "solid-js";

import { CardText } from "#support/ui/components/card/card.tsx";
import { KeyFooter, Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import { closeLossText } from "../../../modules/closing/close_loss_text.ts";
import { switcherFooter, numberAt } from "./switcher-key.ts";
import { glass } from "#support/ui/components/glass/glass.tsx";
import "./switcher.css";
import { T } from "../../../../i18n/index.ts";
import { ICON } from "../icons.ts";
import type { Row } from "../../../../features/workspaces/rows.ts";
import type { Health } from "../../../../features/workspaces/machine_bands.ts";
import { InlineInput } from "#support/ui/components/input/input.tsx";
import { askedIn } from "../../../../features/workspaces/close_ask.ts";
import { ConfirmInline } from "#support/ui/components/confirm/confirm.tsx";
import { RowNumber } from "../workspaces/parts.tsx";
import { type Switcher, rowId } from "./create_switcher.ts";

// Workspace switcher（リーダーの w）のワークスペースの一覧：サイドバーの中身が右へずれて空いた所に出す、ワークスペースの一覧。状態は持たない（create_switcher.ts）。

const healthLabel = (h: Health): string => T(`health.${h}`);

/** 名前を変えている行の入力欄の状態 */
export interface RowEdit {
  /** 今の名前 */
  current: string;
  /** 名前が空のときの、番号の名前 */
  auto: string;
  /** 断られた理由 */
  error?: string;
}

/**
 * 行の右端：鉛筆（名前を変える）と ✕（閉じる）。どの行にもいつも出す。名前を変えている間は出さず、閉じる確認の間は、代わりに問い（ConfirmInline）を出す。
 */
function RowActions(props: {
  row: Row;
  editing: boolean;
  confirming: boolean;
  onRename: () => void;
  onClose: () => void;
  onConfirm: (yes: boolean) => void;
}): JSX.Element {
  const r = () => props.row;
  return (
    <Show
      when={props.confirming}
      fallback={
        <Show when={!props.editing}>
          <button
            type="button"
            class="switch-btn"
            tabIndex={-1}
            aria-label={T("sidebar.renameBand", { title: r().band.title })}
            title={`${T("sidebar.rename")} (r)`}
            onClick={(e) => {
              e.stopPropagation();
              props.onRename();
            }}
          >
            <span class="nf" aria-hidden="true">
              {ICON.pencil}
            </span>
          </button>
          <button
            type="button"
            class="switch-btn"
            tabIndex={-1}
            aria-label={T("sidebar.closeBand", { title: r().band.title })}
            title={`${T("sidebar.closeWorkspace")} (x)`}
            onClick={(e) => {
              e.stopPropagation();
              props.onClose();
            }}
          >
            <span class="nf" aria-hidden="true">
              {ICON.close}
            </span>
          </button>
        </Show>
      }
    >
      <ConfirmInline
        ask={T("confirm.close")}
        label={T("confirm.closeLabel", { name: r().band.title })}
        yes={T("confirm.keys.close")}
        no={T("confirm.keys.no")}
        onYes={() => props.onConfirm(true)}
        onNo={() => props.onConfirm(false)}
      />
    </Show>
  );
}

/**
 * 左の 1 行：つかむ所・マシンの色の丸・名前・鉛筆と ✕。
 * 名前を変えている間は名前の所が入力欄になり、閉じる確認の間は鉛筆と ✕ の所に問いが出て、行が赤くなる。
 * 1 回押すと選び（onPress）、ダブルクリックで開く（onOpen）。
 */
function SwitcherRow(props: {
  id: string;
  row: Row;
  selected: boolean;
  edit?: RowEdit;
  confirming: boolean;
  /** タブをつかんでいる間、つかんだときのワークスペースの行か（点線で囲む） */
  heldFrom?: boolean;
  /** タブをつかんでいる間、移す先に選んでいる行か（「ここの一番後ろに入る →」を出す） */
  dropHere?: boolean;
  /** 行の右に出す番号（押すとその行へ移るキー） */
  number?: number;
  /** 押した（選ぶ） */
  onPress: () => void;
  /** ダブルクリックした（開く。Enter と同じ） */
  onOpen: () => void;
  /** つかむ所を押した */
  onGrab: (e: PointerEvent) => void;
  onRename: () => void;
  onClose: () => void;
  /** 閉じる確認に、マウスで答えた */
  onConfirm: (yes: boolean) => void;
  onRenameSubmit: (name: string) => void;
  onRenameCancel: (byKey: boolean) => void;
}): JSX.Element {
  const r = () => props.row;
  // つかむ所を押して、同じ行の別の所で離すと、click は両方を含むこの li で起きる（つかむ所の stopPropagation は届かない）。
  // 並べ替えのつもりで行を選ばないよう、つかむ所から始まった押し方の click は捨てる
  let fromGrip = false;
  return (
    <li
      id={props.id}
      class="card-row switch-row"
      role="option"
      data-gws={r().gws}
      data-current={r().band.focused ? "" : undefined}
      data-held-from={props.heldFrom ? "" : undefined}
      data-confirming={props.confirming ? "" : undefined}
      data-numbered={props.number !== undefined ? "" : undefined}
      aria-selected={props.selected ? "true" : "false"}
      onPointerDown={(e) => {
        fromGrip = e.target instanceof Element && !!e.target.closest(".grip");
      }}
      onClick={() => {
        if (fromGrip) {
          fromGrip = false;
          return;
        }
        props.onPress();
      }}
      onDblClick={(e) => {
        // つかむ所と、鉛筆・✕ を続けて押しただけのときは開かない
        if (e.target instanceof Element && !e.target.closest(".grip, button"))
          props.onOpen();
      }}
    >
      <span
        class="grip"
        data-grab=""
        aria-hidden="true"
        onPointerDown={(e) => props.onGrab(e)}
        onClick={(e) => e.stopPropagation()}
      />
      <span
        class="switch-dot"
        data-health={r().health}
        style={{ "--machine-color": r().color }}
        role="img"
        aria-label={healthLabel(r().health)}
        title={`${r().machine ? `${r().machine} · ` : ""}${healthLabel(r().health)}`}
      />
      <Show
        when={props.edit}
        fallback={
          <span class="card-row-name">
            {r().band.title}
            <Show when={props.dropHere}>
              <span class="switch-drop-here">{T("switcher.dropHere")}</span>
            </Show>
          </span>
        }
      >
        {(edit) => (
          <InlineInput
            value={edit().current}
            label={T("sidebar.nameLabel")}
            placeholder={T("sidebar.namePlaceholder", { auto: edit().auto })}
            error={edit().error}
            onSubmit={props.onRenameSubmit}
            onCancel={props.onRenameCancel}
          />
        )}
      </Show>
      <Show when={props.number}>{(n) => <RowNumber n={n()} />}</Show>
      <RowActions
        row={r()}
        editing={!!props.edit}
        confirming={props.confirming}
        onRename={props.onRename}
        onClose={props.onClose}
        onConfirm={props.onConfirm}
      />
    </li>
  );
}

/**
 * ワークスペースの列：見出しと、全ワークスペースの行と、その下の「ワークスペースを作る」（押すと、一覧の下端が名前の入力欄になる）。
 * 状態と操作は create_switcher.ts が持つ。
 */
export function WorkspaceColumn(props: { switcher: Switcher }): JSX.Element {
  // 部品は作り直さないので、持ち物は 1 回だけ取り出す
  const s = props.switcher;
  const held = () => s.hold.held();
  onCleanup(() => s.bindList(undefined));
  return (
    <div class="card switcher-rows" {...glass("on")}>
      <div class="switcher-title">{T("switcher.title")}</div>
      <ul
        class="card-rows"
        role="listbox"
        aria-label={T("switcher.title")}
        ref={(el) => s.bindList(el)}
      >
        <For each={s.rows()}>
          {(r, i) => (
            <SwitcherRow
              id={rowId(i())}
              row={r}
              selected={s.index() === i()}
              edit={s.editing()?.gws === r.gws ? s.editing() : undefined}
              confirming={askedIn(s.asking(), r.gws) !== undefined}
              heldFrom={held()?.from === r.gws}
              dropHere={
                !!held() &&
                s.activeCol() === "ws" &&
                s.index() === i() &&
                held()?.from !== r.gws
              }
              number={s.numbered() === "ws" ? numberAt(i()) : undefined}
              onPress={() => s.pressRow(r)}
              onOpen={() => s.openRow(r)}
              onGrab={(e) => s.grab(e, r.gws)}
              onRename={() => s.startRename(r)}
              onClose={() => s.startClose(r)}
              onConfirm={s.answerAsk}
              onRenameSubmit={s.submitRename}
              onRenameCancel={s.cancelRename}
            />
          )}
        </For>
        <Show when={s.rows().length === 0 && !s.creating()}>
          <li class="card-empty">{T("switcher.empty")}</li>
        </Show>
        <Show when={s.creating()}>
          {(c) => (
            <li class="card-row switch-row switch-create">
              <InlineInput
                value=""
                label={T("sidebar.nameLabel")}
                placeholder={T("sidebar.namePlaceholder", { auto: c().auto })}
                error={c().error}
                onSubmit={s.submitCreate}
                onCancel={s.cancelCreate}
              />
            </li>
          )}
        </Show>
      </ul>
      <button
        type="button"
        class="switch-new"
        tabIndex={-1}
        onClick={() => s.startCreate()}
      >
        <span>+ {T("switcher.new")}</span>
        <Kbd>n</Kbd>
      </button>
    </div>
  );
}

// Workspace switcher の Key footer。ワークスペースの一覧の下に、今キーの効く列の操作を出す。

/** ワークスペースの一覧の下に置く Key footer。 */
export function SwitcherFooter(props: { switcher: Switcher }): JSX.Element {
  const ask = () => props.switcher.asking();
  return (
    <div class="card switcher-footer" {...glass("on")}>
      <KeyFooter
        note={
          // ワークスペースの行には、失うものの文を置く幅が無いので、ここに出す（タブの行は、行のすぐ下に出る）
          <Show when={ask()?.key === undefined && closeLossText(ask()?.losses)}>
            {(n) => (
              <CardText role="alert" class="confirm-note">
                {n()}
              </CardText>
            )}
          </Show>
        }
        rows={switcherFooter(props.switcher.footerState())}
      />
    </div>
  );
}
