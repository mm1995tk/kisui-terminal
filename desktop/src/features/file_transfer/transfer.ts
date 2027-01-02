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

import type { ReadItem, TransferInfo } from "./transfer_prompt.ts";
import { deflater, inflater, type Pipe } from "./zlib.ts";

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

/** 許可の Dialog を出して答えを待つ関数（transfer_prompt.ts の askTransfer）。cancel で取り下げる。 */
export type AskTransfer = (info: TransferInfo) => {
  allowed: Promise<boolean>;
  cancel: () => void;
};

/** 欄ごとに同時に持つセッションの数の上限。 */
const MAX_SESSIONS = 4;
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
function toError(e: unknown): {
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

/**
 * 並べた一覧を、許可の画面に見せる形にする。項目は省かない：許すと、ここに並んだファイルが全部読まれるので、
 * ユーザーが見ていないファイルを残さない（数の上限は Rust 側が一覧を作るときに掛ける。transfer.rs の MAX_FILES）。
 */
function readInfo(list: Listing): TransferInfo {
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
  const { describe, expect, it, vi } = import.meta.vitest;
  const { deflateSync, inflateSync } = await import("node:zlib");

  const enc = (s: string) => new TextEncoder().encode(s);
  const dec = (b: Uint8Array) => new TextDecoder().decode(b);

  /** 一覧の項目（普通のファイルは 5 バイト）。id は e1 から */
  const entry = (
    n: number,
    name: string,
    fileType: ReadItem["kind"] = "regular",
  ): ListEntry => ({
    requestId: `f${n}`,
    entryId: `e${n}`,
    name,
    fileType,
    mtime: "1700000000000000000",
    permissions: 0o644,
    size: fileType === "regular" ? 5 : null,
    parent: null,
    data: null,
  });
  const listing = (
    entries: ListEntry[],
    errors: Listing["errors"] = [],
  ): Listing => ({ entries, errors, home: "/home/u", totalSize: 5 });
  const ONE = listing([entry(1, "/home/u/a.txt")]);

  /**
   * 欄 1 つ。answer は人の答え（無ければ待ったまま）、list は Rust 側が並べる一覧、files は手元のファイルの中身（entryId ごと）。
   * calls は端末への答え、log は Rust 側への頼み（書いた・読んだもの）、asked は人に聞いたこと
   */
  function setup(
    answer?: boolean,
    list: Listing = listing([]),
    files: Record<string, string> = {},
  ) {
    const calls: unknown[][] = [];
    const log: string[] = [];
    const asked: TransferInfo[] = [];
    const written: Record<string, number[]> = {};
    const sent: Uint8Array[] = [];
    let cancelled = 0;
    const t = createTransfer(
      {
        replyFileTransferOk: (...a) => void calls.push(["ok", ...a]),
        replyFileTransferStarted: (...a) => void calls.push(["started", ...a]),
        replyFileTransferProgress: (...a) =>
          void calls.push(["progress", ...a]),
        replyFileTransferError: (id, code, o) =>
          void calls.push(["error", id, code, o?.fileId]),
        refuseFileTransfer: (...a) => void calls.push(["refuse", ...a]),
        replyFileTransferCanceled: (...a) =>
          void calls.push(["canceled", ...a]),
        replyFileTransferListing: (id, e) =>
          void calls.push(["listing", id, e.entryId, e.name]),
        replyFileTransferData: (id, f, d, end) => {
          sent.push(d);
          calls.push(["data", id, f, dec(d), end ?? false]);
        },
      },
      {
        dest: async () => "/home/u/Downloads",
        writeBegin: async (k) => (log.push(`begin ${k}`), "/home/u/Downloads"),
        writeOpen: async (_, o) => {
          if (o.name === "exists")
            throw Object.assign(new Error("exists"), { code: "EEXIST" });
          log.push(`open ${o.name} ${o.directory ? "dir" : "file"} ${o.limit}`);
          return o.name;
        },
        writeChunk: async (_, f, b) => (written[f] ??= []).push(...b),
        writeEnd: async (_, f) => written[f]?.length ?? 0,
        writeClose: async (_, keep) => void log.push(`close keep=${keep}`),
        readList: async () => list,
        readApprove: async () => void log.push("approve"),
        readOpen: async (_, id) => log.push(`open ${id}`),
        readNext: async (_, id) => {
          const rest = enc(files[id] ?? "");
          delete files[id];
          return rest;
        },
        readClose: async () => void log.push("close"),
      },
      (info) => {
        asked.push(info);
        let resolve!: (ok: boolean) => void;
        const allowed = new Promise<boolean>((r) => (resolve = r));
        if (answer !== undefined) resolve(answer);
        const cancel = () => {
          cancelled++;
          resolve(false);
        };
        return { allowed, cancel };
      },
      "v1",
    );
    /** Rust 側が、n 個のセッションを片付けるまで待つ（頼みは受けた順に処理するので、ここまでに全部済んでいる） */
    const closed = (n = 1) =>
      vi.waitFor(
        () => expect(log.filter((l) => l.startsWith("close")).length).toBe(n),
        { interval: 1 },
      );
    /** events を受けて、終わりまで処理する */
    const play = async (...events: FileTransferEvent[]) => {
      for (const e of events) t.handle(e);
      const ids = new Set(events.map((e) => e.id));
      for (const id of ids) t.handle({ type: "finish", id });
      await closed(ids.size);
    };
    const asking = () =>
      vi.waitFor(() => expect(asked.length).toBe(1), { interval: 1 });
    return {
      t,
      calls,
      log,
      asked,
      sent,
      text: (f: string) => dec(Uint8Array.from(written[f] ?? [])),
      cancelled: () => cancelled,
      play,
      closed,
      asking,
    };
  }

  const send = (
    id = "s1",
    bypass: string | null = null,
  ): FileTransferEvent => ({
    type: "send",
    id,
    bypass,
    quiet: 0,
    paths: null,
  });
  type FileEvent = Extract<FileTransferEvent, { type: "file" }>;
  const file = (over: Partial<FileEvent>): FileEvent => ({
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
  const data = (data: Uint8Array, end: boolean): FileTransferEvent => ({
    type: "data",
    id: "s1",
    fileId: "f1",
    data,
    end,
  });

  describe("書く（プログラム → 手元）", () => {
    it("聞いて許されたら書き、書き終えたら OK を返す", async () => {
      const s = setup(true);
      await s.play(
        send(),
        file({ size: 5 }),
        data(enc("hel"), false),
        data(enc("lo"), true),
      );
      expect(s.asked).toStrictEqual([
        { direction: "write", destination: "/home/u/Downloads" },
      ]);
      expect(s.calls).toStrictEqual([
        ["ok", "s1"],
        ["started", "s1", "f1", false],
        ["progress", "s1", "f1", 3],
        ["ok", "s1", { fileId: "f1", size: 5 }],
      ]);
      expect(s.text("f1")).toBe("hello");
      expect(s.log).toStrictEqual([
        "begin v1:s1",
        "open a.txt file 5",
        "close keep=true",
      ]);
    });

    it("断られたら、何も書かずに断りで答え、あとの命令は捨てる。確認の省略（bypass）を頼まれても聞く", async () => {
      const s = setup(false);
      await s.play(send("s1", "sha256:abc"), file({}), data(enc("x"), true));
      expect(s.asked.length).toBe(1);
      expect(s.calls).toStrictEqual([["refuse", "s1"]]);
      expect(s.log).toStrictEqual(["close keep=false"]);
    });

    it("zlib のデータは展開して書く", async () => {
      const body = "compressed text ".repeat(100);
      const z = deflateSync(enc(body));
      const s = setup(true);
      await s.play(
        send(),
        file({ compression: "zlib", size: body.length }),
        data(z.subarray(0, 10), false),
        data(z.subarray(10), true),
      );
      expect(s.text("f1")).toBe(body);
      expect(s.calls.at(-1)).toStrictEqual([
        "ok",
        "s1",
        { fileId: "f1", size: body.length },
      ]);
    });

    it("リンクは作らず、ディレクトリは作り、書けなかったファイルは理由の記号名を返してデータを捨てる", async () => {
      const s = setup(true);
      await s.play(
        send(),
        file({ fileType: "symlink", fileId: "l1" }),
        file({ fileType: "link", fileId: "l2" }),
        file({ fileType: "directory", name: "d", fileId: "d1" }),
        file({ name: "exists" }),
        data(enc("x"), true),
      );
      expect(s.calls.slice(1)).toStrictEqual([
        ["error", "s1", "EPERM", "l1"],
        ["error", "s1", "EPERM", "l2"],
        ["ok", "s1", { fileId: "d1" }],
        ["error", "s1", "EEXIST", "f1"],
      ]);
      expect(s.log).toStrictEqual([
        "begin v1:s1",
        "open d dir 2147483648",
        "close keep=true",
      ]);
      expect(s.text("f1")).toBe("");
    });

    it("聞いている最中の取り消しは、Dialog を取り下げて CANCELED で答える", async () => {
      const s = setup();
      s.t.handle(send());
      await s.asking();
      s.t.handle({ type: "cancel", id: "s1" });
      await s.closed();
      expect(s.cancelled()).toBe(1);
      expect(s.calls).toStrictEqual([["canceled", "s1"]]);
      expect(s.log).toStrictEqual(["close keep=false"]);
    });

    it("欄を閉じると、聞いているものを断り、書き終えたファイルは残して途中のものだけ消す", async () => {
      const s = setup();
      s.t.handle(send());
      await s.asking();
      s.t.dispose();
      expect(s.cancelled()).toBe(1);
      expect(s.log).toStrictEqual(["close keep=true"]);
    });

    it("同時に持てるセッションの上限を超える始まりは断る", async () => {
      const s = setup();
      for (let i = 0; i <= MAX_SESSIONS; i++) s.t.handle(send(`s${i}`));
      expect(s.calls).toStrictEqual([["refuse", `s${MAX_SESSIONS}`]]);
    });
  });

  describe("読む（手元 → プログラム）", () => {
    const receive = (paths: number | null, id = "r1"): FileTransferEvent => ({
      type: "receive",
      id,
      bypass: null,
      quiet: 0,
      paths,
    });
    const req = (fileId: string, name: string, over: Partial<FileEvent> = {}) =>
      file({ id: "r1", fileId, name, ...over });

    it("頼みのパスがそろってから、一覧を見せて聞き、許されたら並べて返し、そのあとの頼みで中身を送る", async () => {
      const list = listing(ONE.entries, [
        { requestId: "f2", code: "ENOENT", message: "missing" },
      ]);
      const s = setup(true, list, { e1: "hello" });
      await s.play(
        receive(2),
        req("f1", "~/a.txt"),
        req("f2", "~/nope"),
        req("e1", "/home/u/a.txt"),
      );
      expect(s.asked).toStrictEqual([
        {
          direction: "read",
          items: [{ path: "/home/u/a.txt", kind: "regular", size: 5 }],
          files: 1,
          totalSize: 5,
        },
      ]);
      expect(s.calls).toStrictEqual([
        ["error", "r1", "ENOENT", "f2"],
        ["listing", "r1", "e1", "/home/u/a.txt"],
        ["ok", "r1", { name: "/home/u" }],
        ["data", "r1", "e1", "hello", false],
        ["data", "r1", "e1", "", true],
      ]);
      expect(s.log).toStrictEqual(["approve", "open e1", "close"]);
    });

    it("パスがそろうまでは聞かない", async () => {
      const s = setup(true, ONE);
      await s.play(receive(2), req("f1", "~/a.txt"));
      expect(s.asked).toStrictEqual([]);
    });

    it("断られたら、一覧を返さず断りで答える（読まない）", async () => {
      const s = setup(false, ONE);
      await s.play(receive(1), req("f1", "~/a.txt"), req("e1", "x"));
      expect(s.calls).toStrictEqual([["refuse", "r1"]]);
      expect(s.log).toStrictEqual(["close"]);
    });

    it("許した一覧に無いファイルは読まない。rsync の頼みも断る", async () => {
      const s = setup(true, ONE);
      await s.play(
        receive(1),
        req("f1", "~/a.txt"),
        req("e9", "/home/u/.ssh/id_ed25519"),
        req("e1", "x", { transmission: "rsync" }),
      );
      expect(s.calls.slice(-2)).toStrictEqual([
        ["error", "r1", "EPERM", "e9"],
        ["error", "r1", "EINVAL", "e1"],
      ]);
      expect(s.log).toStrictEqual(["approve", "close"]);
    });

    it("zlib を頼まれたら圧縮して送る", async () => {
      const s = setup(true, ONE, { e1: "hello hello hello" });
      await s.play(
        receive(1),
        req("f1", "~/a.txt"),
        req("e1", "x", { compression: "zlib" }),
      );
      expect(inflateSync(Buffer.concat(s.sent)).toString()).toBe(
        "hello hello hello",
      );
    });

    it("パスの数が分からない・多すぎる頼みは、聞かずに断る", async () => {
      const s = setup(true);
      await s.play(receive(null), receive(1000, "r2"));
      expect(s.calls).toStrictEqual([
        ["refuse", "r1"],
        ["refuse", "r2"],
      ]);
      expect(s.asked).toStrictEqual([]);
    });

    it("見つからない・読めないだけの頼みは、聞かず、理由も返さず、断りだけで答える", async () => {
      const s = setup(
        true,
        listing(
          [],
          [{ requestId: "f1", code: "EACCES", message: "(os error 13)" }],
        ),
      );
      await s.play(receive(1), req("f1", "/root/secret"));
      expect(s.asked).toStrictEqual([]);
      expect(s.calls).toStrictEqual([["refuse", "r1"]]);
    });

    it("許すと読めるものは、数が多くても、ディレクトリの中やリンクも、1 つずつ全部見せてから聞く（「ほか N 件」にまとめない）", async () => {
      const entries = [
        entry(1, "/home/u/d", "directory"),
        entry(2, "/home/u/d/link", "symlink"),
        ...Array.from({ length: 30 }, (_, i) =>
          entry(i + 3, `/home/u/d/f${i}.txt`),
        ),
      ];
      const s = setup(true, listing(entries));
      await s.play(receive(1), req("f1", "~/d"));
      expect(s.asked).toStrictEqual([
        {
          direction: "read",
          items: entries.map((e) => ({
            path: e.name,
            kind: e.fileType,
            size: e.size ?? undefined,
          })),
          files: 30,
          totalSize: 5,
        },
      ]);
      // 相手に返す一覧（許すと読めるもの）は、見せたものと同じ
      expect(
        s.calls.filter((c) => c[0] === "listing").map((c) => c[3]),
      ).toStrictEqual(entries.map((e) => e.name));
    });
  });
}
