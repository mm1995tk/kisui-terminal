import { expect, it } from "vitest";

import { createComposing } from "./createComposing.ts";

it("確定した字を送っても、shj の返事が来るまでは、打ちかけの字があるものとする", () => {
  const { typed, setCompose, came } = createComposing();
  expect(typed()).toBeUndefined();
  setCompose("on", "せかい");
  came();
  expect(typed(), "変換の途中に来た返事では終わらない").toStrictEqual({
    text: "せかい",
    sent: false,
  });
  setCompose("sent", "世界");
  expect(typed()).toStrictEqual({ text: "世界", sent: true });
  came();
  expect(typed()).toBeUndefined();
  setCompose("on", "せ");
  setCompose("off", "");
  expect(typed(), "字を入れずにやめた").toBeUndefined();
});
