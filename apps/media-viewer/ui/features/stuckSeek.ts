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
