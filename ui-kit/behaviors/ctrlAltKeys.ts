// macOS の日本語入力がオンの間も、Ctrl+Alt のキーを、オフのときと同じキーとして画面に届ける（#983）。
//
// 日本語入力は、変換していないときの Ctrl+Alt+N でも、制御文字（\x0e）1 つの変換を始める。イベントは
//   compositionstart → compositionupdate → beforeinput → input → keydown（変換中のキーの形）→ keyup
// の順に届き、keydown を preventDefault しても、制御文字と変換が入力欄に残る。Shortcut には当たらず、次に打つ字も
// 制御文字の続きになる。そこで、Ctrl と Alt を押している間に始まった変換は、
//   1. 画面のほかの所に知らせない
//   2. keydown が来たら、変換をやめて、入力欄を始まる前に戻す
//   3. その keydown の代わりに、ふつうのキーの keydown を送る
// 先に字を打って変換している途中の Ctrl+Alt のキーは、変換のキーのまま（変換が Ctrl+Alt より前に始まっている）。

/** 変換が始まってから keydown までに届くイベントと、変換をやめるときに届くイベント */
const COMPOSING = [
  "compositionupdate",
  "compositionend",
  "beforeinput",
  "input",
] as const;
const FOCUS = ["blur", "focus", "focusin", "focusout"] as const;

type Field = HTMLInputElement | HTMLTextAreaElement;

/** Ctrl+Alt のキーが始めた変換。 */
interface Started {
  field: Field;
  /** 始まる前の、入力欄の中身とカーソル */
  value: string;
  from: number | null;
  to: number | null;
}

/** 記号のキーの keyCode（code ごと） */
const SIGNS: Readonly<Record<string, number>> = {
  Space: 32,
  Semicolon: 186,
  Equal: 187,
  Comma: 188,
  Minus: 189,
  Period: 190,
  Slash: 191,
  Backquote: 192,
  BracketLeft: 219,
  Backslash: 220,
  BracketRight: 221,
  Quote: 222,
};

/** 日本語入力がオフのときの keyCode。 */
function plainKeyCode(code: string): number {
  const char = /^(?:Key([A-Z])|Digit(\d))$/.exec(code);
  return char ? (char[1] ?? char[2]!).charCodeAt(0) : (SIGNS[code] ?? 0);
}

const isField = (t: EventTarget | null): t is Field =>
  !!t && "value" in t && "setSelectionRange" in t;

/** 見張りを始める。ほかの所がキーを受け始める前に、window に 1 回だけ付ける。返す関数でやめる。 */
export function watchCtrlAltKeys(win: Window): () => void {
  /** Ctrl と Alt の両方を押しているか */
  let held = false;
  let started: Started | undefined;
  /** 変換をやめるために、フォーカスを外して戻している間か */
  let ending = false;
  /** 最後に離したキー。keyup が keydown より先に届くことがある */
  let lastUp: { code: string; at: number } | undefined;

  const hide = (e: Event) => e.stopImmediatePropagation();

  const onStart = (e: Event) => {
    if (!held || !isField(e.target)) return;
    const field = e.target;
    started = {
      field,
      value: field.value,
      from: field.selectionStart,
      to: field.selectionEnd,
    };
    hide(e);
  };
  const onComposing = (e: Event) => {
    if (started && e.target === started.field) hide(e);
  };
  const onFocus = (e: Event) => {
    if (ending && e.target !== win) hide(e);
  };

  /** 変換をやめて、入力欄を始まる前に戻す。 */
  const undo = (s: Started) => {
    ending = true;
    try {
      // WebKit では、フォーカスを外すと変換が終わる。字は残るので、中身を戻す
      s.field.blur();
      s.field.value = s.value;
      s.field.focus({ preventScroll: true });
      if (s.from !== null) s.field.setSelectionRange(s.from, s.to);
    } finally {
      ending = false;
      started = undefined;
    }
  };

  const onKeyDown = (e: KeyboardEvent) => {
    held = e.ctrlKey && e.altKey;
    const s = started;
    if (!s || !e.isTrusted || ["Control", "Alt", "Shift"].includes(e.key))
      return;
    undo(s);
    if (!held) return;
    hide(e);
    e.preventDefault();
    const send = (type: "keydown" | "keyup") => {
      const key = new KeyboardEvent(type, {
        key: e.key,
        code: e.code,
        location: e.location,
        ctrlKey: true,
        altKey: true,
        shiftKey: e.shiftKey,
        metaKey: e.metaKey,
        repeat: type === "keydown" && e.repeat,
        bubbles: true,
        cancelable: true,
        composed: true,
      });
      // KeyboardEvent の引数には無い項目
      for (const name of ["keyCode", "which"])
        Object.defineProperty(key, name, { value: plainKeyCode(e.code) });
      s.field.dispatchEvent(key);
    };
    send("keydown");
    // 離したことが先に届いていれば、押したままに見えないように、もう 1 度伝える
    if (lastUp?.code === e.code && lastUp.at >= e.timeStamp) send("keyup");
  };
  const onKeyUp = (e: KeyboardEvent) => {
    held = e.ctrlKey && e.altKey;
    if (e.isTrusted) lastUp = { code: e.code, at: e.timeStamp };
  };
  // ほかのアプリへ移ると、離したことが届かない
  const onLeave = (e: Event) => {
    if (e.target === win) held = false;
  };

  const all: [string, (e: never) => void][] = [
    ["keydown", onKeyDown],
    ["keyup", onKeyUp],
    ["compositionstart", onStart],
    ...COMPOSING.map((t) => [t, onComposing] as [string, typeof onComposing]),
    ...FOCUS.map((t) => [t, onFocus] as [string, typeof onFocus]),
    ["blur", onLeave],
  ];
  for (const [type, on] of all)
    win.addEventListener(type, on as EventListener, true);
  return () => {
    for (const [type, on] of all)
      win.removeEventListener(type, on as EventListener, true);
  };
}
