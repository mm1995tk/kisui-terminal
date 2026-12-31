import assert from "node:assert/strict";
import { it } from "node:test";

import { watchEditKeys } from "./editKeys.ts";

/** 文書の代わり。 */
function fakeDocument() {
  let on = false;
  const doc = Object.assign(new EventTarget(), {
    activeElement: { matches: () => on },
  });
  /** 知らせ type が来て、打つ所が替わる。typing は、属性の付いた入力欄に打っているか */
  const move = async (typing: boolean, type: string) => {
    doc.dispatchEvent(new Event(type));
    on = typing;
    await Promise.resolve();
  };
  return { doc: doc as unknown as Document, move };
}

it("始めと、属性の付いた入力欄に出入りしたときだけ伝える", async () => {
  const { doc, move } = fakeDocument();
  const told: boolean[] = [];
  const stop = watchEditKeys(doc, (on) => told.push(on));
  assert.deepEqual(told, [false], "読み込み直した画面が、前の知らせを取り消す");
  await move(true, "focusin");
  await move(true, "focusin");
  assert.deepEqual(told, [false, true]);
  await move(false, "focusout");
  assert.deepEqual(told, [false, true, false]);
  await move(true, "focusin");
  await move(false, "pointerdown");
  assert.deepEqual(
    told.slice(3),
    [true, false],
    "入力欄が消えて focusout が無い",
  );
  stop();
  await move(true, "focusin");
  assert.equal(told.length, 5);
});
