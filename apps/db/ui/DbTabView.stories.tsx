// DB のタブの画面（DbTabView.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。結果のタブ（#404）の動き（上書き・新しいタブ・
// 切り替え・閉じる）は、アプリと同じ決まり（apps/db/features/results.ts）で動かし、kisui serve の代わりに見本の結果をすぐ返す。
// ページ送り・並べ替え・木・Structure は、ここでは動かさない。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { expect, fn, waitFor } from "storybook/test";
import { createSignal, type JSX } from "solid-js";

import { T } from "#gui/i18n/index.ts";
import { firstPage, nextSort, sortedPage } from "../features/paging.ts";
import {
  closeTab,
  EMPTY_RUN,
  keepTab,
  settleTab,
  startStatement,
  stepTab,
  updateTab,
  type DbRun,
  type RunInto,
} from "../features/results.ts";
import type {
  DbCatalog,
  DbQueryResult,
} from "#gui/infrastructure/rpc/protocol.ts";
import { MACHINE_COLORS } from "#gui/features/sessions/colors.ts";
import { EditorView } from "@codemirror/view";
import { openCompletion } from "./SqlEditor.tsx";
import "#gui/panes/pane.css";
import { NO_CONTEXT } from "#gui/features/apps/context.ts";
import type { PaneView } from "#gui/panes/app.ts";
import { TabAppPane } from "#gui/ui/modules/apps/TabAppPane.tsx";
import { DbTabView } from "./DbTabView.tsx";

/** 1 つだけ出している Pane */
const VIEW: PaneView = {
  active: () => true,
  hidden: () => false,
  behind: () => false,
  leaving: () => false,
  settled: () => true,
  place: () => ({ inset: "0" }),
  onFocus() {},
  focusRef() {},
  onDrawn() {},
};

/** 文 sql の見本の結果（n は何番目に実行したか）。 */
function sampleResult(sql: string, n: number): DbQueryResult {
  return {
    columns: [
      { name: "id", type: "int4", kind: "number" },
      { name: "sql", type: "text", kind: "text" },
      { name: "note", type: "text", kind: "text" },
    ],
    rows: Array.from({ length: 3 + (n % 4) }, (_, i) => [
      String(i + 1),
      sql,
      i === 1 ? null : `run ${n}`,
    ]),
    rowCount: 3 + (n % 4),
    truncated: false,
    wrappable: true,
    elapsedMs: 1.5 * n,
  };
}

/** 補完（#682）の見本のスキーマの一覧（サイドバーの木が読む db.schema の答えと同じ形）。 */
const CATALOG: DbCatalog = {
  schemas: [
    {
      name: "public",
      tables: [
        {
          name: "orders",
          kind: "table",
          columns: [
            { name: "id", type: "int4" },
            { name: "user_id", type: "int4" },
            { name: "total", type: "numeric(10,2)" },
            { name: "ordered_at", type: "timestamptz" },
          ],
        },
        {
          name: "users",
          kind: "table",
          columns: [
            { name: "id", type: "int4" },
            { name: "name", type: "text" },
            { name: "email", type: "text" },
            { name: "created_at", type: "timestamptz" },
          ],
        },
      ],
    },
  ],
  defaultSchema: "public",
  truncated: false,
};

