// 内蔵ブラウザのブックマークの一覧（#205。ブラウザのタブの Dialog の B）。字を打って題か URL で絞り込み、Enter で今のワークスペースの新しいタブに開く。
// Ctrl+D で、選んでいるものを、その行の中で確かめてから消す（confirm.tsx の ConfirmInline。聞いている間、入力欄は字を受けない）。キーの判定は bookmarks.ts の bookmarkKey、`?` の一覧の表は place_keys.ts の bookmarks。
// 見た目はクリップボードの履歴（clipboard_history_dialog.tsx）と同じカードの一覧。
import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import { T } from "../i18n/index.ts";
import { createMemo, createSignal, For, Show, type JSX } from "solid-js";

import { leaderKeyName } from "#desktop/features/commands/commands.ts";
import {
  ModalCard,
  CardBody,
  CardTitle,
} from "#support/ui/components/card/card.tsx";
import { ConfirmInline } from "#support/ui/components/confirm/confirm.tsx";
import { takeConfirmKey } from "#support/ui/components/confirm/confirm-key.ts";
import { confirmFooter } from "#desktop/views/modules/commands/confirm-footer.ts";
import { Badge } from "#support/ui/components/badge/badge.tsx";
import { KeyFooter } from "#support/ui/components/key_guide/key_guide.tsx";
import { bookmarkDialogFooter, canDeleteRow } from "./bookmark-footer.ts";
import { moveSelection } from "#desktop/features/clipboard/history.ts";
import { IS_MAC } from "#desktop/features/commands/gui_keys.ts";
import { openKeyList } from "#desktop/views/modules/commands/key_list_dialog.tsx";
import { bookmarkKey, type Bookmark } from "../features/bookmarks.ts";
import {
  bookmarkRows,
  toggleFolder,
  type BookmarkRow,
  type FirefoxNode,
} from "../features/bookmark_tree.ts";
import "./browser.css";
import { Input } from "#support/ui/components/input/input.tsx";

/** 一覧の 1 行（フォルダか、ブックマーク）。フォルダは深さだけ字下げする。 */
function BookmarkDialogRow(props: {
  row: BookmarkRow;
  selected: boolean;
  onSelect: () => void;
  onOpen: () => void;
  /** 消すかを聞いている行か（ボタンの中にボタンは置けないので、聞いている間は div の行を出す） */
  confirming: boolean;
  onConfirm: (yes: boolean) => void;
}): JSX.Element {
  const r = props.row;
  const pad = { "padding-left": `${0.75 + r.depth * 1.25}em` };
  const name = () =>
    r.kind === "folder" ? r.name : r.bookmark.title || r.bookmark.url;
  return (
    <li role="presentation">
      <Show when={props.confirming}>
        <div
          class="card-row"
          role="option"
          aria-selected={props.selected}
          data-confirming=""
          style={pad}
        >
          <span class="card-row-name">{name()}</span>
          <ConfirmInline
            ask={T("confirm.delete")}
            label={T("confirm.deleteLabel", { name: name() })}
            yes={T("confirm.keys.delete")}
            no={T("confirm.keys.no")}
            onYes={() => props.onConfirm(true)}
            onNo={() => props.onConfirm(false)}
          />
        </div>
      </Show>
      <Show when={!props.confirming}>
        <button
          type="button"
          class="card-row"
          role="option"
          tabIndex={-1}
          aria-selected={props.selected}
          aria-expanded={r.kind === "folder" ? r.open : undefined}
          style={pad}
          title={r.kind === "folder" ? r.name : r.bookmark.url}
          // 入力欄からフォーカスを動かさない（押したあとも↑↓と Enter が効くように）
          onMouseDown={(ev) => ev.preventDefault()}
          onClick={props.onSelect}
          onDblClick={props.onOpen}
        >
          {r.kind === "folder" ? (
            <span class="card-row-name bookmark-folder">
              {r.open ? "▾ " : "▸ "}
              {name()}
            </span>
          ) : (
            <>
              <span class="card-row-name">{name()}</span>
              <Show when={r.bookmark.source === "firefox"}>
                <Badge>{T("bookmarks.firefox")}</Badge>
              </Show>
              <span class="card-row-state bookmark-url">{r.bookmark.url}</span>
            </>
          )}
        </button>
      </Show>
    </li>
  );
}

