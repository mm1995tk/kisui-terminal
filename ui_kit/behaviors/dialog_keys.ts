// Dialog（card.tsx の ModalCard）が閉じた後に、キーをどこへ戻すかの受け口。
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

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("差し込む前は、Dialog が自分でフォーカスを戻す（偽を返す）", () => {
    expect(holdDialogKeys(null)()).toBe(false);
  });

  it("差し込んだ後は、開くときと閉じるときに、差し込んだ側を呼ぶ", () => {
    const calls: string[] = [];
    setDialogKeys(() => {
      calls.push("open");
      return () => {
        calls.push("close");
        return true;
      };
    });
    const close = holdDialogKeys(null);
    expect(calls).toStrictEqual(["open"]);
    expect(close()).toBe(true);
    expect(calls).toStrictEqual(["open", "close"]);
  });
}
