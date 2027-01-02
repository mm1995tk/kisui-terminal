// 動画・画像・PDF の欄の中身を取る（#555）。設計書 docs/design/gui-protocol.md の「ターミナルでないペイン」。
//
// ssh の向こうにある動画も、shj との同じ接続の上で media.read を繰り返して取る（1 回で 4 MiB まで）。
// WebView の <video> に範囲を指して渡す道（Tauri の独自のスキーム）は無いので、全部取って Blob にして渡す。
// 取る前に大きさを見て、種類ごとの上限（MAX_BYTES）を超えるものは取らない（WebView のメモリを使い切らないため）。

import { isComposingKey } from "#ui-kit/ime.ts";
import type { KeyLike } from "#desktop/features/commands/guiKeys.ts";
import { T } from "../i18n/index.ts";
import type { Requests } from "#desktop/infrastructure/rpc/protocol.ts";

type MediaRead = Requests["media.read"];

/** base64 をバイト列にする。 */
function decodeBase64(s: string): Uint8Array {
  const bin = atob(s);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

/** media.read を送る関数（欄の id はもう束ねてある）。 */
export type MediaFetch = (
  params: Pick<MediaRead["params"], "offset">,
) => Promise<MediaRead["result"]>;

/** apps/media-viewer/backend/kinds.go の fileKinds の maxSize と同じ値にする（片方だけ変えない）。 */
/** 取って開くファイルの大きさの上限（バイト）。種類（ExtraPane.kind）ごと。種類を足すときはここにも足す。 */
export const MAX_BYTES: Record<string, number> = {
  video: 512 * 1024 * 1024,
  image: 64 * 1024 * 1024,
  pdf: 128 * 1024 * 1024,
};

/** 動画の上限（バイト）。 */
export const MAX_VIDEO_BYTES = MAX_BYTES.video!;

/** 欄の見出しや失敗の理由に出す、種類の呼び名。 */
export function fileLabel(kind: string): string {
  return T(
    kind === "video" || kind === "image" || kind === "pdf" || kind === "text"
      ? `file.kind.${kind}`
      : "file.kind.other",
  );
}

/** kind のファイルの上限（バイト）。 */
export function maxBytes(kind: string): number {
  return MAX_BYTES[kind] ?? MAX_VIDEO_BYTES;
}

/** size バイトの kind のファイルを取るのを断るか。 */
export function tooLarge(kind: string, size: number): boolean {
  return size > maxBytes(kind);
}

/**
 * ペインの種類（ExtraPane.kind）ごとの、拡張子（小文字。点つき）から Blob の type への表。
 * apps/media-viewer/backend/kinds.go の fileKinds の mime と同じにする（このファイルのテストが、違えば落ちる）。
 */
export const FILE_MIME: ReadonlyMap<
  string,
  ReadonlyMap<string, string>
> = new Map([
  [
    "video",
    new Map([
      [".mp4", "video/mp4"],
      [".m4v", "video/mp4"],
      [".mov", "video/quicktime"],
      [".webm", "video/webm"],
      [".ogv", "video/ogg"],
      [".mkv", "video/x-matroska"],
    ]),
  ],
  [
    "image",
    new Map([
      [".png", "image/png"],
      [".jpg", "image/jpeg"],
      [".jpeg", "image/jpeg"],
      [".gif", "image/gif"],
      [".webp", "image/webp"],
      [".avif", "image/avif"],
      [".bmp", "image/bmp"],
      [".svg", "image/svg+xml"],
    ]),
  ],
  ["pdf", new Map([[".pdf", "application/pdf"]])],
]);

/** パスの最後の名前の拡張子（小文字。点つき）。無ければ ""。Go の filepath.Ext と同じ切り方。 */
function extension(path: string): string {
  const name = baseName(path);
  const i = name.lastIndexOf(".");
  return i < 0 ? "" : name.slice(i).toLowerCase();
}

/**
 * kind のペインに出す、path のファイルの Blob の type。出せなければ undefined（中身を取らず、ペインに理由を出す）。
 *
 * Blob の type は、WebView が中身を何として扱うかを決める。だから、kisui serve（ssh の向こうのマシンでも動く）が
 * 返した型をそのまま使わず、Dialog の側で決める。返る型はいつも FILE_MIME のその種類のもの：まず拡張子で決める。拡張子が
 * その種類のものでないとき（kisui open が中身から種類を決めたファイル）だけ served（serve の言う型）を見て、
 * その種類の型のどれかならそれにする。
 */
export function fileMime(
  kind: string,
  path: string,
  served: string,
): string | undefined {
  const mimes = FILE_MIME.get(kind);
  if (!mimes) return undefined;
  const byExt = mimes.get(extension(path));
  if (byExt) return byExt;
  for (const m of mimes.values()) if (m === served) return m;
  return undefined;
}

/**
 * ファイルを eof まで分けて取り、type の 1 つの Blob にする。type は fileMime で決めたもの（media.read の返事の mime は使わない）。
 * max は取るのを断る大きさ。progress は取れた割合（0〜1）。signal が中止されたら
 * AbortError で終わる（欄を閉じた・別の動画に替わった）。ファイルが途中で縮んで進まなくなったら、そこで打ち切る。
 */
export async function loadFile(
  read: MediaFetch,
  signal: AbortSignal,
  type: string,
  progress: (ratio: number) => void = () => {},
  max: number = MAX_VIDEO_BYTES,
): Promise<Blob> {
  const parts: Uint8Array<ArrayBuffer>[] = [];
  let offset = 0;
  for (;;) {
    signal.throwIfAborted();
    const r = await read(offset === 0 ? {} : { offset });
    signal.throwIfAborted();
    if (r.size > max) throw new Error(`file too large: ${r.size}`);
    const part = decodeBase64(r.data) as Uint8Array<ArrayBuffer>;
    parts.push(part);
    offset += part.length;
    progress(r.size > 0 ? Math.min(1, offset / r.size) : 1);
    if (r.eof || offset >= r.size) break;
    if (part.length === 0) throw new Error("empty chunk");
  }
  return new Blob(parts, { type });
}

/** パスの最後の名前（欄の見出し）。 */
export function baseName(path: string): string {
  const i = Math.max(path.lastIndexOf("/"), path.lastIndexOf("\\"));
  return i < 0 ? path : path.slice(i + 1);
}

/** 再生位置を dt 秒動かした先（0 から長さまで）。 */
export function seekTo(current: number, dt: number, duration: number): number {
  const end = Number.isFinite(duration) ? duration : Infinity;
  return Math.min(Math.max(0, current + dt), end);
}

/** <video> に向けたキーの働き。空白と k は再生と停止、左右は 5 秒、j と l は 10 秒、m は消音、? はキーの一覧。 */
export type VideoKey =
  | { kind: "toggle" }
  | { kind: "seek"; dt: number }
  | { kind: "mute" }
  | { kind: "leave" }
  | { kind: "help" };

/** Ctrl・Alt・Meta を押していないキー k を、動画の操作にする。当てはまらなければ null（GUI のキーや、ブラウザの動きに回す）。 */
export function videoKey(e: KeyLike): VideoKey | null {
  if (e.ctrlKey || e.altKey || e.metaKey || isComposingKey(e)) return null;
  switch (e.key) {
    case " ":
    case "k":
      return { kind: "toggle" };
    case "ArrowLeft":
      return e.shiftKey ? null : { kind: "seek", dt: -5 };
    case "ArrowRight":
      return e.shiftKey ? null : { kind: "seek", dt: 5 };
    case "j":
      return { kind: "seek", dt: -10 };
    case "l":
      return { kind: "seek", dt: 10 };
    case "m":
      return { kind: "mute" };
    case "Escape":
      return e.shiftKey ? null : { kind: "leave" };
    case "?":
      return { kind: "help" };
    default:
      return null;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { readFileSync } = await import("node:fs");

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
      expect((await loadFile(served, signal, pdf!)).type).toBe(
        "application/pdf",
      );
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
      const go = readFileSync("apps/media-viewer/backend/kinds.go", "utf8");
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
}
