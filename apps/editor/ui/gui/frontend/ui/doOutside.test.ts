import assert from "node:assert/strict";
import { it } from "node:test";

import type { Outside } from "../features/store.ts";
import type { ToEditor } from "../../schema/wire.ts";
import { doOutside } from "./doOutside.ts";

it("URL を開いた結果と、ターミナルに断られた理由を、shj に知らせる", async () => {
  const sent: ToEditor[] = [];
  const to = (fail: boolean): Parameters<typeof doOutside>[1] => {
    const answer = () =>
      fail ? Promise.reject(new Error("no")) : Promise.resolve();
    return {
      outside: {
        copy: () => {},
        copied: () => {},
        openUrl: answer,
        terminal: answer,
        store: undefined,
      },
      send: (m) => sent.push(m),
      title: () => {},
      folder: () => {},
      showSide: () => {},
      moveBorders: () => {},
    };
  };
  const asks: Outside[] = [
    { do: "openUrl", url: "https://a.example/" },
    { do: "terminal", act: "show", text: "", env: {} },
  ];
  for (const fail of [false, true])
    for (const o of asks) {
      doOutside(o, to(fail));
      await new Promise(setImmediate);
    }
  assert.deepEqual(sent, [
    { t: "opened", error: "" },
    { t: "opened", error: "no" },
    { t: "terminalFailed", error: "no" },
  ]);
});
