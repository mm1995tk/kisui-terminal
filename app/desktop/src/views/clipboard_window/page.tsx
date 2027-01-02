// kisui-terminal の外から開くクリップボードの履歴の Window（#95）。Window を出し入れするのは Tauri の側（clipboard_popup.rs）。
// 全体のキー（Mac は Option+Space、Linux は Alt+Space）で出る小さな Dialog に、履歴の一覧（HistoryPanel）だけを出す。
// 選ぶとクリップボードに戻し、「コピーしました」を少し見せてから Window を隠し、前のアプリに戻る（貼るのはユーザー）。Esc は何もせずに隠す。
// ほかのアプリを使っている間でもデスクトップから呼び出す Window なので、メインウィンドウ（views/main_window/）とは別に置く。
import { isComposingKey } from "#support/ui/ime.ts";
import type {
  ClipboardPopupOs,
  ListClipboardHistory,
} from "../../features/clipboard/history.ts";
import { T } from "../../i18n/index.ts";
import { createSignal, onCleanup, Show, type JSX } from "solid-js";

import "#support/ui/components/card/card.css";
import { HistoryPanel } from "../modules/clipboard_history/history_panel.tsx";
import { glass } from "#support/ui/components/glass/glass.tsx";

/** kisui-terminal の外から開く履歴の Window の中身。出し直されるたびに一覧を作り直し、Esc で Window を隠す。 */
export function ClipboardWindowPage(props: {
  /** Window の出し入れとクリップボードへの書き込み（native 側への頼み） */
  os: ClipboardPopupOs;
  /** 履歴を読む */
  list: ListClipboardHistory;
  /** Window の後ろに、OS のリキッドグラスを敷いているか（window_ground.rs の fill） */
  desktop?: boolean;
}): JSX.Element {
  // Dialog を出し直すたびに中身を作り直す（履歴を読み直し、絞り込みを空にし、入力欄にフォーカスを置く）
  const [shown, setShown] = createSignal(1);
  const unlisten = props.os.onShown(() => setShown((n) => n + 1));
  onCleanup(() => void unlisten.then((f) => f()));

  const dismiss = () => void props.os.dismiss();
  // クリップボードに書くだけ（Dialog を隠すのは、「コピーしました」を見せたあとの dismiss）
  const copy = (text: string) =>
    props.os.copy(text).then(
      () => true,
      () => false,
    );

  const onKeyDown = (e: KeyboardEvent) => {
    if (e.key === "Escape" && !isComposingKey(e)) {
      e.preventDefault();
      dismiss();
    }
  };
  window.addEventListener("keydown", onKeyDown);
  onCleanup(() => window.removeEventListener("keydown", onKeyDown));
  // カードのまわりの透けた余白（macOS）を押したら、外を押したのと同じに、隠す
  const onMouseDown = (e: MouseEvent) => {
    if (!(e.target as Element).closest(".history-popup")) dismiss();
  };
  window.addEventListener("mousedown", onMouseDown);
  onCleanup(() => window.removeEventListener("mousedown", onMouseDown));

  return (
    <Show when={shown()} keyed>
      {(_shown) => (
        <div
          class="card history-popup"
          {...glass(props.desktop ? "plate" : "float")}
          role="dialog"
          aria-label={T("history.label")}
        >
          <HistoryPanel
            list={props.list}
            onPutBack={copy}
            onClose={dismiss}
            outside
          />
        </div>
      )}
    </Show>
  );
}
