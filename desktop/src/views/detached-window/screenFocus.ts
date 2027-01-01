// Detached Window の画面にキーが来たとき（window の focus）に、キーを向けている Pane へ向け直す。
// 画面にも Tauri にも触らない。触れるもの（時計・向け直し）は deps で受け取る。

/**
 * キーを向けている Pane がページのとき、ページに向け直すまで待つ時間（ミリ秒）。
 * ページにキーがあるときに画面のターミナルを押すと、画面には、押したことより数ミリ秒先にキーが来る（Linux で確かめた）。
 * そこですぐにページへ向けると、押した所からキーを取り返してしまう。
 */
export const PAGE_WAIT_MS = 100;

/** createScreenFocus が画面に触れる口。テストでは手で進める偽物を渡す。 */
export interface ScreenFocusDeps {
  /** ms 後に cb を呼ぶ。返す関数で取り消す */
  later: (cb: () => void, ms: number) => () => void;
  /** キーを画面に残しておく間か（リーダー・Dialog・リサイズモード） */
  held: () => boolean;
  /** キーを向けている Pane が、内蔵ブラウザのページか */
  onPage: () => boolean;
  /** 画面の中の要素（ターミナルの入力欄など）が、キーを受けているか */
  taken: () => boolean;
  /** キーを向けている Pane に、キーを向ける */
  focusActive: () => void;
}

/**
 * 中身が出た直後に、キーを向けている Pane へ向けてみる。向け終えた（または、もう画面の中の要素が受けている）なら true、
 * まだなら false（次のフレームでもう一度呼ぶ）。リーダー・Dialog・リサイズモードの間は向けずに、終わるのを待つ。
 */
export function focusFirst(
  deps: Pick<ScreenFocusDeps, "held" | "onPage" | "taken"> & {
    /** キーを向けている Pane に、キーを向ける。Pane をまだ描いていなければ false */
    focusActive: () => boolean;
  },
): boolean {
  if (deps.taken()) return true;
  if (deps.held()) return false;
  const sent = deps.focusActive();
  // ページは、向けても画面の要素にはキーが来ないので、向けられたかで決める
  return (sent && deps.onPage()) || deps.taken();
}

/** 画面にキーが来た・離れた・押された、を受ける関数を作る。 */
export function createScreenFocus(deps: ScreenFocusDeps) {
  let cancel: (() => void) | undefined;
  let pressed = false;
  const stop = () => {
    cancel?.();
    cancel = undefined;
  };
  return {
    /** 画面にキーが来た */
    came(): void {
      stop();
      if (deps.held()) return;
      if (!deps.onPage()) {
        deps.focusActive();
        return;
      }
      pressed = false;
      cancel = deps.later(() => {
        cancel = undefined;
        // 押した所がキーを受けた
        if (deps.held() || (pressed && deps.taken())) return;
        deps.focusActive();
      }, PAGE_WAIT_MS);
    },
    /** 画面のどこかを押した */
    pressed(): void {
      pressed = true;
    },
    /** 画面からキーが離れた（ページを押した・ほかの Window に移った）・画面が無くなった */
    left: stop,
  };
}
