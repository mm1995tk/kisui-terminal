// Workspace context の一覧の Dialog（リーダーの `r`。#607）。今のワークスペースに登録した URL と、フォルダへのパスを並べる。
// j k / ↓ ↑ で選び、Enter で開く（URL はそのワークスペースの新しい Browser tab、パスはそのマシンの新しい Terminal tab）、
// p でパスを今出している Terminal tab のペインを分けて開く（そのタブのマシンのパスだけ。#610）、o で URL を OS のブラウザで開く、y で URL かパスをコピーする、a で足す、d で消す（y / n で確かめる）。
// 行には、題だけでなく、実際の URL・マシンとパスを出す（開く前に、何が開くかが見える）。
// キーの判定は features/workspace-context/items.ts の contextKey、`?` の一覧の表は placeKeys.ts の workspaceContext、
// Key footer に出す今効く操作は contextFooter.ts。開く・覚えるのは呼んだ側（features/workspace-context/store.ts）。
import { createScrollSelected } from "../../components/scrollSelected.ts";
import { T } from "../../../i18n/index.ts";
import { createSignal, For, Show, type JSX } from "solid-js";

import { moveRow } from "../../../features/sessions/machineList.ts";
import {
  contextConfirmKey,
  contextEntryKey,
  contextKey,
  itemFromEntry,
  itemText,
  kindOfEntry,
  sameItem,
  type ContextAction,
  type ContextItem,
  type ContextMachine,
  type ContextOpen,
} from "../../../features/workspace-context/items.ts";
import type { ContextMachineChoice } from "../../../features/workspace-context/store.ts";
import {
  ModalCard,
  CardBody,
  CardError,
  CardText,
  CardTitle,
} from "../../components/Card.tsx";
import { Field, Input } from "../../components/Field.tsx";
import { KeyFooter } from "../../components/KeyFooter.tsx";
import { openKeyList } from "../commands/KeyListDialog.tsx";
import { contextDialogFooter } from "./contextFooter.ts";
import styles from "./WorkspaceContextDialog.module.css";

const rowId = (i: number) => `workspace-context-row-${i}`;

/** 行の右に出す、実際の URL・マシンとパス（題が無い行は、題の所に URL かパスが出ているので、重ねて出さない）。 */
function targetText(
  item: ContextItem,
  machineOf: (target: string) => ContextMachine | undefined,
): string {
  if (item.kind === "url") return item.title ? item.url : "";
  const m = machineOf(item.machine);
  // 今のマシンの一覧に無いマシンは、覚えている ssh の行き先のまま出し、無いことを添える
  const label = m
    ? m.label
    : T("workspaceContext.machineGone", { machine: item.machine });
  return item.title ? `${label}: ${item.path}` : label;
}

/** 一覧の 1 行（種類の札・題（無ければ URL かパス）・実際の URL か、マシンとパス）。 */
function ContextRow(props: {
  item: ContextItem;
  id: string;
  selected: boolean;
  machineOf: (target: string) => ContextMachine | undefined;
  onPick: () => void;
  onOpen: () => void;
}): JSX.Element {
  const it = () => props.item;
  const target = () => targetText(it(), props.machineOf);
  return (
    <li
      id={props.id}
      class={`card-row ${styles.row}`}
      role="option"
      aria-selected={props.selected ? "true" : "false"}
      title={[it().title, itemText(it())].filter(Boolean).join("\n")}
      onClick={props.onPick}
      onDblClick={props.onOpen}
    >
      <span class={styles.kind}>
        {T(
          it().kind === "url"
            ? "workspaceContext.kind.url"
            : "workspaceContext.kind.path",
        )}
      </span>
      <span class="card-row-name">{it().title || itemText(it())}</span>
      <Show when={target()}>
        <span class={`card-row-state ${styles.target}`}>{target()}</span>
      </Show>
    </li>
  );
}

