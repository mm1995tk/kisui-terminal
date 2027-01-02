// キャラクター（MascotCarrier.tsx）が案内を運ぶ・一息つく・さようならをするときの、DOM とコマを動かす手続き。
// 始める関数は、止める関数を返す（タイマーとアニメーションを止める）。場面の状態は持たない。
import {
  pickVariant,
  playOnceDuration,
  restingScene,
  sceneFrame,
  travelDuration,
  type Mascot,
  type MascotScene,
} from "../../../features/mascot/mascot.ts";

/** コマを切り替えるかを確かめる間隔（ミリ秒） */
const TICK_MS = 30;

/** 顔を出すとき、画面の右端から出てくる時間（ミリ秒） */
export const PEEK_MS = 250;
/** 顔を出してから、案内を引っ張り出し始めるまでの間（ミリ秒） */
export const PAUSE_MS = 300;

/** 左端が `left` にあるものが、画面の右端（`viewportWidth`）の外に全部隠れるまでの距離（px） */
export function outsideDistance(viewportWidth: number, left: number): number {
  return Math.max(0, viewportWidth - left);
}

/**
 * 運ぶ動きを止めた時点で、キャラクターが運び終えた位置から右にずれていた距離（px。0 以上）。
 * さようなら（startBye）を、今見えている位置で（移動せずに）始めるため、止めるときに覚えておく。
 */
const leftover = new WeakMap<HTMLElement, number>();

/** `el` を止めた時点の、運び終えた位置からのずれ（px。0 以上）を取り出す（無ければ 0）。取り出したら忘れる */
export function takeOffset(el: HTMLElement | undefined): number {
  if (!el) return 0;
  const v = leftover.get(el) ?? 0;
  leftover.delete(el);
  return v;
}

/**
 * 場面 `scene` のコマを `onFrame` に知らせ続ける（くり返さない場面は最後のコマで止まる）。
 * `onDone` を渡すと、くり返しにかかわらず 1 回再生し終えたところで呼ぶ（さようなら）。
 */
export function startFrames(
  scene: MascotScene,
  onFrame: (frame: string) => void,
  onDone?: () => void,
): () => void {
  const t0 = performance.now();
  const once: MascotScene = onDone ? { ...scene, loop: false } : scene;
  onFrame(scene.frames[0]);
  const animated = scene.frames.length > 1;
  const tick = animated
    ? setInterval(
        () => onFrame(scene.frames[sceneFrame(once, performance.now() - t0)]),
        TICK_MS,
      )
    : undefined;
  const done = onDone
    ? setTimeout(() => {
        clearInterval(tick);
        onDone();
      }, playOnceDuration(scene))
    : undefined;
  return () => {
    clearInterval(tick);
    clearTimeout(done);
  };
}

/**
 * 一息つく場面から始め、待ち時間（`restAfterMs`）が経つと休憩の具体を 1 つ選んで動かす（`random` は 0 以上 1 未満を返す）。
 * くり返さない具体は、最後のコマのあと一息つく場面に戻り、また待ってから選び直す（前と同じ具体になることもある）。
 * くり返す具体は、止めるまでくり返す。休憩の具体が無ければ、一息つく場面のまま。
 */
export function startRest(
  m: Pick<Mascot, "carry" | "sigh" | "rest" | "restAfterMs">,
  onFrame: (frame: string) => void,
  random: () => number,
): () => void {
  let stopCurrent: () => void = () => {};
  let wait: ReturnType<typeof setTimeout> | undefined;
  const sigh = () => {
    stopCurrent();
    stopCurrent = startFrames(restingScene(m), onFrame);
    if (m.rest.length > 0) wait = setTimeout(rest, m.restAfterMs);
  };
  const rest = () => {
    const scene = pickVariant(m.rest, random());
    if (!scene) return;
    stopCurrent();
    stopCurrent = startFrames(scene, onFrame, scene.loop ? undefined : sigh);
  };
  sigh();
  return () => {
    clearTimeout(wait);
    stopCurrent();
  };
}

/**
 * 案内（`menu`）とキャラクターを、同じ動き（`keyframes`）で `options.duration` ミリ秒かけて動かす。その間のコマは `play` が出す
 * （止める関数を返す）。動かし終えたら `onDone` を呼ぶ（止められたら呼ばない）。
 * `char` は、描画が出るまで無いことがあるので、アニメーションを始めるときに取る。
 */
