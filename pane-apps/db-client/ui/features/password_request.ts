// パスワードの要る DB の要求：password_required で断られたら、覚えているものを渡し直すか、利用者に聞いて、送り直す。
// 画面にも Solid にも Tauri にも依存しない。
import type { DbPasswordRequiredData } from "#desktop/infrastructure/rpc/protocol.ts";
import {
  failedAfterLogin,
  PasswordCancelled,
  queryFailure,
} from "./failure.ts";
import type { PasswordKeeper } from "./passwords.ts";

/**
 * send（password を付けて要求を送る。undefined なら付けない）を呼ぶ。kisui serve が password_required を返したら、
 * ask でパスワードを聞いて、それを付けて送り直す（DB が断った rejected なら、また聞く）。ask の第 2 引数は、キーチェーンか
 * ファイルで見つけたパスワードが断られたときの、その場所。ask が null（やめた）なら
 * PasswordCancelled を投げる。ほかの断りは、そのまま投げる。
 *
 * keeper（passwords.ts）は、Window が覚えているパスワードの扱い。渡さなければ、聞いたパスワードはこの中の変数にだけ持つ。渡すと：
 * - 聞いたパスワードでログインが通ったら、覚える（ログインのあとで DB が文を断ったときも。ログインは通っている）。
 * - パスワードを付けない要求が、kisui serve が Window で打ったパスワードを持っていないために断られたら（どこにも無い missing・
 *   キーチェーンかファイルのものを使って断られた rejected）、覚えているものを kisui serve に渡し直し（db.remember）、
 *   聞かずに送り直す。これは 1 度だけ。渡せなければ（覚えていない・行き先が変わった）、聞く。
 * - 覚えていたものを DB が断ったら（passwordSource の無い rejected）、覚えたものを捨てて、聞く。
 */
export async function withPassword<R>(
  send: (password: string | undefined) => Promise<R>,
  ask: (
    reason: DbPasswordRequiredData["reason"],
    passwordSource?: DbPasswordRequiredData["passwordSource"],
  ) => Promise<string | null>,
  keeper?: PasswordKeeper,
): Promise<R> {
  let password: string | undefined;
  let handedBack = false;
  for (;;) {
    let worked: (() => void) | undefined;
    try {
      if (password !== undefined) worked = await keeper?.typed(password);
      const result = await send(password);
      worked?.();
      return result;
    } catch (e) {
      const f = queryFailure(e);
      if (f.kind !== "password") {
        // DB が文を断ったのは、ログインが通ったあと：kisui serve は付けたパスワードを覚えたので、Window も覚える
        if (failedAfterLogin(e)) worked?.();
        throw e;
      }
      if (keeper && password === undefined) {
        if (f.reason === "rejected" && f.passwordSource === undefined) {
          keeper.forget();
        } else if (!handedBack) {
          handedBack = true;
          if (await keeper.handBack()) continue;
        }
      }
      const p = await ask(f.reason, f.passwordSource);
      if (p === null) throw new PasswordCancelled();
      password = p;
    }
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { ErrorCode, RpcError } =
    await import("#desktop/infrastructure/rpc/message.ts");

  // Window が覚えているパスワード（keeper）を使う流れは、pane-apps/db-client/ui/tests/password_reuse.ts。

  const need = (data: Partial<DbPasswordRequiredData>) =>
    new RpcError({
      code: ErrorCode.PasswordRequired,
      message: "password required",
      data,
    });

  /** パスワード undefined・"wrong"… に answer で答える要求を送る。sent は送ったもの、asked は聞いたこと。 */
  async function run(
    answer: (password: string | undefined) => string,
    typed: (string | null)[] = [],
  ) {
    const sent: (string | undefined)[] = [];
    const asked: unknown[] = [];
    const result = await withPassword(
      async (p) => {
        sent.push(p);
        return answer(p);
      },
      async (...why) => {
        asked.push(why);
        return typed.shift() ?? null;
      },
    ).catch((e: unknown) => e);
    return { result, sent, asked };
  }

  describe("withPassword（password_required なら聞いて送り直す）", () => {
    it("要らなければ、パスワードを付けずに 1 回送るだけ", async () => {
      expect(await run(() => "rows")).toStrictEqual({
        result: "rows",
        sent: [undefined],
        asked: [],
      });
    });

    it("missing なら聞いて、それを付けて送り直す。rejected ならまた聞く", async () => {
      const answer = (p: string | undefined) => {
        if (p === undefined) throw need({ reason: "missing" });
        if (p === "wrong") throw need({ reason: "rejected" });
        return "rows";
      };
      expect(await run(answer, ["wrong", "right"])).toStrictEqual({
        result: "rows",
        sent: [undefined, "wrong", "right"],
        asked: [
          ["missing", undefined],
          ["rejected", undefined],
        ],
      });
    });

    it("見つけたパスワードが断られたら、その場所を ask に渡す", async () => {
      const r = await run(
        (p) => {
          if (p !== undefined) return "rows";
          throw need({ reason: "rejected", passwordSource: "keychain" });
        },
        ["typed"],
      );
      expect(r.asked).toStrictEqual([["rejected", "keychain"]]);
    });

    it("聞く Dialog をやめたら PasswordCancelled を投げ、送り直さない", async () => {
      const r = await run(() => {
        throw need({ reason: "missing" });
      }, [null]);
      expect(r.result).toBeInstanceOf(PasswordCancelled);
      expect(r.sent).toStrictEqual([undefined]);
    });

    it("ほかの断りは、聞かずにそのまま投げる", async () => {
      const err = new RpcError({ code: ErrorCode.DbError, message: "syntax" });
      const r = await run(() => {
        throw err;
      });
      expect(r.result).toBe(err);
      expect(r.asked).toStrictEqual([]);
    });
  });
}
