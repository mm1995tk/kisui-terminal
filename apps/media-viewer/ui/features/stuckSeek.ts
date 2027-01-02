// 止めた動画の移動が終わらないとき、少しだけ再生して終わらせる。
//
// macOS の WebKit は、コマの間隔の長い動画（1 秒 2 コマで起き、10 コマでは起きなかった）で、止めたまま currentTime を変えると、移動が
// 終わらない（seeking が true のまま、seeked が来ない。操作バーの時刻が進まない）。再生すると終わるので、音を消して再生し、終わったら止める。
// seeked が来ても、絵はまだ古いことがある。そこで止めると古い絵が残るので、移動した先のコマが出るまで再生する。その分、時刻は
// 移動した先より少し進む。キー（VideoView.tsx）でも、動画の操作バーでも同じように起きるので、動画の知らせを見て決める。

/** <video> のうち、ここで使うもの。 */
export type SeekingVideo = Pick<
  HTMLVideoElement,
  | "seeking"
  | "paused"
  | "ended"
  | "muted"
  | "currentTime"
  | "duration"
  | "play"
  | "pause"
  | "requestVideoFrameCallback"
  | "cancelVideoFrameCallback"
  | "addEventListener"
  | "removeEventListener"
>;

/** 移動が終わるのを待つ時間（ms）。ふつうの移動は、これより早く終わる */
export const SEEK_WAIT_MS = 300;
/** 移動を終わらせるために再生する、いちばん長い時間（ms）。1 秒 2 コマの動画で、移動した先のコマが出るまで 1.5 秒かかることがある */
export const NUDGE_LIMIT_MS = 2500;
/** コマの時刻と currentTime の差がこれ以内なら、移動した先のコマとみなす（秒） */
const NEAR_SECONDS = 1;

export type StuckSeekWatch = {
  /** 再生と停止を切り替える。移動を終わらせるための再生は、人には止まって見えるので、そのまま本当の再生にする */
  toggle: () => void;
  /** 消音を切り替える。移動を終わらせるための消音は、数に入れない */
  toggleMute: () => void;
  dispose: () => void;
};

