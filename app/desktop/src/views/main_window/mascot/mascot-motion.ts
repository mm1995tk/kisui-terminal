// キャラクター（mascot_carrier.tsx）が案内を運ぶ・一息つく・さようならをするときの、DOM とコマを動かす手続き。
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
const PEEK_MS = 250;
/** 顔を出してから、案内を引っ張り出し始めるまでの間（ミリ秒） */
const PAUSE_MS = 300;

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
function takeOffset(el: HTMLElement | undefined): number {
  if (!el) return 0;
  const v = leftover.get(el) ?? 0;
  leftover.delete(el);
  return v;
}

/**
 * 場面 `scene` のコマを `onFrame` に知らせ続ける（くり返さない場面は最後のコマで止まる）。
 * `onDone` を渡すと、くり返しにかかわらず 1 回再生し終えたところで呼ぶ（さようなら）。
 */
function startFrames(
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
  const { mascot, scene } =
    await import("../../../../tests/support/mascots.ts");

  /** 出したコマ（続けて同じものは 1 つに数える）と、終えた知らせの数 */
  function watcher() {
    const seen: string[] = [];
    const w = {
      seen,
      done: 0,
      onFrame: (f: string) => void (seen.at(-1) !== f && seen.push(f)),
      onDone: () => void w.done++,
    };
    return w;
  }

  /** Web Animations の代わり。`animate` で始めた動きと、止められたかを覚える。動いている間は、`moved` だけ右にずれて見える */
  function fakeEl(moved = 0) {
    const started: { keyframes: Keyframe[]; cancelled: boolean }[] = [];
    const el = {
      style: { transform: "" },
      getBoundingClientRect: () => ({
        left: started.some((a) => !a.cancelled) ? moved : 0,
      }),
      animate(keyframes: Keyframe[]) {
        const a = { keyframes, cancelled: false };
        started.push(a);
        return { cancel: () => void (a.cancelled = true) };
      },
    } as unknown as HTMLElement;
    return { el, started };
  }

  beforeEach(() =>
    vi.useFakeTimers({
      toFake: [
        "setTimeout",
        "clearTimeout",
        "setInterval",
        "clearInterval",
        "performance",
      ],
    }),
  );
  afterEach(() => vi.useRealTimers());
  /** アニメーションは、描画を待って始まる */
  const begun = () => Promise.resolve();

  describe("休憩（一息つく → 待つ → 休憩の具体 → 一息つくに戻る）", () => {
    /** rest は休憩の具体、randoms は具体を選ぶ乱数 */
    function start(rest: MascotScene[], randoms = [0], restAfterMs = 3000) {
      const w = watcher();
      const sigh = scene(["sigh"]);
      const stop = startRest(
        mascot({ sigh, rest, restAfterMs }),
        w.onFrame,
        () => randoms.shift() ?? 0,
      );
      return { seen: w.seen, stop };
    }

    it("くり返さない具体は、終わると一息つくに戻り、また同じだけ待ってから選び直す", () => {
      const { seen } = start(
        [scene(["a1", "a2"], { loop: false }), scene(["b"], { loop: false })],
        [0, 0.9],
        500,
      );
      vi.advanceTimersByTime(499);
      expect(seen).toStrictEqual(["sigh"]);
      vi.advanceTimersByTime(1);
      expect(seen.at(-1)).toBe("a1");
      vi.advanceTimersByTime(200);
      expect(seen).toStrictEqual(["sigh", "a1", "a2", "sigh"]);
      vi.advanceTimersByTime(499);
      expect(seen.at(-1)).toBe("sigh");
      vi.advanceTimersByTime(1);
      expect(seen.at(-1)).toBe("b");
    });

    it("くり返す具体は、止めるまでくり返す", () => {
      const { seen, stop } = start([scene(["c1", "c2"])]);
      vi.advanceTimersByTime(3000 + 350);
      expect(seen).toStrictEqual(["sigh", "c1", "c2", "c1", "c2"]);
      stop();
      vi.advanceTimersByTime(1000);
      expect(seen.length).toBe(5);
    });

    it("休憩の具体が無い・待っている間に止めたなら、一息つく姿のまま", () => {
      const none = start([]);
      const stopped = start([scene(["coffee"])]);
      stopped.stop();
      vi.advanceTimersByTime(60_000);
      expect(none.seen).toStrictEqual(["sigh"]);
      expect(stopped.seen).toStrictEqual(["sigh"]);
    });
  });

  describe("運ぶ", () => {
    const scenes = {
      peek: scene(["peek"]),
      carry: scene(["w"], { speed: 376 }),
    };
    const place = { dx: 376, width: 72 };

    it("動かす距離は、画面の右端の外に隠れるまで", () => {
      expect(outsideDistance(1000, 400)).toBe(600);
      expect(outsideDistance(1000, 1200)).toBe(0);
    });

    it("右の端から顔を出し、間を置いて、案内を今の位置まで引っ張り出す（案内とキャラクターは同じ動き）。止めると、動きも止める", async () => {
      const [menu, char] = [fakeEl(), fakeEl()];
      const { onFrame, onDone } = watcher();
      const stop = startCarry(
        menu.el,
        () => char.el,
        place,
        scenes,
        onFrame,
        onDone,
      );
      await begun();
      stop();
      const total = PEEK_MS + PAUSE_MS + 1000;
      for (const { started } of [menu, char]) {
        expect(started).toStrictEqual([
          {
            keyframes: [
              // キャラクターも案内も、画面の外
              expect.objectContaining({
                transform: "translateX(448px)",
                offset: 0,
              }),
              // キャラクターだけが見える
              { transform: "translateX(376px)", offset: PEEK_MS / total },
              {
                transform: "translateX(376px)",
                offset: (PEEK_MS + PAUSE_MS) / total,
              },
              { transform: "translateX(0)", offset: 1 },
            ],
            cancelled: true,
          },
        ]);
      }
    });

    it("引っ張り始めるまでは顔を出す場面、そこからは運ぶ場面のコマを出し、運ぶ場面の速さで着く", () => {
      const w = watcher();
      const el = fakeEl().el;
      startCarry(el, () => el, place, scenes, w.onFrame, w.onDone);
      vi.advanceTimersByTime(PEEK_MS + PAUSE_MS - 1);
      expect(w.seen).toStrictEqual(["peek"]);
      vi.advanceTimersByTime(1);
      expect(w.seen).toStrictEqual(["peek", "w"]);
      vi.advanceTimersByTime(999);
      expect(w.done).toBe(0);
      vi.advanceTimersByTime(1);
      expect(w.done).toBe(1);
    });

    it.each([640, 0])(
      "止めたときに %ipx ずれて見えていたら、さようならはその位置で（移動せずに）始める",
      async (moved) => {
        const char = fakeEl(moved);
        const { onFrame, onDone } = watcher();
        const stop = startCarry(
          fakeEl().el,
          () => char.el,
          place,
          scenes,
          onFrame,
          onDone,
        );
        await begun();
        stop();
        startBye(
          () => char.el,
          scene(["wave"]),
          onFrame,
          onDone,
          () => false,
        );
        await begun();
        expect(char.el.style.transform).toBe(`translateX(${moved}px)`);
        expect(char.started.length).toBe(1);
      },
    );
  });

  describe("さようなら", () => {
    const bye = (interrupted = false, el: HTMLElement | null = fakeEl().el) => {
      const w = watcher();
      const s = scene(["a", "b"], { loop: true });
      const stop = startBye(
        () => el ?? undefined,
        s,
        w.onFrame,
        w.onDone,
        () => interrupted,
      );
      return { w, stop };
    };

    it("くり返す場面でも、1 回再生し終えたら消える", () => {
      const { w } = bye();
      vi.advanceTimersByTime(199);
      expect(w).toMatchObject({ seen: ["a", "b"], done: 0 });
      vi.advanceTimersByTime(1000);
      expect(w).toMatchObject({ seen: ["a", "b"], done: 1 });
    });

    it("キャラクターの要素が無くても、終わる", () => {
      const { w } = bye(false, null);
      vi.advanceTimersByTime(1000);
      expect(w.done).toBe(1);
    });

    it("ダイアログが開いたら、再生を待たずに、1 回だけ消える", async () => {
      const { w } = bye(true);
      await begun();
      expect(w.done).toBe(1);
      vi.advanceTimersByTime(1000);
      expect(w.done).toBe(1);
    });

    it("止められた後（開き直した）は、消す知らせを出さない", () => {
      const { w, stop } = bye();
      stop();
      vi.advanceTimersByTime(1000);
      expect(w.done).toBe(0);
    });
  });

  describe("押していく", () => {
    /** 案内の写しとキャラクターを、100px 押し始める */
    async function push() {
      const w = watcher();
      const [menu, char] = [fakeEl(), fakeEl()];
      const s = scene(["p1", "p2"], { speed: 1000 });
      const stop = startPush(
        menu.el,
        () => char.el,
        100,
        s,
        w.onFrame,
        w.onDone,
      );
      await begun();
      return { w, stop, moving: [...menu.started, ...char.started] };
    }

    it("案内の写しとキャラクターを、場面の速さで右へ動かし、着いたら知らせる", async () => {
      const { w, moving } = await push();
      const keyframes = [
        { transform: "none" },
        { transform: "translateX(100px)" },
      ];
      expect(moving).toStrictEqual([
        { keyframes, cancelled: false },
        { keyframes, cancelled: false },
      ]);
      vi.advanceTimersByTime(99);
      expect(w).toMatchObject({ seen: ["p1"], done: 0 });
      vi.advanceTimersByTime(1);
      expect(w.done).toBe(1);
    });

    it("止められたら（開き直した）、動きを止め、着いた知らせを出さない", async () => {
      const { w, stop, moving } = await push();
      stop();
      expect(moving.map((m) => m.cancelled)).toStrictEqual([true, true]);
      vi.advanceTimersByTime(1000);
      expect(w.done).toBe(0);
    });
  });
}
