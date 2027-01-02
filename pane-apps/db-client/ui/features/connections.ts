// DB の接続の一覧：Window がつないでいる全部のマシンの接続を、1 つの一覧にまとめる。画面にも Solid にも Tauri にも依存しない。
// タブそのもの（どのワークスペースの、どのマシンの、どの接続か・並び）は features/workspaces/model.ts の DbRef が持つ。
import { T } from "../i18n/index.ts";
import type { DbConnection } from "#desktop/infrastructure/rpc/protocol.ts";

/** 接続を選ぶ一覧の 1 行：どのマシンの、どの接続か。 */
export interface DbChoice {
  /** 接続を書いたマシン（ssh の行き先か `@local`） */
  target: string;
  /** マシンの名前（画面に出す） */
  machine: string;
  /** マシンの色 */
  color: string;
  connection: DbConnection;
}

/** 1 台のマシンから集めたもの。connections は db.connections の答え、error は聞けなかった理由。 */
export interface MachineConnections {
  target: string;
  machine: string;
  color: string;
  connections?: readonly DbConnection[];
  /** db.connections の problems（設定の間違い。間違いのある接続は connections に入らない） */
  problems?: readonly string[];
  error?: string;
}

/** まとめた一覧と、一覧の下に出す知らせ（どのマシンの、何か）。 */
export interface CollectedConnections {
  choices: DbChoice[];
  notes: string[];
}

/** マシンごとに集めたものを、1 つの一覧にまとめる（マシンの並びの順、その中は設定に書いた順）。 */
export function collectConnections(
  machines: readonly MachineConnections[],
): CollectedConnections {
  const choices: DbChoice[] = [];
  const notes: string[] = [];
  for (const m of machines) {
    for (const c of m.connections ?? [])
      choices.push({
        target: m.target,
        machine: m.machine,
        color: m.color,
        connection: c,
      });
    for (const p of m.problems ?? [])
      notes.push(T("db.picker.problem", { machine: m.machine, problem: p }));
    if (m.error !== undefined)
      notes.push(T("db.picker.failed", { machine: m.machine, error: m.error }));
  }
  return { choices, notes };
}

/** kisui serve の接続の一覧 list から、タブの接続 ref（名前と環境の変種）のものを探す（無ければ undefined）。 */
export function connectionOf(
  list: readonly DbConnection[],
  ref: { connection: string; variant?: string },
): DbConnection | undefined {
  return list.find(
    (c) =>
      c.name === ref.connection && (c.variant ?? "") === (ref.variant ?? ""),
  );
}

/** 接続の行き先の短い説明（`postgres · app@db.example:5432/shop`。Unix ソケットはそのパス）。 */
export function connectionDetail(c: DbConnection): string {
  const where = c.host.startsWith("/") ? c.host : `${c.host}:${c.port}`;
  const db = c.database ? `/${c.database}` : "";
  const user = c.user ? `${c.user}@` : "";
  return `${c.kind} · ${user}${where}${db}`;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dbConnection } = await import("../tests/support/connection.ts");

  const conn = (name: string, over: Partial<DbConnection> = {}) =>
    dbConnection({ name, ...over });

  describe("collectConnections（接続の一覧をまとめる）", () => {
    it("マシンの順、その中は設定の順。どのマシンのものかを付ける。設定の間違いと聞けなかったマシンは知らせにする", () => {
      const r = collectConnections([
        {
          target: "@local",
          machine: "Local",
          color: "#1",
          connections: [conn("dev"), conn("test")],
          problems: ["db.connections[2]: unknown key password"],
        },
        { target: "host-b", machine: "B", color: "#2", error: "closed" },
        {
          target: "host-c",
          machine: "C",
          color: "#3",
          connections: [conn("prod")],
        },
      ]);
      expect(
        r.choices.map((c) => [c.target, c.machine, c.connection.name]),
      ).toStrictEqual([
        ["@local", "Local", "dev"],
        ["@local", "Local", "test"],
        ["host-c", "C", "prod"],
      ]);
      expect(r.notes).toStrictEqual([
        "Local: db.connections[2]: unknown key password",
        "B: could not get the connections (closed)",
      ]);
    });
  });

  describe("connectionOf", () => {
    it("名前と変種が両方合うものを探す。変種が無ければ変種の無い接続", () => {
      const list = [
        conn("shop"),
        conn("shop", { variant: "prod" }),
        conn("log"),
      ];
      const find = (connection: string, variant?: string) =>
        connectionOf(list, { connection, variant });
      expect(find("shop")).toBe(list[0]);
      expect(find("shop", "prod")).toBe(list[1]);
      expect(find("x")).toBeUndefined();
      expect(find("log", "dev")).toBeUndefined();
    });
  });

  describe("connectionDetail（接続の行き先の説明）", () => {
    it.each([
      [{}, "postgres · app@db.example:5432/shop"],
      // Unix ソケットはパス。DB 名・ユーザーが無ければ省く
      [
        { kind: "mysql", host: "/run/mysqld", user: "", database: "" },
        "mysql · /run/mysqld",
      ],
    ] as const)("%j は %s", (over, want) => {
      expect(connectionDetail(conn("x", over))).toBe(want);
    });
  });
}
