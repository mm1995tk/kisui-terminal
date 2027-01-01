import assert from "node:assert/strict";
import { it } from "node:test";

import { createComposing } from "./createComposing.ts";

it("確定した字を送っても、shj の返事が来るまでは、打ちかけの字があるものとする", () => {
  const { typed, setCompose, came } = createComposing();
  assert.equal(typed(), undefined);
  setCompose("on", "せかい");
  came();
  assert.deepEqual(
    typed(),
    { text: "せかい", sent: false },
    "変換の途中に来た返事では終わらない",
  );
  setCompose("sent", "世界");
  assert.deepEqual(typed(), { text: "世界", sent: true });
  came();
  assert.equal(typed(), undefined);
  setCompose("on", "せ");
  setCompose("off", "");
  assert.equal(typed(), undefined, "字を入れずにやめた");
});
