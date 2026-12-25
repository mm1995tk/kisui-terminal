// 1 回目の click で押したものが画面から消えると、2 回目の click は、その下にあったものに届き、そこでダブルクリックになる
// （行の問いの y を 2 回続けて押すと、問いが消えたあとの行が「開く」になる）。続けて押したダブルクリックだけを捨てる。

/** いまの click から続くダブルクリックを捨てる。次に押し始めたら（detail が 1 に戻ったら）やめる。click の中で呼ぶ。 */
export function dropDoubleClick(target: EventTarget = window): void {
  const end = () => {
    target.removeEventListener("dblclick", drop, { capture: true });
    target.removeEventListener("mousedown", onDown, { capture: true });
  };
  const drop = (e: Event) => {
    e.stopImmediatePropagation();
    end();
  };
  const onDown = (e: Event) => {
    if ((e as MouseEvent).detail <= 1) end();
  };
  target.addEventListener("dblclick", drop, { capture: true });
  target.addEventListener("mousedown", onDown, { capture: true });
}
