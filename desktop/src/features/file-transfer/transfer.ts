// ターミナルのファイル転送（kitty の file transfer protocol、OSC 5113）を OS につなぐ。
// coneko-term が出すイベント（FileTransferEvent）を受け、ユーザーに聞き、手元のファイルの読み書き（Rust 側、transfer.rs）を
// 呼んで、答えを coneko-term に返す。ここは画面の欄ごとに 1 つ作る（createTransfer）。
//
// 信頼の決まり（ssh 先のプログラムが手元のファイルに触れるので）:
// - 送る・受け取るの頼みは、そのたびにユーザーに聞く。覚えない。パスワードによる確認の省略（bypass）は聞かずに通す形には使わない。
// - 書くのは、聞いた 1 つのディレクトリの中だけ（Rust 側が守る）。リンクは作らない。同じ名前のファイルは上書きしない。
// - 読むのは、ユーザーに見せて許した一覧の中のファイルだけ（Rust 側が守る）。
// - 圧縮（zlib）はここで読み解く・かける。rsync の差分は扱わない（仕様の形で断る）。
import type {
  FileTransferErrorName,
  FileTransferEvent,
  FileTransferFileType,
  FileTransferListing,
} from "coneko-term";

import type { ReadItem, TransferInfo } from "./transferPrompt.ts";

/** Rust 側が並べた 1 項目。 */
export interface ListEntry {
  requestId: string;
  entryId: string;
  name: string;
  fileType: FileTransferFileType;
  /** 更新時刻（ナノ秒、10 進の文字列） */
  mtime: string | null;
  permissions: number | null;
  size: number | null;
  parent: string | null;
  /** シンボリックリンクの先 */
  data: string | null;
}

/** Rust 側（transfer_read_list）が並べた結果。許可の Dialog に見せ、許されたら相手に返す。 */
export interface Listing {
  entries: ListEntry[];
  errors: { requestId: string; code: string; message: string }[];
  home: string;
  totalSize: number;
}

/** 手元のファイルの読み書き（Rust 側。本物は infrastructure/tauri/transfer.ts）。失敗は `code`（記号名）を持つ Error で投げる。 */
export interface TransferOs {
  dest(): Promise<string>;
  writeBegin(key: string): Promise<string>;
  writeOpen(
    key: string,
    open: {
      fileId: string;
      name: string;
      directory: boolean;
      permissions: number | null;
      mtime: string | null;
      limit: number;
    },
  ): Promise<string>;
  writeChunk(key: string, fileId: string, bytes: Uint8Array): Promise<number>;
  writeEnd(key: string, fileId: string): Promise<number>;
  writeClose(key: string, keepDone: boolean): Promise<void>;
  readList(
    key: string,
    requests: { fileId: string; name: string }[],
  ): Promise<Listing>;
  readApprove(key: string): Promise<void>;
  readOpen(key: string, entryId: string): Promise<number>;
  readNext(key: string, entryId: string, len: number): Promise<Uint8Array>;
  readClose(key: string): Promise<void>;
}

/** coneko-term の Terminal のうち、答えを返す口。 */
export interface TransferReplies {
  replyFileTransferOk(
    id: string,
    opts?: { fileId?: string; size?: number; name?: string },
  ): void;
  replyFileTransferStarted(id: string, fileId: string, rsync?: boolean): void;
  replyFileTransferProgress(id: string, fileId: string, written: number): void;
  replyFileTransferError(
    id: string,
    error: FileTransferErrorName,
    opts?: { fileId?: string; message?: string },
  ): void;
  refuseFileTransfer(id: string): void;
  replyFileTransferCanceled(id: string): void;
  replyFileTransferListing(id: string, entry: FileTransferListing): void;
  replyFileTransferData(
    id: string,
    fileId: string,
    data: Uint8Array,
    end?: boolean,
  ): void;
}

/** 許可の Dialog を出して答えを待つ関数（transferPrompt.ts の askTransfer）。cancel で取り下げる。 */
export type AskTransfer = (info: TransferInfo) => {
  allowed: Promise<boolean>;
  cancel: () => void;
};

/** 欄ごとに同時に持つセッションの数の上限。 */
export const MAX_SESSIONS = 4;
/** 受け取りの頼みで受け付けるパスの数の上限。 */
const MAX_PATHS = 64;
/** 大きさが分からないファイルを書くときの上限（バイト）。 */
const DEFAULT_LIMIT = 2 * 1024 ** 3;
/** 手元のファイルを読んで送るときの 1 回の大きさ。 */
const READ_CHUNK = 256 * 1024;

