// DB のタブ（db_tab_view.tsx）の結果の場所にある、タブの列：結果のタブと、データと Structure の切り替え。
import { T } from "../i18n/index.ts";
import { createEffect, For, Show, type JSX } from "solid-js";

import type { DbResultTab, DbRun } from "../features/controller.ts";
import { dbResultTabKey } from "../features/keys.ts";
import { resultTabLabel } from "../features/result_text.ts";
import type { DbResultView } from "../features/structure.ts";
import styles from "./db_tab_view.module.css";

/** 結果のタブの列で、選んでいるタブにキーを向ける。タブが無ければ false。 */
export function focusSelectedTab(root: HTMLElement): boolean {
  const tab = root.querySelector<HTMLElement>(
    '[role=tab][aria-selected="true"]',
  );
  tab?.focus();
  return tab !== null;
}

/**
 * 結果のタブの列（#404）。タブ 1 つ（ResultTab）が、実行した文 1 つとその結果。多ければ、この列だけが横にスクロールする。
 * 列にキーがあるときは、`[` `]` と `←` `→` で切り替え、キーを選んだタブに移す（WAI-ARIA のタブの動き。ViewSwitch と同じ）。
 */
export function ResultTabs(props: {
  run: DbRun;
  onResult: (tab: string) => void;
  onStepResult: (step: 1 | -1) => void;
  onClose: (tab: string) => void;
  /** 仮のタブを、残るタブに変える（ダブルクリック） */
  onKeep: (tab: string) => void;
  /**
   * 結果が変わったら、キーを選んだタブ（無ければ SQL の入力欄）に向けるよう頼む。tab：キーがこの列にあれば向ける、
   * lost：キーが消えた所にあったときだけ向ける
   */
  refocusAfterChange: (kind: "tab" | "lost") => void;
}): JSX.Element {
  let list!: HTMLDivElement;
  function keydown(e: KeyboardEvent) {
    const step = dbResultTabKey(e, true);
    if (step === 0) return;
    e.preventDefault();
    // 結果の場所のキー（DbTabView の resultKeydown）に、もう一度受けさせない
    e.stopPropagation();
    props.refocusAfterChange("tab");
    props.onStepResult(step);
  }
  /** タブを閉じる。キーが閉じたタブにあったなら、選んだタブ（無ければ SQL の入力欄）に移す */
  function close(tab: string) {
    props.refocusAfterChange("lost");
    props.onClose(tab);
  }
  // 出しているタブが替わったら、列の見える所に入れる
  createEffect(() => {
    void props.run.active;
    queueMicrotask(() =>
      list
        .querySelector('[role=tab][aria-selected="true"]')
        ?.scrollIntoView({ block: "nearest", inline: "nearest" }),
    );
  });
  return (
    <div
      ref={list}
      class={styles.results}
      role="tablist"
      aria-label={T("db.view.results")}
      onKeyDown={keydown}
    >
      {/* 行は、タブの id で見分ける。タブの中身（結果・ページ）は届くたびに作り直されるので、中身で見分けると、
          そのたびにタブの DOM が作り直され、タブの見出しにあったキーが場所を失う */}
      <For each={props.run.tabs.map((t) => t.id)}>
        {(id) => (
          <Show when={props.run.tabs.find((t) => t.id === id)}>
            {(t) => (
              <ResultTab
                tab={t()}
                selected={props.run.active === id}
                running={props.run.running?.tab === id}
                preview={props.run.preview === id}
                onKeep={() => props.onKeep(id)}
                onShow={() => props.onResult(id)}
                onClose={() => close(id)}
              />
            )}
          </Show>
        )}
      </For>
    </div>
  );
}

/**
 * 結果のタブ 1 つ（#404）：見出しのボタンと、閉じる ×。見出しは文の先頭（全部はツールチップ）で、失敗した文は赤い字、
 * 実行している文は斜体。× か、マウスの中ボタンで閉じる。
 */
function ResultTab(props: {
  tab: DbResultTab;
  /** 結果の場所に出しているタブか */
  selected: boolean;
  /** このタブの文を実行しているか */
  running: boolean;
  /** 仮のタブか（木でテーブルを選んで出したもの。#405。斜体で見分ける。別のテーブルを選ぶと置き換わる） */
  preview: boolean;
  /** 仮のタブを、残るタブに変える（ダブルクリック） */
  onKeep: () => void;
  onShow: () => void;
  onClose: () => void;
}): JSX.Element {
  const label = () => props.tab.label ?? resultTabLabel(props.tab.sql);
  return (
    <div
      class={styles.resultTab}
      role="presentation"
      data-selected={props.selected ? "" : undefined}
      data-failed={props.tab.failure?.kind === "error" ? "" : undefined}
      data-running={props.running ? "" : undefined}
      data-preview={props.preview ? "" : undefined}
      onDblClick={props.onKeep}
      onAuxClick={(e) => {
        if (e.button !== 1) return;
        e.preventDefault();
        props.onClose();
      }}
    >
      <button
        type="button"
        role="tab"
        class={styles.resultLabel}
        aria-selected={props.selected ? "true" : "false"}
        tabindex={props.selected ? 0 : -1}
        title={props.tab.sql}
        onClick={props.onShow}
      >
        {label()}
      </button>
      <button
        type="button"
        class={styles.resultClose}
        tabindex={-1}
        aria-label={T("db.view.closeResult", { sql: label() })}
        onClick={props.onClose}
      >
        ×
      </button>
    </div>
  );
}

/**
 * 結果の場所の上の切り替え（#379）：「データ」（SQL を実行した結果）と「Structure」（木で選んだテーブルの構造）。
 * 左右のキーでも移れる。DB のタブの Dialog（リーダーの a）の s でも切り替えられる。
 */
export function ViewSwitch(props: {
  view: DbResultView;
  /** 選んだテーブル（"schema.table"。読み上げとツールチップ） */
  table: string;
  onView: (view: DbResultView) => void;
}): JSX.Element {
  const views: { view: DbResultView; label: () => string }[] = [
    { view: "data", label: () => T("db.view.data") },
    { view: "structure", label: () => T("db.view.structure") },
  ];
  function keydown(e: KeyboardEvent) {
    if (e.key !== "ArrowLeft" && e.key !== "ArrowRight") return;
    e.preventDefault();
    const next: DbResultView = e.key === "ArrowLeft" ? "data" : "structure";
    props.onView(next);
    (e.currentTarget as HTMLElement)
      .querySelector<HTMLElement>(`[data-view="${next}"]`)
      ?.focus();
  }
  return (
    <div
      class={styles.views}
      role="tablist"
      aria-label={T("db.view.switch")}
      title={props.table}
      onKeyDown={keydown}
    >
      <For each={views}>
        {(v) => (
          <button
            type="button"
            role="tab"
            class={styles.viewTab}
            data-view={v.view}
            aria-selected={props.view === v.view ? "true" : "false"}
            tabindex={props.view === v.view ? 0 : -1}
            onClick={() => props.onView(v.view)}
          >
            {v.label()}
          </button>
        )}
      </For>
      <span class={styles.viewTable}>{props.table}</span>
    </div>
  );
}
