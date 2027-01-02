// DB のタブ（#347）を出している間に、右のペインに出す画面。グリッドの場所すべてを覆う（ブラウザのページ・空のワークスペースの画面と同じ）。
// Main Window と、Detached Window（#611。detached_db_app.tsx）の両方が使う。
// 上に SQL の入力欄、その下に結果のタブの列（#404）、結果の表、件数とかかった時間を出す。
// 中身（書きかけの SQL・結果・実行中の印）は pane-apps/db-client/ui/features/controller.ts が持ち、ここは出すことと入力だけ。
// スキーマとテーブルの木は、Main Window のサイドバーに出す（#348・#374。pane-apps/db-client/ui/views/tree/tree.tsx）。
import { T } from "../i18n/index.ts";
import {
  createEffect,
  createSignal,
  Match,
  on,
  onCleanup,
  Show,
  Switch,
  type JSX,
} from "solid-js";
import { Dynamic, Portal } from "solid-js/web";

import type { DbRun, RunInto } from "../features/controller.ts";
import { dbEditorKey, dbResultTabKey } from "../features/keys.ts";
import { activeRunning, activeTab } from "../features/results.ts";
import { resultSummary } from "../features/result_text.ts";
import {
  canStep,
  pageable,
  sortable,
  type DbPage,
  type PageStep,
} from "../features/paging.ts";
import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";
import type { DbResultView, DbStructureState } from "../features/structure.ts";
import {
  sqlCompletion,
  type SqlCompletionKind,
  type SqlCompletionSource,
} from "../features/sql_completion.ts";
import type { AppPort } from "#desktop/features/apps/port.ts";
import type {
  TextFieldHandle,
  TextFieldOffer,
} from "#desktop/features/apps/text_field.ts";
import type { TextField } from "#desktop/views/modules/apps/text_field.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import { ResultTable, StructureTables } from "./table.tsx";
import { focusSelectedTab, ResultTabs, ViewSwitch } from "./tabs.tsx";
import styles from "./db_tab_view.module.css";

/** SQL の入力欄に置く、エディタの画面（登録表が渡す）。 */
export interface SqlField {
  view: TextField;
  /** 欄のエディタとやりとりする口 */
  port: AppPort;
  /** この PC のクリップボードの文字を読む（欄のエディタは、この PC で動く） */
  readClipboard: () => Promise<string>;
}

/** 候補の種類の字（候補の右に出す）。 */
function kindText(kind: SqlCompletionKind): string {
  switch (kind) {
    case "table":
      return T("db.complete.kind.table");
    case "column":
      return T("db.complete.kind.column");
    case "keyword":
      return T("db.complete.kind.keyword");
  }
}

