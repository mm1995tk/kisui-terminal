// 画面（DOM）と、内蔵ブラウザのページ（子の webview）の間での、キーの受け渡し。Main Window と Detached Window の両方で使う。

/**
 * 画面の中でキーを持っていた所（ターミナルの入力欄など）から外す。ページにキーが移っても、document.activeElement はそこに残る。
 * 残すと、ページから画面に戻ったキーがそこへ行く。同じ所を押し直しても focusin が来ない（WebKit は focus だけを送る）ので、
 * キーを向けている Pane もページのまま替わらない。
 */
export function releaseScreenKeys(): void {
  if (document.activeElement instanceof HTMLElement)
    document.activeElement.blur();
}

/** 画面のどこにもキーが無いか。 */
export const nothingFocused = (): boolean =>
  document.activeElement === null || document.activeElement === document.body;

/**
 * ページにキーが来た（ページを押した）という、native 側の知らせを受けたときに呼ぶ。キーを画面から外して、真を返す。
 * 届くまでの間に、キーが画面（ターミナルなど）に戻っていたら、古い知らせなので、何もせずに偽を返す。
 */
export function pageTookKeys(): boolean {
  if (document.hasFocus()) return false;
  releaseScreenKeys();
  return true;
}
