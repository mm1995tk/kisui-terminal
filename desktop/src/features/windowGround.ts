// Window の地（サイドバーと Pane の後ろに見えるもの）の決まりと、外（Tauri の native 側。native/src/window_ground.rs）に頼むこと。
// macOS では、後ろのデスクトップが透けて見え、面（リキッドグラス）は OS の view が描く。フルスクリーンの間（後ろにデスクトップが無い）と、
// ほかの OS では、画像を敷く。

/** Window の大きさが変わったとき、面の位置と大きさが、変わった分のどれだけの割合で変わるか（0〜1）。 */
export interface Growth {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** 面 1 つの場所（論理ピクセル。viewport の左上が原点）。 */
export interface PlateRect {
  x: number;
  y: number;
  w: number;
  h: number;
  /** 角の丸み */
  r: number;
  /** 丸い角が、上の 2 つだけか（Pane の上の端の帯） */
  top: boolean;
  grow: Growth;
}

/**
 * サイドバーの面。Window の高さにだけ付いて変わる。上下 2 枚に分けている間の上の面は、変わった分のうち share（0〜1）だけを受ける
 * （タブが少なく、中身の高さまで縮んでいれば 0）。
 */
export const sidebarGrowth = (share = 1): Growth => ({
  x: 0,
  y: 0,
  w: 0,
  h: share,
});

/** サイドバーの下の面。上の面が受けた分だけ下がり、残りの分だけ伸びる。 */
export const sidebarLowerGrowth = (share: number): Growth => ({
  x: 0,
  y: share,
  w: 0,
  h: 1 - share,
});

/** Pane の帯の面。Pane の場所（desktop/src/panes/place.ts の panePlace が作る CSS の値）の割合で決まる。grid は、Pane の並びが、Window の幅の変わった分のどれだけを受けるか。 */
export function barGrowth(
  place: { left: string; top: string; width: string },
  grid = 1,
): Growth {
  const share = (css: string, none: number) => {
    const m = /([\d.]+)%/.exec(css);
    return m ? Number(m[1]) / 100 : none;
  };
  return {
    x: share(place.left, 0) * grid,
    y: share(place.top, 0),
    w: share(place.width, 1) * grid,
    h: 0,
  };
}

/** 面の場所のうち、Window の大きさだけが変わったときには変わらない数。 */
export const settledPlace = (
  p: PlateRect,
  vw: number,
  vh: number,
): number[] => [
  p.x - p.grow.x * vw,
  p.y - p.grow.y * vh,
  p.w - p.grow.w * vw,
  p.h - p.grow.h * vh,
  p.r,
];

/** Window の大きさが変わり終わったと見るまでの時間（ミリ秒） */
export const SETTLE_MS = 150;

/**
 * 測った面を、いつ native 側に送るかを決める。measured は測るたびに呼ぶ。stop のあとは、待っている分も送らない。
 *
 * Window の大きさだけが変わった間は、native 側が面を同じ割合で伸び縮みさせている（page_frame.rs）ので送らず、落ち着いてから 1 回だけ送る。
 * 毎コマ送ると、内蔵ブラウザのページの描き直しが遅れる。大きさが変わる間、native 側は面を、画面の描き直しを待つ形（はみ出さない広さ）で
 * 置くので、変わったあとは、途中で何を送っていても、落ち着いたら必ずもう 1 回送る。
 * 送ってある場所からの動きが 1 ピクセルに満たないときも、すぐには送らず、落ち着いてから送る。
 */
export function createPlateSender(
  send: (list: readonly PlateRect[], vw: number, vh: number) => void,
): {
  measured: (list: readonly PlateRect[], vw: number, vh: number) => void;
  stop: () => void;
} {
  /** 送ってある面の、Window の大きさだけが変わったときには変わらない数 */
  let settled: number[] = [NaN];
  /** 送ってある場所そのもの */
  let sent = "";
  /** 送ったときの、Window の大きさ */
  let sentSize = "";
  /** Window の大きさが変わってから、まだ落ち着いていないか。同じ場所に戻っても、落ち着いたら送り直す */
  let moved = false;
  let later: ReturnType<typeof setTimeout> | undefined;
  return {
    measured(list, vw, vh) {
      const now = JSON.stringify([list, vw, vh]);
      const size = `${vw} ${vh}`;
      clearTimeout(later);
      if (now === sent && !moved) return;
      const kept = list.flatMap((p) => settledPlace(p, vw, vh));
      const deliver = () => {
        sent = now;
        sentSize = size;
        settled = kept;
        send(list, vw, vh);
      };
      moved ||= sentSize !== size;
      if (
        kept.length !== settled.length ||
        !kept.every((n, i) => Math.abs(n - settled[i]!) < 1)
      )
        deliver();
      if (now === sent && !moved) return;
      later = setTimeout(() => {
        moved = false;
        deliver();
      }, SETTLE_MS);
    },
    stop: () => clearTimeout(later),
  };
}

/** Window の地について、外に頼むこと。 */
export interface WindowGroundOs {
  /** デスクトップが透けて見える Window か（desktop）と、今フルスクリーンか */
  state: () => Promise<{ desktop: boolean; fullscreen: boolean }>;
  /** フルスクリーンに入る・出たことを聞く */
  onFullscreen: (h: (on: boolean) => void) => Promise<() => void>;
  /** 面の場所を渡す。OS の view が、そこにリキッドグラスを描く。vw・vh は、測ったときの viewport の大きさ */
  plates: (
    plates: readonly PlateRect[],
    vw: number,
    vh: number,
  ) => Promise<void>;
  /** 設定ファイルの `[gui.window] image` の画像の中身。書いていなければ空。読めなければ失敗する */
  image: () => Promise<Uint8Array>;
}

/** 画像の明るさ。上に置く面の色の濃さを決める（ui-kit/components/glass/glass.css の data-ground-tone） */
export type GroundTone = "light" | "dark";

/** 画素（RGBA の並び）の平均の明るさから、画像が明るいか暗いかを決める。 */
export function toneOf(rgba: ArrayLike<number>): GroundTone {
  let sum = 0;
  let n = 0;
  for (let i = 0; i + 3 < rgba.length; i += 4) {
    sum += 0.2126 * rgba[i] + 0.7152 * rgba[i + 1] + 0.0722 * rgba[i + 2];
    n++;
  }
  return n > 0 && sum / n > 140 ? "light" : "dark";
}

/** 画像の中身の初めの字から、画像の種類を決める（ブラウザの `<img>` が描けるもの）。分からなければ undefined。 */
export function imageTypeOf(bytes: Uint8Array): string | undefined {
  const at = (i: number, s: string) =>
    [...s].every((c, k) => bytes[i + k] === c.charCodeAt(0));
  if (at(1, "PNG")) return "image/png";
  if (bytes[0] === 0xff && bytes[1] === 0xd8) return "image/jpeg";
  if (at(0, "GIF8")) return "image/gif";
  if (at(0, "RIFF") && at(8, "WEBP")) return "image/webp";
  if (at(4, "ftypavif")) return "image/avif";
  if (at(4, "ftyphei") || at(4, "ftypmif1")) return "image/heic";
  if (at(0, "<svg") || at(0, "<?xml")) return "image/svg+xml";
  return undefined;
}