function moveTogether(
  menu: HTMLElement,
  char: () => HTMLElement | undefined,
  keyframes: Keyframe[],
  options: KeyframeAnimationOptions,
  play: () => () => void,
  onDone: () => void,
): () => void {
  const anims: Animation[] = [];
  let live = true;
  const stopFrames = play();
  queueMicrotask(() => {
    if (!live) return;
    for (const el of [menu, char()]) {
      const a = el?.animate?.(keyframes, options);
      if (a) anims.push(a);
    }
  });
  const done = setTimeout(() => {
    stopFrames();
    onDone();
  }, options.duration as number);
  return () => {
    live = false;
    stopFrames();
    clearTimeout(done);
    for (const a of anims) a.cancel();
  };
}

/** 場面 `first` のコマを出し、`ms` ミリ秒後に場面 `next` のコマに替える */
function playThen(
  first: MascotScene,
  ms: number,
  next: MascotScene,
  onFrame: (frame: string) => void,
): () => void {
  let stop = startFrames(first, onFrame);
  const change = setTimeout(() => {
    stop();
    stop = startFrames(next, onFrame);
  }, ms);
  return () => {
    clearTimeout(change);
    stop();
  };
}

/**
 * 運ぶ: キャラクター（案内の左隣にいて、幅は `width`）が、画面の右端から顔を出し、間を置いて、案内を今の位置まで引っ張り出す。
 * `dx` は、案内が画面の外に全部隠れる距離。顔を出す間は場面 `peek`、引っ張る間は場面 `carry` のコマを `onFrame` に知らせ、
 * 着いたら `onDone` を呼ぶ。引っ張る速さは、場面 `carry` の速さ。
 */
export function startCarry(
  menu: HTMLElement,
  char: () => HTMLElement | undefined,
  { dx, width }: { dx: number; width: number },
  { peek, carry }: { peek: MascotScene; carry: MascotScene },
  onFrame: (frame: string) => void,
  onDone: () => void,
): () => void {
  const pullAt = PEEK_MS + PAUSE_MS;
  const duration = pullAt + travelDuration(dx, carry.speed);
  const hidden = `translateX(${dx + width}px)`;
  const peeking = `translateX(${dx}px)`;
  const stop = moveTogether(
    menu,
    char,
    [
      {
        transform: hidden,
        offset: 0,
        easing: "cubic-bezier(0.2, 0.9, 0.3, 1)",
      },
      { transform: peeking, offset: PEEK_MS / duration },
      { transform: peeking, offset: pullAt / duration },
      { transform: "translateX(0)", offset: 1 },
    ],
    { duration, easing: "linear" },
    () => playThen(peek, pullAt, carry, onFrame),
    onDone,
  );
  return () => {
    // 動きを止めると、運び終えた位置に戻る。戻る前と後の差が、今見えている位置のずれ
    const el = char();
    const seen = el?.getBoundingClientRect().left ?? 0;
    stop();
    if (el) leftover.set(el, seen - el.getBoundingClientRect().left);
  };
}

/**
 * さようなら: キャラクター（`char`）が、その場で（移動せずに）場面 `scene` を 1 回再生し、終えたら `onDone` を呼ぶ。
 * 運ぶ途中で閉じたときは、今見えている位置に留める。`interrupted` が true を返したら（ダイアログが開いたなど）、すぐ `onDone` を呼ぶ。
 */
export function startBye(
  char: () => HTMLElement | undefined,
  scene: MascotScene,
  onFrame: (frame: string) => void,
  onDone: () => void,
  interrupted: () => boolean,
): () => void {
  let live = true;
  const el = char();
  if (el) el.style.transform = `translateX(${takeOffset(el)}px)`;
  const finish = () => {
    if (!live) return;
    stop();
    onDone();
  };
  const stopFrames = startFrames(scene, onFrame, finish);
  // リーダーから開いたダイアログは、閉じた後の同じキーの処理の中で開く。その後で確かめる
  queueMicrotask(() => {
    if (interrupted()) finish();
  });
  const watch = setInterval(() => {
    if (interrupted()) finish();
  }, TICK_MS);
  const stop = () => {
    live = false;
    stopFrames();
    clearInterval(watch);
  };
  return stop;
}

