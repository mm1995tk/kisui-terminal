// DB の権限を、時間を決めて一時的に強める（#383）の、画面にも Solid にも Tauri にも依存しない部分。
// 強めてよいか・いつまでかを決めて覚えるのは kisui serve（pane-apps/db-client/backend/elevate.go）。Window は、強める・戻すを頼み、
// 強めていることと残りの時間を出すだけ。時間の書き方（"30m"・"1h30m"）を読むのも kisui serve で、Window は打たれた字をそのまま送る。
import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  DbConnection,
  DbElevateDeniedData,
  DbRun,
} from "#desktop/infrastructure/rpc/protocol.ts";

/** 誰の権限か：人（Window）か、コーディングエージェント（kisui db のコマンド）。 */
export type DbActor = "human" | "agent";

/** 権限を持つ相手の全部（Dialog に並べる順：人・エージェント）。 */
export const ACTORS: readonly DbActor[] = ["human", "agent"];

/** 強める Dialog の 1 行：強められる権限 1 つ。 */
export interface ElevateRow {
  actor: DbActor;
  /** 元の権限の名前（強めている間も、元の名前） */
  from: string;
  /** 強めた間に使う権限の名前と、その間の実行の段階 */
  to: string;
  run: DbRun;
  /** 一度に強められる時間の上限（秒） */
  maxSeconds: number;
  /** 今強めていれば、答えたときの残りの時間（秒） */
  remainingSeconds?: number;
}

/** 接続 c の、強められる権限（人・エージェントの順。強められないものは入らない）。 */
export function elevateRows(c: DbConnection): ElevateRow[] {
  const rows: ElevateRow[] = [];
  for (const actor of ACTORS) {
    const a = c[actor];
    if (!a?.elevate) continue;
    rows.push({
      actor,
      from: a.elevated?.from ?? a.permission,
      to: a.elevate.to,
      run: a.elevate.run,
      maxSeconds: a.elevate.maxSeconds,
      ...(a.elevated ? { remainingSeconds: a.elevated.remainingSeconds } : {}),
    });
  }
  return rows;
}

/** 今強めている権限 1 つ（Window が覚える形）。 */
export interface Elevation {
  actor: DbActor;
  /** 強めた間に使っている権限の名前 */
  permission: string;
  /** 元に戻る時刻（Window の時計のミリ秒。答えを受けた時刻に、残りの時間を足したもの） */
  deadline: number;
}

/** 接続 c の、今強めている権限。now は答えを受けた時刻（Window の時計のミリ秒）。 */
export function elevationsOf(c: DbConnection, now: number): Elevation[] {
  const out: Elevation[] = [];
  for (const actor of ACTORS) {
    const a = c[actor];
    if (!a?.elevated) continue;
    out.push({
      actor,
      permission: a.permission,
      deadline: now + a.elevated.remainingSeconds * 1000,
    });
  }
  return out;
}

/** 時刻 now に、deadline までの残りの秒（切り上げ。過ぎていれば 0）。 */
export function remainingSeconds(deadline: number, now: number): number {
  return Math.max(0, Math.ceil((deadline - now) / 1000));
}

/**
 * 秒 seconds を、kisui serve が読む時間の書き方にする（"30m"・"1h30m"・"1m30s"。0 の単位は書かない）。
 * 強める Dialog の入力欄に、上限の時間を初めから入れておくのに使う。
 */
export function durationText(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds));
  const parts = [
    [Math.floor(s / 3600), "h"],
    [Math.floor((s % 3600) / 60), "m"],
    [s % 60, "s"],
  ] as const;
  const text = parts
    .filter(([n]) => n > 0)
    .map(([n, unit]) => `${n}${unit}`)
    .join("");
  return text === "" ? "0s" : text;
}

/** 残りの時間の字：1 分より短ければ秒（"45s"）、長ければ分に切り上げる（"12m"・"1h5m"）。 */
export function remainingText(seconds: number): string {
  const s = Math.max(0, Math.ceil(seconds));
  if (s < 60) return `${s}s`;
  return durationText(Math.ceil(s / 60) * 60);
}

/** 誰の権限かの字（「自分」「コーディングエージェント」）。 */
export function actorText(actor: DbActor): string {
  return T(actor === "human" ? "db.elevate.human" : "db.elevate.agent");
}

/** DB のタブの見出しに出す、強めていることと残りの時間の字（強めているものごとに 1 つ）。 */
export function elevationTexts(
  list: readonly Elevation[],
  now: number,
): string[] {
  return list.map((e) =>
    T("db.elevate.badge", {
      who: actorText(e.actor),
      permission: e.permission,
      time: remainingText(remainingSeconds(e.deadline, now)),
    }),
  );
}

