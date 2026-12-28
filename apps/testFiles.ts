// apps/ のファイルを読んで決まりを見張るテストが使う、App のファイルの一覧（アプリは読まない）。
import { readdirSync } from "node:fs";

const root = new URL("./", import.meta.url);

/** Window の画面のコードを持つ App のフォルダ（apps/editor は Go で、画面のコードは ui/gui/frontend/ にまとめてある）。足したら、package.json の test・tsconfig.json・
 * flake-treefmt.nix・packaging/nix/kisui-terminal.nix の webSrc・.storybook/main.ts にも足す。 */
export const APPS = [
  "browser",
  "db",
  "editor/ui/gui/frontend",
  "media",
  "terminal",
] as const;

/** 名前が match に当たるファイル（根からの相対 `apps/…` → 場所）。 */
export function appFiles(match: RegExp): Map<string, URL> {
  const out = new Map<string, URL>();
  for (const app of APPS)
    for (const f of readdirSync(new URL(`${app}/`, root), {
      recursive: true,
      encoding: "utf8",
    })
      .map((f) => f.replaceAll("\\", "/"))
      .sort())
      if (match.test(f))
        out.set(`apps/${app}/${f}`, new URL(`${app}/${f}`, root));
  return out;
}
