import { expect, it } from "vitest";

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
  expect(told, "読み込み直した画面が、前の知らせを取り消す").toStrictEqual([
    false,
  ]);
  await move(true, "focusin");
  await move(true, "focusin");
  expect(told).toStrictEqual([false, true]);
  await move(false, "focusout");
  expect(told).toStrictEqual([false, true, false]);
  await move(true, "focusin");
  await move(false, "pointerdown");
  expect(told.slice(3), "入力欄が消えて focusout が無い").toStrictEqual([
    true,
    false,
  ]);
  stop();
  await move(true, "focusin");
  expect(told.length).toBe(5);
});
