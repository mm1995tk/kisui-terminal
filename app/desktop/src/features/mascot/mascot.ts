// リーダーの案内を運んでくるキャラクター（実験的）。形式は docs/mascot.md。
// キャラクターは設定のフォルダの `mascot/<名前>/` に置き、設定ファイルの `[gui] mascot` で選ぶ。
// `mascot.toml` と画像を読むのは Rust 側（mascot.rs）。画面からはパスを渡さない（画像は `mascot:` のスキームの番号で受け取る）。
// 画像を読み込んで使える形にするのは load.ts。Rust 側への頼みは MascotOs にまとめる（本物は infrastructure/tauri/mascot.ts）。
// 選んでいない・使えないときは null で、案内だけが出る。

/** キャラクターについて、外（Tauri の native 側。mascot.rs）に頼むこと。 */
export interface MascotOs {
  /** 設定で選んだキャラクター（コマの画像は番号）。選んでいなければ null */
  load(): Promise<Mascot | null>;
  /** 今選んでいるキャラクターを `mascot.toml` と画像から読み直す。選んでいなければ null */
  reload(): Promise<Mascot | null>;
  /** 読み直した画像（世代 generation）を、使うものにする */
  commit(generation: number): Promise<void>;
  /** `mascot/` の中のキャラクターの一覧と、今選んでいるもの */
  list(): Promise<MascotListing>;
  /** キャラクターを選び、`config.local.toml` に書く。書けなければ理由で失敗する */
  select(name: string): Promise<void>;
  /** コマの画像の番号を、画面で読める URL にする */
  frameUrl(id: string): string;
}

/** 場面 1 つ（Rust 側の mascot.rs の `Scene`）。既定の値は Rust 側が埋めてある */
export interface MascotScene {
  /** コマの画像（Rust 側からは番号、読んだ後は URL）。1 枚なら静止画 */
  frames: string[];
  /** 1 コマの時間（ミリ秒） */
  frameMs: number;
  /** 最後のコマのあと最初に戻るか（false は最後のコマで止まる） */
  loop: boolean;
  /** 動く速さ（px/秒）。動く場面（運ぶ・押していく）だけが使う */
  speed: number;
}

/** キャラクター 1 つ分（Rust 側の `Character`）。無い場面は null か空の並び */
export interface Mascot {
  /** 顔を出す。右の端から出てきて、案内を引っ張り出し始めるまで。無ければ止まっているときの姿（restingScene）を使う */
  peek: MascotScene | null;
  /** 運ぶ。案内の左に立って、右の画面の外から引っ張り出す */
  carry: MascotScene;
  sigh: MascotScene | null;
  /** 休憩の具体。一息つく場面になってから `restAfterMs` 経つと、1 つをランダムに選んで動かす */
  rest: MascotScene[];
  /** 一息つく場面になってから休憩に入るまでの待ち時間（ミリ秒） */
  restAfterMs: number;
  bye: MascotScene[];
  /** 押していく。リーダーを Esc で閉じたとき、案内を左から押して、右の画面の外まで持っていく。無ければ運ぶ場面を使う */
  push: MascotScene | null;
}

/** キャラクターの表示の高さ（px）。幅は画像の縦横比のまま */
export const MASCOT_HEIGHT = 72;

/** `distance`（px）を一定の速さ `speed`（px/秒）で動く時間（ミリ秒）。距離に比例する */
export function travelDuration(distance: number, speed: number): number {
  if (!(speed > 0)) return 0;
  return (Math.max(0, distance) / speed) * 1000;
}

/** 場面を始めてから `elapsed` ミリ秒後に出すコマ（0 始まり）。くり返さない場面は最後のコマで止まる */
export function sceneFrame(scene: MascotScene, elapsed: number): number {
  const n = scene.frames.length;
  const i = Math.floor(Math.max(0, elapsed) / scene.frameMs);
  return scene.loop ? i % n : Math.min(i, n - 1);
}

/** 1 回再生し終えるまでの時間（ミリ秒。さようならの長さ） */
export function playOnceDuration(scene: MascotScene): number {
  return scene.frames.length * scene.frameMs;
}

/** 押していく速さの既定（px/秒。Rust 側 mascot.rs の `DEFAULT_SPEED` と同じ） */
const DEFAULT_PUSH_SPEED = 90;

