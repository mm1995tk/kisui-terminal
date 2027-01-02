import { expect, it } from "vitest";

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
  expect(macEditKey(key("a"), false)).toBe("all");
  expect(macEditKey(key("c"), false)).toBe("copy");
  for (const e of [key("x"), key("z"), key("Z", { shiftKey: true })])
    expect(macEditKey(e, false)).toBe("nothing");
});

it("ほかのキーと、変換中のキーは受けない", () => {
  for (const e of [
    key("v"),
    key("c", { metaKey: false, ctrlKey: true }),
    key("c", { shiftKey: true }),
    key("a", { altKey: true }),
    key("a", { isComposing: true }),
  ])
    expect(macEditKey(e, false)).toBeUndefined();
});

it("プログラムがマウスを受けている間の Cmd+A は、消せない選択を作らない", () => {
  expect(macEditKey(key("a"), true)).toBe("nothing");
  expect(macEditKey(key("c"), true)).toBe("copy");
});
