// macOS の Edit メニューのキー（Cmd+A・C・X・Z・Shift+Z）を、自分で受ける所（エディタの入力欄・DB の結果の表・ターミナル）。
//
// ふつうの入力欄では、メニューの操作（全選択・コピーなど）がそのまま効く。エディタの文章・表で選んだセル・ターミナルの字は、WebView の選択ではないので、
// キーそのものを受ける。そういう要素に属性 data-edit-keys を付けておき、そこにキーがある間だけ、native 側に知らせる。

const MARK = "[data-edit-keys]";

/** 打つ所が替わるかもしれないとき。押したときも見るのは、打っていた入力欄が消えると、WebView が focusout を出さないことがあるため */
const EVENTS = ["focusin", "focusout", "pointerdown"] as const;

/** 途中の部品が知らせを止めても受ける */
const CAPTURE = { capture: true } as const;

/** 属性の付いた入力欄に打っているかを、始めと、変わるたびに tell に伝える。やめる関数を返す。 */
export function watchEditKeys(
  doc: Document,
  tell: (on: boolean) => void,
): () => void {
  let was: boolean | undefined;
  const look = () => {
    const on = !!doc.activeElement?.matches(MARK);
    if (on === was) return;
    was = on;
    tell(on);
  };
  // 知らせの間は、まだ次の打つ所に移っていない
  const later = () => queueMicrotask(look);
  for (const type of EVENTS) doc.addEventListener(type, later, CAPTURE);
  look();
  return () => {
    for (const type of EVENTS) doc.removeEventListener(type, later, CAPTURE);
  };
}
