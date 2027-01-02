// Main Window の Tab に置く DB の App（#347）。SQL の入力欄と結果（db_tab_view.tsx）を Pane に、スキーマとテーブルの木を
// サイドバーに出す（tree/tree.tsx の DbSide）。中身（書きかけの SQL・結果・実行中の印）は features/controller.ts が持つ。
import { Show, type JSX } from "solid-js";

import { IS_MAC } from "#desktop/features/commands/gui_keys.ts";
import { dbLabel } from "#desktop/features/workspaces/model.ts";
import type { TabAppProps } from "#desktop/views/modules/apps/tab_app.ts";
import type { DbTabs } from "../features/controller.ts";
import { DbTabView, type SqlField } from "./db_tab_view.tsx";
import { DbSide } from "./tree/tree.tsx";

/** DB のタブ 1 つ。 */
export function DbApp(
  props: TabAppProps & { db: DbTabs; field: SqlField },
): JSX.Element {
  // Pane が出ている間、タブは同じ
  const { id, db } = props;
  const connection = () => {
    const ref = db.refOf(id);
    return dbLabel(ref?.connection ?? "", ref?.variant);
  };
  return (
    <>
      <DbTabView
        connection={connection()}
        bar={props.bar}
        mac={IS_MAC}
        sql={db.draftOf(id)}
        onSql={(sql) => db.setDraft(id, sql)}
        run={db.runOf(id)}
        onRun={(text, from, to, into) =>
          void db.runSelection(id, text, from, to, into)
        }
        onPage={(step) => void db.stepPage(id, step)}
        onSort={(column) => void db.sortBy(id, column)}
        onCancel={() => db.cancel(id)}
        onCopyCells={db.copyCells}
        onResult={(tab) => db.showResult(id, tab)}
        onStepResult={(step) => db.stepResultTab(id, step)}
        onCloseResult={(tab) => void db.closeResult(id, tab)}
        onKeepResult={(tab) => db.keepResult(id, tab)}
        elevated={db.elevatedOf(id)}
        completion={{
          dialect: db.catalogOf(id).kind ?? "postgres",
          catalog: db.catalogOf(id).catalog,
          defaultSchema:
            db.defaultSchemaOf(id) ?? db.catalogOf(id).catalog?.defaultSchema,
        }}
        structure={db.structureOf(id)}
        onView={(v) => void db.showView(id, v)}
        field={props.field}
        focusRef={props.focusRef}
      />
      <Show when={props.sidebar}>
        {(sidebar) => (
          <DbSide
            sidebar={sidebar()}
            connection={connection()}
            tree={{
              get catalog() {
                return db.catalogOf(id);
              },
              get expanded() {
                return db.expandedOf(id);
              },
              onToggle: (node, open) => db.toggleNode(id, node, open),
              onPreview: (schema, table) => db.previewTable(id, schema, table),
              get chosenSchema() {
                return db.defaultSchemaOf(id);
              },
              onSchema: (option) => db.setDefaultSchema(id, option),
              onReload: () => void db.reloadCatalog(id),
            }}
          />
        )}
      </Show>
    </>
  );
}
