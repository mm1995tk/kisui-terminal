// かな漢字変換（IME）のキーの判定。Dialog（ui/gui/src）のキーを見る場所は、すべてこの isComposingKey で変換のキーを除く。
//
// e.isComposing だけでは足りない。macOS の WKWebView は、変換を確定する Enter の keydown が compositionend の後に来て、
// isComposing が false・keyCode が 229（key が Process）になることがある。isComposing だけを見ると、この Enter で
// 入力そのもの（名前を決める・URL を開くなど）まで確定してしまう（#172 で 1 か所だけ直し、#298 で全体をここにまとめた）。
//
// 新しく入力欄やキーの判定を足すときも、e.isComposing や e.keyCode を直に読まず、isComposingKey を使う。
// ime.ts の外で isComposing・keyCode を読むと oxlint が止め（oxlint.config.ts）、Enter・Esc を見るファイルが isComposingKey を
// 呼ぶことは tools/checks/window/composingKey.test.ts が確かめる。DOM には触らない（node --test で確かめられる）。

/** KeyboardEvent のうち、変換のキーかを見分けるのに使う項目。 */
export interface ComposingKeyLike {
  key: string;
  isComposing?: boolean;
  keyCode?: number;
  ctrlKey?: boolean;
  altKey?: boolean;
}

/**
 * キー e が、かな漢字変換のためのキー（変換中のキーと、変換を確定する Enter・取り消す Esc）か。
 * 当たるなら、入力欄の確定・取り消しや、Dialog のキーの割り当てに使わない。
 *
 * macOS では、日本語入力がオンなら、変換していなくても Ctrl+Alt のキーが keyCode 229 で来る。Ctrl と Alt を両方押すキーは
 * 変換に使わないので、変換中（isComposing）でなければ、ふつうのキーとして扱う（Shortcut に使える。#983）。
 */
export function isComposingKey(e: ComposingKeyLike): boolean {
  if (e.isComposing) return true;
  if (e.ctrlKey && e.altKey) return false;
  return e.key === "Process" || e.keyCode === 229;
}
