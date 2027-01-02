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

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it.each([
    ["続けて押した 2 回目は捨てる", ["mousedown 2", "dblclick 2"], 0],
    ["捨てるのは 1 回だけ", ["mousedown 2", "dblclick 2", "dblclick 2"], 1],
    ["押し直したあとは届く", ["mousedown 1", "mousedown 2", "dblclick 2"], 1],
  ])("ダブルクリックを、%s", (_, events, want) => {
    // window の代わり。捨てる側は先に付くので、同じ相手でも先に受ける
    const win = new EventTarget();
    let opened = 0;
    dropDoubleClick(win);
    win.addEventListener("dblclick", () => opened++);
    for (const e of events) {
      const [type, detail] = e.split(" ");
      win.dispatchEvent(new CustomEvent(type!, { detail: Number(detail) }));
    }
    expect(opened).toBe(want);
  });
}
