import { expect, it } from "vitest";

import { focusLeft } from "./focusLeft.ts";

const body = {} as Element;
const other = {} as Element;
const button = {} as Element;
/** 問いや入力欄。中に button を持つ */
const el = {} as Element;
el.contains = (n) => n === el || n === button;

it("kisui のほかの所を押した・内蔵ブラウザのページを押して画面からフォーカスを外したときは、やめる", () => {
  expect(focusLeft(el, other)).toBe(true);
  expect(focusLeft(el, body)).toBe(true);
  expect(focusLeft(el, null)).toBe(true);
});

it("ほかのアプリに切り替えただけ・中の別の要素へ移っただけなら、やめない", () => {
  expect(focusLeft(el, el)).toBe(false);
  expect(focusLeft(el, button)).toBe(false);
});
