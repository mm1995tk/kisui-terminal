// 画面のソースを読んで決まりを確かめる検査が使う、ファイルの一覧。
import { globSync, readFileSync } from "node:fs";

/** リポジトリの根 */
export const root = new URL("../../../", import.meta.url);

/** 画面のコードを置くフォルダ（根からの相対） */
const DIRS = ["support/ui", "app/desktop/src", "pane-apps/*/{ui,gui/frontend}"];

/** 画面のコードのうち、拡張子が ext（"ts"・"tsx"・"css"）のもの（根からの相対、名前の順）。 */
export function files(ext: string): string[] {
  return globSync(
    DIRS.map((d) => `${d}/**/*.${ext}`),
    { cwd: root },
  )
    .map((f) => f.replaceAll("\\", "/"))
    .sort();
}

/** file（根からの相対）の中身。コードの末尾の単体テスト（製品に入らない）は除く。 */
export const read = (file: string): string =>
  readFileSync(new URL(file, root), "utf8").replace(
    /^if \(import\.meta\.vitest\) \{[\s\S]*/m,
    "",
  );
