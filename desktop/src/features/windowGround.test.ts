import { describe, expect, it, vi } from "vitest";

import {
  barGrowth,
  createPlateSender,
  imageTypeOf,
  SETTLE_MS,
  settledPlace,
  sidebarGrowth,
  sidebarLowerGrowth,
  toneOf,
} from "./windowGround.ts";

import { panePlace } from "../panes/place.ts";
import { layoutRects } from "../panes/tree.ts";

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
    expect(imageTypeOf(new Uint8Array([0xff, 0xd8, 0xff]))).toBe("image/jpeg");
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
      const s = createPlateSender((list, _, vh) => sent.push([list[0]!.h, vh]));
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
