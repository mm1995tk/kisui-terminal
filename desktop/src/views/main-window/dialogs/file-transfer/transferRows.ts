// ファイルの送り出しの確認の Dialog（TransferDialog.tsx）の一覧の行。
// 許すと、ここに並んだファイルが全部読まれる。だから行は項目 1 つに 1 行で、数が多くても省かない
// （「ほか N 件」とまとめると、見えていないファイルまで許すことになる）。
import { T } from "../../../../i18n/index.ts";
import { formatBytes } from "../../../../features/file-transfer/transfer.ts";
import type { ReadItem } from "../../../../features/file-transfer/transferPrompt.ts";

/** 一覧の行の文（項目と同じ数、同じ順）。どの行にも、その項目の手元の絶対パスが入る。 */
export function readRows(items: readonly ReadItem[]): string[] {
  return items.map((item) => {
    const kind = T(`transfer.kind.${item.kind}`);
    return item.size !== undefined
      ? T("transfer.read.itemSize", {
          path: item.path,
          kind,
          size: formatBytes(item.size),
        })
      : T("transfer.read.item", { path: item.path, kind });
  });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("ファイルの送り出しの確認の Dialog の一覧", () => {
    it("13 件以上でも、項目 1 つに 1 行で、全部のパスが行に入る", () => {
      for (const n of [1, 12, 13, 500]) {
        const items: ReadItem[] = Array.from({ length: n }, (_, i) => ({
          path: `/home/u/dir/f${i + 1}.txt`,
          kind: "regular",
          size: 5,
        }));
        const rows = readRows(items);
        expect(rows.length).toBe(n);
        items.forEach((item, i) =>
          expect(rows[i]!.includes(item.path)).toBeTruthy(),
        );
      }
    });

    it("ファイルは種類と大きさ、ディレクトリとリンクは種類を添える", () => {
      expect(
        readRows([
          { path: "/home/u/.ssh/id_ed25519", kind: "regular", size: 1536 },
          { path: "/home/u/d", kind: "directory", size: undefined },
          { path: "/home/u/d/l", kind: "symlink", size: undefined },
        ]),
      ).toStrictEqual([
        "/home/u/.ssh/id_ed25519 (file, 1.5 KiB)",
        "/home/u/d (directory)",
        "/home/u/d/l (link)",
      ]);
    });
  });
}
