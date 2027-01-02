// サイドバーの絵に使う Nerd Fonts の字（Symbols Nerd Font Mono。support/ui/styles/symbols_nerd_font.css が持つ）。
// 字の名前は Nerd Fonts の cheat sheet のもの。描くときは .nf（sidebar.css）を付けた要素に入れる。

export const ICON = {
  /** nf-fa-terminal：ターミナルのタブ */
  terminal: "",
  /** nf-fa-globe：ブラウザのタブ */
  globe: "",
  /** nf-fa-database：DB のタブ（#347） */
  database: "\uf1c0",
  /** nf-fa-plug：DB のタブの接続の名前 */
  plug: "\uf1e6",
  /** nf-fa-link：ブラウザのタブの URL */
  link: "",
  /** nf-fa-folder：フォルダのパス */
  folder: "",
  /** nf-fa-square_o：空のタブ（まだ Pane が無い） */
  emptyTab: "\uf096",
  /** nf-fa-th_large：2 つ以上の Pane を並べた Tab */
  split: "\uf009",
  /** nf-fa-plus：タブを足す */
  plus: "",
  /** nf-fa-pencil：名前を変える */
  pencil: "",
  /** nf-fa-times：閉じる */
  close: "",
} as const;