const CODES: readonly FileTransferErrorName[] = [
  "EPERM",
  "ENOENT",
  "EEXIST",
  "EISDIR",
  "ENOTDIR",
  "EACCES",
  "EINVAL",
  "EIO",
  "EFBIG",
  "ENOSPC",
];

/** 投げられたものを、答えに使う記号名と理由にする。 */
export function toError(e: unknown): {
  code: FileTransferErrorName;
  message: string;
} {
  const code = (e as { code?: unknown } | null)?.code;
  const message = e instanceof Error ? e.message : String(e);
  return {
    code: CODES.find((c) => c === code) ?? "EIO",
    message,
  };
}

/** 記号名に対する、固定の説明（OS の文を外に出さないため）。 */
function errorText(code: string): string {
  return code === "ENOENT" ? "Does not exist" : "Cannot be read";
}

/** 大きさを読みやすくする（1024 区切り）。 */
export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  const units = ["KiB", "MiB", "GiB", "TiB"];
  let v = n / 1024;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(v < 10 ? 1 : 0)} ${units[i]}`;
}

/**
 * 並べた一覧を、許可の画面に見せる形にする。項目は省かない：許すと、ここに並んだファイルが全部読まれるので、
 * ユーザーが見ていないファイルを残さない（数の上限は Rust 側が一覧を作るときに掛ける。transfer.rs の MAX_FILES）。
 */
export function readInfo(list: Listing): TransferInfo {
  const kinds = new Set(["regular", "directory", "symlink"]);
  const items: ReadItem[] = list.entries
    .filter((e) => kinds.has(e.fileType))
    .map((e) => ({
      path: e.name,
      kind: e.fileType as ReadItem["kind"],
      size: e.size ?? undefined,
    }));
  return {
    direction: "read",
    items,
    files: items.filter((i) => i.kind === "regular").length,
    totalSize: list.totalSize,
  };
}

/** zlib（RFC 1950）の圧縮・展開の流れ。出てきたものは onData に順に渡す。 */
class Pipe {
  private readonly writer: WritableStreamDefaultWriter<BufferSource>;
  private readonly pump: Promise<void>;
  private failure: unknown;

  constructor(
    stream: {
      readable: ReadableStream<Uint8Array>;
      writable: WritableStream<BufferSource>;
    },
    onData: (chunk: Uint8Array) => Promise<void>,
  ) {
    const writer = stream.writable.getWriter();
    this.writer = writer;
    const reader = stream.readable.getReader();
    this.pump = (async () => {
      try {
        for (;;) {
          const { done, value } = await reader.read();
          if (done) return;
          await onData(value);
        }
      } catch (e) {
        this.failure = e;
        // 書く側が待ち続けないよう、流れを止める
        await writer.abort(e).catch(() => undefined);
        await reader.cancel(e).catch(() => undefined);
      }
    })();
  }

  async write(chunk: Uint8Array): Promise<void> {
    try {
      await this.writer.write(chunk as Uint8Array<ArrayBuffer>);
    } catch (e) {
      await this.pump;
      throw this.failure ?? e;
    }
  }

  async close(): Promise<void> {
    try {
      await this.writer.close();
    } catch (e) {
      await this.pump;
      throw this.failure ?? e;
    }
    await this.pump;
    if (this.failure) throw this.failure;
  }

  async abort(): Promise<void> {
    await this.writer.abort().catch(() => undefined);
    await this.pump;
  }
}

const inflater = (onData: (c: Uint8Array) => Promise<void>) =>
  new Pipe(new DecompressionStream("deflate"), onData);
const deflater = (onData: (c: Uint8Array) => Promise<void>) =>
  new Pipe(new CompressionStream("deflate"), onData);

interface WriteFile {
  limit: number;
  /** Rust 側が書いた大きさ */
  written: number;
  pipe: Pipe | undefined;
  failed: boolean;
}

interface Session {
  kind: "write" | "read";
  key: string;
  /** 受けた順に 1 つずつ処理する */
  chain: Promise<void>;
  cancelled: boolean;
  cancelAsk: (() => void) | undefined;
  // 書く側
  files: Map<string, WriteFile>;
  // 読む側
  expected: number;
  requests: { fileId: string; name: string }[];
  entries: Map<string, ListEntry>;
  listed: boolean;
}

/** 欄ごとの転送の入り口。TerminalView が coneko-term のイベントを渡す。 */
export interface Transfer {
  /** coneko-term の onFileTransfer に渡す */
  handle(e: FileTransferEvent): void;
  /** 欄を閉じる。聞いている最中のものは断り、途中のファイルは消す */
  dispose(): void;
}

/** 欄ごとの転送。`prefix` は、欄どうしでセッションの id が重なっても Rust 側で混ざらないようにする印。 */
export function createTransfer(
  term: TransferReplies,
  os: TransferOs,
  ask: AskTransfer,
  prefix: string,
): Transfer {
  const sessions = new Map<string, Session>();

  const finish = (id: string, s: Session, keepDone: boolean) => {
    if (sessions.get(id) === s) sessions.delete(id);
    s.cancelAsk?.();
    for (const f of s.files.values()) void f.pipe?.abort();
    void (
      s.kind === "write" ? os.writeClose(s.key, keepDone) : os.readClose(s.key)
    ).catch(() => undefined);
  };

  const fail = (
    id: string,
    e: unknown,
    fileId?: string,
  ): FileTransferErrorName => {
    const { code, message } = toError(e);
    term.replyFileTransferError(id, code, { fileId, message });
    return code;
  };

  /** 聞く。取り消されたら false。 */
  const confirm = async (s: Session, info: TransferInfo) => {
    const a = ask(info);
    s.cancelAsk = a.cancel;
    try {
      return (await a.allowed) && !s.cancelled;
    } finally {
      s.cancelAsk = undefined;
    }
  };

  // ---- 書く（プログラム → 手元） ----

  async function startWrite(id: string, s: Session) {
    let destination: string;
    try {
      destination = await os.dest();
    } catch {
      return refuse(id, s);
    }
    if (!(await confirm(s, { direction: "write", destination }))) {
      if (!s.cancelled) refuse(id, s);
      return;
    }
    try {
      await os.writeBegin(s.key);
    } catch (e) {
      fail(id, e);
      finish(id, s, false);
      return;
    }
    term.replyFileTransferOk(id);
  }

  function refuse(id: string, s: Session) {
    term.refuseFileTransfer(id);
    finish(id, s, false);
  }

  async function writeFile(
    id: string,
    s: Session,
    e: Extract<FileTransferEvent, { type: "file" }>,
  ) {
    const { fileId } = e;
    if (e.fileType === "symlink" || e.fileType === "link") {
      // リンクは作らない（リンクの先を作る・書き換える経路になるため）
      fail(id, { code: "EPERM", message: "links are not supported" }, fileId);
      return;
    }
    const directory = e.fileType === "directory";
    const limit = e.size ?? DEFAULT_LIMIT;
    try {
      await os.writeOpen(s.key, {
        fileId,
        name: e.name,
        directory,
        permissions: e.permissions,
        mtime: e.mtime === null ? null : e.mtime.toString(),
        limit,
      });
    } catch (err) {
      fail(id, err, fileId);
      return;
    }
    if (directory) return void term.replyFileTransferOk(id, { fileId });
    const f: WriteFile = { limit, written: 0, pipe: undefined, failed: false };
    s.files.set(fileId, f);
    if (e.compression === "zlib") {
      f.pipe = inflater(async (chunk) => {
        f.written = await os.writeChunk(s.key, fileId, chunk);
      });
    }
    // rsync の差分は扱わない。rsync を付けずに答えると、クライアントはファイルを丸ごと送る
    term.replyFileTransferStarted(id, fileId, false);
  }

  async function writeData(
    id: string,
    s: Session,
    e: Extract<FileTransferEvent, { type: "data" }>,
  ) {
    // STARTED の前や、失敗したあとのデータは捨てる（仕様）
    const f = s.files.get(e.fileId);
    if (!f || f.failed) return;
    try {
      if (f.pipe) await f.pipe.write(e.data);
      else f.written = await os.writeChunk(s.key, e.fileId, e.data);
      if (e.end) {
        await f.pipe?.close();
        const size = await os.writeEnd(s.key, e.fileId);
        s.files.delete(e.fileId);
        term.replyFileTransferOk(id, { fileId: e.fileId, size });
      } else {
        term.replyFileTransferProgress(id, e.fileId, f.written);
      }
    } catch (err) {
      f.failed = true;
      fail(id, err, e.fileId);
    }
  }

  // ---- 読む（手元 → プログラム） ----

  async function listAndAsk(id: string, s: Session) {
    let list: Listing;
    try {
      list = await os.readList(s.key, s.requests);
    } catch (e) {
      fail(id, e);
      finish(id, s, false);
      return;
    }
    if (list.entries.length === 0) {
      // 見つからない・読めないという答えは、ユーザーに聞かずには返さない（手元のファイルの有無や権限を外に出さない）。
      // 聞く中身が無いので、断りとして答える
      return refuse(id, s);
    }
    if (!(await confirm(s, readInfo(list)))) {
      if (!s.cancelled) refuse(id, s);
      return;
    }
    try {
      await os.readApprove(s.key);
    } catch (e) {
      fail(id, e);
      finish(id, s, false);
      return;
    }
    // 許されたあとでも、返すのは記号名だけ。OS の文は外に出さない
    for (const er of list.errors) {
      fail(id, { code: er.code, message: errorText(er.code) }, er.requestId);
    }
    const enc = new TextEncoder();
    for (const en of list.entries) {
      s.entries.set(en.entryId, en);
      term.replyFileTransferListing(id, {
        requestId: en.requestId,
        entryId: en.entryId,
        name: en.name,
        fileType: en.fileType,
        ...(en.mtime === null ? {} : { mtime: BigInt(en.mtime) }),
        ...(en.permissions === null ? {} : { permissions: en.permissions }),
        ...(en.size === null ? {} : { size: en.size }),
        ...(en.parent === null ? {} : { parent: en.parent }),
        ...(en.data === null ? {} : { data: enc.encode(en.data) }),
      });
    }
    s.listed = true;
    term.replyFileTransferOk(id, { name: list.home });
  }

  async function readFile(
    id: string,
    s: Session,
    e: Extract<FileTransferEvent, { type: "file" }>,
  ) {
    const { fileId } = e;
    const entry = s.entries.get(fileId);
    // 許した一覧に無いものは読まない
    if (!entry || entry.fileType !== "regular") {
      fail(id, { code: "EPERM", message: "not in the approved list" }, fileId);
      return;
    }
    if (e.transmission === "rsync") {
      fail(id, { code: "EINVAL", message: "rsync is not supported" }, fileId);
      return;
    }
    try {
      await os.readOpen(s.key, fileId);
      const send = async (chunk: Uint8Array) =>
        term.replyFileTransferData(id, fileId, chunk, false);
      const pipe = e.compression === "zlib" ? deflater(send) : undefined;
      for (;;) {
        if (s.cancelled) {
          await pipe?.abort();
          return;
        }
        const chunk = await os.readNext(s.key, fileId, READ_CHUNK);
        if (chunk.length === 0) break;
        if (pipe) await pipe.write(chunk);
        else await send(chunk);
        // 画面や、ほかの欄を止めないよう、1 回ごとに譲る
        await new Promise((r) => setTimeout(r, 0));
      }
      await pipe?.close();
      term.replyFileTransferData(id, fileId, new Uint8Array(), true);
    } catch (err) {
      fail(id, err, fileId);
    }
  }

  // ---- 受けたイベントの振り分け ----

  async function step(id: string, s: Session, e: FileTransferEvent) {
    if (s.cancelled || sessions.get(id) !== s) return;
    switch (e.type) {
      case "send":
        return startWrite(id, s);
      case "receive":
        // 頼むパスの数が分からないものや多すぎるものは断る
        if (e.paths === null || e.paths < 1 || e.paths > MAX_PATHS) {
          return refuse(id, s);
        }
        s.expected = e.paths;
        return;
      case "file":
        if (s.kind === "write") return writeFile(id, s, e);
        if (!s.listed) {
          if (s.requests.length >= s.expected) return;
          s.requests.push({ fileId: e.fileId, name: e.name });
          if (s.requests.length === s.expected) return listAndAsk(id, s);
          return;
        }
        return readFile(id, s, e);
      case "data":
        // 書く側のデータだけ。読む側の rsync の署名は扱わない
        if (s.kind === "write") return writeData(id, s, e);
        return;
      case "finish":
        finish(id, s, true);
        return;
      case "cancel":
        return;
    }
  }

  return {
    handle(e) {
      if (e.type === "send" || e.type === "receive") {
        const old = sessions.get(e.id);
        // 同じ id の始まりをもう一度受けたら、前のものを捨てる（仕様）
        if (old) {
          old.cancelled = true;
          finish(e.id, old, false);
        }
        if (sessions.size >= MAX_SESSIONS) {
          term.refuseFileTransfer(e.id);
          return;
        }
        const s: Session = {
          kind: e.type === "send" ? "write" : "read",
          key: `${prefix}:${e.id}`,
          chain: Promise.resolve(),
          cancelled: false,
          cancelAsk: undefined,
          files: new Map(),
          expected: 0,
          requests: [],
          entries: new Map(),
          listed: false,
        };
        sessions.set(e.id, s);
      }
      const s = sessions.get(e.id);
      // 知らないセッションへの命令は捨てる
      if (!s) return;
      if (e.type === "cancel") {
        // 聞いている最中でも、すぐ取り下げる
        s.cancelled = true;
        s.cancelAsk?.();
        const id = e.id;
        s.chain = s.chain.then(() => {
          finish(id, s, false);
          term.replyFileTransferCanceled(id);
        });
        return;
      }
      const id = e.id;
      s.chain = s.chain
        .then(() => step(id, s, e))
        .catch((err) => {
          // 予期しない失敗でも、セッションを閉じて断る
          fail(id, err);
          finish(id, s, false);
        });
    },
    dispose() {
      for (const [id, s] of [...sessions]) {
        s.cancelled = true;
        finish(id, s, true);
      }
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { deflateSync, inflateSync } = await import("node:zlib");

  const enc = (s: string) => new TextEncoder().encode(s);
  const dec = (b: Uint8Array) => new TextDecoder().decode(b);
  const tick = () => new Promise((r) => setTimeout(r, 5));
  const settle = async () => {
    for (let i = 0; i < 6; i++) await tick();
  };

  type Call = [string, ...unknown[]];

  function fakeTerm() {
    const calls: Call[] = [];
    const term: TransferReplies = {
      replyFileTransferOk: (...a) => void calls.push(["ok", ...a]),
      replyFileTransferStarted: (...a) => void calls.push(["started", ...a]),
      replyFileTransferProgress: (...a) => void calls.push(["progress", ...a]),
      replyFileTransferError: (id, code, o) =>
        void calls.push(["error", id, code, o?.fileId]),
      refuseFileTransfer: (...a) => void calls.push(["refuse", ...a]),
      replyFileTransferCanceled: (...a) => void calls.push(["canceled", ...a]),
      replyFileTransferListing: (id, e) =>
        void calls.push(["listing", id, e.entryId, e.name]),
      replyFileTransferData: (id, f, d, end) =>
        void calls.push(["data", id, f, dec(d), end ?? false]),
    };
    return { term, calls };
  }

  function fakeOs(
    opts: { list?: Listing; files?: Record<string, string> } = {},
  ) {
    const log: string[] = [];
    const written = new Map<string, number[]>();
    const os: TransferOs = {
      dest: async () => "/home/u/Downloads",
      writeBegin: async (k) => (log.push(`begin ${k}`), "/home/u/Downloads"),
      writeOpen: async (_k, o) => {
        if (o.name === "exists") {
          throw Object.assign(new Error("exists"), { code: "EEXIST" });
        }
        log.push(`open ${o.name} ${o.directory ? "dir" : "file"} ${o.limit}`);
        return o.name;
      },
      writeChunk: async (_k, f, b) => {
        const cur = written.get(f) ?? [];
        cur.push(...b);
        written.set(f, cur);
        return cur.length;
      },
      writeEnd: async (_k, f) => written.get(f)?.length ?? 0,
      writeClose: async (_k, keep) => void log.push(`wclose ${keep}`),
      readList: async (_k, req) => {
        log.push(`list ${req.map((r) => r.name).join(",")}`);
        return (
          opts.list ?? {
            entries: [],
            errors: [],
            home: "/home/u",
            totalSize: 0,
          }
        );
      },
      readApprove: async () => void log.push("approve"),
      readOpen: async (_k, id) => (log.push(`ropen ${id}`), 0),
      readNext: async (_k, id) => {
        const rest = opts.files?.[id] ?? "";
        opts.files = { ...opts.files, [id]: "" };
        return enc(rest);
      },
      readClose: async () => void log.push("rclose"),
    };
    return { os, log, written };
  }

  function fakeAsk(answer: boolean | "wait") {
    const asked: TransferInfo[] = [];
    let cancelled = 0;
    let release!: (b: boolean) => void;
    const ask = (info: TransferInfo) => {
      asked.push(info);
      const allowed =
        answer === "wait"
          ? new Promise<boolean>((r) => (release = r))
          : Promise.resolve(answer);
      return {
        allowed,
        cancel: () => {
          cancelled++;
          release?.(false);
        },
      };
    };
    return {
      ask,
      asked,
      cancelled: () => cancelled,
      release: (b: boolean) => release(b),
    };
  }

  const send = (id = "s1"): FileTransferEvent => ({
    type: "send",
    id,
    bypass: null,
    quiet: 0,
    paths: null,
  });
  const file = (
    over: Partial<Extract<FileTransferEvent, { type: "file" }>>,
  ): FileTransferEvent => ({
    type: "file",
    id: "s1",
    fileId: "f1",
    name: "a.txt",
    fileType: "regular",
    compression: "none",
    transmission: "simple",
    mtime: null,
    permissions: null,
    size: null,
    parent: null,
    ...over,
  });
  const data = (
    d: Uint8Array,
    end: boolean,
    id = "s1",
    fileId = "f1",
  ): FileTransferEvent => ({
    type: "data",
    id,
    fileId,
    data: d,
    end,
  });

  describe("write (プログラム → 手元)", () => {
    it("聞いて許されたら書き、書き終えたら OK を返す", async () => {
      const { term, calls } = fakeTerm();
      const { os, log, written } = fakeOs();
      const { ask, asked } = fakeAsk(true);
      const t = createTransfer(term, os, ask, "v1");
      t.handle(send());
      t.handle(file({ size: 5 }));
      t.handle(data(enc("hel"), false));
      t.handle(data(enc("lo"), true));
      t.handle({ type: "finish", id: "s1" });
      await settle();
      expect(asked).toStrictEqual([
        { direction: "write", destination: "/home/u/Downloads" },
      ]);
      expect(calls).toStrictEqual([
        ["ok", "s1"],
        ["started", "s1", "f1", false],
        ["progress", "s1", "f1", 3],
        ["ok", "s1", { fileId: "f1", size: 5 }],
      ]);
      expect(dec(Uint8Array.from(written.get("f1")!))).toBe("hello");
      expect(log).toStrictEqual([
        "begin v1:s1",
        "open a.txt file 5",
        "wclose true",
      ]);
    });

    it("断られたら、何も書かずに断りで答え、あとの命令は捨てる", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs();
      const t = createTransfer(term, os, fakeAsk(false).ask, "v1");
      t.handle(send());
      t.handle(file({}));
      t.handle(data(enc("x"), true));
      await settle();
      expect(calls).toStrictEqual([["refuse", "s1"]]);
      expect(
        !log.some((l) => l.startsWith("open") || l.startsWith("begin")),
      ).toBeTruthy();
    });

    it("パスワードによる確認の省略（bypass）があっても聞く", async () => {
      const { term } = fakeTerm();
      const { os } = fakeOs();
      const a = fakeAsk(false);
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle({ ...send(), bypass: "sha256:abc" } as FileTransferEvent);
      await settle();
      expect(a.asked.length).toBe(1);
    });

    it("zlib のデータは展開して書く", async () => {
      const { term, calls } = fakeTerm();
      const { os, written } = fakeOs();
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      const body = "compressed text ".repeat(100);
      const z = deflateSync(enc(body));
      t.handle(send());
      t.handle(file({ compression: "zlib", size: body.length }));
      t.handle(data(z.subarray(0, 10), false));
      t.handle(data(z.subarray(10), true));
      await settle();
      expect(dec(Uint8Array.from(written.get("f1")!))).toBe(body);
      expect(calls.at(-1)).toStrictEqual([
        "ok",
        "s1",
        { fileId: "f1", size: body.length },
      ]);
    });

    it("リンクは作らず、EPERM で答える", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs();
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      t.handle(send());
      t.handle(file({ fileType: "symlink", fileId: "l1" }));
      t.handle(file({ fileType: "link", fileId: "l2" }));
      await settle();
      expect(calls.slice(1)).toStrictEqual([
        ["error", "s1", "EPERM", "l1"],
        ["error", "s1", "EPERM", "l2"],
      ]);
      expect(!log.some((l) => l.startsWith("open"))).toBeTruthy();
    });

    it("書けなかったファイルのデータは捨て、記号名をそのまま返す", async () => {
      const { term, calls } = fakeTerm();
      const { os, written } = fakeOs();
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      t.handle(send());
      t.handle(file({ name: "exists" }));
      t.handle(data(enc("x"), true));
      await settle();
      expect(calls.slice(1)).toStrictEqual([["error", "s1", "EEXIST", "f1"]]);
      expect(written.size).toBe(0);
    });

    it("ディレクトリは OK で答える", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs();
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      t.handle(send());
      t.handle(file({ fileType: "directory", name: "d", fileId: "d1" }));
      await settle();
      expect(calls.slice(1)).toStrictEqual([["ok", "s1", { fileId: "d1" }]]);
      expect(log.includes("open d dir 2147483648")).toBeTruthy();
    });

    it("聞いている最中の取り消しは、Dialog を取り下げて CANCELED で答える", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs();
      const a = fakeAsk("wait");
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle(send());
      await settle();
      t.handle({ type: "cancel", id: "s1" });
      await settle();
      expect(a.cancelled()).toBe(1);
      expect(calls).toStrictEqual([["canceled", "s1"]]);
      expect(log.includes("wclose false")).toBeTruthy();
    });

    it("欄を閉じると、聞いているものを断り、書き終えたファイルは残して途中のものだけ消す", async () => {
      const { term } = fakeTerm();
      const { os, log } = fakeOs();
      const a = fakeAsk("wait");
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle(send());
      await settle();
      t.dispose();
      await settle();
      expect(a.cancelled()).toBe(1);
      expect(log.includes("wclose true")).toBeTruthy();
    });
  });

  const listing: Listing = {
    entries: [
      {
        requestId: "f1",
        entryId: "e1",
        name: "/home/u/a.txt",
        fileType: "regular",
        mtime: "1700000000000000000",
        permissions: 0o644,
        size: 5,
        parent: null,
        data: null,
      },
    ],
    errors: [{ requestId: "f2", code: "ENOENT", message: "missing" }],
    home: "/home/u",
    totalSize: 5,
  };
  /** 普通のファイル n 個の一覧（`/home/u/f1.txt` から。どれも 5 バイト）。 */
  const manyFiles = (n: number): Listing => ({
    entries: Array.from({ length: n }, (_, i) => ({
      ...listing.entries[0]!,
      requestId: `f${i + 1}`,
      entryId: `e${i + 1}`,
      name: `/home/u/f${i + 1}.txt`,
    })),
    errors: [],
    home: "/home/u",
    totalSize: n * 5,
  });
  const receive = (paths: number | null = 2): FileTransferEvent => ({
    type: "receive",
    id: "r1",
    bypass: null,
    quiet: 0,
    paths,
  });
  const req = (fileId: string, name: string, over = {}): FileTransferEvent =>
    file({ id: "r1", fileId, name, ...over });

  describe("read (手元 → プログラム)", () => {
    it("頼みのパスがそろってから、一覧を見せて聞き、許されたら並べて返す", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs({ list: listing, files: { e1: "hello" } });
      const a = fakeAsk(true);
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle(receive());
      t.handle(req("f1", "~/a.txt"));
      await settle();
      expect(a.asked.length).toBe(0);
      t.handle(req("f2", "~/nope"));
      await settle();
      expect(a.asked).toStrictEqual([
        {
          direction: "read",
          items: [{ path: "/home/u/a.txt", kind: "regular", size: 5 }],
          files: 1,
          totalSize: 5,
        },
      ]);
      expect(calls).toStrictEqual([
        ["error", "r1", "ENOENT", "f2"],
        ["listing", "r1", "e1", "/home/u/a.txt"],
        ["ok", "r1", { name: "/home/u" }],
      ]);
      // 並べたあとの頼みでデータを送る
      t.handle(req("e1", "/home/u/a.txt"));
      await settle();
      expect(calls.slice(-2)).toStrictEqual([
        ["data", "r1", "e1", "hello", false],
        ["data", "r1", "e1", "", true],
      ]);
      expect(log.indexOf("approve") < log.indexOf("ropen e1")).toBeTruthy();
    });

    it("断られたら、一覧を返さず断りで答える（読まない）", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs({ list: listing });
      const t = createTransfer(term, os, fakeAsk(false).ask, "v1");
      t.handle(receive(1));
      t.handle(req("f1", "~/a.txt"));
      await settle();
      expect(calls).toStrictEqual([["refuse", "r1"]]);
      expect(!log.includes("approve")).toBeTruthy();
    });

    it("許した一覧に無いファイルは読まない", async () => {
      const { term, calls } = fakeTerm();
      const { os, log } = fakeOs({ list: listing });
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      t.handle(receive(1));
      t.handle(req("f1", "~/a.txt"));
      await settle();
      t.handle(req("e9", "/home/u/.ssh/id_ed25519"));
      await settle();
      expect(calls.at(-1)).toStrictEqual(["error", "r1", "EPERM", "e9"]);
      expect(!log.includes("ropen e9")).toBeTruthy();
    });

    it("rsync の頼みは EINVAL で断る", async () => {
      const { term, calls } = fakeTerm();
      const { os } = fakeOs({ list: listing });
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      t.handle(receive(1));
      t.handle(req("f1", "~/a.txt"));
      await settle();
      t.handle(req("e1", "x", { transmission: "rsync" }));
      await settle();
      expect(calls.at(-1)).toStrictEqual(["error", "r1", "EINVAL", "e1"]);
    });

    it("zlib を頼まれたら圧縮して送る", async () => {
      const { term, calls } = fakeTerm();
      const out: Uint8Array[] = [];
      term.replyFileTransferData = (_i, _f, d) => void out.push(d);
      const { os } = fakeOs({
        list: listing,
        files: { e1: "hello hello hello" },
      });
      const t = createTransfer(term, os, fakeAsk(true).ask, "v1");
      t.handle(receive(1));
      t.handle(req("f1", "~/a.txt"));
      await settle();
      t.handle(req("e1", "x", { compression: "zlib" }));
      await settle();
      const all = Buffer.concat(out);
      expect(inflateSync(all).toString()).toBe("hello hello hello");
      expect(calls.length > 0).toBeTruthy();
    });

    it("パスの数が分からない・多すぎる頼みは断る", async () => {
      const { term, calls } = fakeTerm();
      const { os } = fakeOs();
      const a = fakeAsk(true);
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle(receive(null));
      t.handle({ ...receive(1000), id: "r2" } as FileTransferEvent);
      await settle();
      expect(calls).toStrictEqual([
        ["refuse", "r1"],
        ["refuse", "r2"],
      ]);
      expect(a.asked.length).toBe(0);
    });
  });

  describe("セッションの数", () => {
    it("上限を超える始まりは断る", async () => {
      const { term, calls } = fakeTerm();
      const { os } = fakeOs();
      const t = createTransfer(term, os, fakeAsk("wait").ask, "v1");
      for (const id of ["a", "b", "c", "d", "e"]) t.handle(send(id));
      await settle();
      expect(calls).toStrictEqual([["refuse", "e"]]);
    });
  });

  describe("helpers", () => {
    it("formatBytes", () => {
      expect(formatBytes(0)).toBe("0 B");
      expect(formatBytes(1536)).toBe("1.5 KiB");
      expect(formatBytes(5 * 1024 ** 2)).toBe("5.0 MiB");
      expect(formatBytes(300 * 1024 ** 3)).toBe("300 GiB");
    });
    it("readInfo は、数が多くても項目を省かず、並べた順に全部を見せる", () => {
      for (const n of [13, 15, 500]) {
        const many = manyFiles(n);
        const info = readInfo(many);
        expect(info.direction).toBe("read");
        if (info.direction !== "read") continue;
        expect(info.items.map((i) => i.path)).toStrictEqual(
          many.entries.map((e) => e.name),
        );
        expect(info.files).toBe(n);
        expect(info.totalSize).toBe(n * 5);
      }
    });
    it("readInfo は、ディレクトリの中のファイル・ディレクトリ・リンクも 1 つずつ見せる", () => {
      const entry = (
        entryId: string,
        name: string,
        fileType: "regular" | "directory" | "symlink",
        parent: string | null,
      ) => ({
        ...listing.entries[0]!,
        entryId,
        name,
        fileType,
        size: fileType === "regular" ? 5 : null,
        parent,
      });
      const info = readInfo({
        ...listing,
        entries: [
          entry("e1", "/home/u/d", "directory", null),
          entry("e2", "/home/u/d/a.txt", "regular", "e1"),
          entry("e3", "/home/u/d/sub", "directory", "e1"),
          entry("e4", "/home/u/d/sub/key", "regular", "e3"),
          entry("e5", "/home/u/d/link", "symlink", "e1"),
        ],
        totalSize: 10,
      });
      expect(info).toStrictEqual({
        direction: "read",
        items: [
          { path: "/home/u/d", kind: "directory", size: undefined },
          { path: "/home/u/d/a.txt", kind: "regular", size: 5 },
          { path: "/home/u/d/sub", kind: "directory", size: undefined },
          { path: "/home/u/d/sub/key", kind: "regular", size: 5 },
          { path: "/home/u/d/link", kind: "symlink", size: undefined },
        ],
        files: 2,
        totalSize: 10,
      });
    });
  });

  describe("13 件以上の頼み", () => {
    it("聞くときに、頼まれた全部のパスを見せる（後ろの項目を「ほか N 件」にまとめない）", async () => {
      const n = 20;
      const many = manyFiles(n);
      const { term, calls } = fakeTerm();
      const { os } = fakeOs({ list: many });
      const a = fakeAsk(true);
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle(receive(n));
      for (let i = 0; i < n; i++) t.handle(req(`f${i + 1}`, `~/f${i + 1}.txt`));
      await settle();
      expect(a.asked.length).toBe(1);
      const info = a.asked[0]!;
      expect(info.direction).toBe("read");
      if (info.direction !== "read") return;
      const shown = info.items.map((i) => i.path);
      expect(shown.length).toBe(n);
      expect(shown.includes("/home/u/f13.txt")).toBeTruthy();
      expect(shown.includes("/home/u/f20.txt")).toBeTruthy();
      // 相手に返す一覧（許すと読めるもの）は、見せたものと同じ
      const listed = calls.filter((c) => c[0] === "listing").map((c) => c[3]);
      expect(listed).toStrictEqual(shown);
    });
  });

  describe("見つからないだけの頼み", () => {
    it("聞かず、エラーの中身も返さず、断りだけで答える", async () => {
      const { term, calls } = fakeTerm();
      const empty: Listing = {
        entries: [],
        errors: [{ requestId: "f1", code: "EACCES", message: "(os error 13)" }],
        home: "/home/u",
        totalSize: 0,
      };
      const { os } = fakeOs({ list: empty });
      const a = fakeAsk(true);
      const t = createTransfer(term, os, a.ask, "v1");
      t.handle(receive(1));
      t.handle(req("f1", "/root/secret"));
      await settle();
      expect(a.asked.length).toBe(0);
      expect(calls).toStrictEqual([["refuse", "r1"]]);
    });
  });
}
