import type { DndLocation, DropRequest } from "coneko-term";

/** 落とされたものの 1 項目。MIME の種類と、読む関数（ファイルは頼まれるまで読まない）。 */
export interface DropItem {
  mime: string;
  read: () => Promise<Uint8Array>;
}

/** ファイルの MIME の種類が分からないとき */
export const UNKNOWN_FILE_MIME = "application/octet-stream";

/**
 * ドラッグ中（中身はまだ読めない）に見える情報から、落とされたものの MIME の種類の並びを作る。
 * テキスト系（`types`。ファイルを表す "Files" は除く）が先、ファイルがあとで、落とされたあと
 * `collectDrop` が作る並びと同じ順。プログラムは、この並びの番号でデータを頼む。
 */
export function offeredMimes(
  types: readonly string[],
  items: readonly { kind: string; type: string }[],
): string[] {
  const out = types.filter((t) => t !== "Files");
  for (const it of items) {
    if (it.kind === "file") out.push(it.type || UNKNOWN_FILE_MIME);
  }
  return out;
}

/**
 * ドロップされた瞬間に呼ぶ（テキストはこの中でしか読めない）。ファイルの中身は、
 * プログラムが頼んだときに読む（ユーザーが落としたものだけが対象）。
 */
export function collectDrop(dt: DataTransfer): DropItem[] {
  const enc = new TextEncoder();
  const out: DropItem[] = [];
  for (const t of Array.from(dt.types)) {
    if (t === "Files") continue;
    const bytes = enc.encode(dt.getData(t));
    out.push({ mime: t, read: async () => bytes });
  }
  for (const f of Array.from(dt.files)) {
    out.push({
      mime: f.type || UNKNOWN_FILE_MIME,
      read: async () => new Uint8Array(await f.arrayBuffer()),
    });
  }
  return out;
}

/** ドラッグしているもの・落とされたものに、OS のファイルがあるか（ドラッグ中は、中身も名前もまだ分からない）。 */
export function hasFiles(dt: Pick<DataTransfer, "types">): boolean {
  return dt.types.includes("Files");
}

/** 落とされたファイル。フォルダが混ざっていれば "folder"。落とされた瞬間に呼ぶ。 */
export function droppedFiles(dt: DataTransfer): File[] | "folder" {
  const folder = Array.from(dt.items).some(
    (i) => i.kind === "file" && i.webkitGetAsEntry()?.isDirectory,
  );
  return folder ? "folder" : Array.from(dt.files);
}

/**
 * パスの並びを、シェルに貼れる形にする（空白で区切る）。シェルが解釈する字は、引用符で囲まずに \ を付ける：macOS の
 * ターミナルと同じ形で、貼られたパスを見分けるプログラム（Claude Code は「空白と /」で区切る）が、2 つ目からも見分けられる。
 */
export function pastedPaths(paths: readonly string[]): string {
  return paths
    .map((p) => p.replace(/[^\w@%+=:,./\-\u0080-\uffff]/g, "\\$&"))
    .join(" ");
}

/** 欄の中の画面上の位置を、ターミナルのセルと画素の位置にする（欄の外にはみ出したら端に寄せる）。 */
export function locate(
  rect: { left: number; top: number },
  cell: { width: number; height: number },
  grid: { cols: number; rows: number },
  client: { x: number; y: number },
): DndLocation {
  const px = Math.max(0, Math.floor(client.x - rect.left));
  const py = Math.max(0, Math.floor(client.y - rect.top));
  const col = Math.max(0, Math.min(grid.cols - 1, Math.floor(px / cell.width)));
  const row = Math.max(
    0,
    Math.min(grid.rows - 1, Math.floor(py / cell.height)),
  );
  return {
    x: col,
    y: row,
    pixelX: Math.max(0, Math.round(px - col * cell.width)),
    pixelY: Math.max(0, Math.round(py - row * cell.height)),
  };
}

