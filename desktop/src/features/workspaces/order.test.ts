import { describe, expect, it } from "vitest";

import type { KeyValueStore } from "../keyValueStore.ts";
import { loadOrder, ORDER_KEY } from "./order.ts";

const r = (target: string, id: string) => ({ target, id });
const mem = (init?: string): KeyValueStore => ({
  getItem: () => init ?? null,
  setItem() {},
});

describe("loadOrder", () => {
  it("前の版が書いたものを読める。無い・壊れている・形が違うときは空（重なりと形の違う行は捨てる）", () => {
    const s = mem(JSON.stringify([r("a", "1"), r("b", "2")]));
    expect(loadOrder(s)).toStrictEqual([r("a", "1"), r("b", "2")]);
    expect(loadOrder(mem())).toStrictEqual([]);
    expect(loadOrder(mem("{"))).toStrictEqual([]);
    expect(loadOrder(mem('{"a":1}'))).toStrictEqual([]);
    expect(
      loadOrder(
        mem(
          JSON.stringify([r("a", "1"), r("a", "1"), { target: "a" }, 3, null]),
        ),
      ),
    ).toStrictEqual([r("a", "1")]);
    expect(loadOrder(undefined)).toStrictEqual([]);
  });

  it("読めなくても例外にしない", () => {
    const bad: KeyValueStore = {
      getItem() {
        throw new Error("x");
      },
      setItem() {},
    };
    expect(loadOrder(bad)).toStrictEqual([]);
    expect(typeof ORDER_KEY).toBe("string");
  });
});
