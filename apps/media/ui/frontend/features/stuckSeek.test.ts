import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it, mock } from "node:test";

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
  beforeEach(() => mock.timers.enable({ apis: ["setTimeout"] }));
  afterEach(() => mock.timers.reset());
  const start = () => {
    const v = new Video();
    return { v, watch: watchStuckSeek(v as unknown as SeekingVideo) };
  };
  /** 移動が終わらず、終わらせるための再生が始まったところ */
  const startNudging = () => {
    const s = start();
    s.v.seek(11);
    mock.timers.tick(SEEK_WAIT_MS);
    assert.deepEqual([s.v.paused, s.v.muted], [false, true]);
    s.v.begin();
    return s;
  };

  it("移動が終わらなければ、音を消して再生し、移動した先のコマが出たら止めて、音を戻す", () => {
    const { v } = startNudging();
    v.done();
    v.show(2);
    assert.equal(v.paused, false, "古いコマでは止めない");
    v.show(11);
    assert.deepEqual([v.paused, v.muted], [true, false]);
  });

  it("コマが先に出ても、移動が終わるまでは止めない", () => {
    const { v } = startNudging();
    v.show(11);
    assert.equal(v.paused, false);
    v.done();
    assert.equal(v.paused, true);
  });

  it("コマが先に出ても、再生が本当に始まるまでは止めない（始まる前に止めると、後から再生が始まるため）", () => {
    const { v } = start();
    v.seek(11);
    mock.timers.tick(SEEK_WAIT_MS);
    v.done();
    v.show(11);
    assert.equal(v.paused, false);
    v.begin();
    assert.deepEqual([v.paused, v.muted], [true, false]);
  });

  it("消音にしていた動画は、消音のままにする", () => {
    const { v } = start();
    v.muted = true;
    v.seek(11);
    mock.timers.tick(SEEK_WAIT_MS);
    v.begin();
    v.done();
    v.show(11);
    assert.deepEqual([v.paused, v.muted], [true, true]);
  });

  it("すぐ終わる移動と、再生中の移動には、何もしない", () => {
    const { v } = start();
    v.seek(11);
    v.done();
    mock.timers.tick(SEEK_WAIT_MS);
    assert.equal(v.plays, 0);
    v.paused = false;
    v.seek(21);
    mock.timers.tick(SEEK_WAIT_MS);
    assert.deepEqual([v.plays, v.paused], [0, false]);
  });

  it("移動が終わらなかったことのある動画は、終わっても、コマが出なければ再生する", () => {
    const { v } = startNudging();
    v.done();
    v.show(11);
    v.seek(6);
    v.done();
    mock.timers.tick(SEEK_WAIT_MS);
    assert.equal(v.plays, 2);
    v.begin();
    v.show(6);
    assert.equal(v.paused, true);
    v.seek(16);
    v.done();
    v.show(16);
    mock.timers.tick(SEEK_WAIT_MS);
    assert.equal(v.plays, 2, "コマが出た移動では再生しない");
  });

  it("終わりまで進めたら、再生しない（初めに戻るため）", () => {
    const { v } = start();
    v.seek(60);
    mock.timers.tick(SEEK_WAIT_MS);
    assert.equal(v.plays, 0);
  });

  it("再生しても終わらなければ、止めて、音を戻す", () => {
    const { v } = startNudging();
    mock.timers.tick(NUDGE_LIMIT_MS);
    assert.deepEqual([v.paused, v.muted], [true, false]);
  });

  it("続けて移動したら、最後の移動から待つ", () => {
    const { v } = start();
    v.seek(11);
    mock.timers.tick(SEEK_WAIT_MS - 1);
    v.seek(21);
    mock.timers.tick(SEEK_WAIT_MS - 1);
    assert.equal(v.plays, 0);
    mock.timers.tick(1);
    assert.equal(v.plays, 1);
  });

  it("再生している間に次の移動が来たら、その先のコマまで再生する", () => {
    const { v } = startNudging();
    mock.timers.tick(NUDGE_LIMIT_MS - 1);
    v.seek(21);
    v.done();
    v.show(11);
    mock.timers.tick(NUDGE_LIMIT_MS - 1);
    assert.equal(v.paused, false);
    v.show(21);
    assert.deepEqual([v.paused, v.muted, v.plays], [true, false, 1]);
  });

  it("再生している間に人が再生を頼んだら、音を戻して、そのまま再生を続ける", () => {
    const { v, watch } = startNudging();
    watch.toggle();
    v.done();
    v.show(11);
    mock.timers.tick(NUDGE_LIMIT_MS);
    assert.deepEqual([v.paused, v.muted], [false, false]);
    watch.toggle();
    assert.equal(v.paused, true);
  });

  it("再生している間に人が消音を切り替えたら、止めた後に効く", () => {
    const { v, watch } = startNudging();
    watch.toggleMute();
    assert.equal(v.muted, true);
    v.done();
    v.show(11);
    assert.equal(v.muted, true);
    watch.toggleMute();
    assert.equal(v.muted, false);
  });

  it("見張るのをやめたら、再生を止めて、あとは何もしない", () => {
    const { v, watch } = startNudging();
    watch.dispose();
    assert.deepEqual([v.paused, v.muted], [true, false]);
    v.seek(21);
    mock.timers.tick(SEEK_WAIT_MS);
    assert.equal(v.plays, 1);
  });
});
