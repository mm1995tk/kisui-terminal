// ペインの中のコマンド（kisui pane …・kisui tab など）が Window に頼んだことの中身を、kisui serve の知らせから読む。
// 形が違えば undefined を返す（答えようがないので捨てる。答えを待つ serve は、時間切れで断る）。どこへ渡すかは pane_events.ts。
import type {
  DbProposeRequest,
  PaneOpenRequest,
  PaneOrigin,
  PaneRelayRequest,
  PaneRunRequest,
  TermId,
  WindowRunRequest,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { MicStart } from "../mic/mic_link.ts";

/** 知らせの中身を、項目を読める形にする。 */
const fields = (n: unknown): Record<string, unknown> =>
  typeof n === "object" && n !== null ? (n as Record<string, unknown>) : {};

/** 頼みの id だけの知らせ（調べ直す頼みと、取り下げ）。 */
export function parseId(n: unknown): string | undefined {
  const { id } = fields(n);
  return typeof id === "string" ? id : undefined;
}

/** pane.show：ペインのコマンドが、欄（ターミナルか、動画など）を出した。 */
export function parsePaneShow(
  n: unknown,
):
  | { workspaceId: WorkspaceId; termId: TermId }
  | { workspaceId: WorkspaceId; extraId: string }
  | undefined {
  const { workspaceId, termId, extraId } = fields(n);
  if (typeof workspaceId !== "string") return undefined;
  if (typeof termId === "string") return { workspaceId, termId };
  return typeof extraId === "string" ? { workspaceId, extraId } : undefined;
}

/** browser.open：`kisui open`。 */
export function parseBrowserOpen(
  n: unknown,
): { workspaceId: WorkspaceId; url: string } | undefined {
  const { workspaceId, url } = fields(n);
  return typeof workspaceId === "string" && typeof url === "string"
    ? { workspaceId, url }
    : undefined;
}

/** mic.start：`kisui arecord`（#717）。 */
export function parseMicStart(n: unknown): MicStart | undefined {
  const { id, pane, workspaceId, program } = fields(n);
  if (
    typeof id !== "string" ||
    typeof pane !== "string" ||
    typeof workspaceId !== "string"
  )
    return undefined;
  return {
    id,
    pane,
    workspaceId,
    program: typeof program === "string" ? program : "",
  };
}

/** db.propose の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parseDbPropose(n: unknown): DbProposeRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  if (
    typeof p.id !== "string" ||
    typeof p.connection !== "string" ||
    typeof p.sql !== "string" ||
    (p.variant !== undefined && typeof p.variant !== "string")
  )
    return undefined;
  return {
    id: p.id,
    connection: p.connection,
    sql: p.sql,
    ...(p.variant ? { variant: p.variant } : {}),
  };
}

/**
 * pane.open・pane.relay の ancestry（作るタブのペインに持たせる系譜）を読む。形の合う項目だけを残す。
 * 無い・1 つも残らなければ、何も付けない（そのタブは、どのペインからも届かない）。
 */
function ancestryOf(v: unknown): { ancestry?: PaneOrigin[] } {
  if (!Array.isArray(v)) return {};
  const list: PaneOrigin[] = [];
  for (const x of v) {
    if (typeof x !== "object" || x === null) continue;
    const { server, pane } = x as { server?: unknown; pane?: unknown };
    if (typeof pane !== "string" || pane === "") continue;
    list.push(
      typeof server === "string" && server !== "" ? { server, pane } : { pane },
    );
  }
  return list.length > 0 ? { ancestry: list } : {};
}

/** window.run の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parseWindowRun(n: unknown): WindowRunRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  if (
    typeof p.id !== "string" ||
    typeof p.command !== "string" ||
    typeof p.args !== "object" ||
    p.args === null ||
    Array.isArray(p.args)
  )
    return undefined;
  return {
    id: p.id,
    pane: typeof p.pane === "string" ? p.pane : "",
    tab: typeof p.tab === "string" ? p.tab : "",
    command: p.command,
    args: p.args as Record<string, unknown>,
  };
}

/** pane.open の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parsePaneOpen(n: unknown): PaneOpenRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  const strings = (v: unknown): v is string[] =>
    Array.isArray(v) && v.every((x) => typeof x === "string");
  if (
    typeof p.id !== "string" ||
    typeof p.workspace !== "string" ||
    typeof p.name !== "string" ||
    typeof p.dir !== "string" ||
    (p.new !== undefined && typeof p.new !== "boolean") ||
    (p.argv !== undefined && !strings(p.argv)) ||
    (p.env !== undefined && !strings(p.env))
  )
    return undefined;
  return {
    id: p.id,
    workspace: p.workspace,
    name: p.name,
    dir: p.dir,
    ...(p.new === true ? { new: true } : {}),
    ...(p.argv !== undefined ? { argv: p.argv as string[] } : {}),
    ...(p.env !== undefined ? { env: p.env as string[] } : {}),
    ...ancestryOf(p.ancestry),
  };
}

/**
 * PaneRunRequest の cmd 以外の項目と、その型の確かめ方。pane.relay の確かめと写しは、この表だけから行う
 * （serve の panecmd.Request に項目を足したら、ここと PaneRunRequest に足す）。
 */
const PANE_RUN_FIELDS: {
  [K in Exclude<keyof PaneRunRequest, "cmd">]-?: (v: unknown) => boolean;
} = {
  to: (v) => typeof v === "string",
  text: (v) => typeof v === "string",
  keys: (v) => Array.isArray(v) && v.every((x) => typeof x === "string"),
  lines: (v) => typeof v === "number",
  workspace: (v) => typeof v === "string",
  new: (v) => typeof v === "boolean",
  name: (v) => typeof v === "string",
  cwd: (v) => typeof v === "string",
  argv: (v) => Array.isArray(v) && v.every((x) => typeof x === "string"),
};

/** pane.relay の中身を確かめる。形が違えば undefined（答えようがないので捨てる。serve は時間切れで断る）。 */
export function parsePaneRelay(n: unknown): PaneRelayRequest | undefined {
  if (typeof n !== "object" || n === null) return undefined;
  const p = n as Record<string, unknown>;
  if (typeof p.id !== "string" || typeof p.machine !== "string")
    return undefined;
  const r = p.request;
  if (typeof r !== "object" || r === null) return undefined;
  const q = r as Record<string, unknown>;
  if (typeof q.cmd !== "string") return undefined;
  const request: Record<string, unknown> = { cmd: q.cmd };
  for (const [k, ok] of Object.entries(PANE_RUN_FIELDS)) {
    if (q[k] === undefined) continue;
    if (!ok(q[k])) return undefined;
    request[k] = q[k];
  }
  return {
    id: p.id,
    machine: p.machine,
    request: request as unknown as PaneRunRequest,
    ...(typeof p.pane === "string" && p.pane !== "" ? { pane: p.pane } : {}),
    ...ancestryOf(p.ancestry),
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  // ペインの中のコマンドの頼みの読み方（pane_requests.ts）のテスト

  describe("pane.relay の中身", () => {
    it("形が合えば、知っている項目だけを取り出す", () => {
      expect(
        parsePaneRelay({
          id: "r1",
          machine: "dev",
          request: { cmd: "send", to: "foo", text: "hi", other: 1 },
        }),
      ).toStrictEqual({
        id: "r1",
        machine: "dev",
        request: { cmd: "send", to: "foo", text: "hi" },
      });
      expect(
        parsePaneRelay({
          id: "r2",
          machine: "dev",
          request: {
            cmd: "open-tab",
            workspace: "w",
            new: true,
            name: "n",
            argv: ["/bin/sh"],
          },
        })?.request,
      ).toStrictEqual({
        cmd: "open-tab",
        workspace: "w",
        new: true,
        name: "n",
        argv: ["/bin/sh"],
      });
    });

    it("形が違えば undefined", () => {
      for (const n of [
        null,
        { machine: "dev", request: { cmd: "list" } },
        { id: "r", request: { cmd: "list" } },
        { id: "r", machine: "dev" },
        { id: "r", machine: "dev", request: { to: "x" } },
        { id: "r", machine: "dev", request: { cmd: "keys", keys: [1] } },
        { id: "r", machine: "dev", request: { cmd: "read", lines: "3" } },
      ])
        expect(parsePaneRelay(n), JSON.stringify(n)).toBeUndefined();
    });
  });

  describe("pane.relay・pane.open の、頼んだペインと系譜", () => {
    it("頼んだペインの id と、形の合う系譜だけを取り出す", () => {
      const got = parsePaneRelay({
        id: "r1",
        machine: "dev",
        pane: "t4",
        ancestry: [
          { server: "sid", pane: "t1" },
          { pane: "t4" },
          { server: 1, pane: "t5" },
          { server: "sid" },
          "x",
        ],
        request: { cmd: "open-tab", workspace: "w", name: "n" },
      });
      expect(got?.pane).toBe("t4");
      expect(got?.ancestry).toStrictEqual([
        { server: "sid", pane: "t1" },
        { pane: "t4" },
        { pane: "t5" },
      ]);
      const old = parsePaneRelay({
        id: "r2",
        machine: "dev",
        request: { cmd: "list" },
      });
      expect(old?.pane).toBeUndefined();
      expect(old?.ancestry).toBeUndefined();
    });
  });

  describe("window.run の中身", () => {
    it("形が合えば、知っている項目だけを取り出す。違えば undefined", () => {
      expect(
        parseWindowRun({
          id: "x1",
          pane: "t1",
          tab: "w1",
          command: "tab.rename",
          args: { tab: "a" },
          extra: 1,
        }),
      ).toStrictEqual({
        id: "x1",
        pane: "t1",
        tab: "w1",
        command: "tab.rename",
        args: { tab: "a" },
      });
      // pane と tab は、無ければ空
      expect(
        parseWindowRun({ id: "x1", command: "tab.list", args: {} }),
      ).toStrictEqual({
        id: "x1",
        pane: "",
        tab: "",
        command: "tab.list",
        args: {},
      });
      for (const bad of [
        null,
        { command: "tab.list", args: {} },
        { id: "x1", args: {} },
        { id: "x1", command: "tab.list" },
        { id: "x1", command: "tab.list", args: [] },
        { id: "x1", command: "tab.list", args: "a" },
      ])
        expect(parseWindowRun(bad)).toBeUndefined();
    });
  });

  describe("pane.open の中身", () => {
    const p = {
      id: "o1",
      workspace: "review",
      new: true,
      name: "reviewer",
      dir: "/src",
      argv: ["/bin/claude"],
    };
    it("形が合えばそのまま、違えば undefined", () => {
      expect(parsePaneOpen({ ...p, other: 1 })).toStrictEqual(p);
      for (const bad of [null, { ...p, argv: [1] }, { id: "o2" }])
        expect(parsePaneOpen(bad)).toBeUndefined();
    });
  });

  describe("db.propose の中身", () => {
    const p = {
      id: "d1",
      connection: "shop",
      variant: "prod",
      sql: "SELECT 1",
    };
    it("形が合えばそのまま（変種は無くてもよい）、違えば undefined", () => {
      expect(parseDbPropose(p)).toStrictEqual(p);
      const { variant: _, ...plain } = p;
      expect(parseDbPropose(plain)).toStrictEqual(plain);
      for (const bad of [
        null,
        { id: "d3", connection: "shop" },
        { ...p, variant: 1 },
      ])
        expect(parseDbPropose(bad)).toBeUndefined();
    });
  });
}