/** 足す入力欄（URL かパス・題・パスのときのマシン）。Enter で登録し、Esc でやめる（Esc は Dialog が受ける）。 */
function AddForm(props: {
  machines: readonly ContextMachineChoice[];
  defaultMachine: string;
  /** 登録する。登録できなければ理由を返す */
  onAdd: (item: ContextItem) => Promise<string | undefined>;
  /** 登録できた */
  onAdded: (item: ContextItem) => void;
  /** 登録できなかった理由を出す・消す（出すのは Dialog の status の段。中身がスクロールしても見えたままにする） */
  onError: (why: string | undefined) => void;
}): JSX.Element {
  const [entry, setEntry] = createSignal("");
  const [title, setTitle] = createSignal("");
  // 初めに選んでおくのは、そのワークスペースのマシン（一覧に無ければ先頭）
  const [machine, setMachine] = createSignal(
    props.machines.some((m) => m.target === props.defaultMachine)
      ? props.defaultMachine
      : props.machines[0]?.target,
  );
  const setError = (why: string | undefined) => props.onError(why);
  const [busy, setBusy] = createSignal(false);
  const isPath = () => kindOfEntry(entry()) === "path";

  async function submit() {
    if (busy()) return;
    const made = itemFromEntry(entry(), title(), machine());
    if ("error" in made) {
      setError(made.error);
      return;
    }
    setBusy(true);
    const why = await props.onAdd(made.item);
    setBusy(false);
    if (why) setError(why);
    else props.onAdded(made.item);
  }

  function onKeyDown(e: KeyboardEvent) {
    if (contextEntryKey(e) !== "submit") return;
    e.preventDefault();
    // この Enter を、ほかのキーの受け手に届かせない（登録のあとに戻る一覧が、同じ Enter で項目を開かないように）
    e.stopPropagation();
    void submit();
  }

  return (
    <CardBody onKeyDown={onKeyDown}>
      <CardText>{T("workspaceContext.add.lead")}</CardText>
      <Field>
        {T("workspaceContext.add.entry")}
        <Input
          type="text"
          spellcheck={false}
          autocomplete="off"
          placeholder={T("workspaceContext.add.entryPlaceholder")}
          value={entry()}
          disabled={busy()}
          onInput={(e) => {
            setEntry(e.currentTarget.value);
            setError(undefined);
          }}
          ref={(el) => queueMicrotask(() => el.focus())}
        />
      </Field>
      <Field>
        {T("workspaceContext.add.title")}
        <Input
          type="text"
          autocomplete="off"
          placeholder={T("workspaceContext.add.titlePlaceholder")}
          value={title()}
          disabled={busy()}
          onInput={(e) => {
            setTitle(e.currentTarget.value);
            setError(undefined);
          }}
        />
      </Field>
      <Show when={isPath()}>
        <Field>
          {T("workspaceContext.add.machine")}
          <select
            class="card-input"
            value={machine() ?? ""}
            disabled={busy()}
            onChange={(e) => setMachine(e.currentTarget.value)}
          >
            <For each={props.machines}>
              {(m) => <option value={m.target}>{m.label}</option>}
            </For>
          </select>
        </Field>
      </Show>
    </CardBody>
  );
}

/**
 * Workspace context の一覧の Dialog。items が undefined なら読み込み中、failed なら読めなかった。
 * 開く・コピー・足す・消すそのものは呼んだ側がする（onOpen・onCopy・onAdd・onRemove）。この Dialog は、できない操作を
 * 呼ばずに理由を出す（cannotDo）。Esc は、足す入力欄・消す問いを出していればそれをやめ、そうでなければ onCancel を呼ぶ。
 */
