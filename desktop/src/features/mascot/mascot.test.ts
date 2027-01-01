import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  generationOf,
  mapFrames,
  nextAction,
  peekScene,
  pickVariant,
  pushScene,
  playOnceDuration,
  restingScene,
  sceneFrame,
  travelDuration,
  usableMascot,
  type Mascot,
  type MascotScene,
} from "./mascot.ts";

const scene = (
  frames: string[],
  o: Partial<MascotScene> = {},
): MascotScene => ({
  frames,
  frameMs: 200,
  loop: true,
  speed: 90,
  ...o,
});

const mascot = (o: Partial<Mascot> = {}): Mascot => ({
  peek: null,
  carry: scene(["w1", "w2", "w3", "w4"]),
  sigh: null,
  rest: [],
  restAfterMs: 3000,
  bye: [],
  push: null,
  ...o,
});

describe("sceneFrame", () => {
  it("1 コマずつ進み、くり返す場面は最初に戻る（コマの数は自由）", () => {
    const s = scene(["a", "b", "c"]);
    assert.equal(sceneFrame(s, 0), 0);
    assert.equal(sceneFrame(s, 199), 0);
    assert.equal(sceneFrame(s, 200), 1);
    assert.equal(sceneFrame(s, 400), 2);
    assert.equal(sceneFrame(s, 600), 0);
  });

  it("コマの時間を変えられる", () => {
    const s = scene(["a", "b"], { frameMs: 50 });
    assert.equal(sceneFrame(s, 49), 0);
    assert.equal(sceneFrame(s, 50), 1);
    assert.equal(sceneFrame(s, 100), 0);
  });

  it("くり返さない場面は最後のコマで止まる", () => {
    const s = scene(["a", "b", "c"], { loop: false });
    assert.equal(sceneFrame(s, 400), 2);
    assert.equal(sceneFrame(s, 10_000), 2);
  });

  it("負の時間は最初のコマ。1 枚なら静止画", () => {
    assert.equal(sceneFrame(scene(["a", "b"]), -5), 0);
    assert.equal(sceneFrame(scene(["a"]), 1234), 0);
  });
});

describe("travelDuration", () => {
  it("時間は距離に比例し、速さに反比例する", () => {
    assert.equal(travelDuration(0, 90), 0);
    assert.equal(travelDuration(90, 90), 1000);
    assert.equal(travelDuration(400, 90) * 2, travelDuration(800, 90));
    assert.equal(travelDuration(180, 180), 1000);
  });

  it("負の距離・使えない速さは 0", () => {
    assert.equal(travelDuration(-10, 90), 0);
    assert.equal(travelDuration(10, 0), 0);
  });
});

describe("場面が無いとき", () => {
  it("一息つく場面が無ければ、運ぶ場面の 1 コマ目で止まる", () => {
    const r = restingScene(mascot());
    assert.deepEqual(r.frames, ["w1"]);
    assert.equal(r.loop, false);
    const sigh = scene(["s1", "s2"], { loop: false });
    assert.equal(restingScene(mascot({ sigh })), sigh);
  });

  it("さようならが無ければ null（その場で消える。運ぶ場面のコマは使わない）", () => {
    assert.equal(pickVariant(mascot().bye, 0.5), null);
  });

  it("さようならは具体から 1 つを選ぶ", () => {
    const a = scene(["wave"]);
    const b = scene(["door"]);
    const m = mascot({ bye: [a, b] });
    assert.equal(pickVariant(m.bye, 0), a);
    assert.equal(pickVariant(m.bye, 0.49), a);
    assert.equal(pickVariant(m.bye, 0.5), b);
    assert.equal(pickVariant(m.bye, 0.9999), b);
    assert.equal(pickVariant(m.bye, 1), b);
  });

  it("さようならは 1 回再生する長さ", () => {
    assert.equal(
      playOnceDuration(scene(["a", "b", "c"], { frameMs: 100 })),
      300,
    );
  });
});

