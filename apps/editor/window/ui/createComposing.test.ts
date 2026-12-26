import assert from "node:assert/strict";
import { it } from "node:test";

import { createComposing } from "./createComposing.ts";

it("確定した字を送っても、shj の返事が来るまでは、変換しているものとする", () => {
  const { composing, setCompose, came } = createComposing();
  assert.equal(composing(), false);
  setCompose("on");
  came();
  assert.equal(composing(), true, "変換の途中に来た返事では終わらない");
  setCompose("sent");
  assert.equal(composing(), true);
  came();
  assert.equal(composing(), false);
  setCompose("on");
  setCompose("off");
  assert.equal(composing(), false, "字を入れずにやめた");
});
