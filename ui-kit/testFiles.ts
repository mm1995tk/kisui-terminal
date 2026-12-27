// ui-kit/ のファイルを読んで決まりを見張るテストが使う、ファイルの一覧（アプリは読まない）。
import { readdirSync } from "node:fs";

const root = new URL("./", import.meta.url);

/** 名前が match に当たるファイル（根からの相対 `ui-kit/…` → 場所）。 */
export function kitFiles(match: RegExp): Map<string, URL> {
  const out = new Map<string, URL>();
  for (const f of readdirSync(root, { recursive: true, encoding: "utf8" })
    .map((f) => f.replaceAll("\\", "/"))
    .sort())
    if (match.test(f)) out.set(`ui-kit/${f}`, new URL(f, root));
  return out;
}