describe("usableMascot（画像が 1 枚でも読めない場面は無いものとして扱う）", () => {
  const broken = new Set(["bad"]);
  const usable = (f: string) => !broken.has(f);

  it("運ぶ場面が読めなければキャラクターは出ない", () => {
    assert.equal(
      usableMascot(mascot({ carry: scene(["w1", "bad"]) }), usable),
      null,
    );
  });

  it("ほかの場面は、その場面・具体だけを外す", () => {
    const good = scene(["wave"]);
    const m = usableMascot(
      mascot({
        sigh: scene(["s", "bad"]),
        bye: [scene(["bad"]), good],
        rest: [scene(["bad"])],
        push: scene(["bad"]),
      }),
      usable,
    );
    assert.ok(m);
    assert.equal(m.sigh, null);
    assert.deepEqual(m.bye, [good]);
    assert.deepEqual(m.rest, []);
    assert.equal(m.push, null);
  });

  it("番号を URL に直す（全部の場面）", () => {
    const m = mapFrames(
      mascot({ sigh: scene(["1-4"]), bye: [scene(["1-5"])] }),
      (f) => `u:${f}`,
    );
    assert.deepEqual(m.carry.frames, ["u:w1", "u:w2", "u:w3", "u:w4"]);
    assert.deepEqual(m.sigh?.frames, ["u:1-4"]);
    assert.deepEqual(m.bye[0].frames, ["u:1-5"]);
  });
});

describe("nextAction", () => {
  const base = {
    isOpen: true,
    wasOpen: false,
    hasMascot: true,
    reduced: false,
    shown: true,
    closedBy: "other" as const,
    carrying: false,
  };

  it("開いたら運ぶ", () => {
    assert.equal(nextAction(base), "carry");
  });

  it("キャラクターが無いときは出さない", () => {
    assert.equal(nextAction({ ...base, hasMascot: false }), "clear");
  });

  it("視差効果を減らすときは、動かさずに出し、閉じたらその場で消える", () => {
    assert.equal(nextAction({ ...base, reduced: true }), "still");
    assert.equal(
      nextAction({ ...base, reduced: true, isOpen: false, wasOpen: true }),
      "clear",
    );
  });

  it("閉じたとき、出ていればさようなら。出ていなければすぐ消える", () => {
    const closed = { ...base, isOpen: false, wasOpen: true };
    assert.equal(nextAction(closed), "bye");
    assert.equal(nextAction({ ...closed, shown: false }), "clear");
  });

  it("Esc で閉じたときだけ、出ていれば押していく", () => {
    const closed = { ...base, isOpen: false, wasOpen: true };
    assert.equal(nextAction({ ...closed, closedBy: "escape" }), "push");
    assert.equal(nextAction({ ...closed, closedBy: "other" }), "bye");
    assert.equal(
      nextAction({ ...closed, closedBy: "escape", shown: false }),
      "clear",
    );
  });

  it("運んでいる途中に Esc で閉じたら、押していかず、すぐ消える。Esc 以外ならさようなら", () => {
    const closed = { ...base, isOpen: false, wasOpen: true, carrying: true };
    assert.equal(nextAction({ ...closed, closedBy: "escape" }), "clear");
    assert.equal(nextAction({ ...closed, closedBy: "other" }), "bye");
  });

  it("視差効果を減らすときは、Esc でも押していかず、その場で消える", () => {
    assert.equal(
      nextAction({
        ...base,
        isOpen: false,
        wasOpen: true,
        closedBy: "escape",
        reduced: true,
      }),
      "clear",
    );
  });

  it("開き直したら、閉じ方に関わらず運ぶ", () => {
    assert.equal(nextAction({ ...base, closedBy: "escape" }), "carry");
  });

  it("最初から閉じているときは何もしない", () => {
    assert.equal(
      nextAction({ ...base, isOpen: false, wasOpen: undefined }),
      "clear",
    );
  });
});

/** Web Animations の代わり。`animate` で始めた動きと、止められたかを覚える。動いている間は、`moved` だけ右にずれて見える */
function fakeEl(left: number, moved = 0) {
  const el = {
    style: { transform: "" },
    started: [] as { keyframes: Keyframe[]; cancelled: boolean }[],
    getBoundingClientRect: () => ({
      left: left + (el.started.some((a) => !a.cancelled) ? moved : 0),
    }),
    animate(keyframes: Keyframe[]) {
      const rec = { keyframes, cancelled: false };
      el.started.push(rec);
      return {
        cancel: () => {
          rec.cancelled = true;
        },
      };
    },
  };
  return el;
}
const asEl = (e: unknown) => e as HTMLElement;
const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