/** 押していくときの場面。`[push]` が無ければ、運ぶ場面のコマ・コマの時間・くり返しを使い、速さは既定（運ぶ場面の速さは借りない） */
export function pushScene(m: Pick<Mascot, "carry" | "push">): MascotScene {
  return m.push ?? { ...m.carry, speed: DEFAULT_PUSH_SPEED };
}

/** 運び終えて止まっているときの姿（一息つく場面。無ければ運ぶ場面の 1 コマ目で止まる） */
export function restingScene(m: Pick<Mascot, "carry" | "sigh">): MascotScene {
  return m.sigh ?? { ...m.carry, frames: [m.carry.frames[0]], loop: false };
}

/** 顔を出すときの姿。`[peek]` が無ければ、止まっているときの姿 */
export function peekScene(
  m: Pick<Mascot, "carry" | "sigh" | "peek">,
): MascotScene {
  return m.peek ?? restingScene(m);
}

/** 具体（さようなら・休憩）を 1 つ選ぶ（`random` は 0 以上 1 未満）。無ければ null */
export function pickVariant(
  list: MascotScene[],
  random: number,
): MascotScene | null {
  if (list.length === 0) return null;
  const i = Math.min(list.length - 1, Math.floor(random * list.length));
  return list[Math.max(0, i)];
}

