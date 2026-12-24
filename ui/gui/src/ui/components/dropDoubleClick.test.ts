import assert from "node:assert/strict";
import { test } from "node:test";

import { dropDoubleClick } from "./dropDoubleClick.ts";

/** window の代わり。届いたダブルクリックを数える（捨てる側は先に付くので、同じ相手でも先に受ける） */
function setup() {
  const win = new EventTarget();
  let opened = 0;
  dropDoubleClick(win);
  win.addEventListener("dblclick", () => opened++);
  const fire = (type: string, detail: number) =>
    win.dispatchEvent(new CustomEvent(type, { detail }));
  return { fire, opened: () => opened };
}

test("続けて押した 2 回目のダブルクリックは捨てる", () => {
  const s = setup();
  s.fire("mousedown", 2);
  s.fire("dblclick", 2);
  assert.equal(s.opened(), 0);
});

test("押し直したあとのダブルクリックは届く", () => {
  const s = setup();
  s.fire("mousedown", 1);
  s.fire("mousedown", 2);
  s.fire("dblclick", 2);
  assert.equal(s.opened(), 1);
});

test("捨てるのは 1 回だけ", () => {
  const s = setup();
  s.fire("mousedown", 2);
  s.fire("dblclick", 2);
  s.fire("dblclick", 2);
  assert.equal(s.opened(), 1);
});