/** DB のタブの画面。 */
export function DbTabView(props: {
  /** 接続の名前（そのマシンの [[db.connections]] の name。環境の変種があれば `接続 (変種)`。t r で付けたタブの名前ではない） */
  connection: string;
  /** 上の端の帯の、App の部分。接続の名前・強めている権限・Run を描く */
  bar: HTMLElement;
  /** macOS か（実行のキーの書き方と判定） */
  mac: boolean;
  /** 入力欄の SQL */
  sql: string;
  onSql: (sql: string) => void;
  run: DbRun;
  /**
   * 実行する。入力欄の字と、選んでいる範囲（選んでいなければ、どちらもカーソルの位置）を渡す。何を実行するかは pane-apps/db-client/ui/features/ が決める（#375）。
   * into は結果を出す先（active：出している結果のタブに上書き、new：新しい結果のタブ。#404）
   */
  onRun: (
    text: string,
    selStart: number,
    selEnd: number,
    into: RunInto,
  ) => void;
  /** 結果のページを切り替える（#373） */
  onPage: (step: PageStep) => void;
  /** 列 column（0 から数える）で並べ替える（#377）。押すたびに昇順 → 降順 → 並べ替えなし */
  onSort: (column: number) => void;
  onCancel: () => void;
  /** 結果の表で選んだセルをコピーする（#372） */
  onCopyCells: (text: string) => void;
  /** 結果のタブ（#404）：タブ tab を出す・step だけ動かす・タブ tab を閉じる */
  onResult: (tab: string) => void;
  onStepResult: (step: 1 | -1) => void;
  onCloseResult: (tab: string) => void;
  /** 仮のタブ tab を、残るタブに変える（タブのダブルクリック。#405） */
  onKeepResult: (tab: string) => void;
  /** 出している結果のタブのテーブル（木で選んだもの）と、その構造・結果の場所に出している側（#379）。テーブルが無ければ undefined（切り替えを出さない） */
  structure: DbStructureState | undefined;
  /** 結果の場所に view を出す（#379） */
  onView: (view: DbResultView) => void;
  /** この接続で今強めている権限の字（#383。「誰の権限を、何に、残りどれだけ」。強めていなければ空か、渡さない） */
  elevated?: readonly string[];
  /**
   * SQL の入力欄の補完（#682）の材料：方言と、サイドバーの木が読んだスキーマの一覧。渡さなければ PostgreSQL の予約語だけを出す
   */
  completion?: SqlCompletionSource;
  field: SqlField;
  /** SQL の入力欄にキーを向ける関数を受け取る（消えるときは undefined） */
  focusRef?: (f: (() => void) | undefined) => void;
}): JSX.Element {
  let editor: TextFieldHandle | undefined;
  /** SQL の入力欄の枠 */
  let sqlBox!: HTMLDivElement;
  /** 結果の場所（結果のタブの列・切り替え・表） */
  let data!: HTMLDivElement;
  /** 結果の場所の上の、SQL の入力欄を含む列 */
  let query!: HTMLDivElement;
  /** SQL の入力欄の高さ（px。つまみで変えるまでは undefined で、CSS の高さ） */
  const [sqlHeight, setSqlHeight] = createSignal<number | undefined>();
  props.focusRef?.(() => editor?.focus());
  onCleanup(() => props.focusRef?.(undefined));
  const runKey = () => (props.mac ? "Cmd+Enter" : "Ctrl+Enter");

  /** 入力欄で選んでいる部分か、選んでいなければカーソルのある文を実行する（#375）。結果は into の先に出す（#404） */
  async function runSelected(into: RunInto = "active") {
    const p = await editor?.picked();
    if (p) props.onRun(p.text, p.from, p.to, into);
  }

  /**
   * 上のボタン（実行・取り消し）を押した。押したボタンはもう片方と入れ替わって消えるので、キーを SQL の入力欄に戻す
   * （実行した直後の Esc で取り消せて、続けて SQL を打てる）。
   */
  function press(run: () => void) {
    editor?.focus();
    run();
  }

  function onKey(e: KeyboardEvent): boolean {
    const a = dbEditorKey(e, props.mac);
    if (a) void runSelected(a === "runNew" ? "new" : "active");
    return a !== null;
  }

  function complete(
    text: string,
    at: number,
    explicit: boolean,
  ): TextFieldOffer | null {
    const source = props.completion ?? { dialect: "postgres" };
    const r = sqlCompletion(text, at, source, explicit);
    return (
      r && {
        from: r.from,
        items: r.options.map((o) => ({
          label: o.label,
          detail: kindText(o.kind),
          insert: o.apply ?? o.label,
        })),
      }
    );
  }

  /** 結果の場所に出している側（#379）。出している結果のタブにテーブルが無ければ、いつもデータ */
  const view = (): DbResultView => props.structure?.view ?? "data";

  /** 結果の場所（結果のタブの列・切り替え・表）で押した `[` `]` で、結果のタブを切り替える（タブの列で押したものは ResultTabs が受ける） */
  function resultKeydown(e: KeyboardEvent) {
    if (props.run.tabs.length < 2) return;
    const step = dbResultTabKey(e, false);
    if (step === 0) return;
    e.preventDefault();
    // 次のタブに、キーのあった所が無い（表が無い：エラー・行が無い、切り替えが無い）ときは、キーを失わないよう選んだタブに移す
    refocusAfterChange("lost");
    props.onStepResult(step);
  }

  /**
   * 結果のタブを切り替えた・閉じたあとの、キーの行き先（#611）。結果が変わったら（Main Window ではその場で、Detached Window では
   * Main Window の画面から状態が返ってきたとき）、キーが消えた所にあれば（lost）、またはタブの列にあれば（tab）、選んだタブに
   * 向ける。選んだタブが無ければ SQL の入力欄に向ける。キーが、頼んだときの要素から（消えずに）ほかへ移っていたら、動かさない
   * （操作で結果が変わらなかったあとに、利用者が表をクリックしてからページを送った、など。印が残っていても、キーを奪わない）。
   */
  let refocus: { kind: "tab" | "lost"; from: Element | null } | undefined;
  function refocusAfterChange(kind: "tab" | "lost") {
    refocus = { kind, from: document.activeElement };
  }
  createEffect(
    on(
      () => props.run,
      () => {
        const mark = refocus;
        if (!mark) return;
        queueMicrotask(() => {
          refocus = undefined;
          const a = document.activeElement;
          const lost = !a || a === document.body || !a.isConnected;
          // 消えたのが、頼んだときにキーのあった要素か（ほかの所から消えたなら、利用者が移したあと）
          const fromGone = !mark.from?.isConnected;
          const move = lost ? fromGone : mark.kind === "tab" && a === mark.from;
          if (!move) return;
          if (!data.isConnected || !focusSelectedTab(data)) editor?.focus();
        });
      },
      { defer: true },
    ),
  );

  return (
    <div
      class={styles.root}
      role="region"
      aria-label={T("db.view.label", { connection: props.connection })}
    >
      <Portal mount={props.bar}>
        <span class={styles.connection} title={props.connection}>
          {props.connection}
        </span>
        <Show when={(props.elevated ?? []).length > 0}>
          <span class={styles.elevated} role="status">
            {(props.elevated ?? []).join(" · ")}
          </span>
        </Show>
        <Show
          when={props.run.running}
          fallback={
            <Button
              variant="primary"
              disabled={props.sql.trim() === ""}
              onClick={() => press(() => void runSelected())}
            >
              {T("db.view.run")}
            </Button>
          }
        >
          <Button onClick={() => press(props.onCancel)}>
            {T("db.view.cancel")}
          </Button>
        </Show>
      </Portal>
      <div ref={query} class={styles.query}>
        <div
          ref={sqlBox}
          class={styles.sql}
          style={{
            height: sqlHeight() === undefined ? undefined : `${sqlHeight()}px`,
          }}
        >
          <Dynamic
            component={props.field.view}
            ref={(f: TextFieldHandle | undefined) => (editor = f)}
            port={props.field.port}
            value={props.sql}
            onInput={props.onSql}
            label={T("db.view.sql")}
            placeholder={T("db.view.placeholder", { key: runKey() })}
            keys={[{ key: runKey(), name: T("db.view.keys.run") }]}
            complete={complete}
            onKey={onKey}
            onEscape={() => {
              if (props.run.running) props.onCancel();
            }}
            onCopy={props.onCopyCells}
            readClipboard={props.field.readClipboard}
            within={() => query}
          />
        </div>
        <SqlResizer
          sql={() => sqlBox}
          query={() => query}
          onHeight={setSqlHeight}
        />
        <div
          ref={data}
          class={styles.data}
          data-place="dbResult"
          onKeyDown={resultKeydown}
        >
          <Show when={props.run.tabs.length > 0}>
            <ResultTabs
              run={props.run}
              onResult={props.onResult}
              onStepResult={props.onStepResult}
              onClose={props.onCloseResult}
              onKeep={props.onKeepResult}
              refocusAfterChange={refocusAfterChange}
            />
          </Show>
          {/* 結果の場所の切り替え（#379）。出している結果のタブが、木でテーブルを選んで出したものなら出す */}
          <Show when={props.structure}>
            {(s) => (
              <ViewSwitch
                view={s().view}
                table={`${s().table.schema}.${s().table.table}`}
                onView={props.onView}
              />
            )}
          </Show>
          <Show
            when={view() === "data"}
            fallback={
              <Show when={props.structure}>
                {(s) => <StructureView state={s()} />}
              </Show>
            }
          >
            <DataView
              run={props.run}
              mac={props.mac}
              onPage={props.onPage}
              onSort={props.onSort}
              onCopyCells={props.onCopyCells}
            />
          </Show>
        </div>
      </div>
    </div>
  );
}

