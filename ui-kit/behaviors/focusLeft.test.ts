import assert from "node:assert/strict";
import { it } from "node:test";

import { focusLeft } from "./focusLeft.ts";

const body = {} as Element;
const other = {} as Element;
const button = {} as Element;
/** 問いや入力欄。中に button を持つ */
const el = {} as Element;
el.contains = (n) => n === el || n === button;

it("kisui のほかの所を押した・内蔵ブラウザのページを押して画面からフォーカスを外したときは、やめる", () => {
  assert.equal(focusLeft(el, other), true);
  assert.equal(focusLeft(el, body), true);
  assert.equal(focusLeft(el, null), true);
});

it("ほかのアプリに切り替えただけ・中の別の要素へ移っただけなら、やめない", () => {
  assert.equal(focusLeft(el, el), false);
  assert.equal(focusLeft(el, button), false);
});