describe("運ぶ途中に閉じたとき", () => {
  /** 右に `moved` ずれて見えている間に止め、続けてさようならを始めたときの、キャラクター */
  async function byeAt(moved: number) {
    const { startBye, startCarry } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    const char = fakeEl(300, moved);
    const stopCarry = startCarry(
      asEl(fakeEl(0)),
      () => asEl(char),
      { dx: 1000, width: 72 },
      { peek: scene(["peek"]), carry: scene(["w"]) },
      () => {},
      () => {},
    );
    await wait(5);
    stopCarry();
    const stopBye = startBye(
      () => asEl(char),
      scene(["wave"]),
      () => {},
      () => {},
      () => false,
    );
    await wait(5);
    stopBye();
    return char;
  }

  it("さようならは今見えている位置で（移動せずに）始める", async () => {
    const char = await byeAt(640);
    assert.equal(char.style.transform, "translateX(640px)");
    // さようならで動かない（新しいアニメーションを始めない）
    assert.equal(char.started.length, 1);
  });

  it("運び終えてから閉じたときは、運び終えた位置のまま", async () => {
    assert.equal((await byeAt(0)).style.transform, "translateX(0px)");
  });
});

describe("さようなら", () => {
  it("1 回再生し終えたら消える（くり返す場面でも）", async () => {
    const { startBye } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    const frames: string[] = [];
    let done = 0;
    startBye(
      () => asEl(fakeEl(0)),
      scene(["a", "b"], { frameMs: 20, loop: true }),
      (f) => frames.push(f),
      () => done++,
      () => false,
    );
    await wait(150);
    assert.equal(done, 1);
    assert.equal(frames[0], "a");
    assert.ok(frames.includes("b"));
  });

  it("ダイアログが開いたら、再生を待たずにすぐ消える", async () => {
    const { startBye } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    let done = 0;
    startBye(
      () => asEl(fakeEl(0)),
      scene(["a"], { frameMs: 10_000 }),
      () => {},
      () => done++,
      () => true,
    );
    await wait(5);
    assert.equal(done, 1);
    await wait(50);
    assert.equal(done, 1);
  });

  it("止められた後（開き直した）は、消す知らせを出さない", async () => {
    const { startBye } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    let done = 0;
    const stop = startBye(
      () => undefined,
      scene(["a"], { frameMs: 10 }),
      () => {},
      () => done++,
      () => false,
    );
    stop();
    await wait(40);
    assert.equal(done, 0);
  });
});

describe("止める関数は Web Animations も止める", () => {
  it("運ぶ途中で止めると、案内とキャラクターの動きを cancel する", async () => {
    const { startCarry } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    const menu = fakeEl(0);
    const char = fakeEl(0);
    const stop = startCarry(
      asEl(menu),
      () => asEl(char),
      { dx: 1000, width: 72 },
      { peek: scene(["peek"]), carry: scene(["w1", "w2"]) },
      () => {},
      () => {},
    );
    await wait(5);
    assert.equal(menu.started.length, 1);
    assert.equal(char.started.length, 1);
    stop();
    assert.equal(menu.started[0].cancelled, true);
    assert.equal(char.started[0].cancelled, true);
  });
});

