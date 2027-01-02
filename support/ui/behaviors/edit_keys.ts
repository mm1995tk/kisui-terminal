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

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  /** 文書の代わり。 */
  function fakeDocument() {
    let on = false;
    const doc = Object.assign(new EventTarget(), {
      activeElement: { matches: () => on },
    });
    /** 知らせ type が来て、打つ所が替わる。typing は、属性の付いた入力欄に打っているか */
    const move = async (typing: boolean, type: string) => {
      doc.dispatchEvent(new Event(type));
      on = typing;
      await Promise.resolve();
    };
    return { doc: doc as unknown as Document, move };
  }

  it("始めと、属性の付いた入力欄に出入りしたときだけ伝える", async () => {
    const { doc, move } = fakeDocument();
    const told: boolean[] = [];
    const stop = watchEditKeys(doc, (on) => told.push(on));
    expect(told, "読み込み直した画面が、前の知らせを取り消す").toStrictEqual([
      false,
    ]);
    await move(true, "focusin");
    await move(true, "focusin");
    expect(told).toStrictEqual([false, true]);
    await move(false, "focusout");
    expect(told).toStrictEqual([false, true, false]);
    await move(true, "focusin");
    await move(false, "pointerdown");
    expect(told.slice(3), "入力欄が消えて focusout が無い").toStrictEqual([
      true,
      false,
    ]);
    stop();
    await move(true, "focusin");
    expect(told.length).toBe(5);
  });
}