/** 文を `;` で分けて実行する見本の DB のタブ。`fail` を含む文は失敗し、後の文は実行しない。 */
function Demo(props: {
  sql: string;
  first?: readonly string[];
  /** 補完の材料のスキーマの一覧を渡すか（#682） */
  schema?: boolean;
}): JSX.Element {
  const [sql, setSql] = createSignal(props.sql);
  const [run, setRun] = createSignal<DbRun>(EMPTY_RUN);
  let count = 0;
  function exec(text: string, into: RunInto) {
    let prev: string | undefined;
    for (const s of text.split(";").map((x) => x.trim())) {
      if (s === "") continue;
      const n = ++count;
      const begun = startStatement(run(), {
        sql: s,
        running: { queryId: `q${n}`, target: "local" },
        newId: `r${n}`,
        into,
        ...(prev !== undefined ? { prev } : {}),
      });
      prev = begun.tab;
      if (s.includes("pg_sleep")) {
        setRun(begun.run);
        return;
      }
      const failed = s.includes("fail");
      const { running: _, ...done } = updateTab(begun.run, begun.tab, (t) =>
        failed
          ? {
              id: t.id,
              sql: t.sql,
              failure: {
                kind: "error",
                message: 'relation "fail" does not exist',
                sqlState: "42P01",
              },
            }
          : {
              id: t.id,
              sql: t.sql,
              result: sampleResult(s, n),
              page: firstPage(s),
            },
      );
      setRun(done);
      if (failed) break;
    }
  }
  for (const s of props.first ?? []) exec(s, "new");
  return (
    <div style={{ position: "relative", height: "560px" }}>
      <TabAppPane
        kind="db"
        id="d1"
        view={VIEW}
        context={() => NO_CONTEXT}
        machine={{ label: "devbox", color: MACHINE_COLORS[1]! }}
        app={(app) => (
          <DbTabView
            bar={app.bar}
            connection="app (local)"
            mac={true}
            sql={sql()}
            onSql={setSql}
            run={run()}
            onRun={(text, from, to, into) =>
              exec(from === to ? text : text.slice(from, to), into)
            }
            onPage={fn()}
            onSort={(column) =>
              setRun((r) =>
                updateTab(r, r.active ?? "", (t) => {
                  if (!t.page) return t;
                  const sort = nextSort(t.page.sort, column) ?? undefined;
                  return { ...t, page: sortedPage(t.page, sort) };
                }),
              )
            }
            onCancel={() =>
              setRun(({ running, ...r }) =>
                running
                  ? updateTab(r, running.tab, (t) =>
                      settleTab(t, { failure: { kind: "cancelled" } }),
                    )
                  : r,
              )
            }
            onCopyCells={fn()}
            onResult={(tab) => setRun((r) => ({ ...r, active: tab }))}
            onStepResult={(step) =>
              setRun((r) => {
                const to = stepTab(r, step);
                return to === undefined ? r : { ...r, active: to };
              })
            }
            onCloseResult={(tab) => setRun((r) => closeTab(r, tab))}
            onKeepResult={(tab) => setRun((r) => keepTab(r, tab))}
            completion={
              props.schema
                ? {
                    dialect: "postgres",
                    catalog: CATALOG,
                    defaultSchema: "public",
                  }
                : { dialect: "postgres" }
            }
            structure={undefined}
            onView={fn()}
          />
        )}
      />
    </div>
  );
}

const meta = {
  title: "apps/db/ui/DbTabView",
  component: Demo,
  args: { sql: "select * from users where id = 3" },
} satisfies Meta<typeof Demo>;

export default meta;
type Story = StoryObj<typeof meta>;

/** まだ実行していない（結果のタブの列は出ない）。Cmd+Enter で実行すると、結果のタブが 1 つ出る。 */
export const Empty: Story = {};

/**
 * 結果のタブが 3 つある。Cmd+Enter は出しているタブに上書きし、Cmd+Option+Enter は右隣に新しいタブを足す。
 * タブのクリック・`[` `]`（タブか表にキーがあるとき）で切り替え、× かマウスの中ボタンで閉じる。
 */
export const Tabs: Story = {
  args: {
    first: [
      "select * from users",
      "select * from orders where user_id = 3 order by created_at desc",
      "select count(*) from fail",
    ],
  },
};