describe("運ぶ", () => {
  it("動かす距離は、画面の右端の外に隠れるまで", async () => {
    const { outsideDistance } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    assert.equal(outsideDistance(1000, 400), 600);
    assert.equal(outsideDistance(1000, 1200), 0);
  });

  it("右の端から顔を出し、間を置いて、案内を今の位置まで引っ張り出す（案内とキャラクターは同じ動き）", async () => {
    const { PAUSE_MS, PEEK_MS, startCarry } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    const menu = fakeEl(624);
    const char = fakeEl(552);
    const stop = startCarry(
      asEl(menu),
      () => asEl(char),
      { dx: 376, width: 72 },
      { peek: scene(["peek"]), carry: scene(["w"], { speed: 376 }) },
      () => {},
      () => {},
    );
    await wait(5);
    stop();
    const total = PEEK_MS + PAUSE_MS + 1000;
    for (const el of [menu, char])
      assert.deepEqual(
        el.started[0].keyframes.map((k) => [k.transform, k.offset]),
        [
          // キャラクターも案内も、画面の外
          ["translateX(448px)", 0],
          // キャラクターだけが見える
          ["translateX(376px)", PEEK_MS / total],
          ["translateX(376px)", (PEEK_MS + PAUSE_MS) / total],
          ["translateX(0)", 1],
        ],
      );
  });

  it("引っ張り始めるまでは顔を出す場面、そこからは運ぶ場面のコマを出し、運ぶ場面の速さで着く", async (t) => {
    const { PAUSE_MS, PEEK_MS, startCarry } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    t.mock.timers.enable({ apis: ["setTimeout", "setInterval"] });
    const seen: string[] = [];
    let done = 0;
    startCarry(
      asEl(fakeEl(0)),
      () => asEl(fakeEl(0)),
      { dx: 100, width: 72 },
      { peek: scene(["peek"]), carry: scene(["w"], { speed: 200 }) },
      (f) => seen.push(f),
      () => done++,
    );
    t.mock.timers.tick(PEEK_MS + PAUSE_MS - 1);
    assert.deepEqual(seen, ["peek"]);
    t.mock.timers.tick(1);
    assert.deepEqual(seen, ["peek", "w"]);
    t.mock.timers.tick(499);
    assert.equal(done, 0);
    t.mock.timers.tick(1);
    assert.equal(done, 1);
  });
});

describe("peekScene", () => {
  it("`[peek]` があればそのまま使う", () => {
    const peek = scene(["peek"]);
    assert.equal(peekScene(mascot({ peek })), peek);
  });

  it("無ければ一息つく場面、それも無ければ運ぶ場面の 1 コマ目", () => {
    const sigh = scene(["sigh"]);
    assert.equal(peekScene(mascot({ sigh })), sigh);
    assert.deepEqual(peekScene(mascot()).frames, ["w1"]);
  });
});

describe("押していく", () => {
  it("案内の写しとキャラクターを、場面の速さで右へ動かし、着いたら知らせる", async () => {
    const { startPush } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    const menu = fakeEl(0);
    const char = fakeEl(0);
    const frames: string[] = [];
    let done = 0;
    startPush(
      asEl(menu),
      () => asEl(char),
      10,
      scene(["p1", "p2"], { speed: 1000 }),
      (f) => frames.push(f),
      () => done++,
    );
    await wait(5);
    assert.equal(menu.started.length, 1);
    assert.equal(char.started.length, 1);
    assert.equal(menu.started[0].keyframes[1].transform, "translateX(10px)");
    assert.equal(frames[0], "p1");
    await wait(60);
    assert.equal(done, 1);
  });

  it("止められたら（開き直した）、動きを止め、着いた知らせを出さない", async () => {
    const { startPush } =
      await import("../../views/main-window/mascot/mascotMotion.ts");
    const menu = fakeEl(0);
    const char = fakeEl(0);
    let done = 0;
    const stop = startPush(
      asEl(menu),
      () => asEl(char),
      1000,
      scene(["p"], { speed: 90 }),
      () => {},
      () => done++,
    );
    await wait(5);
    stop();
    assert.equal(menu.started[0].cancelled, true);
    assert.equal(char.started[0].cancelled, true);
    await wait(30);
    assert.equal(done, 0);
  });
});

describe("pushScene", () => {
  it("`[push]` があればそのまま使う", () => {
    const push = scene(["p1", "p2"], { speed: 240 });
    assert.equal(pushScene(mascot({ push })), push);
  });

  it("無ければ、運ぶ場面のコマを使い、速さは運ぶ場面のものではなく既定の 90", () => {
    const carry = scene(["w1", "w2"], { speed: 240, frameMs: 50 });
    const s = pushScene(mascot({ carry }));
    assert.deepEqual(s.frames, ["w1", "w2"]);
    assert.equal(s.frameMs, 50);
    assert.equal(s.speed, 90);
  });
});

describe("generationOf", () => {
  it("画像の番号 <世代>-<番号> の世代を取り出す", () => {
    assert.equal(generationOf({ carry: scene(["12-0"]) }), 12);
    assert.equal(generationOf({ carry: scene(["3-7", "3-8"]) }), 3);
  });
});
