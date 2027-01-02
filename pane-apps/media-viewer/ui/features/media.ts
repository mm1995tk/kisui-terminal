// 動画・画像・PDF の欄の中身を取る（#555）。設計書 docs/design/gui-protocol.md の「ターミナルでないペイン」。
//
// ssh の向こうにある動画も、shj との同じ接続の上で media.read を繰り返して取る（1 回で 4 MiB まで）。
// WebView の <video> に範囲を指して渡す道（Tauri の独自のスキーム）は無いので、全部取って Blob にして渡す。
// 取る前に大きさを見て、種類ごとの上限（MAX_BYTES）を超えるものは取らない（WebView のメモリを使い切らないため）。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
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

/** pane-apps/media-viewer/backend/kinds.go の fileKinds の maxSize と同じ値にする（片方だけ変えない）。 */
/** 取って開くファイルの大きさの上限（バイト）。種類（ExtraPane.kind）ごと。種類を足すときはここにも足す。 */
const MAX_BYTES: Record<string, number> = {
  video: 512 * 1024 * 1024,
  image: 64 * 1024 * 1024,
  pdf: 128 * 1024 * 1024,
};

/** 動画の上限（バイト）。 */
const MAX_VIDEO_BYTES = MAX_BYTES.video!;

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
 * pane-apps/media-viewer/backend/kinds.go の fileKinds の mime と同じにする（このファイルのテストが、違えば落ちる）。
 */
