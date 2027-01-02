// KeyValueStore（本物は webview の localStorage）の代わり。
import type { KeyValueStore } from "#desktop/features/key_value_store.ts";

/** メモリに覚える記録。data は、書かれた中身。 */
export function memStore() {
  const data = new Map<string, string>();
  const store: KeyValueStore = {
    getItem: (k) => data.get(k) ?? null,
    setItem: (k, v) => void data.set(k, v),
  };
  return { ...store, data };
}

/** 書けない記録（空きが無い）。 */
export const fullStore: KeyValueStore = {
  getItem: () => null,
  setItem: () => {
    throw new Error("full");
  },
};
