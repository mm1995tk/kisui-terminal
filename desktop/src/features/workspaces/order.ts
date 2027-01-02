// 前の版のサイドバーの並び順の記録（リーダーの w J / w K が覚えていたもの）を読む。
// 並びは GUI のワークスペースが覚えるようになった（features/workspaces/model.ts。#231）ので、この記録はもう書かない。
// GUI のワークスペースの記録が無い GUI が初めて一覧を見たときに、新しく作るワークスペースの並びを、この記録の順にそろえるのだけに使う。
// 記録の形は、{ target, id } の配列を JSON にしたもの（ワークスペースの並びの順）。置き場所は webview の localStorage。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../keyValueStore.ts";

/** マシンのワークスペース 1 つを指すもの（どのマシンの、どれか）。 */
export interface WsRef {
  target: string;
  id: WorkspaceId;
}

/** localStorage のキー。値は WsRef の JSON 配列。 */
export const ORDER_KEY = "kisui-terminal.workspaceOrder";

const same = (a: WsRef, b: WsRef): boolean =>
  a.target === b.target && a.id === b.id;

/** 記録を読む。無い・壊れている・読めないときは空。形の違うものと重なりは捨てる。 */
export function loadOrder(store: KeyValueStore | undefined): WsRef[] {
  try {
    const raw = store?.getItem(ORDER_KEY);
    if (!raw) return [];
    const v: unknown = JSON.parse(raw);
    if (!Array.isArray(v)) return [];
    const out: WsRef[] = [];
    for (const e of v) {
      if (
        typeof e === "object" &&
        e !== null &&
        typeof (e as WsRef).target === "string" &&
        typeof (e as WsRef).id === "string" &&
        !out.some((o) => same(o, e as WsRef))
      )
        out.push({ target: (e as WsRef).target, id: (e as WsRef).id });
    }
    return out;
  } catch {
    return [];
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
            JSON.stringify([
              r("a", "1"),
              r("a", "1"),
              { target: "a" },
              3,
              null,
            ]),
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
}
