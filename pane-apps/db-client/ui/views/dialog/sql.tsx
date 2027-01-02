// DB のタブの SQL と結果の Dialog：エージェントの SQL で上書きしてよいかを聞く Dialog（DbProposeDialog）・履歴の Dialog（DbHistoryDialog）・書き出しの Dialog（DbExportDialog）。
import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import { T } from "../../i18n/index.ts";
import { createMemo, createSignal, For, Show, type JSX } from "solid-js";

import {
  basicHints,
  pickOnlyRows,
} from "#desktop/features/commands/place_keys.ts";
import type { DbHistoryAsk } from "../../features/history-controller.ts";
import {
  atText,
  filterHistory,
  historyEmptyText,
  sqlPreview,
} from "../../features/history.ts";
import { dbHistoryKey } from "../../features/keys.ts";
import type { DbHistoryEntry } from "#desktop/infrastructure/rpc/protocol.ts";
import "#support/ui/components/card/card.css";
import {
  CardBody,
  CardText,
  CardTitle,
  ModalCard,
} from "#support/ui/components/card/card.tsx";
import { Input } from "#support/ui/components/input/input.tsx";
import {
  KeyHints,
  KeyFooter,
} from "#support/ui/components/key_guide/key_guide.tsx";
import { openKeyList } from "#desktop/views/modules/commands/key_list_dialog.tsx";
import type { DbProposeAsk } from "../../features/propose-controller.ts";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";
import styles from "./db_propose_dialog.module.css";
import type { DbExportAsk } from "../../features/export-controller.ts";
import {
  EXPORT_CHOICES,
  exportNoteKeys,
  type ExportChoice,
} from "../../features/export.ts";
import { moveRow, pickerKey } from "#desktop/features/sessions/machine_list.ts";

// コーディングエージェントが DB のタブの入力欄に SQL を書こうとしたとき（`kisui db propose`。#382）、入力欄に SQL があれば、
// 上書きしてよいかを聞く Dialog（キーは confirm.tsx の ConfirmCard）。どちらを選んでも SQL は実行しない。
// 聞く・答えを返すのは pane-apps/db-client/ui/features/propose-controller.ts。

/** 上書きしてよいかを聞く Dialog。答えは onReply に渡す（false はやめた）。上書きすると今の SQL が消えるので、実行のボタンは赤い。 */
export function DbProposeDialog(props: {
  ask: DbProposeAsk;
  onReply: (yes: boolean) => void;
}): JSX.Element {
  return (
    <ConfirmCard
      label={T("db.propose.label")}
      title={T("db.propose.title", { connection: props.ask.connection })}
      width={640}
      yes={T("db.propose.yes")}
      no={T("confirm.no")}
      danger
      asked
      onYes={() => props.onReply(true)}
      onNo={() => props.onReply(false)}
    >
      <CardText>
        {T("db.propose.text", {
          connection: props.ask.connection,
          machine: props.ask.machine,
        })}
      </CardText>
      <CardText>{T("db.propose.new")}</CardText>
      <pre class={styles.sql}>{props.ask.sql}</pre>
      <CardText>{T("db.propose.current")}</CardText>
      <pre class={styles.sql}>{props.ask.current}</pre>
    </ConfirmCard>
  );
}

// DB のタブの、接続ごとのクエリの履歴の Dialog（DB のタブの Dialog（リーダーの `a`）の `h`。#349・#458）。その接続で実行した SQL を新しい順に出し、
// 字を打って絞り込み、選んだものを入力欄に入れる（実行はしない）。履歴は kisui serve が持ち、Dialog を開けるたびに聞く。
// 一覧の見た目（.history-*）は、クリップボードの履歴の Dialog と同じ（support/ui/components/card/card.css）。

