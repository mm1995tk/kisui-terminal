// 移っている間に打たれたキー（features/workspaces/typeahead.ts）のうち、取っておくものを選び、あとで打ち直す。
import { isComposingKey } from "#ui-kit/ime.ts";
import { isOperationKey } from "../../features/workspaces/lastTab.ts";

/**
 * キー e を取っておいて、あとで打ち直せるか。日本語の変換のキー・dead key・Cmd を押したキー（貼り付けなど）・
 * Ctrl+Shift のキー（Linux の貼り付けなど）は、webview の既定の動きが要るので、打ち直せない。
 * ターミナルの外の入力欄に打っているキーも取らない。
 */
export function canReplay(e: KeyboardEvent, mac: boolean): boolean {
  if (isComposingKey(e) || e.key === "Dead" || e.metaKey) return false;
  if ((e.ctrlKey && e.shiftKey) || !isOperationKey(e, mac)) return false;
  const at = e.target;
  return (
    at === document.body ||
    (at instanceof Element && at.classList.contains("coneko-term-input"))
  );
}

/** キー e を、今キーの向いているターミナルに打ち直す。ターミナルでなければ何もしない。 */
export function replayKey(e: KeyboardEvent): void {
  const at = document.activeElement;
  if (!at?.classList.contains("coneko-term-input")) return;
  const send = (type: "keydown" | "keypress", code: number) => {
    const ev = new KeyboardEvent(type, {
      key: e.key,
      code: e.code,
      location: e.location,
      ctrlKey: e.ctrlKey,
      shiftKey: e.shiftKey,
      altKey: e.altKey,
      repeat: e.repeat,
      bubbles: true,
      cancelable: true,
      composed: true,
    });
    // KeyboardEvent の引数には無い項目。ターミナルは、これで字を打つキーかを見分ける
    for (const p of ["keyCode", "which", "charCode"] as const)
      Object.defineProperty(ev, p, {
        value: p === "charCode" && type === "keydown" ? 0 : code,
      });
    return at.dispatchEvent(ev);
  };
  // ターミナルが keydown で送らない字（大文字・空白など）は、webview と同じに、続けて keypress を送る
  if (send("keydown", e.which) && [...e.key].length === 1)
    send("keypress", e.key.codePointAt(0)!);
}
