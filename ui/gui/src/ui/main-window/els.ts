/** メインウィンドウの要素のうち、キーの行き先や大きさを決めるのに読むもの。描いたときに layout.tsx・Sidebar・ContentArea が入れる。 */
export interface WindowEls {
  /** Window 全体（main.app） */
  app?: HTMLElement;
  /** サイドバー（nav） */
  nav?: HTMLElement;
  /** 右のペイン（ターミナルのグリッドとブラウザのページを出す所） */
  main?: HTMLDivElement;
  /** Window の地（modules/window-ground/） */
  ground?: HTMLElement;
  /** 内蔵ブラウザのページ（子の webview）を、画面の並びが変わるより先に動かす（apps/browser/ui/gui/frontend/ui/pageViews.ts） */
  movePagesAhead?: (preview: () => () => void, change: () => void) => void;
}