/** 動画 v の移動を見張る。 */
export function watchStuckSeek(v: SeekingVideo): StuckSeekWatch {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let frame: number | undefined;
  /** 最後の移動の先のコマが出たか */
  let arrived = false;
  /**
   * この動画で、移動が終わらなかったことがあるか。あった動画は、seeked が来ても絵が古いままのことがあるので、コマも確かめる。
   * 無い動画では確かめない（同じ絵が長く続く動画では、正しく移動しても、コマの時刻が離れているため）
   */
  let stuck = false;
  /**
   * 移動を終わらせるために再生しているところか。muted は、終わったら戻す値。
   * playing は、再生が本当に始まったか。始まる前に pause() すると、WebKit は、その後で再生を始めてしまうことがある
   */
  let nudging: { muted: boolean; playing: boolean } | undefined;

  const stopWatching = () => {
    clearTimeout(timer);
    if (frame !== undefined) v.cancelVideoFrameCallback(frame);
    frame = undefined;
  };
  const end = () => {
    stopWatching();
    if (!nudging) return;
    v.muted = nudging.muted;
    nudging = undefined;
  };
  const watchFrame = () => {
    frame = v.requestVideoFrameCallback((_now, { mediaTime }) => {
      frame = undefined;
      if (Math.abs(mediaTime - v.currentTime) > NEAR_SECONDS) {
        watchFrame();
        return;
      }
      arrived = true;
      pauseIfDone();
    });
  };
  const pauseIfDone = () => {
    if (nudging?.playing && arrived && !v.seeking) v.pause();
  };
  const onPlaying = () => {
    if (!nudging) return;
    nudging.playing = true;
    pauseIfDone();
  };
  const check = () => {
    const done = !v.seeking && (arrived || !stuck);
    // 終わりまで進めた動画は、再生すると初めに戻るので、再生しない
    if (done || !v.paused || v.ended || v.currentTime >= v.duration) {
      stopWatching();
      return;
    }
    stuck = true;
    nudging = { muted: v.muted, playing: false };
    v.muted = true;
    timer = setTimeout(() => v.pause(), NUDGE_LIMIT_MS);
    v.play().catch(end);
  };
  const onSeeking = () => {
    if (!nudging && !v.paused) return;
    stopWatching();
    arrived = false;
    watchFrame();
    timer = nudging
      ? setTimeout(() => v.pause(), NUDGE_LIMIT_MS)
      : setTimeout(check, SEEK_WAIT_MS);
  };
  v.addEventListener("seeking", onSeeking);
  v.addEventListener("seeked", pauseIfDone);
  v.addEventListener("playing", onPlaying);
  v.addEventListener("pause", end);
  return {
    toggle: () => {
      if (nudging) end();
      else if (v.paused) void v.play();
      else v.pause();
    },
    toggleMute: () => {
      if (nudging) nudging.muted = !nudging.muted;
      else v.muted = !v.muted;
    },
    dispose: () => {
      v.removeEventListener("seeking", onSeeking);
      v.removeEventListener("seeked", pauseIfDone);
      v.removeEventListener("playing", onPlaying);
      v.removeEventListener("pause", end);
      if (nudging) v.pause();
      end();
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  /** <video> の代わり。移動は done、コマは show を呼ぶまで来ない。 */
  class Video extends EventTarget {
    seeking = false;
    paused = true;
    ended = false;
    muted = false;
    currentTime = 1;
    duration = 60;
    plays = 0;
    private frame: VideoFrameRequestCallback | undefined;
    play() {
      this.plays++;
      this.paused = false;
      return Promise.resolve();
    }
    pause() {
      if (this.paused) return;
      this.paused = true;
      this.dispatchEvent(new Event("pause"));
    }
    requestVideoFrameCallback(callback: VideoFrameRequestCallback) {
      this.frame = callback;
      return 1;
    }
    cancelVideoFrameCallback() {
      this.frame = undefined;
    }
    /** 頼まれた再生が、本当に始まる */
    begin() {
      this.dispatchEvent(new Event("playing"));
    }
    seek(to: number) {
      this.currentTime = to;
      this.seeking = true;
      this.dispatchEvent(new Event("seeking"));
    }
    done() {
      this.seeking = false;
      this.dispatchEvent(new Event("seeked"));
    }
    show(mediaTime: number) {
      const frame = this.frame;
      this.frame = undefined;
      frame?.(0, { mediaTime } as VideoFrameCallbackMetadata);
    }
  }

  describe("watchStuckSeek", () => {
    beforeEach(() =>
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
    );
    afterEach(() => vi.useRealTimers());
    const start = () => {
      const v = new Video();
      return { v, watch: watchStuckSeek(v as unknown as SeekingVideo) };
    };
    /** 移動が終わらず、終わらせるための再生が始まったところ */
    const startNudging = () => {
      const s = start();
      s.v.seek(11);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect([s.v.paused, s.v.muted]).toStrictEqual([false, true]);
      s.v.begin();
      return s;
    };

    it("移動が終わらなければ、音を消して再生し、移動した先のコマが出たら止めて、音を戻す", () => {
      const { v } = startNudging();
      v.done();
      v.show(2);
      expect(v.paused, "古いコマでは止めない").toBe(false);
      v.show(11);
      expect([v.paused, v.muted]).toStrictEqual([true, false]);
    });

    it("コマが先に出ても、移動が終わるまでは止めない", () => {
      const { v } = startNudging();
      v.show(11);
      expect(v.paused).toBe(false);
      v.done();
      expect(v.paused).toBe(true);
    });

    it("コマが先に出ても、再生が本当に始まるまでは止めない（始まる前に止めると、後から再生が始まるため）", () => {
      const { v } = start();
      v.seek(11);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      v.done();
      v.show(11);
      expect(v.paused).toBe(false);
      v.begin();
      expect([v.paused, v.muted]).toStrictEqual([true, false]);
    });

    it("消音にしていた動画は、消音のままにする", () => {
      const { v } = start();
      v.muted = true;
      v.seek(11);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      v.begin();
      v.done();
      v.show(11);
      expect([v.paused, v.muted]).toStrictEqual([true, true]);
    });

    it("すぐ終わる移動と、再生中の移動には、何もしない", () => {
      const { v } = start();
      v.seek(11);
      v.done();
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect(v.plays).toBe(0);
      v.paused = false;
      v.seek(21);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect([v.plays, v.paused]).toStrictEqual([0, false]);
    });

    it("移動が終わらなかったことのある動画は、終わっても、コマが出なければ再生する", () => {
      const { v } = startNudging();
      v.done();
      v.show(11);
      v.seek(6);
      v.done();
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect(v.plays).toBe(2);
      v.begin();
      v.show(6);
      expect(v.paused).toBe(true);
      v.seek(16);
      v.done();
      v.show(16);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect(v.plays, "コマが出た移動では再生しない").toBe(2);
    });

    it("終わりまで進めたら、再生しない（初めに戻るため）", () => {
      const { v } = start();
      v.seek(60);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect(v.plays).toBe(0);
    });

    it("再生しても終わらなければ、止めて、音を戻す", () => {
      const { v } = startNudging();
      vi.advanceTimersByTime(NUDGE_LIMIT_MS);
      expect([v.paused, v.muted]).toStrictEqual([true, false]);
    });

    it("続けて移動したら、最後の移動から待つ", () => {
      const { v } = start();
      v.seek(11);
      vi.advanceTimersByTime(SEEK_WAIT_MS - 1);
      v.seek(21);
      vi.advanceTimersByTime(SEEK_WAIT_MS - 1);
      expect(v.plays).toBe(0);
      vi.advanceTimersByTime(1);
      expect(v.plays).toBe(1);
    });

    it("再生している間に次の移動が来たら、その先のコマまで再生する", () => {
      const { v } = startNudging();
      vi.advanceTimersByTime(NUDGE_LIMIT_MS - 1);
      v.seek(21);
      v.done();
      v.show(11);
      vi.advanceTimersByTime(NUDGE_LIMIT_MS - 1);
      expect(v.paused).toBe(false);
      v.show(21);
      expect([v.paused, v.muted, v.plays]).toStrictEqual([true, false, 1]);
    });

    it("再生している間に人が再生を頼んだら、音を戻して、そのまま再生を続ける", () => {
      const { v, watch } = startNudging();
      watch.toggle();
      v.done();
      v.show(11);
      vi.advanceTimersByTime(NUDGE_LIMIT_MS);
      expect([v.paused, v.muted]).toStrictEqual([false, false]);
      watch.toggle();
      expect(v.paused).toBe(true);
    });

    it("再生している間に人が消音を切り替えたら、止めた後に効く", () => {
      const { v, watch } = startNudging();
      watch.toggleMute();
      expect(v.muted).toBe(true);
      v.done();
      v.show(11);
      expect(v.muted).toBe(true);
      watch.toggleMute();
      expect(v.muted).toBe(false);
    });

    it("見張るのをやめたら、再生を止めて、あとは何もしない", () => {
      const { v, watch } = startNudging();
      watch.dispose();
      expect([v.paused, v.muted]).toStrictEqual([true, false]);
      v.seek(21);
      vi.advanceTimersByTime(SEEK_WAIT_MS);
      expect(v.plays).toBe(1);
    });
  });
}