/** OS の「視差効果を減らす」が入っているか */
export function reducedMotion(): boolean {
  return (
    typeof matchMedia === "function" &&
    matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

/** 一覧の 1 行（Rust 側の mascot.rs の `Entry`） */
export interface MascotEntry {
  name: string;
  /** 使えないときの理由。使えれば null */
  error: string | null;
}

/** 選べるキャラクターの一覧（Rust 側の `Listing`） */
export interface MascotListing {
  /** キャラクターの置き場（`mascot/`） */
  root: string;
  /** 今選んでいるキャラクターの名前。選んでいなければ null */
  current: string | null;
  entries: MascotEntry[];
}

/** リーダーの閉じ方。`escape` は Esc。`other` はそれ以外（リーダーのキー・操作の実行・一覧に無いキー・Window のフォーカスが外れた、など） */
export type CloseReason = "escape" | "other";

/**
 * 案内の開閉に応じて、キャラクターがすること。
 * - carry: 顔を出して、案内を運ぶ。still: 動かさずに右下に出す（視差効果を減らすとき）
 * - push: 押していく（Esc で閉じたときだけ。案内を左から押して、右の画面の外へ持っていく）
 * - bye: さようなら（その場で 1 回再生して消える）。clear: その場ですぐ消す
 */
export function nextAction(s: {
  isOpen: boolean;
  wasOpen: boolean | undefined;
  /** キャラクターが使えるか */
  hasMascot: boolean;
  reduced: boolean;
  /** 今キャラクターが出ているか */
  shown: boolean;
  /** 閉じ方。Esc で閉じたときだけ押していく */
  closedBy: CloseReason;
  /** 案内を運んでいる途中か（運び終える前）。この間に Esc で閉じたときは、押していかず、すぐ消す */
  carrying: boolean;
}): "carry" | "still" | "push" | "bye" | "clear" {
  if (!s.hasMascot) return "clear";
  if (s.isOpen) return s.reduced ? "still" : "carry";
  if (!s.wasOpen || !s.shown || s.reduced) return "clear";
  if (s.closedBy === "escape") return s.carrying ? "clear" : "push";
  return "bye";
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { mascot, scene } = await import("../../../tests/support/mascots.ts");

  describe("場面の長さとコマ", () => {
    it("コマの時間ごとに 1 つ進む。くり返す場面は最初に戻り、くり返さない場面は最後のコマで止まる", () => {
      const at = [-5, 0, 99, 100, 200, 300, 10_000];
      const played = (loop: boolean) =>
        at.map((ms) => sceneFrame(scene(["a", "b", "c"], { loop }), ms));
      expect(played(true)).toStrictEqual([0, 0, 0, 1, 2, 0, 1]);
      expect(played(false)).toStrictEqual([0, 0, 0, 1, 2, 2, 2]);
      expect(sceneFrame(scene(["a"]), 1234), "1 枚なら静止画").toBe(0);
    });

    it("動く時間は距離 ÷ 速さ。負の距離・使えない速さは 0", () => {
      expect(travelDuration(90, 90)).toBe(1000);
      expect(travelDuration(180, 90)).toBe(2000);
      expect(travelDuration(180, 180)).toBe(1000);
      expect(travelDuration(-10, 90)).toBe(0);
      expect(travelDuration(10, 0)).toBe(0);
    });

    it("1 回再生する長さは、コマの数だけ", () => {
      expect(playOnceDuration(scene(["a", "b", "c"]))).toBe(300);
    });
  });

  describe("場面が無いとき", () => {
    const sigh = scene(["sigh"]);

    it("止まっている姿は一息つく場面、無ければ運ぶ場面の 1 コマ目", () => {
      expect(restingScene(mascot({ sigh }))).toBe(sigh);
      expect(restingScene(mascot())).toMatchObject({
        frames: ["w1"],
        loop: false,
      });
    });

    it("顔を出す姿は `[peek]`、無ければ止まっている姿", () => {
      const peek = scene(["peek"]);
      expect(peekScene(mascot({ peek, sigh }))).toBe(peek);
      expect(peekScene(mascot({ sigh }))).toBe(sigh);
    });

    it("押していく場面は `[push]`、無ければ運ぶ場面のコマを、運ぶ場面のものでない既定の速さで使う", () => {
      const push = scene(["p1", "p2"], { speed: 240 });
      expect(pushScene(mascot({ push }))).toBe(push);
      const carry = scene(["w1", "w2"], { speed: 240, frameMs: 50 });
      expect(pushScene(mascot({ carry }))).toStrictEqual({
        ...carry,
        speed: 90,
      });
    });

    it("さようならと休憩は、具体から 1 つを選ぶ。具体が無ければ null（運ぶ場面のコマは使わない）", () => {
      const [a, b] = [scene(["wave"]), scene(["door"])];
      const picked = [0, 0.49, 0.5, 0.9999, 1].map((r) =>
        pickVariant([a, b], r),
      );
      expect(picked).toStrictEqual([a, a, b, b, b]);
      expect(pickVariant([], 0.5)).toBeNull();
    });
  });

  describe("案内の開閉に応じて、キャラクターがすること", () => {
    const open = {
      isOpen: true,
      wasOpen: false,
      hasMascot: true,
      reduced: false,
      shown: true,
      closedBy: "other" as const,
      carrying: false,
    };
    const closed = { ...open, isOpen: false, wasOpen: true };
    const escape = { ...closed, closedBy: "escape" as const };

    it.each<
      [string, Parameters<typeof nextAction>[0], ReturnType<typeof nextAction>]
    >([
      ["開いたら運ぶ", open, "carry"],
      [
        "前に Esc で閉じていても、開いたら運ぶ",
        { ...open, closedBy: "escape" },
        "carry",
      ],
      [
        "キャラクターが無ければ出さない",
        { ...open, hasMascot: false },
        "clear",
      ],
      [
        "視差効果を減らすなら、動かさずに出す",
        { ...open, reduced: true },
        "still",
      ],
      ["Esc のほかで閉じたら、さようなら", closed, "bye"],
      ["出ていなければ、すぐ消える", { ...closed, shown: false }, "clear"],
      [
        "視差効果を減らすなら、すぐ消える",
        { ...closed, reduced: true },
        "clear",
      ],
      [
        "運んでいる途中に閉じても、さようなら",
        { ...closed, carrying: true },
        "bye",
      ],
      ["Esc で閉じたら、押していく", escape, "push"],
      [
        "Esc で閉じても、出ていなければ、すぐ消える",
        { ...escape, shown: false },
        "clear",
      ],
      [
        "Esc で閉じても、視差効果を減らすなら、すぐ消える",
        { ...escape, reduced: true },
        "clear",
      ],
      [
        "運んでいる途中に Esc で閉じたら、押していかず、すぐ消える",
        { ...escape, carrying: true },
        "clear",
      ],
      [
        "最初から閉じていれば、何もしない",
        { ...closed, wasOpen: undefined },
        "clear",
      ],
    ])("%s", (_, s, action) => {
      expect(nextAction(s)).toBe(action);
    });
  });
}