/** db.elevate・db.elevateEnd が投げたものを、Dialog に出す文にする。 */
export function elevateFailure(e: unknown): string {
  if (e instanceof RpcError) {
    if (e.code === ErrorCode.Denied) {
      const d = (e.data ?? {}) as Partial<DbElevateDeniedData>;
      if (d.reason === "over_max" && typeof d.maxSeconds === "number")
        return T("db.elevate.err.overMax", {
          max: durationText(d.maxSeconds),
        });
      if (d.reason === "not_elevatable")
        return T("db.elevate.err.notElevatable");
    }
    if (e.code === ErrorCode.InvalidParams) return T("db.elevate.err.time");
    if (e.code === ErrorCode.NotFound) return T("db.err.noConnection");
    return e.reason;
  }
  return e instanceof Error ? e.message : String(e);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dbConnection } = await import("../tests/support/connection.ts");

  const elevate = { to: "free", run: "free", maxSeconds: 1800 } as const;
  const conn = dbConnection({
    human: { permission: "reader", run: "read", elevate },
  });
  /** 人の権限を free に強めている接続（残り 100 秒）。 */
  const elevated = dbConnection({
    human: {
      permission: "free",
      run: "free",
      elevate,
      elevated: {
        from: "reader",
        until: "2026-01-02T03:04:05Z",
        remainingSeconds: 100,
      },
    },
  });

  describe("時間の字", () => {
    it.each([
      [1800, "30m"],
      [3600, "1h"],
      [5400, "1h30m"],
      [90, "1m30s"],
      [3605, "1h5s"],
      [0, "0s"],
    ])(
      "durationText は kisui serve が読む書き方（0 の単位は書かない）：%d は %s",
      (seconds, want) => {
        expect(durationText(seconds)).toBe(want);
      },
    );

    it.each([
      [45, "45s"],
      [60, "1m"],
      [61, "2m"],
      [725, "13m"],
      [3601, "1h1m"],
      [-5, "0s"],
    ])(
      "remainingText は 1 分より短ければ秒、長ければ分に切り上げる：%d は %s",
      (seconds, want) => {
        expect(remainingText(seconds)).toBe(want);
      },
    );

    it("remainingSeconds は切り上げ、過ぎていれば 0", () => {
      expect(remainingSeconds(10_000, 9_001)).toBe(1);
      expect(remainingSeconds(10_000, 4_000)).toBe(6);
      expect(remainingSeconds(10_000, 10_000)).toBe(0);
      expect(remainingSeconds(10_000, 12_000)).toBe(0);
    });
  });

  describe("強められる権限と、強めている権限", () => {
    const humanRow = { actor: "human", from: "reader", ...elevate };

    it("elevateRows は、強められるものだけを人・エージェントの順に", () => {
      const agent = {
        permission: "off",
        run: "none",
        propose: true,
        user: "app",
      } as const;
      expect(elevateRows({ ...conn, agent })).toStrictEqual([humanRow]);
      expect(
        elevateRows({
          ...conn,
          agent: {
            ...agent,
            elevate: { to: "reader", run: "read", maxSeconds: 600 },
          },
        }).map((r) => r.actor),
      ).toStrictEqual(["human", "agent"]);
      // 権限を知らない古い kisui serve の接続（human・agent が無い）
      expect(elevateRows(dbConnection())).toStrictEqual([]);
    });

    it("強めている間の行は、元の権限の名前と残りの時間を持つ", () => {
      expect(elevateRows(elevated)).toStrictEqual([
        { ...humanRow, remainingSeconds: 100 },
      ]);
    });

    it("elevationsOf は、残りの時間を Window の時計の時刻にし、elevationTexts は、誰の権限を・何に・残りどれだけかを書く", () => {
      expect(elevationsOf(conn, 1000)).toStrictEqual([]);
      const list = elevationsOf(elevated, 1000);
      expect(list).toStrictEqual([
        { actor: "human", permission: "free", deadline: 101_000 },
      ]);
      expect(elevationTexts(list, 41_000)).toStrictEqual([
        T("db.elevate.badge", {
          who: T("db.elevate.human"),
          permission: "free",
          time: "1m",
        }),
      ]);
    });
  });

  describe("elevateFailure（db.elevate の断りの文）", () => {
    it("上限を超えた・強められない・時間の書き方・接続が無いは画面の文。ほかは、相手の文のまま", () => {
      const text = (code: number, data?: unknown) =>
        elevateFailure(new RpcError({ code, message: "raw", data }));
      expect(
        text(ErrorCode.Denied, { reason: "over_max", maxSeconds: 1800 }),
      ).toBe(T("db.elevate.err.overMax", { max: "30m" }));
      expect(text(ErrorCode.Denied, { reason: "not_elevatable" })).toBe(
        T("db.elevate.err.notElevatable"),
      );
      expect(text(ErrorCode.InvalidParams)).toBe(T("db.elevate.err.time"));
      expect(text(ErrorCode.NotFound)).toBe(T("db.err.noConnection"));
      expect(text(ErrorCode.Denied)).toBe("raw");
      expect(elevateFailure(new Error("boom"))).toBe("boom");
    });
  });
}
