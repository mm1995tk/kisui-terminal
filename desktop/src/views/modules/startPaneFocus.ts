// 画面が動き出した直後に、最初に出すターミナルにキーを向ける（Main Window は、起動して最初に入ったワークスペースのターミナル。#596。
// Detached Window は、そこに置いた Terminal tab。#609）。
// ターミナルは、フォントを読み終えて開く（term.open）まで、キーを受けない。マシンにつながって欄が出てくるのも、
// 入ったあとになることがある。そこで、向けられるまで 1 フレームごとに試す。
// 利用者がキーを打った・押した、または時間が過ぎたら、やめる（あとから横取りしない）。
// 画面にも Tauri にも触らない。触れるもの（フレーム・入力の見張り・ターミナルへの向け直し）は env で受け取る。

/** 試すのをやめるまでのフレーム数（60fps でおよそ 10 秒）。 */
export const START_FOCUS_MAX_FRAMES = 600;

/** startPaneFocus が画面に触れる口（フレーム・入力の見張り・ターミナルへの向け直し）。テストでは手で進める偽物を渡す。 */
export interface StartPaneFocusEnv {
  /** 次のフレームで cb を呼ぶ。返す関数で取り消す。 */
  nextFrame: (cb: () => void) => () => void;
  /** 利用者のキー・ポインタの入力を見張る。返す関数でやめる。 */
  onUserInput: (cb: () => void) => () => void;
  /** 向けてみる。向け終えた（または試す必要が無い）なら "done"、まだ向けられないなら "retry"。 */
  tryFocus: () => "done" | "retry";
}

/** 起動した直後のフォーカスを始める。返す関数で取り消す。 */
export function startPaneFocus(env: StartPaneFocusEnv): () => void {
  let stopped = false;
  let cancelFrame: (() => void) | undefined;
  let frames = 0;
  const stopInput = env.onUserInput(() => stop());
  function stop() {
    if (stopped) return;
    stopped = true;
    cancelFrame?.();
    stopInput();
  }
  function step() {
    if (stopped) return;
    if (env.tryFocus() === "done" || ++frames >= START_FOCUS_MAX_FRAMES) {
      stop();
      return;
    }
    cancelFrame = env.nextFrame(step);
  }
  // 入った直後に、まず 1 回試す
  step();
  return stop;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** フレームと入力を手で進める env。 */
  function fakeEnv(results: Array<"done" | "retry">) {
    const queue: Array<() => void> = [];
    let input: (() => void) | undefined;
    let tries = 0;
    const env: StartPaneFocusEnv = {
      nextFrame(cb) {
        queue.push(cb);
        return () => {
          const i = queue.indexOf(cb);
          if (i >= 0) queue.splice(i, 1);
        };
      },
      onUserInput(cb) {
        input = cb;
        return () => {
          input = undefined;
        };
      },
      tryFocus: () => results[Math.min(tries++, results.length - 1)]!,
    };
    return {
      env,
      frame: () => queue.shift()?.(),
      pending: () => queue.length,
      press: () => input?.(),
      listening: () => input !== undefined,
      tries: () => tries,
    };
  }

  describe("startPaneFocus", () => {
    it("向けられたら 1 回で終わる", () => {
      const f = fakeEnv(["done"]);
      startPaneFocus(f.env);
      expect(f.tries()).toBe(1);
      expect(f.pending()).toBe(0);
      expect(f.listening()).toBe(false);
    });

    it("ターミナルが開くまで、1 フレームごとに試す", () => {
      const f = fakeEnv(["retry", "retry", "done"]);
      startPaneFocus(f.env);
      expect(f.tries()).toBe(1);
      f.frame();
      expect(f.tries()).toBe(2);
      f.frame();
      expect(f.tries()).toBe(3);
      expect(f.pending()).toBe(0);
      expect(f.listening()).toBe(false);
    });

    it("待っている間に利用者が押したら、あとから向けない", () => {
      const f = fakeEnv(["retry", "done"]);
      startPaneFocus(f.env);
      f.press();
      f.frame();
      expect(f.tries()).toBe(1);
      expect(f.pending()).toBe(0);
      expect(f.listening()).toBe(false);
    });

    it("向けられないまま時間が過ぎたら、やめる", () => {
      const f = fakeEnv(["retry"]);
      startPaneFocus(f.env);
      for (let i = 0; i < START_FOCUS_MAX_FRAMES + 5; i++) f.frame();
      expect(f.tries()).toBe(START_FOCUS_MAX_FRAMES);
      expect(f.listening()).toBe(false);
    });

    it("返した関数で取り消せる", () => {
      const f = fakeEnv(["retry"]);
      const stop = startPaneFocus(f.env);
      stop();
      f.frame();
      expect(f.tries()).toBe(1);
      expect(f.listening()).toBe(false);
    });
  });
}