export function WorkspaceContextDialog(props: {
  /** ワークスペースの、画面に出す名前 */
  name: string;
  /** 項目（足した順。undefined は読み込み中） */
  items: readonly ContextItem[] | undefined;
  failed: boolean;
  /** パスのマシンに選べるもの */
  machines: readonly ContextMachineChoice[];
  /** パスのマシンに、初めに選んでおくもの（そのワークスペースのマシン） */
  defaultMachine: string;
  machineOf: (target: string) => ContextMachine | undefined;
  /** 選んでいる項目に、操作が今できないなら、その理由（できるなら null） */
  cannotDo: (item: ContextItem, action: ContextAction) => string | null;
  /** 開く（how が external なら、URL を OS のブラウザで。pane なら、パスを今のタブのペインで） */
  onOpen: (item: ContextItem, how: ContextOpen) => void;
  onCopy: (item: ContextItem) => void;
  /** 足す。足せなければ理由を返す */
  onAdd: (item: ContextItem) => Promise<string | undefined>;
  /** 消す。消せなければ理由を返す */
  onRemove: (item: ContextItem) => Promise<string | undefined>;
  onCancel: () => void;
}): JSX.Element {
  const [sel, setSel] = createSignal(0);
  const [adding, setAdding] = createSignal(false);
  /** 消してよいかを聞いている項目 */
  const [removing, setRemoving] = createSignal<ContextItem | undefined>();
  const [note, setNote] = createSignal<string | undefined>();
  /** 足す入力欄で、登録できなかった理由 */
  const [addError, setAddError] = createSignal<string | undefined>();
  let list: HTMLUListElement | undefined;
  const shown = () => props.items ?? [];
  const index = () => Math.max(0, Math.min(sel(), shown().length - 1));
  const selected = (): ContextItem | undefined => shown()[index()];
  const mode = () => (adding() ? "adding" : removing() ? "confirming" : "list");

  createScrollSelected(index, (i) => list?.children[i]);

  /** 選んでいる項目に操作を行う。できなければ、理由を Key footer の上に出す。 */
  function act(action: ContextAction, item: ContextItem | undefined) {
    if (!item) return;
    const why = props.cannotDo(item, action);
    if (why) {
      setNote(why);
      return;
    }
    if (action === "open" || action === "pane" || action === "external")
      props.onOpen(item, action);
    else if (action === "copy") props.onCopy(item);
    else setRemoving(item);
  }

  function onKeyDown(e: KeyboardEvent) {
    const asked = removing();
    if (asked) {
      // 聞いている間は、y と n だけを受ける（Esc は Dialog が受けて、やめる）
      const k = contextConfirmKey(e);
      if (!k) return;
      e.preventDefault();
      setRemoving(undefined);
      if (k === "yes")
        void props.onRemove(asked).then((why) => {
          if (why) setNote(why);
        });
      return;
    }
    const k = contextKey(e);
    if (!k) return;
    e.preventDefault();
    setNote(undefined);
    if (k.kind === "move") setSel(moveRow(index(), k.to, shown().length));
    else if (k.kind === "help") openKeyList("workspaceContext");
    else if (k.kind === "add") {
      // 読めていない間は足さない（読めないまま覚えると、覚えていたものを消してしまう）
      if (props.items === undefined)
        setNote(
          T(
            props.failed
              ? "workspaceContext.empty.failed"
              : "workspaceContext.empty.loading",
          ),
        );
      else setAdding(true);
    } else act(k.action, selected());
  }

  /** Esc：足す入力欄・消す問いを出していれば、それをやめる。そうでなければ Dialog を閉じる。 */
  function cancel() {
    if (adding()) {
      setAdding(false);
      setAddError(undefined);
    } else if (removing()) setRemoving(undefined);
    else props.onCancel();
  }

  const emptyText = () =>
    props.failed
      ? T("workspaceContext.empty.failed")
      : props.items === undefined
        ? T("workspaceContext.empty.loading")
        : T("workspaceContext.empty.none");

  return (
    <ModalCard
      label={T("workspaceContext.title")}
      width={640}
      onCancel={cancel}
      header={<CardTitle>{T("workspaceContext.title")}</CardTitle>}
      status={
        <Show when={adding() && addError()}>
          {(why) => <CardError role="alert">{why()}</CardError>}
        </Show>
      }
      footer={
        <KeyFooter
          note={
            <>
              <Show when={removing()} keyed>
                {(item) => (
                  <CardText role="alert">
                    {T("workspaceContext.confirmRemove", {
                      name: item.title || itemText(item),
                    })}
                  </CardText>
                )}
              </Show>
              <Show when={note()}>
                {(n) => <CardText role="alert">{n()}</CardText>}
              </Show>
            </>
          }
          rows={contextDialogFooter({
            mode: mode(),
            selected: selected(),
            cannotDo: props.cannotDo,
          })}
        />
      }
    >
      <CardBody>
        <CardText>{T("workspaceContext.lead", { name: props.name })}</CardText>
      </CardBody>
      <Show
        when={!adding()}
        fallback={
          <AddForm
            machines={props.machines}
            defaultMachine={props.defaultMachine}
            onAdd={props.onAdd}
            onError={setAddError}
            onAdded={(item) => {
              setAdding(false);
              // 足した（か、題を書き換えた）項目を選ぶ
              const at = shown().findIndex((x) => sameItem(x, item));
              if (at >= 0) setSel(at);
            }}
          />
        }
      >
        <ul
          class={`card-rows ${styles.rows}`}
          tabIndex={0}
          role="listbox"
          aria-label={T("workspaceContext.list")}
          aria-activedescendant={selected() ? rowId(index()) : undefined}
          onKeyDown={onKeyDown}
          ref={(el) => {
            list = el;
            queueMicrotask(() => el.focus());
          }}
        >
          <For
            each={shown()}
            fallback={<li class="card-empty">{emptyText()}</li>}
          >
            {(item, i) => (
              <ContextRow
                item={item}
                id={rowId(i())}
                selected={index() === i()}
                machineOf={props.machineOf}
                onPick={() => {
                  setSel(i());
                  setNote(undefined);
                }}
                onOpen={() => act("open", item)}
              />
            )}
          </For>
        </ul>
      </Show>
    </ModalCard>
  );
}
