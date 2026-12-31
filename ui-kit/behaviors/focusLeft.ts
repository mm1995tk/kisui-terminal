// フォーカスを受けて字やキーを待つ部品（InlineInput・ConfirmBelow）が、フォーカスが外れたときに、やめるかを決める。

/**
 * el の中からフォーカスが外れたとき（blur・focusout）に、kisui のほかの所へ移ったか。
 * ほかのアプリに切り替えただけなら、フォーカスは el の中に残っている（戻ると続きを打てる）ので false。内蔵ブラウザのページを
 * 押したときは、画面が el からフォーカスを外す（apps/browser/ui/gui/frontend/ui/pageKeys.ts）ので、ほかの所を押したときと同じく true。
 * document.hasFocus() では、この 2 つを見分けられない（どちらも、キーは画面に無い）。
 */
export const focusLeft = (
  el: Pick<Element, "contains">,
  active: Element | null = document.activeElement,
): boolean => !el.contains(active);
