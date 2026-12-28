// 右クリックで、WebView のメニュー（「再読み込み」など）を出さない。どの Window の画面でも、index.tsx がここを 1 回だけ呼ぶ。
// 「再読み込み」を選ぶと、画面が作り直されて接続が切れ、開いているもの・書きかけのものが失われる。
//
// 残すのは、メニューの「コピー」「貼り付け」が要る所だけ：
// - 字を打つ入力欄（input・textarea・contenteditable）。
// - 押す前から選んであった字の上（エラーの文・説明の文などのコピー）。macOS の WebKit は、右クリックした所の単語を、メニューを出す前に
//   自分で選ぶので、押したときの選択で決める。後の選択で決めると、字の上ではいつもメニューが出る。
// ターミナルやエディタの、打ったものを受けるだけの見えない入力欄は、入力欄に数えない（その欄か、それを中に持つ要素に、
// 属性 data-keys-only を付ける）。
//
// 止めるのはメニューだけで、押したことは止めない。右クリックを使うターミナルの中のプログラムには、今までどおり届く。
// kisui が自分のメニューを出す所（Workspace band・エディタのファイルツリー）は、contextmenu を自分で受けて出す。
// 内蔵ブラウザのページ（子の webview）と、PDF の欄（iframe）の中は、別の文書なので、ここには届かない（それぞれのメニューのまま）。

/** 字を打たない input の種類。 */
const NOT_TEXT = [
  "button",
  "checkbox",
  "color",
  "file",
  "image",
  "radio",
  "range",
  "reset",
  "submit",
];

/** 押された所のうち、ここで見る部分（DOM の HTMLElement）。 */
export interface Pressed {
  closest(selector: string): unknown;
  isContentEditable?: boolean;
}

/** 押された所が、字を打つ入力欄か。 */
export function isTextField(el: Pressed | null): boolean {
  if (!el || el.closest("[data-keys-only]")) return false;
  const input = `input${NOT_TEXT.map((t) => `:not([type=${t}])`).join("")}`;
  return !!el.isContentEditable || !!el.closest(`${input}, textarea`);
}

/** 画面の点 (x, y) が、選んである字の上にあるか。 */
function onSelection(sel: Selection | null, x: number, y: number): boolean {
  if (!sel || sel.isCollapsed) return false;
  for (let i = 0; i < sel.rangeCount; i++)
    for (const r of sel.getRangeAt(i).getClientRects())
      if (x >= r.left && x <= r.right && y >= r.top && y <= r.bottom)
        return true;
  return false;
}

/** 右クリックで WebView のメニューが出ないようにする。 */
export function watchWebMenu(win: Window): void {
  const selection = () => win.getSelection();
  const look = (e: MouseEvent) => ({
    /** 選んである字の上か */
    onText: onSelection(selection(), e.clientX, e.clientY),
    /** 何か選んであるか */
    some: selection()?.isCollapsed === false,
  });
  /** 右クリック（macOS の Ctrl を押したクリックも）で押したときの選択。キーで出したメニューには無い */
  let before: ReturnType<typeof look> | undefined;
  win.addEventListener(
    "pointerdown",
    (e) => {
      before = e.button === 2 || e.ctrlKey ? look(e) : undefined;
    },
    true,
  );
  // 部品が先に受けて止めても働くように、capture で受ける
  win.addEventListener(
    "contextmenu",
    (e) => {
      const was = before ?? look(e);
      before = undefined;
      if (was.onText || isTextField(e.target as HTMLElement | null)) return;
      e.preventDefault();
      // メニューのために WebKit が選んだ単語は、メニューを出さないので戻す
      if (!was.some && selection()?.isCollapsed === false)
        selection()?.removeAllRanges();
    },
    true,
  );
}
