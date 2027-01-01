// サイドバーの下の面の高さ。面のガラスは Window の地（window-ground.css）が描くので、面の持ち主（sidebar/Panes.tsx）の高さをそこへ伝える。

const NAME = "--side-lower-h";

/** 今の下の面の高さを .app に入れる。下の面が無ければ、何もしない。 */
export function tellLowerHeight(app: HTMLElement | null): void {
  const panel = app?.querySelector(".side-panel");
  // zoom-outside: 使う所（window-ground.css）は zoom の外なので、画面の値のまま渡す
  const h = panel?.getBoundingClientRect().height;
  if (h !== undefined) app?.style.setProperty(NAME, `${h}px`);
}

/** 下の面が無くなったことを伝える。 */
export function forgetLowerHeight(app: HTMLElement): void {
  app.style.removeProperty(NAME);
}