/** 結果を並べ替えた後に、別の文を実行して取り消す：「実行中…」から「取り消しました」に変わる。 */
export const CancelAfterSort: Story = {
  args: { sql: "select pg_sleep(60)", first: ["select * from users"] },
  play: async ({ canvas, userEvent }) => {
    await userEvent.click(canvas.getByRole("columnheader", { name: "id" }));
    await waitFor(() =>
      expect(canvas.getByRole("columnheader", { name: /id/ })).toHaveAttribute(
        "aria-sort",
        "ascending",
      ),
    );
    await userEvent.click(canvas.getByRole("button", { name: /Run/ }));
    await canvas.findByText(T("db.view.running"));
    await userEvent.click(canvas.getByRole("button", { name: /Cancel/ }));
    await canvas.findByText(T("db.view.cancelled"));
  },
};

/** 「実行」をマウスで押しても、キーは SQL の入力欄にある：続けて Esc で取り消せて、取り消すボタンの後もそのまま打てる。 */
export const CancelAfterRunButton: Story = {
  args: { sql: "select pg_sleep(60)" },
  play: async ({ canvas, userEvent }) => {
    const run = () =>
      userEvent.click(canvas.getByRole("button", { name: /Run/ }));
    await run();
    await canvas.findByText(T("db.view.running"));
    await userEvent.keyboard("{Escape}");
    await canvas.findByText(T("db.view.cancelled"));
    await run();
    await canvas.findByText(T("db.view.running"));
    await userEvent.click(canvas.getByRole("button", { name: /Cancel/ }));
    await canvas.findByText(T("db.view.cancelled"));
    await waitFor(() => expect(canvas.getByRole("textbox")).toHaveFocus());
  },
};

/** 文を 2 つ以上実行する：入力欄の全部を選んで Cmd+Enter。1 つ目は出しているタブに上書きし、残りは新しいタブに出る。 */
export const Statements: Story = {
  args: {
    sql: "select 1;\nselect 2;\nselect 3",
    first: ["select * from users", "select * from orders"],
  },
};

/**
 * 入力欄の SQL のカーソルを end（無ければ末尾）に置いて、Completion list を開く（#682）。
 * アプリでは打つと自動で開く。見本では打たずに、開いた姿を見せる。
 */
async function openList(canvas: HTMLElement, end?: number) {
  await new Promise((r) => setTimeout(r, 100));
  const content = canvas.querySelector(".cm-content");
  const view = content && EditorView.findFromDOM(content as HTMLElement);
  if (!view) throw new Error("SQL の入力欄が無い");
  const pos = end ?? view.state.doc.length;
  view.dispatch({ selection: { anchor: pos } });
  openCompletion(view);
  await new Promise((r) => setTimeout(r, 100));
  if (!canvas.ownerDocument.querySelector(".cm-tooltip-autocomplete"))
    throw new Error("Completion list が出ていない");
}

/**
 * Completion list（#682）。打った字で始まる予約語・テーブル名・列名を、カーソルの下に出す。候補の右は種類、打った部分は青い太字。
 * 一覧の下に効くキー（Tab select・Esc close）。↑ ↓ で選び、Tab で決める（Enter は改行）。
 */
export const Completion: Story = {
  args: { sql: "select * from orders where o", schema: true },
  play: async ({ canvasElement }) => openList(canvasElement),
};

/** 別名の後ろ（`o.`）では、そのテーブル（orders）の列だけを出す。 */
export const CompletionAfterAlias: Story = {
  args: {
    sql: "select o.\nfrom orders o\njoin users u on u.id = o.user_id",
    schema: true,
  },
  play: async ({ canvasElement }) => openList(canvasElement, 9),
};

/** 色付け（#682）：予約語・文字列・数・コメント・型の名前。 */
export const Highlight: Story = {
  args: {
    sql: [
      "-- 先月の注文の多い利用者",
      "select u.name, count(*) as n, sum(o.total)::numeric(10, 2) as total",
      "from orders o",
      "join users u on u.id = o.user_id",
      "where o.ordered_at >= now() - interval '1 month'",
      "  and u.email like '%@example.com' /* 社内の人 */",
      "  and u.deleted_at is null and true",
      "group by u.name",
      "order by n desc",
      "limit 20",
    ].join("\n"),
    schema: true,
  },
};
