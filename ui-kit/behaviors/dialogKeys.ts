// Dialog（Card.tsx の ModalCard）が閉じた後に、キーをどこへ戻すかの受け口。
// ふつうは、開く前にフォーカスがあった要素へ戻す。開いている間にキーを向ける先が替わる画面（Pane の並び）は、起動のときに
// setDialogKeys で差し込み、戻す役を引き受ける。

/**
 * Dialog が開くときに呼ぶ。from は、開く前にフォーカスがあった要素。返す関数を、閉じるときに 1 回呼ぶ。
 * 真なら、差し込んだ側がキーを向けた（Dialog は from に戻さない）。偽なら、Dialog が from に戻す。
 */
export type HoldDialogKeys = (from: Element | null) => () => boolean;

let hold: HoldDialogKeys = () => () => false;

/** 戻す役を差し込む。起動のときに 1 回だけ呼ぶ。 */
export function setDialogKeys(h: HoldDialogKeys): void {
  hold = h;
}

/** Dialog が開いたことを、差し込んだ側に知らせる（ModalCard が呼ぶ）。 */
export const holdDialogKeys: HoldDialogKeys = (from) => hold(from);
