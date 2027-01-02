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

if (import.meta.vitest) {
  const { describe, expect, it, vi } = import.meta.vitest;
  const { panePlace } = await import("../panes/place.ts");
  const { layoutRects } = await import("../panes/tree.ts");

  const bytes = (s: string) => new TextEncoder().encode(s);

  describe("Window に敷く画像", () => {
    it("平均の明るさで、明るい画像か暗い画像かを決める", () => {
      expect(toneOf([255, 255, 255, 255, 200, 220, 240, 255])).toBe("light");
      expect(toneOf([10, 12, 40, 255, 90, 80, 120, 255])).toBe("dark");
      expect(toneOf([])).toBe("dark");
    });

    it("中身の初めの字で、画像の種類を決める", () => {
      expect(imageTypeOf(new Uint8Array([0x89, 0x50, 0x4e, 0x47]))).toBe(
        "image/png",
      );
      expect(imageTypeOf(new Uint8Array([0xff, 0xd8, 0xff]))).toBe(
        "image/jpeg",
      );
      expect(imageTypeOf(bytes("RIFF0000WEBPVP8 "))).toBe("image/webp");
      expect(imageTypeOf(bytes("\0\0\0 ftypheic"))).toBe("image/heic");
      expect(imageTypeOf(bytes("<svg xmlns=''/>"))).toBe("image/svg+xml");
      expect(imageTypeOf(bytes("hello"))).toBeUndefined();
      expect(imageTypeOf(new Uint8Array())).toBeUndefined();
    });
  });

  describe("Window の大きさが変わる間の、面の場所", () => {
    // 左右に 3 対 7、右を上下に半分
    const rects = layoutRects({
      dir: "right",
      ratio: 0.3,
      a: { pane: "a" },
      b: { dir: "down", ratio: 0.5, a: { pane: "b" }, b: { pane: "c" } },
    });
    const growthOf = (id: string, grid?: number) => {
      const p = panePlace(rects, id, false, 6);
      return barGrowth(
        { left: p.left ?? "", top: p.top ?? "", width: p.width ?? "" },
        grid,
      );
    };

    it("Pane の帯は、Pane の割合で動いて伸び、高さは変わらない", () => {
      expect(growthOf("a")).toStrictEqual({ x: 0, y: 0, w: 0.3, h: 0 });
      expect(growthOf("c")).toStrictEqual({ x: 0.3, y: 0.5, w: 0.7, h: 0 });
      // プロキシのパネルが、右の欄の 45% を取っている
      expect(growthOf("c", 0.5)).toStrictEqual({
        x: 0.15,
        y: 0.5,
        w: 0.35,
        h: 0,
      });
    });

    it("1 つだけの Pane の帯は、変わった幅の全部を受ける", () => {
      expect(barGrowth({ left: "0px", top: "0px", width: "" })).toStrictEqual({
        x: 0,
        y: 0,
        w: 1,
        h: 0,
      });
    });

    it("Window の大きさだけが変わったら、変わらない数は同じ", () => {
      const side = { x: 4, y: 4, w: 300, r: 18, top: false };
      const at = (vw: number, vh: number) =>
        settledPlace({ ...side, h: vh - 8, grow: sidebarGrowth() }, vw, vh);
      expect(at(1200, 800)).toStrictEqual(at(1500, 900));
    });

    it("サイドバーを 2 枚に分けている間、上の面はタブの段の割合だけ伸び、下の面は同じだけ下がって残りだけ伸びる", () => {
      const at = (share: number, vh: number) => {
        const h = 100 + share * vh;
        const base = { x: 4, w: 300, r: 18 };
        return [
          { ...base, y: 4, h, top: false, grow: sidebarGrowth(share) },
          {
            ...base,
            y: 10 + h,
            h: vh - 14 - h,
            top: false,
            grow: sidebarLowerGrowth(share),
          },
        ].flatMap((p) => settledPlace(p, 1200, vh));
      };
      for (const share of [0, 0.4])
        expect(at(share, 800)).toStrictEqual(at(share, 900));
    });
  });

  describe("面を native 側に送る時", () => {
    /** 上の面の高さを h として測ったことにする。Window の高さが変わった分は、下の面が受ける */
    const top = (h: number) => [
      { x: 8, y: 8, w: 240, h, r: 12, top: false, grow: sidebarGrowth(0) },
    ];
    const withSender = (
      run: (
        measured: (h: number, vh: number) => void,
        sent: [h: number, vh: number][],
        stop: () => void,
      ) => void,
    ) => {
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] });
      try {
        const sent: [number, number][] = [];
        const s = createPlateSender((list, _, vh) =>
          sent.push([list[0]!.h, vh]),
        );
        run((h, vh) => s.measured(top(h), 1200, vh), sent, s.stop);
      } finally {
        vi.useRealTimers();
      }
    };

    it("Window の大きさだけが変わる間は送らず、落ち着いてから 1 回だけ送る", () => {
      withSender((measured, sent) => {
        measured(200, 800);
        vi.advanceTimersByTime(SETTLE_MS);
        sent.length = 0;
        for (const vh of [780, 760, 740]) {
          measured(200, vh);
          vi.advanceTimersByTime(16);
        }
        expect(sent).toStrictEqual([]);
        vi.advanceTimersByTime(SETTLE_MS);
        expect(sent).toStrictEqual([[200, 740]]);
      });
    });

    it("元の大きさに戻っても、落ち着いたら送り直す", () => {
      withSender((measured, sent) => {
        measured(200, 800);
        vi.advanceTimersByTime(SETTLE_MS);
        sent.length = 0;
        measured(200, 760);
        measured(200, 800);
        vi.advanceTimersByTime(SETTLE_MS);
        expect(sent).toStrictEqual([[200, 800]]);
      });
    });

    it("大きさが変わったあと、同じ大きさのまま場所が変わっても、落ち着いたら送り直す", () => {
      withSender((measured, sent) => {
        measured(200, 760);
        vi.advanceTimersByTime(SETTLE_MS);
        sent.length = 0;
        measured(240, 800);
        measured(200, 800);
        vi.advanceTimersByTime(16);
        expect(sent.at(-1)).toStrictEqual([200, 800]);
        const before = sent.length;
        vi.advanceTimersByTime(SETTLE_MS);
        expect(sent.length).toBe(before + 1);
        expect(sent.at(-1)).toStrictEqual([200, 800]);
      });
    });

    it("大きさが変わっていなければ、場所が変わったときに 1 回だけ送る", () => {
      withSender((measured, sent) => {
        measured(200, 800);
        vi.advanceTimersByTime(SETTLE_MS);
        sent.length = 0;
        measured(260, 800);
        measured(260, 800);
        vi.advanceTimersByTime(SETTLE_MS);
        expect(sent).toStrictEqual([[260, 800]]);
      });
    });

    it("1 ピクセルに満たない動きは、落ち着いてから送る", () => {
      withSender((measured, sent) => {
        measured(200, 800);
        vi.advanceTimersByTime(SETTLE_MS);
        sent.length = 0;
        for (const h of [201.5, 202.1, 202.4]) measured(h, 800);
        expect(sent).toStrictEqual([[201.5, 800]]);
        vi.advanceTimersByTime(SETTLE_MS);
        expect(sent).toStrictEqual([
          [201.5, 800],
          [202.4, 800],
        ]);
      });
    });

    it("止めたあとは、待っている分も送らない", () => {
      withSender((measured, sent, stop) => {
        measured(200, 800);
        sent.length = 0;
        stop();
        vi.advanceTimersByTime(SETTLE_MS);
        expect(sent).toStrictEqual([]);
      });
    });
  });
}
