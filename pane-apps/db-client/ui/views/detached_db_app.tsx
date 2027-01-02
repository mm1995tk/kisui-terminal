// Detached Window に置いた DB の App（#611・#753）。Main Window と同じ部品（pane-apps/db-client/ui/views/db_tab_view.tsx）で描く。
// 中身（書きかけの SQL・結果・実行中の印）は Main Window の画面が持ち、ここは Main Window の画面が渡す状態を描いて、操作を渡すだけ
// （pane-apps/db-client/ui/features/detached_db.ts）。kisui serve には、Main Window の画面がつなぐ。
//
// この Window でできるのは、DB のタブの画面でできること：SQL を書く・実行する・取り消す、結果のタブ・ページ・並べ替え・
// データと Structure の切り替え、選んだセルのコピー。スキーマとテーブルの木・DB のタブの Dialog（書き出し・履歴・権限を強める）は
// Main Window にある。パスワードなど人に聞く Dialog も Main Window に出る（Main Window が前に出る）。
import {
  createEffect,
  createSignal,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";

import type { FromApp } from "#desktop/features/apps/states.ts";
import { refuseClipboard } from "#desktop/features/clipboard/app_read.ts";
import { IS_MAC } from "#desktop/features/commands/gui_keys.ts";
import { T } from "../i18n/index.ts";
import type { TabAppProps } from "#desktop/views/modules/apps/tab_app.ts";
import type { TextField } from "#desktop/views/modules/apps/text_field.ts";
import { createDetachedDb } from "../features/detached_db.ts";
import type { DetachedDbOs } from "../features/detached_relay-client.ts";
import { DbTabView } from "./db_tab_view.tsx";

/** Database tab 1 つ。 */
export function DetachedDbApp(
  props: TabAppProps & {
    os: DetachedDbOs;
    /** SQL の入力欄に置く、エディタの画面 */
    field: TextField;
    /** この App のことを、この Window に知らせる */
    tell: (m: FromApp) => void;
  },
): JSX.Element {
  const db = createDetachedDb({ os: props.os });
  createEffect(() =>
    props.tell({ type: "title", title: db.head()?.connection ?? "" }),
  );

  /** コピーできなかったことを少しの間だけ出す */
  const [copyFailed, setCopyFailed] = createSignal(false);
  let copyTimer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(copyTimer));
  /**
   * 結果の表で選んだセルをコピーする。native 側の命令は Main Window の画面だけのものなので、webview の Clipboard API を使う。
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
    <>
      <Show when={db.head()}>
        {(head) => (
          <DbTabView
            connection={head().connection}
            bar={props.bar}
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
            field={{
              view: props.field,
              port: db.fieldPort,
              readClipboard: refuseClipboard,
            }}
            focusRef={props.focusRef}
          />
        )}
      </Show>
      <Show when={copyFailed()}>
        <p class="detached-note" data-overlay="" role="alert">
          {T("db.detachedCopyFailed")}
        </p>
      </Show>
    </>
  );
}