/** ブックマークの一覧のダイアログ。list が undefined なら読み込み中、failed なら読めなかった。 */
export function BookmarkDialog(props: {
  /** kisui-terminal 自身のブックマーク（undefined は読み込み中） */
  own: readonly Bookmark[] | undefined;
  /** Firefox のブックマークの木（#275。undefined は読み込み中） */
  firefox: readonly FirefoxNode[] | undefined;
  failed: boolean;
  onOpen: (b: Bookmark) => void;
  onDelete: (b: Bookmark) => void;
  onCancel: () => void;
}): JSX.Element {
  const [query, setQuery] = createSignal("");
  const [sel, setSel] = createSignal(0);
  let rows: HTMLUListElement | undefined;
  /** 開け閉めを逆にしたフォルダ（根は最初から開き、その下は閉じている。bookmarkRows） */
  const [flipped, setFlipped] = createSignal<ReadonlySet<string>>(new Set());
  const shown = createMemo(() =>
    bookmarkRows(props.own, props.firefox, flipped(), query()),
  );
  const selectedIndex = () => Math.max(0, Math.min(sel(), shown().length - 1));
  const selected = () => shown()[selectedIndex()];
  /** 選んでいる行がフォルダなら開け閉めし、ブックマークなら開く */
  const activate = (r: BookmarkRow | undefined) => {
    if (!r) return;
    if (r.kind === "folder") setFlipped((s) => toggleFolder(s, r.key));
    else props.onOpen(r.bookmark);
  };

  /** 消すかを聞いているブックマーク（一覧から消えたら、聞くのをやめる） */
  const [asking, setAsking] = createSignal<Bookmark | undefined>();
  const deleting = () =>
    shown().some((r) => r.kind === "bookmark" && r.bookmark === asking())
      ? asking()
      : undefined;
  /** 消すかの問いに答えた（キーでも、行のボタンでも） */
  function answerDelete(b: Bookmark, yes: boolean) {
    setAsking(undefined);
    if (yes) props.onDelete(b);
  }

  // 選んだ行が見える所へ
  createScrollSelected(
    () => selectedIndex(),
    (i) => rows?.children[i],
  );

  function onKeyDown(e: KeyboardEvent) {
    const b = deleting();
    if (b) {
      takeConfirmKey(e, {
        yes: () => answerDelete(b, true),
        no: () => answerDelete(b, false),
      });
      return;
    }
    const k = bookmarkKey(e, query() === "");
    if (!k) return;
    e.preventDefault();
    switch (k.kind) {
      case "step":
        setSel((i) => moveSelection(i, k.step, shown().length));
        break;
      case "open":
        activate(selected());
        break;
      case "delete": {
        const r = selected();
        if (r?.kind === "bookmark" && canDeleteRow(r)) setAsking(r.bookmark);
        break;
      }
      case "help":
        openKeyList("bookmarks");
        break;
    }
  }

  const emptyText = () =>
    props.failed
      ? T("bookmarks.empty.failed")
      : props.own === undefined && props.firefox === undefined
        ? T("bookmarks.empty.loading")
        : query().trim() === ""
          ? T("bookmarks.empty.none", { leader: leaderKeyName(IS_MAC) })
          : T("bookmarks.empty.noMatch");

  return (
    <ModalCard
      label={T("bookmarks.title")}
      closeOnOutside
      onCancel={props.onCancel}
      header={<CardTitle>{T("bookmarks.title")}</CardTitle>}
      footer={
        // 今効く操作は、選んでいるブックマークを消す（Ctrl+D）だけ（bookmark-footer.ts）
        <KeyFooter
          rows={
            deleting()
              ? confirmFooter(T("confirm.keys.delete"))
              : bookmarkDialogFooter(canDeleteRow(selected()))
          }
        />
      }
    >
      <CardBody>
        <Input
          type="text"
          spellcheck={false}
          autocomplete="off"
          placeholder={T("bookmarks.filterPlaceholder")}
          aria-label={T("bookmarks.filter")}
          value={query()}
          // 消すかを聞いている間は、答えの y と n を絞り込みの字にしない（かな漢字変換も始めない）
          readOnly={!!deleting()}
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
        fallback={<p class="card-empty history-empty">{emptyText()}</p>}
      >
        <ul
          class="card-rows bookmark-rows"
          role="listbox"
          aria-label={T("bookmarks.list")}
          ref={(el) => (rows = el)}
        >
          <For each={shown()}>
            {(r, i) => (
              <BookmarkDialogRow
                row={r}
                selected={i() === selectedIndex()}
                confirming={r.kind === "bookmark" && deleting() === r.bookmark}
                onConfirm={(yes) => {
                  if (r.kind === "bookmark") answerDelete(r.bookmark, yes);
                }}
                onSelect={() => {
                  // 聞いている間に別の行を押したら、問いをやめてその行を選ぶ
                  setAsking(undefined);
                  setSel(i());
                  // フォルダは 1 回押すと開け閉めする（ブックマークは、2 回押すと開く）
                  if (r.kind === "folder") activate(r);
                }}
                onOpen={() => {
                  if (r.kind === "bookmark") props.onOpen(r.bookmark);
                }}
              />
            )}
          </For>
        </ul>
      </Show>
    </ModalCard>
  );
}
