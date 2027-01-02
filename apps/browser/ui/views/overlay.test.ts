import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

import {
  floatsOver,
  groundPath,
  insidePane,
  mayFocusPage,
  aroundFloat,
  besideRight,
  OVERLAY_SELECTORS,
  PAGE_INSET,
  pageInset,
  pageRadius,
  MIN_HEIGHT,
  noRoom,
  OVERLAY_GAP,
  pageBounds,
  placeIn,
  toLogical,
} from "./overlay.ts";

const area = { x: 300, y: 0, w: 900, h: 800 };

describe("内蔵ブラウザのページを置く場所", () => {
  it("何も重ならなければ、グリッドの場所すべて", () => {
    expect(pageBounds(area, [], false)).toStrictEqual(area);
    // 場所に重ならないもの（サイドバーの中のメニュー）は避けない
    expect(
      pageBounds(area, [{ x: 10, y: 600, w: 200, h: 100 }], false),
    ).toStrictEqual(area);
  });

  it("上の端の URL バーの分だけ、上の端を下げる（#232）", () => {
    expect(pageBounds(area, [], false, 36)).toStrictEqual({
      x: 300,
      y: 36,
      w: 900,
      h: 764,
    });
    // 下の端の Notice とも合わせて縮む
    const notice = { x: 784, y: 600, w: 400, h: 184 };
    expect(pageBounds(area, [notice], false, 36)).toStrictEqual({
      x: 300,
      y: 36,
      w: 900,
      h: 600 - OVERLAY_GAP - 36,
    });
    // 重なるものを避けて低くなりすぎれば隠す
    expect(
      pageBounds(area, [{ x: 784, y: 150, w: 400, h: 600 }], false, 36),
    ).toBeNull();
  });

  it("Pane がもともと低いだけなら、その高さで出す。URL バーの下に文字 1 行ほども入らなければ隠す", () => {
    const low = { ...area, h: 140 };
    expect(pageBounds(low, [], false, 36)).toStrictEqual({
      x: 300,
      y: 36,
      w: 900,
      h: 104,
    });
    expect(noRoom(low, 36)).toBe(false);
    // 低い Pane に Notice が重なったら隠す（ページが、Notice に押されてもっと低くならないように）
    const notice = { x: 784, y: 100, w: 400, h: 40 };
    expect(pageBounds(low, [notice], false, 36)).toBeNull();
    const strip = { ...area, h: 44 };
    expect(pageBounds(strip, [], false, 36)).toBeNull();
    expect(noRoom(strip, 36)).toBe(true);
    const none = { ...area, h: 30 };
    expect(pageBounds(none, [], false, 36)).toBeNull();
    expect(noRoom(none, 36)).toBe(true);
  });

  it("ダイアログが出ている間は隠す", () => {
    expect(pageBounds(area, [], true)).toBeNull();
  });

  it("右下の Notice・リーダーの案内が重なれば、下の端をその上まで上げる（横は縮めない）", () => {
    const menu = { x: 824, y: 400, w: 360, h: 384 };
    const notice = { x: 784, y: 600, w: 400, h: 184 };
    expect(pageBounds(area, [notice, menu], false)).toStrictEqual({
      x: 300,
      y: 0,
      w: 900,
      h: 400 - OVERLAY_GAP,
    });
  });

  it("低くなりすぎるなら隠す", () => {
    const tall = { x: 824, y: MIN_HEIGHT - 1, w: 360, h: 700 };
    expect(pageBounds(area, [tall], false)).toBeNull();
  });

  it("Window の論理ピクセルにする（表示の大きさを掛けて丸める）", () => {
    expect(toLogical({ x: 10.2, y: 0, w: 100.5, h: 50 }, 1)).toStrictEqual({
      x: 10,
      y: 0,
      w: 101,
      h: 50,
    });
    expect(toLogical({ x: 100, y: 10, w: 200, h: 100 }, 1.25)).toStrictEqual({
      x: 125,
      y: 13,
      w: 250,
      h: 125,
    });
  });

  it("native 側に渡す場所は、四角と viewport の大きさと角の丸み（どれも論理ピクセル）", () => {
    expect(placeIn(area, { w: 1200, h: 800 }, 1)).toStrictEqual({
      ...area,
      vw: 1200,
      vh: 800,
      r: 0,
    });
    expect(
      placeIn({ x: 100, y: 10, w: 200, h: 100 }, { w: 960, h: 640 }, 1.25, 16),
    ).toStrictEqual({
      x: 125,
      y: 13,
      w: 250,
      h: 125,
      vw: 1200,
      vh: 800,
      r: 20,
    });
  });
});

describe("Pane の枠の中で、ページを出せる場所", () => {
  it("左右と下だけを、枠の内側に入れる（上は URL バーが間に入る）", () => {
    expect(insidePane({ x: 100, y: 20, w: 400, h: 300 })).toStrictEqual({
      x: 100 + PAGE_INSET,
      y: 20,
      w: 400 - PAGE_INSET * 2,
      h: 300 - PAGE_INSET,
    });
  });

  it("CSS が塗ったままにする縁の太さと同じ", () => {
    const css = readFileSync(
      new URL("../../../../ui-kit/styles/tokens.css", import.meta.url),
      "utf8",
    );
    expect(/--pane-page-inset:\s*(\d+)px;/.exec(css)?.[1]).toBe(
      String(pageInset(true)),
    );
  });

  it("狭くても、幅と高さは負にならない", () => {
    const b = insidePane({ x: 0, y: 0, w: 5, h: 2 });
    expect([b.w, b.h]).toStrictEqual([0, 0]);
  });
});

