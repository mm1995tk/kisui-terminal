import { popupToDismiss } from "../features/popups.ts";
import type { Popup } from "../features/wire.ts";
import type { EditorUi } from "./context.ts";

const inside = (e: Event, selector: string) =>
  (e.target as HTMLElement).closest(selector) !== null;

/**
 * 画面のどこかを押した。中の部品がそれを受ける前に、キーを受け直し、開いているポップアップ（popups）の外なら、閉じる頼みを送る。
 */
export function pressed(
  e: PointerEvent,
  popups: readonly Popup[],
  ui: Pick<EditorUi, "focus" | "send">,
): void {
  if (!inside(e, ".ed-popup-text")) ui.focus();
  const name = popupToDismiss(popups);
  if (name && !inside(e, ".ed-popup")) ui.send({ t: "dismiss", name });
}

/** 右クリックで、WebView のメニュー（戻る・再読み込み）を出させない。App のメニューを出す所は、中で受けて出す。 */
export function noWebMenu(e: Event): void {
  e.preventDefault();
}

/** 押しても、WebView に文字を選ばせず、フォーカスも移させない。ポップアップの中の文章だけは、WebView の選択で選べる。 */
export function keepFocus(e: MouseEvent): void {
  if (!inside(e, ".ed-popup-text")) e.preventDefault();
}
