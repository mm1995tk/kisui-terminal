// DB のタブの、接続ごとのクエリの履歴の Dialog（DB のタブの Dialog（リーダーの `a`）の `h`。#349・#458）。その接続で実行した SQL を新しい順に出し、
// 字を打って絞り込み、選んだものを入力欄に入れる（実行はしない）。履歴は kisui serve が持ち、Dialog を開けるたびに聞く。
// 一覧の見た目（.history-*）は、クリップボードの履歴の Dialog と同じ（ui-kit/components/card/card.css）。
import { createScrollSelected } from "#ui-kit/behaviors/scrollSelected.ts";
import { T } from "../i18n/index.ts";
import { createMemo, createSignal, For, Show, type JSX } from "solid-js";

import { basicHints } from "#desktop/features/commands/placeKeys.ts";
import type { DbHistoryAsk } from "../features/historyController.ts";
import {
  atText,
  filterHistory,
  historyEmptyText,
  sqlPreview,
} from "../features/history.ts";
import { dbHistoryKey } from "../features/keys.ts";
import type { DbHistoryEntry } from "#desktop/infrastructure/rpc/protocol.ts";
import "#ui-kit/components/card/card.css";
import {
  CardBody,
  CardTitle,
  ModalCard,
} from "#ui-kit/components/card/Card.tsx";
import { Input } from "#ui-kit/components/input/Field.tsx";
import { KeyHints } from "#ui-kit/components/key-guide/KeyHints.tsx";
import { openKeyList } from "#desktop/views/modules/commands/KeyListDialog.tsx";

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
