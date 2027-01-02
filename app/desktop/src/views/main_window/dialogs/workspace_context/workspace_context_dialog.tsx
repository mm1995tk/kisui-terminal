// Workspace context と Global context の一覧の Dialog（リーダーの `r`・`g`。#607）。今のワークスペースに登録した URL と、フォルダへのパスを並べる。
// 項目は 2 つの区画に分ける：今のワークスペースのものと、Global context（どのワークスペースにも属さず、どのワークスペースからも読む。#736）。
// `r` はワークスペースの行、`g` は Global context の行を選んで開く。選ぶ・開く・直す・消すは、どちらの区画でも同じ。足す a m は、選んでいる行の区画に足す
// （空の区画には、選べる行を 1 つ出す）。
// j k / ↓ ↑ で選び、Enter で開く（URL はそのワークスペースの新しい Browser tab、パスはそのマシンの新しい Terminal tab）、
// p でパスを今出している Terminal tab のペインを分けて開く（そのタブのマシンのパスだけ。#610）、o で URL を OS のブラウザで開く、y で URL かパスをコピーする、a で足す、d で消す（y / n で確かめる）。
// e で直す（URL とパスは、足すのと同じ入力欄に今のものを入れて出す。場所は変えない）。
// メモ（#612）は、Enter でプレビューし、e で題を直してから $EDITOR で書き、m で足す（題を打つと、そのまま書き始める）。プレビューのコマンドが無く、
// $EDITOR が shj でもなければ、中身を Markdown として描かずに文字のまま一覧の中に出し、設定でプレビューのコマンドを指定できることも出す
// （中身は文字として出す。HTML として読ませない。制御文字を落とし、長さを切るのは memoShownText）。
// 行には、題だけでなく、実際の URL・マシンとパスを出す（開く前に、何が開くかが見える）。
// キーの判定は features/workspace_context/keys.ts の contextKey、`?` の一覧の表は place_keys.ts の workspaceContext、
// Key footer に出す今効く操作は context-footer.ts。開く・覚えるのは呼んだ側（features/workspace_context/store.ts）。
import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import { T } from "../../../../i18n/index.ts";
import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Match,
  Show,
  Switch,
  type JSX,
} from "solid-js";

import { takeConfirmKey } from "#support/ui/components/confirm/confirm-key.ts";
import { moveRow } from "../../../../features/sessions/machine_list.ts";
import type {
  ContextAction,
  ContextMachine,
  ContextOpen,
} from "../../../../features/workspace_context/actions.ts";
import {
  itemFromEntry,
  itemText,
  keepTitleFrom,
  kindOfEntry,
  sameItem,
  type ContextItem,
  type ContextScope,
} from "../../../../features/workspace_context/items.ts";
import {
  contextEntryKey,
  contextKey,
  memoViewKey,
} from "../../../../features/workspace_context/keys.ts";
import {
  contextLines,
  type ContextLine,
  type ContextRow as Row,
} from "../../../../features/workspace_context/lines.ts";
import { MAX_MEMO_SHOWN } from "../../../../features/workspace_context/memo.ts";
import type { Saved } from "../../../../features/workspace_context/saved.ts";
import type {
  ContextMachineChoice,
  MemoShown,
} from "../../../../features/workspace_context/store.ts";
import {
  ModalCard,
  CardBody,
  CardError,
  CardText,
  CardTitle,
} from "#support/ui/components/card/card.tsx";
import { Field, Input } from "#support/ui/components/input/input.tsx";
import { Badge } from "#support/ui/components/badge/badge.tsx";
import { KeyFooter } from "#support/ui/components/key_guide/key_guide.tsx";
import { ConfirmInline } from "#support/ui/components/confirm/confirm.tsx";
import { openKeyList } from "../../../modules/commands/key_list_dialog.tsx";
import { contextDialogFooter } from "./context-footer.ts";
import styles from "./workspace_context_dialog.module.css";

const rowId = (i: number) => `workspace-context-row-${i}`;

const sameRow = (a: Row, b: Row): boolean =>
  a.scope === b.scope && sameItem(a.item, b.item);

