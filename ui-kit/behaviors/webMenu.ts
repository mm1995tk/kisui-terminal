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
function isTextField(el: Pressed | null): boolean {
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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** 要素の代わり。tags は、自分と祖先（内側から。`input[type=checkbox]` のように書く）。 */
  const el = (...tags: string[]): Pressed => ({
    isContentEditable: tags.includes("[contenteditable]"),
    closest: (selector) =>
      selector.split(", ").some((s) => {
        const [name, ...nots] = s.split(":not(");
        return tags.some(
          (t) =>
            (t === name || t.startsWith(`${name}[`)) &&
            !nots.some((n) => t.endsWith(n.slice(0, -1))),
        );
      }) || null,
  });

  describe("字を打つ入力欄か（isTextField）", () => {
    it.each([
      { at: el("input"), field: true },
      { at: el("input[type=search]"), field: true },
      { at: el("textarea"), field: true },
      { at: el("span", "[contenteditable]"), field: true },
      { at: el("input[type=checkbox]"), field: false },
      { at: el("span", "button"), field: false },
      { at: el("textarea", "[data-keys-only]"), field: false },
      { at: null, field: false },
    ])(
      "input・textarea・contenteditable だけ。字を打たない input と、打ったものを受けるだけの見えない欄は数えない（%#）",
      ({ at, field }) => {
        expect(isTextField(at)).toBe(field);
      },
    );
  });

  /** Window の代わり。選択は、画面の (0,0)〜(10,10) にある字 1 つを選ぶか、何も選ばないか。 */
  function fakeWindow() {
    const target = new EventTarget();
    let selected = false;
    const win = Object.assign(target, {
      getSelection: () => ({
        isCollapsed: !selected,
        rangeCount: selected ? 1 : 0,
        getRangeAt: () => ({
          getClientRects: () => [{ left: 0, top: 0, right: 10, bottom: 10 }],
        }),
        removeAllRanges: () => void (selected = false),
      }),
    }) as unknown as Window;
    watchWebMenu(win);
    const fire = (type: string, at: Pressed, more: object) => {
      const e = new Event(type, { cancelable: true });
      Object.defineProperty(e, "target", { value: at });
      win.dispatchEvent(Object.assign(e, more));
      return e.defaultPrevented;
    };
    return {
      select: (on: boolean) => void (selected = on),
      selected: () => selected,
      /** (x, x) を右クリックする。WebView のメニューが出るなら true。between は、押したあとメニューが出る前に起こること */
      rightClick(at: Pressed, x = 5, between?: () => void): boolean {
        const more = { button: 2, ctrlKey: false, clientX: x, clientY: x };
        expect(fire("pointerdown", at, more), "押したことは止めない").toBe(
          false,
        );
        between?.();
        return !fire("contextmenu", at, more);
      },
    };
  }

  describe("右クリックで WebView のメニューを出さない（watchWebMenu）", () => {
    it("字の無い所・字の上では出さず、入力欄では出す", () => {
      const w = fakeWindow();
      expect(w.rightClick(el("li"))).toBe(false);
      expect(w.rightClick(el("canvas", "[data-keys-only]"))).toBe(false);
      expect(w.rightClick(el("input"))).toBe(true);
    });

    it("選んである字の上では、コピーのために出す。選んでいない所では出さない", () => {
      const w = fakeWindow();
      w.select(true);
      expect(w.rightClick(el("p"), 5)).toBe(true);
      expect(w.rightClick(el("p"), 50)).toBe(false);
      expect(w.selected()).toBe(true);
    });

    it("右クリックで WebKit が選んだ単語は、選んであった字に数えず、選択を戻す", () => {
      const w = fakeWindow();
      const word = () => w.select(true);
      expect(w.rightClick(el("p"), 5, word)).toBe(false);
      expect(w.selected()).toBe(false);
    });
  });
}
