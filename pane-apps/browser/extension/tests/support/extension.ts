// 拡張機能（pane-apps/browser/extension/）のファイルを読む。lib.js・background.js・page.js はブラウザの大域のスクリプトなので、vm の中で動かす。
import { readFileSync } from "node:fs";
import { join } from "node:path";
import vm from "node:vm";

/** 拡張機能のフォルダ */
export const dir = join(import.meta.dirname, "../..");

/** 拡張機能のファイル p の中身。 */
export const read = (p: string) => readFileSync(join(dir, p), "utf8");

/** ブラウザの大域の代わり globals の中で、scripts を順に動かす。続けて同じ中で動かす関数を返す。 */
export function run(globals: Record<string, unknown>, ...scripts: string[]) {
  const ctx = vm.createContext(globals);
  const go = (code: string): any => vm.runInContext(code, ctx);
  for (const s of scripts) go(read(s));
  return go;
}

/** lib.js の KisuiPasskey（background.js が使う決まり）。 */
export const lib = run({ URL }, "lib.js")("KisuiPasskey");

/** vm の中で作られた値を、toStrictEqual で比べられる形（ふつうのオブジェクト）にする。 */
export const plain = (v: unknown) => JSON.parse(JSON.stringify(v));

/** 溜まっている約束を進める。 */
export async function settle(turns = 200) {
  for (let i = 0; i < turns; i++) await new Promise((r) => setImmediate(r));
}