/** Dialog が出しているもの。一度に 1 つだけ出す（入力欄を 2 つ重ねたり、消す問いとメモの中身を同時に出したりしない） */
type DialogView =
  | { kind: "list" }
  /** 消してよいかを聞いている */
  | { kind: "confirming"; row: Row }
  /** 一覧の中に出しているメモの中身（#612） */
  | {
      kind: "viewing";
      scope: ContextScope;
      shown: Extract<MemoShown, { kind: "text" }>;
    }
  | { kind: "adding"; scope: ContextScope }
  /** メモの題を打っている（#612） */
  | { kind: "addingMemo"; scope: ContextScope }
  /** 直している項目（URL かパス。一覧の `e`） */
  | {
      kind: "editing";
      scope: ContextScope;
      item: Extract<ContextItem, { kind: "url" | "path" }>;
    }
  /** 題を直しているメモ（メモの `e`。Enter で題を覚えて、$EDITOR で書き始める） */
  | {
      kind: "editingMemo";
      scope: ContextScope;
      item: Extract<ContextItem, { kind: "memo" }>;
    };

/** 入力欄を出しているもの */
const FORMS: ReadonlySet<DialogView["kind"]> = new Set([
  "adding",
  "addingMemo",
  "editing",
  "editingMemo",
]);

/** 行の右に出す、実際の URL・マシンとパス（題が無い行は、題の所に URL かパスが出ているので、重ねて出さない）。 */
function targetText(
  item: ContextItem,
  machineOf: (target: string) => ContextMachine | undefined,
): string {
  if (item.kind === "url") return item.title ? item.url : "";
  if (item.kind === "memo") return "";
  const m = machineOf(item.machine);
  // 今のマシンの一覧に無いマシンは、覚えている ssh の行き先のまま出し、無いことを添える
  const label = m
    ? m.label
    : T("workspaceContext.machineGone", { machine: item.machine });
  return item.title ? `${label}: ${item.path}` : label;
}

/**
 * 一覧の 1 行（種類の札・題（無ければ URL かパス）・実際の URL か、マシンとパス）。
 * 消すかを聞いている間（removing）は、行を赤くし、右に問いを出す（ConfirmInline。何を消すかを、その行の上で見せる）。
 */
function ContextRow(props: {
  item: ContextItem;
  id: string;
  selected: boolean;
  removing: boolean;
  machineOf: (target: string) => ContextMachine | undefined;
  onPick: () => void;
  onOpen: () => void;
  /** 消すかの問いに、マウスで答えた */
  onConfirm: (yes: boolean) => void;
}): JSX.Element {
  const it = () => props.item;
  const target = () => targetText(it(), props.machineOf);
  return (
    <li
      id={props.id}
      class={`card-row ${styles.row}`}
      role="option"
      aria-selected={props.selected ? "true" : "false"}
      data-confirming={props.removing ? "" : undefined}
      title={[it().title, itemText(it())].filter(Boolean).join("\n")}
      onClick={props.onPick}
      onDblClick={props.onOpen}
    >
      <Badge>
        {T(
          it().kind === "url"
            ? "workspaceContext.kind.url"
            : it().kind === "memo"
              ? "workspaceContext.kind.memo"
              : "workspaceContext.kind.path",
        )}
      </Badge>
      <span class="card-row-name">{it().title || itemText(it())}</span>
      <Show when={target()}>
        <span class={`card-row-state ${styles.target}`}>{target()}</span>
      </Show>
      <Show when={props.removing}>
        <ConfirmInline
          ask={T("confirm.delete")}
          label={T("confirm.deleteLabel", {
            name: it().title || itemText(it()),
          })}
          yes={T("confirm.keys.delete")}
          no={T("confirm.keys.no")}
          onYes={() => props.onConfirm(true)}
          onNo={() => props.onConfirm(false)}
        />
      </Show>
    </li>
  );
}

/**
 * 足す・直す入力欄（URL かパス・題・パスのときのマシン）。Enter で登録し、Esc でやめる（Esc は Dialog が受ける）。
 * initial があれば直す（一覧の `e`）：初めに、その URL かパス・題・マシンを入れておく。
 */
