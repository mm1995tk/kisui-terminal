// キャラクターの画像を読み込み、デコードまで済ませて使える形にする。`mascot.toml` と画像を読むのは Rust 側（mascot.rs。MascotOs）。
import { T } from "../../i18n/index.ts";
import type { Mascot, MascotOs, MascotScene } from "./mascot.ts";

/**
 * 読み込みとデコードを済ませたキャラクター。`aspect` は運ぶ場面の 1 コマ目の幅 / 高さで、キャラクターの幅（画面の外に隠れる距離）を決めるのに使う。
 * `images` は、デコード済みのデータをブラウザが捨てないように、参照を持っておくためのもの。
 */
export type LoadedMascot = Mascot & {
  aspect: number;
  images: HTMLImageElement[];
};

/** 画像 1 枚を読み込んでデコードまで済ませる（コマの切り替えで、一瞬消えないように）。壊れていれば null */
async function decode(src: string): Promise<HTMLImageElement | null> {
  try {
    const img = new Image();
    img.src = src;
    await img.decode();
    return img;
  } catch {
    return null;
  }
}

/**
 * デコードできない画像が 1 枚でもある場面を外す（その場面が無いのと同じ）。運ぶ場面が使えなければ null。
 * `usable` は画像（URL）が使えるか。
 */
function usableMascot(
  m: Mascot,
  usable: (frame: string) => boolean,
): Mascot | null {
  const ok = (s: MascotScene | null): MascotScene | null =>
    s && s.frames.length > 0 && s.frames.every(usable) ? s : null;
  const carry = ok(m.carry);
  if (!carry) return null;
  const many = (list: MascotScene[]) => list.filter((s) => ok(s) !== null);
  return {
    peek: ok(m.peek),
    carry,
    sigh: ok(m.sigh),
    rest: many(m.rest),
    restAfterMs: m.restAfterMs,
    bye: many(m.bye),
    push: ok(m.push),
  };
}

/** 全部の場面の画像を `f` で置き換える */
function mapFrames(m: Mascot, f: (frame: string) => string): Mascot {
  const scene = (s: MascotScene): MascotScene => ({
    ...s,
    frames: s.frames.map(f),
  });
  return {
    peek: m.peek && scene(m.peek),
    carry: scene(m.carry),
    sigh: m.sigh && scene(m.sigh),
    rest: m.rest.map(scene),
    restAfterMs: m.restAfterMs,
    bye: m.bye.map(scene),
    push: m.push && scene(m.push),
  };
}

/** Rust 側から受け取ったキャラクターの画像を全部デコードして、使える形にする。使えなければ null */
async function decodeMascot(
  os: MascotOs,
  raw: Mascot,
): Promise<LoadedMascot | null> {
  const m = mapFrames(raw, (id) => os.frameUrl(id));
  const urls = new Set<string>();
  for (const s of [m.peek, m.carry, m.sigh, m.push, ...m.rest, ...m.bye]) {
    for (const f of s?.frames ?? []) urls.add(f);
  }
  const decoded = new Map(
    await Promise.all(
      [...urls].map(async (u) => [u, await decode(u)] as const),
    ),
  );
  const usable = usableMascot(m, (u) => !!decoded.get(u));
  if (!usable) return null;
  const first = decoded.get(usable.carry.frames[0]);
  const aspect = first ? first.naturalWidth / first.naturalHeight : NaN;
  if (!Number.isFinite(aspect) || aspect <= 0) return null;
  const images = [...decoded.values()].filter(
    (i): i is HTMLImageElement => i !== null,
  );
  return { ...usable, aspect, images };
}

/** 設定で選んだキャラクターを読む（全部デコードしてから返す）。使えなければ null */
export async function loadMascot(os: MascotOs): Promise<LoadedMascot | null> {
  try {
    const raw = await os.load();
    return raw ? await decodeMascot(os, raw) : null;
  } catch {
    return null;
  }
}

/** Rust 側が付けた画像の番号（`<世代>-<番号>`）の世代 */
function generationOf(m: Pick<Mascot, "carry">): number {
  return Number.parseInt(m.carry.frames[0], 10);
}

/** 読み直した結果（リーダーの `c r`）。`none` は、キャラクターを選んでいない */
type Reloaded =
  | { kind: "loaded"; mascot: LoadedMascot }
  | { kind: "none" }
  | { kind: "error"; error: string };

/** 今選んでいるキャラクターを、`mascot.toml` と画像から読み直す。使えなければ理由を返す（前のキャラクターは、呼んだ側がそのまま使う） */
export async function reloadMascot(os: MascotOs): Promise<Reloaded> {
  try {
    const raw = await os.reload();
    if (!raw) return { kind: "none" };
    const mascot = await decodeMascot(os, raw);
    if (!mascot) return { kind: "error", error: T("mascot.err.image") };
    // デコードできたので、読み直した画像を使うものにする（できなければ、前のキャラクターの画像の URL が使えるまま残る）
    await os.commit(generationOf(raw));
    return { kind: "loaded", mascot };
  } catch (e) {
    return { kind: "error", error: String(e) };
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { mascot, scene } = await import("../../../tests/support/mascots.ts");

  describe("画像が 1 枚でも読めない場面は、無いものとして扱う", () => {
    const usable = (f: string) => f !== "bad";

    it("運ぶ場面が読めなければ、キャラクターは出ない", () => {
      const carry = scene(["w1", "bad"]);
      expect(usableMascot(mascot({ carry }), usable)).toBeNull();
    });

    it("ほかの場面は、その場面・具体だけを外す", () => {
      const good = scene(["wave"]);
      const bad = scene(["s", "bad"]);
      const broken = mascot({
        peek: good,
        sigh: bad,
        bye: [bad, good],
        rest: [bad],
        push: bad,
      });
      expect(usableMascot(broken, usable)).toStrictEqual(
        mascot({ peek: good, bye: [good] }),
      );
    });
  });

  it("どの場面の画像の番号も、URL に直す", () => {
    const all = (...frames: string[]) => {
      const s = scene(frames);
      return { peek: s, carry: s, sigh: s, rest: [s], bye: [s], push: s };
    };
    expect(mapFrames(mascot(all("1-4", "1-5")), (f) => `u:${f}`)).toStrictEqual(
      mascot(all("u:1-4", "u:1-5")),
    );
  });

  it("画像の番号 <世代>-<番号> の世代を取り出す", () => {
    expect(generationOf({ carry: scene(["12-0", "12-1"]) })).toBe(12);
  });
}