/** 履歴の Dialog。↓ ↑ で選び、Enter かダブルクリックで onChoose（その SQL を入力欄へ）、Esc で onCancel を呼ぶ。 */
export function DbHistoryDialog(props: {
  ask: DbHistoryAsk;
  onChoose: (sql: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const [query, setQuery] = createSignal("");
  const [sel, setSel] = createSignal(0);

  const shown = createMemo(() =>
    filterHistory(props.ask.entries ?? [], query()),
  );
  const selectedIndex = () => Math.min(sel(), shown().length - 1);
  /** `?` が今効くか（絞り込みが空の間だけ） */
  const helpOn = () => query() === "";

  function choose() {
    const e = shown()[selectedIndex()];
    if (e) props.onChoose(e.sql);
  }

  function onKeyDown(e: KeyboardEvent) {
    const k = dbHistoryKey(e, helpOn());
    if (!k) return;
    e.preventDefault();
    if (k.kind === "step")
      setSel((i) => Math.min(shown().length - 1, Math.max(0, i + k.step)));
    else if (k.kind === "choose") choose();
    else openKeyList("dbHistory");
  }

  return (
    <ModalCard
      label={T("db.history.label")}
      closeOnOutside
      width={720}
      onCancel={props.onCancel}
      header={
        <CardTitle>
          {T("db.history.title", { connection: props.ask.connection })}
        </CardTitle>
      }
      footer={
        <KeyHints
          items={basicHints({
            select: ["↓", "↑"],
            decide: T("db.history.use"),
            help: helpOn(),
            end: "close",
          })}
        />
      }
    >
      <CardBody>
        <Input
          type="text"
          placeholder={T("db.history.filterPlaceholder")}
          aria-label={T("db.history.filter")}
          value={query()}
          onInput={(e) => {
            setQuery(e.currentTarget.value);
            setSel(0);
          }}
          onKeyDown={onKeyDown}
          ref={(el) => queueMicrotask(() => el.focus())}
        />
      </CardBody>
      <Show
        when={shown().length > 0}
        fallback={
          <p class="card-empty history-empty">{historyEmptyText(props.ask)}</p>
        }
      >
        <HistoryRows
          entries={shown()}
          selectedIndex={selectedIndex()}
          onSelect={setSel}
          onChoose={choose}
        />
      </Show>
    </ModalCard>
  );
}

/** 履歴の一覧。選んでいる行は selectedIndex（見える所へスクロールする）。 */
function HistoryRows(props: {
  entries: readonly DbHistoryEntry[];
  selectedIndex: number;
  onSelect: (i: number) => void;
  onChoose: () => void;
}): JSX.Element {
  let list: HTMLUListElement | undefined;
  createScrollSelected(
    () => props.selectedIndex,
    (i) => list?.children[i],
  );
  return (
    <ul
      class="card-rows history-rows"
      role="listbox"
      aria-label={T("db.history.list")}
      ref={(el) => (list = el)}
    >
      <For each={props.entries}>
        {(e, i) => (
          <DbHistoryRow
            entry={e}
            selected={i() === props.selectedIndex}
            onSelect={() => props.onSelect(i())}
            onChoose={props.onChoose}
          />
        )}
      </For>
    </ul>
  );
}

/** 履歴の 1 行：SQL の見出しと、右に（コーディングエージェントが実行した文の札・失敗の札と）送った時刻。 */
function DbHistoryRow(props: {
  entry: DbHistoryEntry;
  selected: boolean;
  onSelect: () => void;
  onChoose: () => void;
}): JSX.Element {
  return (
    <li role="presentation">
      <button
        type="button"
        class="card-row"
        role="option"
        tabIndex={-1}
        aria-selected={props.selected}
        title={props.entry.sql}
        // 入力欄からフォーカスを動かさない（押したあとも↑↓と Enter が効くように）
        onMouseDown={(ev) => ev.preventDefault()}
        onClick={props.onSelect}
        onDblClick={props.onChoose}
      >
        <span class="card-row-name">{sqlPreview(props.entry.sql)}</span>
        <span class="card-row-state">
          {props.entry.actor === "agent"
            ? `${T("db.history.agentMark")} · `
            : ""}
          {props.entry.ok ? "" : `${T("db.history.failedMark")} · `}
          {atText(props.entry.at)}
        </span>
      </button>
    </li>
  );
}

// DB のタブの結果の書き出しの Dialog（DB のタブの Dialog（リーダーの `a`）の `e`。#349・#458）。形（CSV・TSV・JSON）と書き出し先（クリップボード・ファイル）の組を、
// 1 つの一覧から選ぶ。Dialog のキーは、ほかの一覧から選ぶ Dialog と同じ（machine_list.ts の pickerKey）。決まりは docs/key-design.md。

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