describe("浮かべるものがページに重なっているか", () => {
  it("ページを出す場所に重なっていれば true", () => {
    expect(floatsOver(area, [{ x: 784, y: 600, w: 400, h: 184 }])).toBe(true);
  });

  it("重ならないもの・大きさの無いものは false", () => {
    expect(floatsOver(area, [])).toBe(false);
    expect(floatsOver(area, [{ x: 10, y: 600, w: 200, h: 100 }])).toBe(false);
    expect(floatsOver(area, [{ x: 784, y: 600, w: 0, h: 184 }])).toBe(false);
  });
});

describe("ページにキーを向けてよいとき", () => {
  it("リーダーに入っている間は、ページに重なっていなくても向けない（#256）", () => {
    expect(mayFocusPage(false, false)).toBe(true);
    expect(mayFocusPage(false, true)).toBe(false);
    expect(mayFocusPage(true, false)).toBe(false);
    expect(mayFocusPage(true, true)).toBe(false);
  });
});

describe("重なるものの印（#439）", () => {
  const read = (rel: string) =>
    readFileSync(
      new URL(
        `../../../../desktop/src/views/main-window/${rel}`,
        import.meta.url,
      ),
      "utf8",
    );

  it("避け方は印（属性）だけで選ぶ。物の種類のクラス名では選ばない", () => {
    for (const s of Object.values(OVERLAY_SELECTORS))
      expect(s).toMatch(/^\[data-overlay(-[a-z]+)?\]$/);
  });

  it("Notice・右クリックのメニュー・リーダーの案内・ページ内検索の欄・トーストは、浮かべるもの（data-overlay）の印を付ける", () => {
    for (const rel of [
      "notifications/Notices.tsx",
      "../../../../ui-kit/components/popup-menu/PopupMenu.tsx",
      "commands/LeaderMenu.tsx",
      "../../../../apps/browser/ui/views/FindBar.tsx",
      "notifications/CopiedToast.tsx",
      "notifications/ScaleToast.tsx",
    ])
      expect(read(rel), rel).toMatch(/\sdata-overlay=/);
  });
});

describe("画面をページより前に出している間の、ページのまわりの地", () => {
  const ground = { x: 300, y: 0, w: 900, h: 800 };

  it("ページが無ければ、くり抜かない", () => {
    expect(groundPath(ground, [])).toBe('path(evenodd, "M0 0h900v800h-900z")');
  });

  it("並んだページの所を、地の左上から数えた場所で 1 つずつくり抜く", () => {
    expect(
      groundPath(ground, [
        { x: 308, y: 42, w: 438, h: 745 },
        { x: 754, y: 42, w: 438, h: 745 },
      ]),
    ).toBe(
      'path(evenodd, "M0 0h900v800h-900zM8 42h438v745h-438zM454 42h438v745h-438z")',
    );
  });

  it("ページの角が丸ければ、その角に沿ってくり抜く（URL バーの下では、下の 2 つだけ）", () => {
    const page = { x: 310, y: 40, w: 100, h: 60 };
    expect(groundPath(ground, [page], 10)).toBe(
      'path(evenodd, "M0 0h900v800h-900zM10 40h100v50a10 10 0 0 1 -10 10h-80a10 10 0 0 1 -10 -10v-50z")',
    );
    expect(groundPath(ground, [page], 10, 10)).toBe(
      'path(evenodd, "M0 0h900v800h-900zM20 40h80a10 10 0 0 1 10 10v40a10 10 0 0 1 -10 10h-80a10 10 0 0 1 -10 -10v-40a10 10 0 0 1 10 -10z")',
    );
  });

  it("ページの角は、Pane の角と中心がそろう。丸められない OS では、四角いまま内側に置く", () => {
    expect(pageRadius(true)).toBe(17);
    expect(pageRadius(false)).toBe(0);
    // 四角い角が、Pane の丸い角（18px）からはみ出さない
    expect(pageInset(false) >= 18 * (1 - Math.SQRT1_2)).toBeTruthy();
  });
});

describe("Floating Pane とページ（#1013）", () => {
  const area = { x: 100, y: 40, w: 600, h: 500 };
  const pane = { x: 400, y: 200, w: 400, h: 300 };
  const away = { x: 800, y: 200, w: 100, h: 100 };

  it("中のページは避けない。下のページは、浮かべるものとして避ける", () => {
    expect(
      aroundFloat(area, { pane, holdsPage: true }, true, true),
    ).toStrictEqual({
      floats: [],
      under: false,
    });
    expect(
      aroundFloat(area, { pane, holdsPage: false }, false, true),
    ).toStrictEqual({ floats: [pane], under: false });
  });

  it("中身がページなら、下に重なるページは隠す。重ならない・縮めて避ける OS なら隠さない", () => {
    const under = (at: typeof pane, native: boolean) =>
      aroundFloat(area, { pane: at, holdsPage: true }, false, native).under;
    expect(under(pane, true)).toBe(true);
    expect(under(away, true)).toBe(false);
    expect(under(pane, false)).toBe(false);
  });

  it("隠した Pane のつまみに重なるページは、右の端を手前まで寄せる", () => {
    const tab = { x: 680, y: 200, w: 30, h: 120 };
    const b = besideRight(area, [tab]);
    expect(b.x + b.w <= tab.x).toBeTruthy();
    expect(b.h).toBe(area.h);
    expect(besideRight(area, [away])).toStrictEqual(area);
  });
});
