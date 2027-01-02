// KeyValueStore（webview の localStorage の代わり）の、覚えるだけの偽物。
import type { KeyValueStore } from "../../src/features/key_value_store.ts";

/** init の中身から始まる store。m は、今の中身。 */
export function memoryStore(
  init: Record<string, string> = {},
): KeyValueStore & { m: Map<string, string> } {
  const m = new Map(Object.entries(init));
  return {
    m,
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => void m.set(k, v),
  };
}