/**
 * 結果の場所の「データ」の側：出している結果のタブ（#404）の、SQL を実行した結果（実行中・取り消し・間違い・結果の表）と、
 * その下の件数・ページ送り。
 */
function DataView(props: {
  run: DbRun;
  mac: boolean;
  onPage: (step: PageStep) => void;
  onSort: (column: number) => void;
  onCopyCells: (text: string) => void;
}): JSX.Element {
  /** 出している結果のタブ（まだ実行していなければ undefined） */
  const tab = () => activeTab(props.run);
  /** 出しているタブの文を実行している（ほかのタブの文を実行している間は、出しているタブの結果を出したまま、ページ送りと並べ替えを止める） */
  const running = () => activeRunning(props.run);
  /** この DB のタブで何かを実行している */
  const busy = () => props.run.running !== undefined;
  /** 出しているタブの文の間違い（取り消しは除く） */
  const error = () => {
    const f = tab()?.failure;
    return f?.kind === "error" ? f : undefined;
  };
  /**
   * 見出しを押したときの動き（並べ替えられない結果・実行している間は undefined）。JSX の中に条件を書かない：Solid は JSX の条件を
   * 読むたびに memo にするので、押したとき（持ち主の無い所）に読むと memo が消えずに残り、表を外した後に古い結果を読んで投げる
   * （結果の場所が「実行中…」のまま止まる）。
   */
  const onSort = () => {
    const r = tab()?.result;
    return r && !busy() && sortable(r) ? props.onSort : undefined;
  };
  return (
    <>
      <div
        class={styles.result}
        role="region"
        aria-label={T("db.view.result")}
        aria-busy={running() ? "true" : undefined}
      >
        <Switch fallback={<p class={styles.note}>{T("db.view.empty")}</p>}>
          <Match when={running()}>
            <p class={styles.note}>{T("db.view.running")}</p>
          </Match>
          <Match when={tab()?.failure?.kind === "cancelled"}>
            <p class={styles.note}>{T("db.view.cancelled")}</p>
          </Match>
          <Match when={error()}>
            {(err) => (
              <div class={styles.error} role="alert">
                <Show when={err().sqlState}>
                  {(code) => (
                    <span class={styles.code}>
                      {T("db.view.sqlState", { code: code() })}
                    </span>
                  )}
                </Show>
                <pre class={styles.message}>{err().message}</pre>
              </div>
            )}
          </Match>
          <Match when={tab()?.result}>
            {(r) => (
              <ResultTable
                result={r()}
                mac={props.mac}
                onCopy={props.onCopyCells}
                sort={tab()?.page?.sort}
                onSort={onSort()}
                tab={props.run.active}
              />
            )}
          </Match>
        </Switch>
      </div>
      <Show when={tab()?.result}>
        {(r) => (
          <ResultStatus
            result={r()}
            page={tab()?.page}
            running={running()}
            busy={busy()}
            onPage={props.onPage}
          />
        )}
      </Show>
    </>
  );
}

