// DB のタブ（db_tab_view.tsx）の結果の場所に出す表：SQL を実行した結果と、テーブルの構造。
import { T } from "../i18n/index.ts";
import {
  createEffect,
  createSignal,
  For,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import { dbResultKey } from "../features/keys.ts";
import { cellText } from "../features/result_text.ts";
import { ariaSort, type DbSort } from "../features/paging.ts";
import type {
  DbQueryResult,
  DbStructure,
} from "#desktop/infrastructure/rpc/protocol.ts";
import {
  indexKindText,
  keyColumnsText,
  referenceText,
} from "../features/structure.ts";
import {
  clampRange,
  inRange,
  rangeText,
  type CellPos,
  type CellRange,
} from "../features/selection.ts";
import styles from "./db_tab_view.module.css";

/**
 * 結果の表。数の列は右に寄せ、NULL は印で出し、長い値は切る（全部はツールチップ）。
 * セルはクリックで選び、Shift+クリックかドラッグで矩形に広げ、Cmd+C / Ctrl+C でコピーする（#372。コピーする文字は
 * pane-apps/db-client/ui/features/selection.ts）。表にフォーカスがあるときだけキーを受ける。
 */
export function ResultTable(props: {
  result: DbQueryResult;
  mac: boolean;
  onCopy: (text: string) => void;
  /** 並べ替えている列と、列を押したときの動き（並べ替えられない結果・実行している間は undefined） */
  sort: DbSort | undefined;
  onSort: ((column: number) => void) | undefined;
  /** 出している結果のタブ（#404）。替わったら、別の文の結果なので選びを外す */
  tab: string | undefined;
}): JSX.Element {
  const [range, setRange] = createSignal<CellRange | null>(null);
  let dragging = false;
  // 同じタブの結果が入れ替わったら（ページ送り・並べ替え）、選びを表の大きさに収める（収まるセルが無ければ外す）。
  // 別のタブの結果に替わったら、前のタブで選んだ位置を持ち越さない
  let shown = props.tab;
  createEffect(() => {
    const r = props.result;
    const s = props.tab;
    const same = s === shown;
    shown = s;
    setRange((cur) => (same ? clampRange(cur, r) : null));
  });
  const stopDrag = () => {
    dragging = false;
  };
  window.addEventListener("pointerup", stopDrag);
  onCleanup(() => window.removeEventListener("pointerup", stopDrag));

  function down(e: PointerEvent, pos: CellPos) {
    if (e.button !== 0) return;
    // 文字の選びが走らないようにして、表にフォーカスを向ける
    e.preventDefault();
    (e.currentTarget as HTMLElement).closest("table")?.focus();
    const cur = range();
    setRange(
      e.shiftKey && cur
        ? { anchor: cur.anchor, focus: pos }
        : { anchor: pos, focus: pos },
    );
    dragging = true;
  }
  function enter(e: PointerEvent, pos: CellPos) {
    if (!dragging) return;
    // Window の外で離して pointerup が届かなかったときの備え：今ボタンが押されていなければ、ドラッグは終わっている
    if ((e.buttons & 1) === 0) {
      dragging = false;
      return;
    }
    setRange((cur) => (cur ? { anchor: cur.anchor, focus: pos } : cur));
  }
  function keydown(e: KeyboardEvent) {
    const a = dbResultKey(e, props.mac);
    const r = range();
    if (a === null || r === null) return;
    e.preventDefault();
    if (a === "copy") props.onCopy(rangeText(props.result, r));
    else props.onSort?.(r.focus.col);
  }

  return (
    <Show
      when={props.result.columns.length > 0}
      fallback={<p class={styles.note}>{T("db.view.noTable")}</p>}
    >
      <Show
        when={props.result.rows.length > 0}
        fallback={
          <>
            <table class={styles.table}>
              <Head
                result={props.result}
                sort={props.sort}
                onSort={props.onSort}
              />
            </table>
            <p class={styles.note}>{T("db.view.noRows")}</p>
          </>
        }
      >
        <table
          class={styles.table}
          tabindex={0}
          data-place="dbResult"
          // Cmd+C を、macOS の Edit メニューより先に受ける（support/ui/behaviors/edit_keys.ts）
          data-edit-keys=""
          onKeyDown={keydown}
        >
          <Head result={props.result} sort={props.sort} onSort={props.onSort} />
          <tbody>
            <For each={props.result.rows}>
              {(row, r) => (
                <tr>
                  <For each={row}>
                    {(v, i) => {
                      const pos = (): CellPos => ({ row: r(), col: i() });
                      return (
                        <Cell
                          value={v}
                          kind={props.result.columns[i()]?.kind}
                          selected={inRange(range(), pos())}
                          onPointerDown={(e) => down(e, pos())}
                          onPointerEnter={(e) => enter(e, pos())}
                        />
                      );
                    }}
                  </For>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </Show>
    </Show>
  );
}

/**
 * 表の見出し（列の名前。型はツールチップ）。押すと、その列で並べ替える（#377。昇順 → 降順 → なし）。
 * 並べ替えている列には、向きの印（▲ 昇順・▼ 降順）を付ける。
 */
function Head(props: {
  result: DbQueryResult;
  sort: DbSort | undefined;
  onSort: ((column: number) => void) | undefined;
}): JSX.Element {
  return (
    <thead>
      <tr>
        <For each={props.result.columns}>
          {(c, i) => (
            <th
              class={styles.th}
              title={c.type}
              data-kind={c.kind}
              data-sortable={props.onSort ? "" : undefined}
              aria-sort={ariaSort(props.sort, i())}
              onClick={() => props.onSort?.(i())}
            >
              {c.name}
              <Show when={ariaSort(props.sort, i())}>
                {(dir) => (
                  <span class={styles.sortMark} aria-hidden="true">
                    {dir() === "ascending" ? "▲" : "▼"}
                  </span>
                )}
              </Show>
            </th>
          )}
        </For>
      </tr>
    </thead>
  );
}

/** 構造の 3 つの表。値は 1 行で、はみ出す分は「…」（全部はツールチップ）。 */
export function StructureTables(props: {
  structure: DbStructure;
  schema: string;
}): JSX.Element {
  const words = () => ({
    primary: T("db.structure.primary"),
    unique: T("db.structure.unique"),
  });
  return (
    <>
      <Show when={props.structure.truncated}>
        <p class={styles.note}>{T("db.structure.truncated")}</p>
      </Show>
      <Section
        title={T("db.structure.columns")}
        heads={[
          T("db.structure.name"),
          T("db.structure.type"),
          T("db.structure.nullable"),
          T("db.structure.default"),
        ]}
        rows={props.structure.columns.map((c) => [
          c.name,
          c.type,
          c.nullable ? T("db.structure.yes") : T("db.structure.no"),
          c.default,
        ])}
      />
      <Section
        title={T("db.structure.indexes")}
        heads={[
          T("db.structure.name"),
          T("db.structure.keys"),
          T("db.structure.kind"),
          T("db.structure.method"),
        ]}
        rows={props.structure.indexes.map((ix) => [
          ix.name,
          keyColumnsText(ix.columns),
          indexKindText(ix, words()),
          ix.method,
        ])}
      />
      <Section
        title={T("db.structure.foreignKeys")}
        heads={[
          T("db.structure.name"),
          T("db.structure.keys"),
          T("db.structure.references"),
          T("db.structure.onUpdate"),
          T("db.structure.onDelete"),
        ]}
        rows={props.structure.foreignKeys.map((fk) => [
          fk.name,
          keyColumnsText(fk.columns),
          referenceText(fk, props.schema),
          fk.onUpdate,
          fk.onDelete,
        ])}
      />
    </>
  );
}

/** 構造の表の 1 つ（見出しと行）。null のセルは NULL の印で出す。 */
function Section(props: {
  title: string;
  heads: string[];
  rows: (string | null)[][];
}): JSX.Element {
  return (
    <section class={styles.section} aria-label={props.title}>
      <h3 class={styles.sectionTitle}>{props.title}</h3>
      <Show
        when={props.rows.length > 0}
        fallback={<p class={styles.note}>{T("db.structure.none")}</p>}
      >
        <table class={styles.table}>
          <thead>
            <tr>
              <For each={props.heads}>
                {(h) => <th class={styles.th}>{h}</th>}
              </For>
            </tr>
          </thead>
          <tbody>
            <For each={props.rows}>
              {(row) => (
                <tr>
                  <For each={row}>{(v) => <Cell value={v} />}</For>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </Show>
    </section>
  );
}

/**
 * 表のセル 1 つ（結果の表と構造の表で同じ）。長い値は切り（全部はツールチップ）、改行とタブは印にし、NULL は印で出す。
 */
function Cell(props: {
  value: string | null;
  /** 列の種類（数の列は右に寄せる） */
  kind?: string;
  selected?: boolean;
  onPointerDown?: (e: PointerEvent) => void;
  onPointerEnter?: (e: PointerEvent) => void;
}): JSX.Element {
  const text = () => cellText(props.value);
  return (
    <td
      class={styles.cell}
      data-kind={props.kind}
      data-null={text() === null ? "" : undefined}
      data-selected={props.selected ? "" : undefined}
      title={
        props.value !== null && props.value !== text() ? props.value : undefined
      }
      onPointerDown={(e) => props.onPointerDown?.(e)}
      onPointerEnter={(e) => props.onPointerEnter?.(e)}
    >
      {text() ?? "NULL"}
    </td>
  );
}
