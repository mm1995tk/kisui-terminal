import { expect, it } from "vitest";

import { holdDialogKeys, setDialogKeys } from "./dialogKeys.ts";

it("差し込む前は、Dialog が自分でフォーカスを戻す（偽を返す）", () => {
  expect(holdDialogKeys(null)()).toBe(false);
});

it("差し込んだ後は、開くときと閉じるときに、差し込んだ側を呼ぶ", () => {
  const calls: string[] = [];
  setDialogKeys(() => {
    calls.push("open");
    return () => {
      calls.push("close");
      return true;
    };
  });
  const close = holdDialogKeys(null);
  expect(calls).toStrictEqual(["open"]);
  expect(close()).toBe(true);
  expect(calls).toStrictEqual(["open", "close"]);
});
