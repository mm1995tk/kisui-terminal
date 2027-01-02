import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

import {
  baseName,
  FILE_MIME,
  fileMime,
  loadFile,
  MAX_BYTES,
  MAX_VIDEO_BYTES,
  tooLarge,
  seekTo,
  videoKey,
} from "./media.ts";

const b64 = (s: string) => Buffer.from(s).toString("base64");

describe("loadFile", () => {
  it("eof まで offset をずらして取り、1 つの Blob にする", async () => {
    const body = "0123456789";
    const calls: (number | undefined)[] = [];
    const seen: number[] = [];
    const blob = await loadFile(
      async ({ offset }) => {
        calls.push(offset);
        const at = offset ?? 0;
        const data = body.slice(at, at + 4);
        return {
          mime: "video/webm",
          size: body.length,
          data: b64(data),
          eof: at + data.length >= body.length,
        };
      },
      new AbortController().signal,
      "video/webm",
      (r) => seen.push(r),
    );
    expect(calls).toStrictEqual([undefined, 4, 8]);
    expect(blob.type).toBe("video/webm");
    expect(await blob.text()).toBe(body);
    expect(seen).toStrictEqual([0.4, 0.8, 1]);
  });

  it("Blob の type は渡したもので、media.read の返事の mime は使わない", async () => {
    const body = "<p>x</p>";
    const served = async () => ({
      mime: "text/html",
      size: body.length,
      data: b64(body),
      eof: true,
    });
    const signal = new AbortController().signal;
    const pdf = fileMime("pdf", "/a/doc.pdf", "text/html");
    expect(pdf).toBe("application/pdf");
    expect((await loadFile(served, signal, pdf!)).type).toBe("application/pdf");
    const png = fileMime("image", "/a/pic.png", "text/html");
    expect(png).toBe("image/png");
    expect((await loadFile(served, signal, png!)).type).toBe("image/png");
    const mp4 = fileMime("video", "/a/clip.mp4", "text/html");
    expect(mp4).toBe("video/mp4");
    expect((await loadFile(served, signal, mp4!)).type).toBe("video/mp4");
  });

  it("大きすぎる動画は取らない", async () => {
    await expect(
      loadFile(
        async () => ({
          mime: "video/mp4",
          size: MAX_VIDEO_BYTES + 1,
          data: "",
          eof: false,
        }),
        new AbortController().signal,
        "video/mp4",
      ),
    ).rejects.toThrow(/too large/);
  });

  it("種類ごとの上限で断る", async () => {
    const r = async () => ({
      mime: "image/png",
      size: 11,
      data: "",
      eof: false,
    });
    await expect(
      loadFile(r, new AbortController().signal, "image/png", () => {}, 10),
    ).rejects.toThrow(/too large/);
    expect(tooLarge("image", MAX_BYTES.image! + 1)).toBe(true);
    expect(tooLarge("image", MAX_BYTES.image!)).toBe(false);
    expect(tooLarge("video", MAX_BYTES.image! + 1)).toBe(false);
    expect(tooLarge("pdf", MAX_BYTES.pdf! + 1)).toBe(true);
  });

  it("進まなければ打ち切る", async () => {
    await expect(
      loadFile(
        async () => ({ mime: "video/mp4", size: 10, data: "", eof: false }),
        new AbortController().signal,
        "video/mp4",
      ),
    ).rejects.toThrow(/empty chunk/);
  });

  it("中止したら続きを取らない", async () => {
    const ac = new AbortController();
    let n = 0;
    await expect(
      loadFile(
        async () => {
          n++;
          ac.abort();
          return { mime: "video/mp4", size: 10, data: b64("ab"), eof: false };
        },
        ac.signal,
        "video/mp4",
      ),
    ).rejects.toThrow();
    expect(n).toBe(1);
  });
});

