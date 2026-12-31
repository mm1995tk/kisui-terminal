import assert from "node:assert/strict";
import { it } from "node:test";

import { macEditKey } from "./macEditKeys.ts";

const key = (name: string, more: object = {}) => ({
  key: name,
  code: `Key${name.toUpperCase()}`,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: true,
  ...more,
});

it("Cmd+A は全部選び、Cmd+C はコピーし、Cmd+X・Z・Shift+Z は何もしない", () => {
  assert.equal(macEditKey(key("a")), "all");
  assert.equal(macEditKey(key("c")), "copy");
  for (const e of [key("x"), key("z"), key("Z", { shiftKey: true })])
    assert.equal(macEditKey(e), "nothing");
});

it("ほかのキーと、変換中のキーは受けない", () => {
  for (const e of [
    key("v"),
    key("c", { metaKey: false, ctrlKey: true }),
    key("c", { shiftKey: true }),
    key("a", { altKey: true }),
    key("a", { isComposing: true }),
  ])
    assert.equal(macEditKey(e), undefined);
});
