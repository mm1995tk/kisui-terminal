// Detached Window に置いた Database tab の Pane（#611・#753）。Main Window と同じ部品（apps/db/ui/DbTabView.tsx）で描く。
// 中身（書きかけの SQL・結果・実行中の印）は Main Window の画面が持ち、ここは Main Window の画面が渡す状態を描いて、操作を渡すだけ
// （apps/db/features/detachedDb.ts）。kisui serve には、Main Window の画面がつなぐ。
//
// この Window でできるのは、DB のタブの画面でできること：SQL を書く・実行する・取り消す、結果のタブ・ページ・並べ替え・
// データと Structure の切り替え、選んだセルのコピー。スキーマとテーブルの木・DB のタブの Dialog（書き出し・履歴・権限を強める）は
// Main Window にある。パスワードなど人に聞く Dialog も Main Window に出る（Main Window が前に出る）。
import { createSignal, onCleanup, Show, type JSX } from "solid-js";

import type { PaneView } from "#base/panes/app.ts";
import { IS_MAC } from "../../features/commands/guiKeys.ts";
import { createDetachedDb } from "#apps/db/features/detachedDb.ts";
import type { DetachedDbOs } from "#apps/db/features/detachedRelay.ts";
import type { PaneMachine } from "../../features/sessions/paneMachine.ts";
import { T } from "../../i18n/index.ts";
import { DbTabView } from "#apps/db/ui/DbTabView.tsx";

/** Database tab 1 つの Pane。 */
export function DbPane(props: {
  os: DetachedDbOs;
  view: PaneView;
  /** 接続のマシン（マシンが「ローカル」だけなら undefined） */
  machine: PaneMachine | undefined;
}): JSX.Element {
  // Pane が出ている間、タブは同じ
  const { view } = props;
  const db = createDetachedDb({ os: props.os });

  /** コピーできなかったことを少しの間だけ出す */
  const [copyFailed, setCopyFailed] = createSignal(false);
  let copyTimer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(copyTimer));
  /**
   * 結果の表で選んだセルをコピーする。殻の命令は Main Window の画面だけのものなので、webview の Clipboard API を使う。
   * 使えない・断られたときは、黙らずに 1 行で伝える
   */
  function copyCells(text: string) {
    const failed = () => {
      setCopyFailed(true);
      clearTimeout(copyTimer);
      copyTimer = setTimeout(() => setCopyFailed(false), 4000);
    };
    if (!navigator.clipboard) {
      failed();
      return;
    }
    navigator.clipboard
      .writeText(text)
      .then(() => setCopyFailed(false), failed);
  }

  return (
    <div
      class="pane detached-db"
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      style={view.place()}
      onFocusIn={view.onFocus}
      onMouseDown={view.onFocus}
    >
      <Show when={db.head()}>
        {(head) => (
          <DbTabView
            connection={head().connection}
            machine={props.machine}
            mac={IS_MAC}
            sql={db.sql()}
            onSql={(sql) => db.setSql(sql)}
            run={db.run()}
            onRun={(text, from, to, into) =>
              db.op({
                kind: "run",
                text,
                from,
                to,
                into: into === "new" ? "new" : "active",
              })
            }
            onPage={(step) => db.op({ kind: "page", step })}
            onSort={(column) => db.op({ kind: "sort", column })}
            onCancel={() => db.op({ kind: "cancel" })}
            onCopyCells={copyCells}
            onResult={(tab) => db.op({ kind: "result", tab })}
            onStepResult={(step) => db.op({ kind: "stepResult", step })}
            onCloseResult={(tab) => db.op({ kind: "closeResult", tab })}
            onKeepResult={(tab) => db.op({ kind: "keepResult", tab })}
            elevated={head().elevated}
            completion={{ dialect: head().dialect ?? "postgres" }}
            structure={db.structure()}
            onView={(v) => db.op({ kind: "view", view: v })}
            focusRef={view.focusRef}
          />
        )}
      </Show>
      <Show when={copyFailed()}>
        <p class="detached-note" role="alert">
          {T("db.detachedCopyFailed")}
        </p>
      </Show>
    </div>
  );
}