describe("fileMime", () => {
  it("ペインの種類と拡張子で決める（serve の言う型より先）", () => {
    expect(fileMime("pdf", "/a/b.PDF", "text/html")).toBe("application/pdf");
    expect(fileMime("image", "/a/b.JPG", "text/html")).toBe("image/jpeg");
    expect(fileMime("image", "/a/b.svg", "image/png")).toBe("image/svg+xml");
    expect(fileMime("video", "/a.b/c.mov", "text/html")).toBe(
      "video/quicktime",
    );
    expect(fileMime("video", "C:\\a\\c.webm", "")).toBe("video/webm");
  });

  it("拡張子がその種類のものでなければ、serve の言う型がその種類の型のときだけ使う", () => {
    // kisui open が中身から種類を決めたファイル（拡張子が無い・違う）
    expect(fileMime("image", "/a/photo", "image/png")).toBe("image/png");
    expect(fileMime("pdf", "/a/doc.bin", "application/pdf")).toBe(
      "application/pdf",
    );
    expect(fileMime("video", "/a.mp4/clip", "video/webm")).toBe("video/webm");
    // ほかの種類の型・HTML・空は使わない
    expect(fileMime("pdf", "/a/doc", "text/html")).toBeUndefined();
    expect(fileMime("pdf", "/a/doc.html", "text/html")).toBeUndefined();
    expect(fileMime("pdf", "/a/doc.png", "image/png")).toBeUndefined();
    expect(fileMime("image", "/a/photo", "application/pdf")).toBeUndefined();
    expect(fileMime("image", "/a/photo.pdf", "")).toBeUndefined();
    expect(fileMime("video", "/a/clip", "image/svg+xml")).toBeUndefined();
  });

  it("知らない種類は決めない", () => {
    expect(fileMime("html", "/a/b.html", "text/html")).toBeUndefined();
    expect(fileMime("constructor", "/a/b.png", "image/png")).toBeUndefined();
    expect(fileMime("", "/a/b.pdf", "application/pdf")).toBeUndefined();
  });

  it("拡張子の表は apps/media-viewer/backend/kinds.go の fileKinds と同じ", () => {
    const go = readFileSync(
      new URL("../../backend/kinds.go", import.meta.url),
      "utf8",
    );
    const start = go.indexOf("var fileKinds");
    const table = go.slice(start, go.indexOf("\n}\n", start));
    const want = new Map<string, Map<string, string>>();
    let kind: Map<string, string> | undefined;
    for (const line of table.split("\n")) {
      const k = /^\t"([a-z]+)": \{/.exec(line);
      if (k) want.set(k[1]!, (kind = new Map()));
      for (const m of line.matchAll(/"(\.[a-z0-9]+)":\s*"([^"]+)"/g))
        kind!.set(m[1]!, m[2]!);
    }
    const sorted = (t: ReadonlyMap<string, ReadonlyMap<string, string>>) =>
      [...t]
        .map(([k, v]) => [k, [...v].sort()] as const)
        .sort(([a], [b]) => a.localeCompare(b));
    expect(want.size).toBe(3);
    expect(sorted(FILE_MIME)).toStrictEqual(sorted(want));
  });
});

describe("操作", () => {
  const k = (key: string, o: object = {}) =>
    videoKey({
      key,
      ctrlKey: false,
      altKey: false,
      metaKey: false,
      shiftKey: false,
      ...o,
    });
  it("キーを動画の操作にする", () => {
    expect(k(" ")).toStrictEqual({ kind: "toggle" });
    expect(k("ArrowLeft")).toStrictEqual({ kind: "seek", dt: -5 });
    expect(k("l")).toStrictEqual({ kind: "seek", dt: 10 });
    expect(k("m")).toStrictEqual({ kind: "mute" });
    expect(k("Escape")).toStrictEqual({ kind: "leave" });
    expect(k("x")).toBeNull();
    // GUI のショートカット（Cmd+D・リーダーなど）は動画で受けない
    expect(k("ArrowLeft", { ctrlKey: true, shiftKey: true })).toBeNull();
    expect(k("k", { metaKey: true })).toBeNull();
  });
  it("再生位置は 0 から長さまで", () => {
    expect(seekTo(3, -5, 100)).toBe(0);
    expect(seekTo(98, 5, 100)).toBe(100);
    expect(seekTo(10, 5, NaN)).toBe(15);
  });
  it("見出しはパスの最後の名前", () => {
    expect(baseName("/a/b/c.mp4")).toBe("c.mp4");
    expect(baseName("c.mp4")).toBe("c.mp4");
  });
});