/**
 * 押していく: 案内（`menu`。閉じた後も残してある写し）とキャラクターを、今の位置から `dist` だけ右へ、場面 `scene` の速さで動かす。
 * コマを `onFrame` に知らせ、動かし終えたら `onDone` を呼ぶ（止められたら呼ばない）。
 * 動かし終えたあとの片付け（写しを消す）は呼び出し側がする。
 */
export function startPush(
  menu: HTMLElement,
  char: () => HTMLElement | undefined,
  dist: number,
  scene: MascotScene,
  onFrame: (frame: string) => void,
  onDone: () => void,
): () => void {
  return moveTogether(
    menu,
    char,
    [{ transform: "none" }, { transform: `translateX(${dist}px)` }],
    {
      duration: travelDuration(dist, scene.speed),
      easing: "linear",
      fill: "forwards",
    },
    () => startFrames(scene, onFrame),
    onDone,
  );
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  const scene = (
    frames: string[],
    o: Partial<MascotScene> = {},
  ): MascotScene => ({ frames, frameMs: 100, loop: true, speed: 90, ...o });

  const mascot = (o: Partial<Mascot> = {}): Mascot => ({
    peek: null,
    carry: scene(["w1", "w2"]),
    sigh: scene(["sigh"], { loop: false }),
    rest: [],
    restAfterMs: 3000,
    bye: [],
    push: null,
    ...o,
  });

  describe("startRest（一息つく → 待つ → 休憩の具体 → 一息つくに戻る）", () => {
    beforeEach(() =>
      vi.useFakeTimers({
        toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval"],
      }),
    );
    afterEach(() => vi.useRealTimers());

    it("待ち時間が経つまでは一息つく姿のまま", () => {
      const seen: string[] = [];
      const stop = startRest(
        mascot({ rest: [scene(["coffee"], { loop: false })] }),
        (f) => seen.push(f),
        () => 0,
      );
      vi.advanceTimersByTime(2999);
      expect([...new Set(seen)]).toStrictEqual(["sigh"]);
      stop();
    });

    it("くり返さない具体は、終わると一息つくに戻り、また待ってから選び直す", () => {
      const seen: string[] = [];
      const picks: number[] = [];
      const rests = [
        scene(["a1", "a2"], { loop: false }),
        scene(["b1"], { loop: false }),
      ];
      const randoms = [0, 0.9];
      const stop = startRest(
        mascot({ rest: rests }),
        (f) => seen.push(f),
        () => {
          const r = randoms[picks.length] ?? 0;
          picks.push(r);
          return r;
        },
      );
      vi.advanceTimersByTime(3000);
      expect(seen.at(-1)).toBe("a1");
      vi.advanceTimersByTime(200); // a1, a2 を再生し終える
      expect(seen.at(-1)).toBe("sigh");
      vi.advanceTimersByTime(2900);
      expect(picks.length).toBe(1); // まだ待っている
      vi.advanceTimersByTime(100);
      expect(picks.length).toBe(2);
      expect(seen.at(-1)).toBe("b1");
      stop();
    });

    it("くり返す具体は、止めるまでくり返す", () => {
      const seen: string[] = [];
      const stop = startRest(
        mascot({ rest: [scene(["c1", "c2"])] }),
        (f) => seen.push(f),
        () => 0,
      );
      vi.advanceTimersByTime(3000 + 10_000);
      expect(["c1", "c2"].includes(seen.at(-1) ?? "")).toBeTruthy();
      stop();
    });

    it("休憩の具体が無ければ、一息つく姿のまま", () => {
      const seen: string[] = [];
      const stop = startRest(
        mascot(),
        (f) => seen.push(f),
        () => 0,
      );
      vi.advanceTimersByTime(60_000);
      expect([...new Set(seen)]).toStrictEqual(["sigh"]);
      stop();
    });

    it("止めると、待っていても休憩に入らない", () => {
      const seen: string[] = [];
      const stop = startRest(
        mascot({ rest: [scene(["coffee"])] }),
        (f) => seen.push(f),
        () => 0,
      );
      stop();
      vi.advanceTimersByTime(10_000);
      expect([...new Set(seen)]).toStrictEqual(["sigh"]);
    });

    it("待ち時間は restAfterMs", () => {
      const seen: string[] = [];
      const stop = startRest(
        mascot({ rest: [scene(["coffee"])], restAfterMs: 500 }),
        (f) => seen.push(f),
        () => 0,
      );
      vi.advanceTimersByTime(500);
      expect(seen.at(-1)).toBe("coffee");
      stop();
    });
  });
}
