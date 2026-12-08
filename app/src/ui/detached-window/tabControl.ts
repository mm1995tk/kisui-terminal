// Detached Window の画面の中で、タブの中身（Terminal tab・Database tab・Browser tab のページ）が、リーダーのキーの処理（keys.ts）に
// 渡すもの。中身は、自分の状態（開いている Dialog・リサイズモード）をここに登録し、キーの処理はそれを見て動く。

/**
 * この Window のタブの中身が渡したもの（term・db・page）から、キーの処理が使うものを選ぶ。Terminal tab と Database tab の部品は、
 * どちらも（その Window がどの種類のタブを持っていても）マウントされるので、タブを持っている間だけ登録する（持っていなければ undefined）。
 * 持っているのは 1 種類のタブなので、どれか 1 つだけが登録されている。
 */
export function pickControl(c: {
  term?: TabControl;
  db?: TabControl;
  page?: TabControl;
}): TabControl | undefined {
  return c.term ?? c.db ?? c.page;
}

/** タブの中身が、キーの処理に渡すもの。 */
export interface TabControl {
  /** Dialog が出ている（リーダーに入らない） */
  modal?: () => boolean;
  /** リサイズモードの中か（中の間は、キーをすべて resizeKey に渡す） */
  resizing?: () => boolean;
  /** リサイズモードで key（features/terminal/resizeKeys.ts の resizeKeyName の名前）を押した */
  resizeKey?: (key: string) => void;
  /** ペインの Dialog（Actions for this tab）を開く。持たない種類のタブは省く（リーダーの `a` が出ない） */
  openWindow?: () => void;
  /** リーダーを出たあと、キーをタブの中身に戻す */
  refocus?: () => void;
}
