// フォーカスを受けて字やキーを待つ部品（InlineInput・ConfirmBelow）が、フォーカスが外れたときに、やめるかを決める。

/**
 * el の中からフォーカスが外れたとき（blur・focusout）に、kisui のほかの所へ移ったか。
 * ほかのアプリに切り替えただけなら、フォーカスは el の中に残っている（戻ると続きを打てる）ので false。内蔵ブラウザのページを
 * 押したときは、画面が el からフォーカスを外す（pane-apps/browser/ui/views/page-keys.ts）ので、ほかの所を押したときと同じく true。
 * document.hasFocus() では、この 2 つを見分けられない（どちらも、キーは画面に無い）。
 */
export const focusLeft = (
  el: Pick<Element, "contains">,
  active: Element | null = document.activeElement,
): boolean => !el.contains(active);

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  const body = {} as Element;
  const other = {} as Element;
  const button = {} as Element;
  /** 問いや入力欄。中に button を持つ */
  const el = {} as Element;
  el.contains = (n) => n === el || n === button;

  it("kisui のほかの所を押した・内蔵ブラウザのページを押して画面からフォーカスを外したときは、やめる", () => {
    expect(focusLeft(el, other)).toBe(true);
    expect(focusLeft(el, body)).toBe(true);
    expect(focusLeft(el, null)).toBe(true);
  });

  it("ほかのアプリに切り替えただけ・中の別の要素へ移っただけなら、やめない", () => {
    expect(focusLeft(el, el)).toBe(false);
    expect(focusLeft(el, button)).toBe(false);
  });
}
