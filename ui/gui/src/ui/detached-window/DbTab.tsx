// Detached Window に置いた Database tab（#611）。Main Window と同じ部品（ui/modules/db/DbTabView.tsx）で、Window いっぱいに描く。
// 中身（書きかけの SQL・結果・実行中の印）は Main Window の画面が持ち、ここは Main Window の画面が渡す状態を描いて、操作を渡すだけ
// （features/db/detachedDb.ts）。kisui serve には、Main Window の画面がつなぐ。
//
// この Window でできるのは、DB のタブの画面でできること：SQL を書く・実行する・取り消す、結果のタブ・ページ・並べ替え・
// データと Structure の切り替え、選んだセルのコピー。スキーマとテーブルの木・DB のタブの Dialog（書き出し・履歴・権限を強める）は
// Main Window にある。パスワードなど人に聞く Dialog も Main Window に出る（Main Window が前に出る）。
import {
  createEffect,
  createSignal,
  on,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { IS_MAC } from "../../features/commands/guiKeys.ts";
import { createDetachedDb } from "../../features/db/detachedDb.ts";
import type { DetachedDbOs } from "../../features/db/detachedRelay.ts";
import { T } from "../../i18n/index.ts";
import { DbTabView } from "../modules/db/DbTabView.tsx";
import type { TabControl } from "./tabControl.ts";
import "#base/panes/pane.css";
import "./db-tab.css";

/** この Window にある Database tab。タブを持っていない Window では、何も出さない。 */
export function DbTab(props: {
  os: DetachedDbOs;
  /** キーの処理（keys.ts）に、この中身の状態を渡す */
  bind: (c: TabControl | undefined) => void;
}): JSX.Element {
  const db = createDetachedDb({ os: props.os });
  /** SQL の入力欄にキーを向ける関数（DbTabView から受け取る） */
  let focusInput: (() => void) | undefined;
  const shown = () => db.head() !== undefined;

  // タブが出たら、入力欄にキーを向ける。Window が前に出たときも（キーがどこにも無ければ）
  createEffect(
    on(shown, (s) => {
      if (s) queueMicrotask(() => focusInput?.());
    }),
  );
  // この Window が Database tab を持っている間だけ、キーの処理に渡す（持っていなければ、ほかの種類のタブの登録を上書きしない）。
  // リーダーを出たら、SQL の入力欄にキーを戻す。この種類のタブには、ペインの Dialog（リーダーの a）は無い
  createEffect(() => {
    if (shown()) props.bind({ refocus: () => focusInput?.() });
    else props.bind(undefined);
  });
  onCleanup(() => props.bind(undefined));
  onMount(() => {
    const onFocus = () => {
      const a = document.activeElement;
      if (!a || a === document.body) focusInput?.();
    };
    window.addEventListener("focus", onFocus);
    onCleanup(() => window.removeEventListener("focus", onFocus));
  });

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
    <Show when={db.head()}>
      {(head) => (
        <div class="detached-db">
          <div class="pane detached-db-pane">
            <DbTabView
              connection={head().connection}
              machine={head().machine}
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
              onView={(view) => db.op({ kind: "view", view })}
              focusRef={(f) => (focusInput = f)}
            />
          </div>
          <Show when={copyFailed()}>
            <p class="detached-db-note" role="alert">
              {T("db.detachedCopyFailed")}
            </p>
          </Show>
        </div>
      )}
    </Show>
  );
}
