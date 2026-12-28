import assert from "node:assert/strict";
import { it } from "node:test";

import { holdDialogKeys, setDialogKeys } from "./dialogKeys.ts";

it("差し込む前は、Dialog が自分でフォーカスを戻す（偽を返す）", () => {
  assert.equal(holdDialogKeys(null)(), false);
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
  assert.deepEqual(calls, ["open"]);
  assert.equal(close(), true);
  assert.deepEqual(calls, ["open", "close"]);
});