/** 結果の表の下の、件数とかかった時間と、ページ送り（#373。包める文で 2 ページ以上あるときだけ）。 */
function ResultStatus(props: {
  result: DbQueryResult;
  page: DbPage | undefined;
  /** 出している文を実行している（件数を出さない） */
  running: boolean;
  /** このタブで何かを実行している（ページ送りを押せない） */
  busy: boolean;
  onPage: (step: PageStep) => void;
}): JSX.Element {
  return (
    <div class={styles.status}>
      <span role="status">
        {props.running ? "" : resultSummary(props.result)}
      </span>
      <Show
        when={props.page && pageable(props.result) ? props.page : undefined}
      >
        {(page) => (
          <div
            class={styles.pager}
            role="group"
            aria-label={T("db.view.pages")}
          >
            <Button
              disabled={props.busy || !canStep(props.result, page(), "prev")}
              onClick={() => props.onPage("prev")}
            >
              {T("db.view.prevPage")}
            </Button>
            <Button
              disabled={props.busy || !canStep(props.result, page(), "next")}
              onClick={() => props.onPage("next")}
            >
              {T("db.view.nextPage")}
            </Button>
          </div>
        )}
      </Show>
    </div>
  );
}

/** 木で選んだテーブルの構造（#379）：列・インデックス・外部キーの 3 つの表。 */
function StructureView(props: { state: DbStructureState }): JSX.Element {
  const table = () => `${props.state.table.schema}.${props.state.table.table}`;
  return (
    <div
      class={styles.result}
      role="tabpanel"
      aria-label={T("db.structure.label", { table: table() })}
      aria-busy={props.state.loading ? "true" : undefined}
    >
      <Switch>
        <Match when={props.state.loading}>
          <p class={styles.note}>{T("db.structure.loading")}</p>
        </Match>
        <Match when={props.state.error}>
          {(err) => (
            <div class={styles.error} role="alert">
              <pre class={styles.message}>{err()}</pre>
            </div>
          )}
        </Match>
        <Match when={props.state.structure}>
          {(s) => (
            <StructureTables
              structure={s()}
              schema={props.state.table.schema}
            />
          )}
        </Match>
      </Switch>
    </div>
  );
}