/** `dropRequest` への答えを決める。`data` は番号（1 始まり）のデータ。それ以外は断る。 */
export function resolveRequest(
  req: DropRequest,
  items: readonly DropItem[],
):
  | { kind: "data"; item: DropItem }
  | { kind: "error"; error: "ENOENT" | "EINVAL" }
  | { kind: "none" } {
  switch (req.type) {
    case "data": {
      const item = items[req.index - 1];
      return item ? { kind: "data", item } : { kind: "error", error: "ENOENT" };
    }
    case "dirClose":
      return { kind: "none" };
    default:
      // ファイルのパスもディレクトリも渡さない（中身だけを MIME の種類ごとに渡す）
      return { kind: "error", error: "EINVAL" };
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("offeredMimes", () => {
    it("テキスト系が先、ファイルがあと。Files は除く", () => {
      expect(
        offeredMimes(
          ["Files", "text/plain"],
          [
            { kind: "string", type: "text/plain" },
            { kind: "file", type: "image/png" },
            { kind: "file", type: "" },
          ],
        ),
      ).toStrictEqual(["text/plain", "image/png", "application/octet-stream"]);
    });
  });

  describe("droppedFiles", () => {
    const png = new File(["a"], "a.png");
    const dt = (dirs: boolean[]) =>
      ({
        files: [png],
        items: [
          { kind: "string" },
          ...dirs.map((isDirectory) => ({
            kind: "file",
            webkitGetAsEntry: () => ({ isDirectory }),
          })),
        ],
      }) as unknown as DataTransfer;
    it("ファイルを返す。フォルダが混ざっていれば folder", () => {
      expect(droppedFiles(dt([false]))).toStrictEqual([png]);
      expect(droppedFiles(dt([false, true]))).toBe("folder");
    });
  });

  describe("pastedPaths", () => {
    it("シェルが解釈する字に \\ を付け、空白で区切る。日本語はそのまま", () => {
      expect(pastedPaths(["/tmp/a-1.png", "/tmp/it's (画面) $x.png"])).toBe(
        "/tmp/a-1.png /tmp/it\\'s\\ \\(画面\\)\\ \\$x.png",
      );
    });
  });

  describe("locate", () => {
    const rect = { left: 10, top: 20 };
    const cell = { width: 8, height: 16 };
    const grid = { cols: 10, rows: 5 };
    it("セルと画素のずれ", () => {
      expect(locate(rect, cell, grid, { x: 29, y: 60 })).toStrictEqual({
        x: 2,
        y: 2,
        pixelX: 3,
        pixelY: 8,
      });
    });
    it("はみ出したら端に寄せる", () => {
      const l = locate(rect, cell, grid, { x: 5000, y: 5000 });
      expect(l.x).toBe(9);
      expect(l.y).toBe(4);
      const m = locate(rect, cell, grid, { x: 0, y: 0 });
      expect(m).toStrictEqual({ x: 0, y: 0, pixelX: 0, pixelY: 0 });
    });
  });

  describe("resolveRequest", () => {
    const items: DropItem[] = [
      { mime: "text/plain", read: async () => new Uint8Array() },
    ];
    it("番号は 1 始まり", () => {
      const r = resolveRequest({ drop: 1, type: "data", index: 1 }, items);
      expect(r.kind).toBe("data");
      expect(
        resolveRequest({ drop: 1, type: "data", index: 2 }, items),
      ).toStrictEqual({ kind: "error", error: "ENOENT" });
    });
    it("ディレクトリや遠くの項目は断る。close は答えない", () => {
      expect(
        resolveRequest(
          { drop: 1, type: "entry", index: 1, subIndex: 1 },
          items,
        ),
      ).toStrictEqual({ kind: "error", error: "EINVAL" });
      expect(
        resolveRequest({ drop: 1, type: "dirClose", handle: 2 }, items),
      ).toStrictEqual({ kind: "none" });
    });
  });
}
