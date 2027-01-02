// Detached Window の画面にキーが来たとき（window の focus）に、キーを向けている Pane へ向け直す。
// 画面にも Tauri にも触らない。触れるもの（時計・向け直し）は deps で受け取る。

/**
 * キーを向けている Pane がページのとき、ページに向け直すまで待つ時間（ミリ秒）。
 * ページにキーがあるときに画面のターミナルを押すと、画面には、押したことより数ミリ秒先にキーが来る（Linux で確かめた）。
 * そこですぐにページへ向けると、押した所からキーを取り返してしまう。
 */
const PAGE_WAIT_MS = 100;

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

  /** キーはページに向いている。向け直した回数を sent で、待っているかを waiting で見る */
  function setup(over: { onPage?: boolean; held?: boolean } = {}) {
    const now = { onPage: true, held: false, taken: false, ...over };
    let timer: (() => void) | undefined;
    let sent = 0;
    const focus = createScreenFocus({
      later: (cb) => {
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
      /** 待つ時間が過ぎた */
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
      s.focus.pressed();
      Object.assign(s.now, { onPage: false, taken: true });
      s.pass();
      expect(s.sent()).toBe(0);
    });

    it("押さずに来たとき・キーを受けない所を押したときは、少し待ってページに向ける", () => {
      for (const pressed of [false, true]) {
        const s = setup();
        s.focus.came();
        if (pressed) s.focus.pressed();
        expect(s.sent()).toBe(0);
        s.pass();
        expect(s.sent()).toBe(1);
      }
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
      expect([s.sent(), s.waiting()]).toStrictEqual([1, false]);
    });

    it("待つ間に画面からキーが離れたとき・リーダーや Dialog が開いているときは、向けない", () => {
      const left = setup();
      left.focus.came();
      left.focus.left();
      const held = setup({ held: true });
      held.focus.came();
      expect(held.waiting()).toBe(false);
      const opened = setup();
      opened.focus.came();
      opened.now.held = true;
      for (const s of [left, held, opened]) {
        s.pass();
        expect(s.sent()).toBe(0);
      }
    });
  });

  describe("Detached Window の中身が出た直後に、キーを Pane に向ける", () => {
    /** ready は、Pane がキーを受けられるか（ターミナルなら、フォントを読み終えて開いたか） */
    function first(now: { held?: boolean; onPage?: boolean; ready: boolean }) {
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
            return now.ready;
          },
        });
      return { now, go, sent: () => sent };
    }

    it("Pane がキーを受けられるまで続けて試し、受けたら向け直さない。ページは、向けられたら終える", () => {
      for (const onPage of [false, true]) {
        const s = first({ ready: false, onPage });
        expect(s.go()).toBe(false);
        s.now.ready = true;
        expect(s.go()).toBe(true);
        expect(s.sent()).toBe(2);
        if (onPage) continue;
        expect(s.go()).toBe(true);
        expect(s.sent()).toBe(2);
      }
    });

    it("リーダー・Dialog の間は向けず、終わったら向ける", () => {
      const s = first({ ready: true, held: true });
      expect([s.go(), s.sent()]).toStrictEqual([false, 0]);
      s.now.held = false;
      expect([s.go(), s.sent()]).toStrictEqual([true, 1]);
    });
  });
}