/** SQL の入力欄の最も低い高さ（px。CSS の .sql の min-height と同じ） */
const SQL_MIN_HEIGHT = 64;

/** SQL の入力欄の最も高い高さの、列（.query）の高さに対する割合（CSS の .sql の max-height と同じ） */
const SQL_MAX_RATIO = 0.7;

/**
 * SQL の入力欄と結果の場所の境目のつまみ。上下にドラッグして入力欄の高さを変える（結果の場所が残りを使う）。
 * CSS の resize の角のつまみは、中のエディタに覆われ、Mac の画面（WebKit）ではつかめなかったので、自分で持つ。
 */
function SqlResizer(props: {
  sql: () => HTMLElement;
  query: () => HTMLElement;
  onHeight: (px: number) => void;
}): JSX.Element {
  const [dragging, setDragging] = createSignal(false);
  let startY = 0;
  let startHeight = 0;
  function down(e: PointerEvent) {
    const sql = props.sql();
    if (e.button !== 0 || !sql) return;
    e.preventDefault();
    startY = e.clientY;
    startHeight = sql.getBoundingClientRect().height;
    (e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
    setDragging(true);
  }
  function move(e: PointerEvent) {
    if (!dragging()) return;
    const max = Math.max(
      SQL_MIN_HEIGHT,
      props.query().clientHeight * SQL_MAX_RATIO,
    );
    const h = startHeight + (e.clientY - startY);
    props.onHeight(Math.round(Math.min(max, Math.max(SQL_MIN_HEIGHT, h))));
  }
  function up(e: PointerEvent) {
    if (!dragging()) return;
    setDragging(false);
    (e.currentTarget as HTMLElement).releasePointerCapture?.(e.pointerId);
  }
  return (
    <div
      class={styles.sqlResizer}
      role="separator"
      aria-orientation="horizontal"
      aria-label={T("db.view.sqlResize")}
      data-dragging={dragging() ? "" : undefined}
      onPointerDown={down}
      onPointerMove={move}
      onPointerUp={up}
      onPointerCancel={up}
    />
  );
}
