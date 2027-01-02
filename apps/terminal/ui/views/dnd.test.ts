import { describe, expect, it } from "vitest";

import {
  droppedFiles,
  locate,
  offeredMimes,
  pastedPaths,
  resolveRequest,
  type DropItem,
} from "./dnd.ts";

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
      resolveRequest({ drop: 1, type: "entry", index: 1, subIndex: 1 }, items),
    ).toStrictEqual({ kind: "error", error: "EINVAL" });
    expect(
      resolveRequest({ drop: 1, type: "dirClose", handle: 2 }, items),
    ).toStrictEqual({ kind: "none" });
  });
});