function AddForm(props: {
  machines: readonly ContextMachineChoice[];
  defaultMachine: string;
  /** 直す項目（URL かパス）。足すときは undefined */
  initial?: Extract<ContextItem, { kind: "url" | "path" }>;
  /** 登録する。登録できなければ理由を、登録できたら覚えた項目（native 側が正しい形に直したあとの値）を返す */
  onAdd: (item: ContextItem) => Promise<Saved | undefined>;
  /** 登録できた（item は覚えた項目） */
  onAdded: (item: ContextItem) => void;
  /** 登録できなかった理由を出す・消す（出すのは Dialog の status の段。中身がスクロールしても見えたままにする） */
  onError: (why: string | undefined) => void;
}): JSX.Element {
  const init = props.initial;
  const [entry, setEntry] = createSignal(
    init ? (init.kind === "url" ? init.url : init.path) : "",
  );
  const [title, setTitle] = createSignal(init?.title ?? "");
  // 初めに選んでおくのは、直すパスのマシンか、そのワークスペースのマシン（一覧に無ければ先頭）
  const first = init?.kind === "path" ? init.machine : props.defaultMachine;
  const [machine, setMachine] = createSignal(
    props.machines.some((m) => m.target === first)
      ? first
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
    // 直すときは、題を変えていなければ、ページから取った題の印を残す
    const item = init ? keepTitleFrom(init, made.item) : made.item;
    setBusy(true);
    const done = await props.onAdd(item);
    setBusy(false);
    if (done && "error" in done) setError(done.error);
    else props.onAdded(done?.item ?? item);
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
      <CardText>
        {T(init ? "workspaceContext.edit.lead" : "workspaceContext.add.lead")}
      </CardText>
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
 * 題だけの入力欄。メモを足す（#612。Enter で登録して書き始める）のと、メモを直す（メモの `e`。initial に今の題を入れておき、
 * Enter で題を覚えて書き始める）のに使う。
 * Esc でやめる（Esc は Dialog が受ける）。
 */
function TitleForm(props: {
  /** 入力欄の上に出す案内 */
  lead: string;
  /** 初めに入れておく題 */
  initial?: string;
  /** 決める。できなければ理由を返す */
  onAdd: (title: string) => Promise<string | undefined>;
  onError: (why: string | undefined) => void;
}): JSX.Element {
  const [title, setTitle] = createSignal(props.initial ?? "");
  const [busy, setBusy] = createSignal(false);

  async function submit() {
    if (busy()) return;
    setBusy(true);
    const why = await props.onAdd(title());
    setBusy(false);
    if (why) props.onError(why);
  }

  function onKeyDown(e: KeyboardEvent) {
    if (contextEntryKey(e) !== "submit") return;
    e.preventDefault();
    // この Enter を、ほかのキーの受け手に届かせない
    e.stopPropagation();
    void submit();
  }

  return (
    <CardBody onKeyDown={onKeyDown}>
      <CardText>{props.lead}</CardText>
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
            props.onError(undefined);
          }}
          ref={(el) => queueMicrotask(() => el.focus())}
        />
      </Field>
    </CardBody>
  );
}

/**
 * メモの中身を、Markdown として描かずに文字のまま出す（#612。プレビューのコマンドが無く、$EDITOR が shj でもないとき）。
 * 中身は Solid の文字として入れる（HTML として読ませない）。設定でプレビューのコマンドを指定できることも一緒に出す。
 * e でそのメモを書く。Esc は Dialog が受けて、一覧に戻る。
 */
function MemoView(props: {
  shown: Extract<MemoShown, { kind: "text" }>;
  onEdit: () => void;
}): JSX.Element {
  function onKeyDown(e: KeyboardEvent) {
    if (memoViewKey(e) !== "edit") return;
    e.preventDefault();
    props.onEdit();
  }
  return (
    <CardBody>
      <CardText>{T("workspaceContext.memo.hint")}</CardText>
      <pre
        class={styles.memo}
        tabIndex={0}
        aria-label={T("workspaceContext.memo.text")}
        onKeyDown={onKeyDown}
        ref={(el) => queueMicrotask(() => el.focus())}
      >
        {props.shown.text}
      </pre>
      <Show when={props.shown.truncated}>
        <CardText>
          {T("workspaceContext.memo.truncated", { max: MAX_MEMO_SHOWN })}
        </CardText>
      </Show>
    </CardBody>
  );
}

