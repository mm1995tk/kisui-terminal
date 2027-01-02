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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function setup(over: { onPage?: boolean; held?: boolean } = {}) {
    const now = {
      onPage: over.onPage ?? true,
      held: over.held ?? false,
      taken: false,
    };
    let timer: (() => void) | undefined;
    let sent = 0;
    const focus = createScreenFocus({
      later: (cb, ms) => {
        expect(ms).toBe(PAGE_WAIT_MS);
        timer = cb;
        return () => (timer = undefined);
      },
      held: () => now.held,
      onPage: () => now.onPage,
      taken: () => now.taken,
      focusActive: () => sent++,
    });
    return {
      now,
      focus,
      sent: () => sent,
      waiting: () => timer !== undefined,
      pass() {
        const cb = timer;
        timer = undefined;
        cb?.();
      },
    };
  }

  describe("Detached Window の画面にキーが来たとき、向けている Pane に向け直す", () => {
    it("ページにキーがあるときにターミナルを押したら、キーをページに戻さない", () => {
      const s = setup();
      // 押したことより先に、画面にキーが来る
      s.focus.came();
      expect(s.sent()).toBe(0);
      s.focus.pressed();
      s.now.onPage = false;
      s.now.taken = true;
      s.pass();
      expect(s.sent()).toBe(0);
    });

    it("押さずにキーが来たら、少し待ってページに向ける", () => {
      const s = setup();
      s.focus.came();
      s.pass();
      expect(s.sent()).toBe(1);
    });

    it("キーを受けない所を押したら、ページに向ける", () => {
      const s = setup();
      s.focus.came();
      s.focus.pressed();
      s.pass();
      expect(s.sent()).toBe(1);
    });

    it("前に押したことは、次にキーが来たときには数えない", () => {
      const s = setup();
      s.focus.pressed();
      s.now.taken = true;
      s.focus.came();
      s.pass();
      expect(s.sent()).toBe(1);
    });

    it("ページでない Pane には、待たずに向ける", () => {
      const s = setup({ onPage: false });
      s.focus.came();
      expect(s.sent()).toBe(1);
      expect(s.waiting()).toBe(false);
    });

    it("待つ間に画面からキーが離れたら、向けない", () => {
      const s = setup();
      s.focus.came();
      s.focus.left();
      s.pass();
      expect(s.sent()).toBe(0);
    });

    it("リーダーや Dialog の間は、画面に残す", () => {
      const s = setup({ held: true });
      s.focus.came();
      expect(s.waiting()).toBe(false);
      const t = setup();
      t.focus.came();
      t.now.held = true;
      t.pass();
      expect(t.sent()).toBe(0);
    });
  });

  describe("Detached Window の中身が出た直後に、キーを Pane に向ける", () => {
    /** ready は、ターミナルがキーを受けられるか（フォントを読み終えて開いたか） */
    function first(now: { held?: boolean; onPage?: boolean; ready?: boolean }) {
      let taken = false;
      let sent = 0;
      const go = () =>
        focusFirst({
          held: () => now.held ?? false,
          onPage: () => now.onPage ?? false,
          taken: () => taken,
          focusActive: () => {
            sent++;
            if (now.ready && !now.onPage) taken = true;
            return now.ready ?? false;
          },
        });
      return { now, go, sent: () => sent };
    }

    it("ターミナルがキーを受けられるまで、続けて試す", () => {
      const s = first({ ready: false });
      expect(s.go()).toBe(false);
      s.now.ready = true;
      expect(s.go()).toBe(true);
      // もう受けているので、向け直さない
      expect(s.go()).toBe(true);
      expect(s.sent()).toBe(2);
    });

    it("リーダー・Dialog の間は向けず、終わったら向ける", () => {
      const s = first({ ready: true, held: true });
      expect(s.go()).toBe(false);
      expect(s.sent()).toBe(0);
      s.now.held = false;
      expect(s.go()).toBe(true);
      expect(s.sent()).toBe(1);
    });

    it("ページは、向けられたら終える", () => {
      const s = first({ ready: false, onPage: true });
      expect(s.go()).toBe(false);
      s.now.ready = true;
      expect(s.go()).toBe(true);
    });
  });
}
