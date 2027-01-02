import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  NUDGE_LIMIT_MS,
  SEEK_WAIT_MS,
  watchStuckSeek,
  type SeekingVideo,
} from "./stuckSeek.ts";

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