/**
 * Workspace context の一覧の Dialog。items が undefined なら読み込み中、failed なら読めなかった。
 * 開く・コピー・足す・消すそのものは呼んだ側がする（onOpen・onCopy・onAdd・onRemove）。この Dialog は、できない操作を
 * 呼ばずに理由を出す（cannotDo）。Esc は、入力欄・メモの中身・消す問いを出していればそれをやめ、そうでなければ onCancel を呼ぶ。
 * 頼んだことの答えを待つ間は、キーで出しているものを変えず、Esc は onCancel を呼ぶ。
 */
export function WorkspaceContextDialog(props: {
  /** ワークスペースの、画面に出す名前 */
  name: string;
  /** 項目（足した順。undefined は読み込み中） */
  items: readonly ContextItem[] | undefined;
  /** Global context の項目（足した順。undefined は読み込み中） */
  globalItems: readonly ContextItem[] | undefined;
  /** 初めに選んでおく区画 */
  start: ContextScope;
  failed: boolean;
  /** パスのマシンに選べるもの */
  machines: readonly ContextMachineChoice[];
  /** パスのマシンに、初めに選んでおくもの（そのワークスペースのマシン） */
  defaultMachine: string;
  machineOf: (target: string) => ContextMachine | undefined;
  /** 選んでいる項目に、操作が今できないなら、その理由（できるなら null） */
  cannotDo: (item: ContextItem, action: ContextAction) => string | null;
  /** 開く（how が external なら、URL を OS のブラウザで。pane なら、パスを今のタブのペインで） */
  onOpen: (item: ContextItem, how: ContextOpen, scope: ContextScope) => void;
  onCopy: (item: ContextItem) => void;
  /** 足す。足せなければ理由を、足せたら覚えた項目を返す */
  onAdd: (item: ContextItem, scope: ContextScope) => Promise<Saved | undefined>;
  /** 消す。消せなければ理由を返す */
  onRemove: (
    item: ContextItem,
    scope: ContextScope,
  ) => Promise<string | undefined>;
  /** 項目 old を next に置き換える（直す）。置き換えられなければ理由を、置き換えたら覚えた項目を返す */
  onReplace: (
    old: ContextItem,
    next: ContextItem,
    scope: ContextScope,
  ) => Promise<Saved | undefined>;
  /** メモをプレビューする（#612）。中身を一覧の中に出すときは text が返る。書き始めるのは onEditMemo だけ */
  onPreviewMemo: (item: ContextItem, scope: ContextScope) => Promise<MemoShown>;
  /** メモ item の題を title に直して（変えたときだけ覚える）、書き始める。できなければ理由を返す */
  onEditMemo: (
    item: ContextItem,
    title: string,
    scope: ContextScope,
  ) => Promise<string | undefined>;
  /** 題 title のメモを足して、書き始める（#612）。できなければ理由を返す */
  onAddMemo: (
    title: string,
    scope: ContextScope,
  ) => Promise<string | undefined>;
  onCancel: () => void;
}): JSX.Element {
  /** 選んでいる行の番号。まだ選んでいなければ undefined（start の区画の最初の行） */
  const [sel, setSel] = createSignal<number | undefined>();
  /** 今出しているもの（一覧・消す問い・メモの中身・入力欄のどれか 1 つ） */
  const [view, setView] = createSignal<DialogView>({ kind: "list" });
  /**
   * 頼んだことの答えを待っているか（足す・直す・消す・メモを開く）。待つ間は、キーで出しているものを変えない
   * （答えが届いたときに、出しているものが頼んだときのままになるように）。Esc は Dialog を閉じる（答えは呼んだ側が捨てる）。
   */
  const [waiting, setWaiting] = createSignal(false);
  /** f の答えを待つ間、waiting を立てる */
  async function wait<R>(f: () => Promise<R>): Promise<R> {
    setWaiting(true);
    try {
      return await f();
    } finally {
      setWaiting(false);
    }
  }
  /** 入力欄を出しているか（足す・メモを足す・直す・メモを直す） */
  const typing = () => FORMS.has(view().kind);
  const [note, setNote] = createSignal<string | undefined>();
  /** 足す入力欄で、登録できなかった理由 */
  const [addError, setAddError] = createSignal<string | undefined>();
  /** 出しているものを替える（入力欄の理由は消す） */
  function show(v: DialogView) {
    setAddError(undefined);
    setView(v);
  }
  const rowsOf = (
    scope: ContextScope,
    items: readonly ContextItem[] | undefined,
  ): Row[] => (items ?? []).map((item) => ({ scope, item }));
  const mine = createMemo(() => rowsOf("workspace", props.items));
  const global = createMemo(() => rowsOf("global", props.globalItems));
  /** 選べる行と、区画ごとの最初の行の番号 */
  const lines = createMemo(() =>
    contextLines(props.items ?? [], props.globalItems ?? []),
  );
  const shown = () => lines().all;
  const index = () =>
    Math.min(sel() ?? lines().from[props.start], shown().length - 1);
  const selected = (): ContextLine => shown()[index()];
  /** 選んでいる項目の行（空の区画を選んでいれば undefined） */
  const selectedRow = (): Row | undefined => {
    const l = selected();
    return l.item && l;
  };
  /** 出しているものの種類が kind のときだけ、そのもの（DialogView）を返す。違えば false（Show・Match の when に使う） */
  const when = <K extends DialogView["kind"]>(kind: K) => {
    const v = view();
    return v.kind === kind ? (v as Extract<DialogView, { kind: K }>) : false;
  };

  /** メモをプレビューする。中身が返れば一覧の中に出し、理由が返れば Key footer の上に出す。 */
  function preview({ item, scope }: Row) {
    void wait(() => props.onPreviewMemo(item, scope)).then((r) => {
      if (r.kind === "text") show({ kind: "viewing", scope, shown: r });
      else if (r.kind === "error") setNote(r.error);
    });
  }

  /** 項目を選ぶ（足した・直した項目。見つからなければ選び直さない） */
  function select(row: Row) {
    const at = shown().findIndex((x) => x.item && sameRow(x, row));
    if (at >= 0) setSel(at);
  }

  // 区画の見出しも一覧の子なので、行は id で引く
  createScrollSelected(index, (i) => document.getElementById(rowId(i)));

  /**
   * 直す入力欄で選べるマシン。直すパスのマシンが今の一覧に無ければ、それも（無いことを添えて）選べるようにする
   * （題だけを直すのに、マシンを先頭のものに替えてしまわないため）。
   */
  const editMachines = (item: ContextItem): readonly ContextMachineChoice[] =>
    item.kind !== "path" ||
    props.machines.some((m) => m.target === item.machine)
      ? props.machines
      : [
          ...props.machines,
          {
            target: item.machine,
            label: T("workspaceContext.machineGone", { machine: item.machine }),
          },
        ];

  /** 選んでいる項目に操作を行う。できなければ、理由を Key footer の上に出す。 */
  function act(action: ContextAction, row: Row | undefined) {
    if (!row || waiting()) return;
    const { item, scope } = row;
    const why = props.cannotDo(item, action);
    if (why) {
      setNote(why);
      return;
    }
    if (item.kind === "memo" && action === "open") preview(row);
    else if (action === "edit")
      show(
        item.kind === "memo"
          ? { kind: "editingMemo", scope, item }
          : { kind: "editing", scope, item },
      );
    else if (
      action === "open" ||
      action === "pane" ||
      action === "external" ||
      action === "window"
    )
      props.onOpen(item, action, scope);
    else if (action === "copy") props.onCopy(item);
    else show({ kind: "confirming", row });
  }

  /** 消すかの問いに答えた（キーでも、行のボタンでも） */
  function answerRemove(row: Row, yes: boolean) {
    show({ kind: "list" });
    if (yes)
      void wait(() => props.onRemove(row.item, row.scope)).then((why) => {
        if (why) setNote(why);
      });
  }

  function onKeyDown(e: KeyboardEvent) {
    const v = view();
    if (v.kind === "confirming") {
      takeConfirmKey(e, {
        yes: () => answerRemove(v.row, true),
        no: () => answerRemove(v.row, false),
      });
      return;
    }
    const k = contextKey(e);
    if (!k) return;
    e.preventDefault();
    // 答えを待つ間は、キーで何もしない（Esc だけが Dialog を閉じる）
    if (waiting()) return;
    setNote(undefined);
    if (k.kind === "move") setSel(moveRow(index(), k.to, shown().length));
    else if (k.kind === "help") openKeyList("workspaceContext");
    else if (k.kind === "add" || k.kind === "addMemo") {
      // 読めていない間は足さない（読めないまま覚えると、覚えていたものを消してしまう）
      if (props.items === undefined)
        setNote(
          T(
            props.failed
              ? "workspaceContext.empty.failed"
              : "workspaceContext.empty.loading",
          ),
        );
      else
        show({
          kind: k.kind === "add" ? "adding" : "addingMemo",
          scope: selected().scope,
        });
    } else act(k.action, selectedRow());
  }

  /**
   * Esc：答えを待っていれば、Dialog を閉じる（入力欄だけを閉じて別のものを出すと、届いた答えがそれを閉じたり、
   * 取り違えたりするため。答えは呼んだ側が捨てる）。そうでなく、入力欄・メモの中身・消す問いを出していれば、
   * それをやめて一覧に戻る。そうでなければ Dialog を閉じる。
   */
  function cancel() {
    if (waiting() || view().kind === "list") props.onCancel();
    else show({ kind: "list" });
  }

  /** 消すかを聞いている項目（聞いていなければ undefined） */
  const removingRow = (): Row | undefined => {
    const v = view();
    return v.kind === "confirming" ? v.row : undefined;
  };
  /** 足す入力欄に打っているものを、どこに足すか（足す入力欄を出していなければ undefined） */
  const addingTo = (): ContextScope | undefined => {
    const v = view();
    return v.kind === "adding" || v.kind === "addingMemo" ? v.scope : undefined;
  };

  // 聞いている間に、消す項目が一覧から無くなった（ほかから消された）ら、問いをやめて一覧に戻る
  createEffect(() => {
    const r = removingRow();
    if (r && !shown().some((x) => x.item && sameRow(x, r)))
      show({ kind: "list" });
  });

  const emptyText = () =>
    props.failed
      ? T("workspaceContext.empty.failed")
      : T("workspaceContext.empty.loading");

  /** 一覧の区画 1 つ：見出しと、その行。from は、最初の行が一覧全体で何番目か（0 から） */
  const section = (
    title: string,
    rows: () => readonly Row[],
    from: () => number,
  ): JSX.Element => (
    <>
      <li class={styles.section} role="presentation">
        {title}
      </li>
      <For
        each={rows()}
        fallback={
          <li
            id={rowId(from())}
            class={`card-row ${styles.none}`}
            role="option"
            aria-selected={index() === from() ? "true" : "false"}
            onClick={() => {
              if (removingRow()) show({ kind: "list" });
              setSel(from());
              setNote(undefined);
            }}
          >
            {T("workspaceContext.empty.none")}
          </li>
        }
      >
        {(row, i) => {
          const at = () => from() + i();
          return (
            <ContextRow
              item={row.item}
              id={rowId(at())}
              selected={index() === at()}
              removing={(() => {
                // 選んでいる行の番号ではなく、消す項目そのもので決める（y で消えるのは d のときに覚えた項目）
                const r = removingRow();
                return r !== undefined && sameRow(r, row);
              })()}
              machineOf={props.machineOf}
              onPick={() => {
                // 聞いている間に別の行を押したら、問いをやめてその行を選ぶ
                const asked = removingRow();
                if (asked && sameRow(asked, row)) return;
                if (asked) show({ kind: "list" });
                setSel(at());
                setNote(undefined);
              }}
              onOpen={() => {
                if (view().kind !== "confirming") act("open", row);
              }}
              onConfirm={(yes) => answerRemove(row, yes)}
            />
          );
        }}
      </For>
    </>
  );

  return (
    <ModalCard
      label={T("workspaceContext.title")}
      width={640}
      closeOnOutside={!typing()}
      onCancel={cancel}
      header={<CardTitle>{T("workspaceContext.title")}</CardTitle>}
      status={
        <Show when={typing() && addError()}>
          {(why) => <CardError role="alert">{why()}</CardError>}
        </Show>
      }
      footer={
        <KeyFooter
          note={
            <>
              <Show when={removingRow()?.scope === "global"}>
                <CardText role="alert" class="confirm-note">
                  {T("workspaceContext.confirmRemoveGlobal")}
                </CardText>
              </Show>
              <Show when={removingRow()?.item.kind === "memo"}>
                {/* メモは、書いた中身のファイルも消えることを出す（#612）。問いとキーは、消す行の右と Key footer に出す */}
                <CardText role="alert" class="confirm-note">
                  {T("workspaceContext.confirmRemoveMemo")}
                </CardText>
              </Show>
              <Show when={note()}>
                {(n) => <CardText role="alert">{n()}</CardText>}
              </Show>
            </>
          }
          rows={contextDialogFooter({
            mode: view().kind,
            selected: selected().item,
            scope: addingTo() ?? selected().scope,
            cannotDo: props.cannotDo,
          })}
        />
      }
    >
      <CardBody>
        <CardText>{T("workspaceContext.lead", { name: props.name })}</CardText>
      </CardBody>
      <Show
        when={view().kind === "list" || view().kind === "confirming"}
        fallback={
          <Switch>
            <Match when={when("addingMemo")} keyed>
              {(v) => (
                <TitleForm
                  lead={T("workspaceContext.memo.lead")}
                  onAdd={async (title) => {
                    const why = await wait(() =>
                      props.onAddMemo(title, v.scope),
                    );
                    if (!why) show({ kind: "list" });
                    return why;
                  }}
                  onError={setAddError}
                />
              )}
            </Match>
            <Match when={when("viewing")} keyed>
              {(v) => (
                <MemoView
                  shown={v.shown}
                  onEdit={() => {
                    const item = v.shown.item;
                    show(
                      item.kind === "memo"
                        ? { kind: "editingMemo", scope: v.scope, item }
                        : { kind: "list" },
                    );
                  }}
                />
              )}
            </Match>
            <Match when={when("editingMemo")} keyed>
              {(v) => (
                <TitleForm
                  lead={T("workspaceContext.editMemo.lead")}
                  initial={v.item.title}
                  onAdd={async (title) => {
                    const why = await wait(() =>
                      props.onEditMemo(v.item, title, v.scope),
                    );
                    if (!why) show({ kind: "list" });
                    return why;
                  }}
                  onError={setAddError}
                />
              )}
            </Match>
            <Match when={when("editing")} keyed>
              {(v) => (
                <AddForm
                  machines={editMachines(v.item)}
                  defaultMachine={props.defaultMachine}
                  initial={v.item}
                  onAdd={(next) =>
                    wait(() => props.onReplace(v.item, next, v.scope))
                  }
                  onError={setAddError}
                  onAdded={(next) => {
                    show({ kind: "list" });
                    // 直した項目を選ぶ（場所は変わらないが、念のため探す）
                    select({ scope: v.scope, item: next });
                  }}
                />
              )}
            </Match>
            <Match when={when("adding")} keyed>
              {(v) => (
                <AddForm
                  machines={props.machines}
                  defaultMachine={props.defaultMachine}
                  onAdd={(item) => wait(() => props.onAdd(item, v.scope))}
                  onError={setAddError}
                  onAdded={(item) => {
                    show({ kind: "list" });
                    // 足した（か、題を書き換えた）項目を選ぶ
                    select({ scope: v.scope, item });
                  }}
                />
              )}
            </Match>
          </Switch>
        }
      >
        <ul
          class={`card-rows ${styles.rows}`}
          tabIndex={0}
          role="listbox"
          aria-label={T("workspaceContext.list")}
          aria-activedescendant={
            props.items && props.globalItems ? rowId(index()) : undefined
          }
          onKeyDown={onKeyDown}
          ref={(el) => {
            queueMicrotask(() => el.focus());
          }}
        >
          <Show
            when={props.items && props.globalItems}
            fallback={<li class="card-empty">{emptyText()}</li>}
          >
            {section(
              T("workspaceContext.section.workspace", { name: props.name }),
              mine,
              () => lines().from.workspace,
            )}
            {section(
              T("workspaceContext.section.global"),
              global,
              () => lines().from.global,
            )}
          </Show>
        </ul>
      </Show>
    </ModalCard>
  );
}