const FILE_MIME: ReadonlyMap<string, ReadonlyMap<string, string>> = new Map([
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
  progress: (ratio: number) => void,
  max: number,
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

  describe("loadFile", () => {
    /** ファイル body を、1 回に 4 文字ずつ返す media.read。answer を渡せば、どの返事もそれで置き換える。 */
    function load(
      body: string,
      answer: Partial<MediaRead["result"]> = {},
      o: { max?: number; onRead?: (ac: AbortController) => void } = {},
    ) {
      const offsets: (number | undefined)[] = [];
      const ratios: number[] = [];
      const ac = new AbortController();
      const blob = loadFile(
        async ({ offset }) => {
          offsets.push(offset);
          o.onRead?.(ac);
          const at = offset ?? 0;
          const data = body.slice(at, at + 4);
          return {
            mime: "text/html", // 返事の mime は使わない
            size: body.length,
            data: btoa(data),
            eof: at + data.length >= body.length,
            ...answer,
          };
        },
        ac.signal,
        "video/webm",
        (r) => ratios.push(r),
        o.max ?? 100,
      );
      return { blob, offsets, ratios };
    }

    it("eof まで offset をずらして取り、渡した type の 1 つの Blob にする", async () => {
      const { blob, offsets, ratios } = load("0123456789");
      expect((await blob).type).toBe("video/webm");
      expect(await (await blob).text()).toBe("0123456789");
      expect(offsets).toStrictEqual([undefined, 4, 8]);
      expect(ratios).toStrictEqual([0.4, 0.8, 1]);
    });

    it("上限より大きいファイルは断る", async () => {
      await expect(load("01234567890", {}, { max: 10 }).blob).rejects.toThrow(
        /too large/,
      );
    });

    it("進まなければ打ち切る", async () => {
      await expect(
        load("0123456789", { data: "", eof: false }).blob,
      ).rejects.toThrow(/empty chunk/);
    });

    it("中止したら続きを取らない", async () => {
      const { blob, offsets } = load(
        "0123456789",
        {},
        { onRead: (ac) => ac.abort() },
      );
      await expect(blob).rejects.toThrow();
      expect(offsets.length).toBe(1);
    });
  });

  it("tooLarge は、種類ごとの上限で断る", () => {
    for (const kind of ["image", "video", "pdf"]) {
      expect(tooLarge(kind, MAX_BYTES[kind]!), kind).toBe(false);
      expect(tooLarge(kind, MAX_BYTES[kind]! + 1), kind).toBe(true);
    }
  });

  it("baseName は、最後の / か \\ の後ろ", () => {
    expect(baseName("/a/b.png")).toBe("b.png");
    expect(baseName("C:\\a\\b.png")).toBe("b.png");
    expect(baseName("b.png")).toBe("b.png");
  });

  describe("fileMime", () => {
    it.each([
      // ペインの種類と拡張子で決める（serve の言う型より先）
      ["pdf", "/a/b.PDF", "text/html", "application/pdf"],
      ["image", "/a/b.JPG", "text/html", "image/jpeg"],
      ["image", "/a/b.svg", "image/png", "image/svg+xml"],
      ["video", "/a.b/c.mov", "text/html", "video/quicktime"],
      ["video", "C:\\a\\c.webm", "", "video/webm"],
      // 拡張子がその種類のものでなければ（kisui open が中身から種類を決めたファイル）、serve の言う型がその種類の型のときだけ使う
      ["image", "/a/photo", "image/png", "image/png"],
      ["pdf", "/a/doc.bin", "application/pdf", "application/pdf"],
      ["video", "/a.mp4/clip", "video/webm", "video/webm"],
      // ほかの種類の型・HTML・空は使わない
      ["pdf", "/a/doc", "text/html", undefined],
      ["pdf", "/a/doc.png", "image/png", undefined],
      ["image", "/a/photo", "application/pdf", undefined],
      ["image", "/a/photo.pdf", "", undefined],
      ["video", "/a/clip", "image/svg+xml", undefined],
      // 知らない種類は決めない
      ["html", "/a/b.html", "text/html", undefined],
      ["constructor", "/a/b.png", "image/png", undefined],
      ["", "/a/b.pdf", "application/pdf", undefined],
    ])("%s のペインの %s（serve は %j）は %s", (kind, path, served, want) => {
      expect(fileMime(kind, path, served)).toBe(want);
    });

    it("拡張子の表は pane-apps/media-viewer/backend/kinds.go の fileKinds と同じ", () => {
      const go = readFileSync(
        "pane-apps/media-viewer/backend/kinds.go",
        "utf8",
      );
      const start = go.indexOf("var fileKinds");
      const table = go.slice(start, go.indexOf("\n}\n", start));
      const want: [string, string, string][] = [];
      let kind = "";
      for (const line of table.split("\n")) {
        kind = /^\t"([a-z]+)": \{/.exec(line)?.[1] ?? kind;
        for (const m of line.matchAll(/"(\.[a-z0-9]+)":\s*"([^"]+)"/g))
          want.push([kind, m[1]!, m[2]!]);
      }
      const got = [...FILE_MIME].flatMap(([kind, mimes]) =>
        [...mimes].map(([ext, mime]) => [kind, ext, mime]),
      );
      expect(got.sort()).toStrictEqual(want.sort());
    });
  });

  describe("videoKey", () => {
    const key = (key: string, over: object = {}) =>
      videoKey({
        key,
        ctrlKey: false,
        altKey: false,
        metaKey: false,
        shiftKey: false,
        ...over,
      });

    it.each<[string, VideoKey | null]>([
      [" ", { kind: "toggle" }],
      ["k", { kind: "toggle" }],
      ["ArrowLeft", { kind: "seek", dt: -5 }],
      ["ArrowRight", { kind: "seek", dt: 5 }],
      ["j", { kind: "seek", dt: -10 }],
      ["l", { kind: "seek", dt: 10 }],
      ["m", { kind: "mute" }],
      ["Escape", { kind: "leave" }],
      ["?", { kind: "help" }],
      ["x", null],
    ])("%j は %j", (k, want) => {
      expect(key(k)).toStrictEqual(want);
    });

    it("GUI のショートカット（Cmd+K・リーダーなど）は受けない", () => {
      expect(key("ArrowLeft", { ctrlKey: true, shiftKey: true })).toBeNull();
      expect(key("ArrowLeft", { shiftKey: true })).toBeNull();
      expect(key("k", { metaKey: true })).toBeNull();
    });
  });

  it("seekTo は、0 から長さまで（長さが分からなければ、上は決めない）", () => {
    expect(seekTo(3, -5, 100)).toBe(0);
    expect(seekTo(98, 5, 100)).toBe(100);
    expect(seekTo(10, 5, NaN)).toBe(15);
  });
}
