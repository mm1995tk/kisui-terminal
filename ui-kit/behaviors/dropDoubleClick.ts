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
  const { expect, test } = import.meta.vitest;

  /** window の代わり。届いたダブルクリックを数える（捨てる側は先に付くので、同じ相手でも先に受ける） */
  function setup() {
    const win = new EventTarget();
    let opened = 0;
    dropDoubleClick(win);
    win.addEventListener("dblclick", () => opened++);
    const fire = (type: string, detail: number) =>
      win.dispatchEvent(new CustomEvent(type, { detail }));
    return { fire, opened: () => opened };
  }

  test("続けて押した 2 回目のダブルクリックは捨てる", () => {
    const s = setup();
    s.fire("mousedown", 2);
    s.fire("dblclick", 2);
    expect(s.opened()).toBe(0);
  });

  test("押し直したあとのダブルクリックは届く", () => {
    const s = setup();
    s.fire("mousedown", 1);
    s.fire("mousedown", 2);
    s.fire("dblclick", 2);
    expect(s.opened()).toBe(1);
  });

  test("捨てるのは 1 回だけ", () => {
    const s = setup();
    s.fire("mousedown", 2);
    s.fire("dblclick", 2);
    s.fire("dblclick", 2);
    expect(s.opened()).toBe(1);
  });
}
