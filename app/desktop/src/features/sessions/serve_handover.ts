// 動いている kisui serve を、Window と同じ版の kisui に切り替えさせる頼み（server.handover。#8）：頼むかの決まりと、返事の受け取り方。
// 頼んだあとのつなぎ直しは session.ts。
import type { Client } from "../../infrastructure/rpc/client.ts";
import { RpcError } from "../../infrastructure/rpc/message.ts";
import {
  hasCapability,
  type AttachInfo,
} from "../../infrastructure/rpc/protocol.ts";
import type { Connection } from "./connect.ts";

/**
 * 動いている kisui serve を、新しい版に切り替えさせるか。kisui attach は GUI と同じ版の kisui（ローカルは
 * 同梱のもの、リモートは GUI の版のキャッシュ）なので、attach が名乗った版（attach.info）と serve の版
 * （hello の shj）を比べる。同じ形（version・commit）どうしなので、同じリリースの GUI と kisui は「同じ」に、
 * nightly どうし（version は X.Y.Z だけ）は commit で見分けられる。serve が server.handover を持たない
 * （#7 より前）か、attach が名乗らなかったときは切り替えない。
 */
export function needsHandover(
  conn: Pick<Connection, "hello" | "attach">,
): boolean {
  const a = conn.attach;
  if (!a || !hasCapability(conn.hello, "server.handover")) return false;
  const s = conn.hello.shj;
  return a.version !== s.version || a.commit !== s.commit;
}

/**
 * server.handover を頼む。切り替わったら undefined、kisui serve が断ったら（古い serve は動き続ける）その理由。
 * 返事の前に接続が切れた・timeoutMs の間に返事が無いときは、切り替わったかは分からないので投げる。
 */
export async function requestHandover(
  client: Pick<Client, "request">,
  { executable, env }: AttachInfo,
  timeoutMs: number,
): Promise<string | undefined> {
  let to: ReturnType<typeof setTimeout> | undefined;
  const timeout = new Promise<never>((_, rej) => {
    to = setTimeout(
      () => rej(new Error("server.handover timed out")),
      timeoutMs,
    );
  });
  try {
    await Promise.race([
      client.request("server.handover", {
        executable,
        ...(env ? { env } : {}),
      }),
      timeout,
    ]);
    return undefined;
  } catch (e) {
    if (e instanceof RpcError) return e.message;
    throw e;
  } finally {
    clearTimeout(to);
  }
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { ErrorCode } = await import("../../infrastructure/rpc/message.ts");

  const info = (version: string, commit: string): AttachInfo => ({
    executable: "/k",
    version,
    commit,
    channel: "nightly",
  });
  const ours = info("0.2.0", "abc");
  const CAN = ["server.handover"];

  // nightly どうしは、version が同じでも commit で見分ける
  it.each([
    ["同じ版", info("0.2.0", "abc"), CAN, ours, false],
    ["commit が違う", info("0.2.0", "def"), CAN, ours, true],
    ["version が違う", info("0.1.0", "abc"), CAN, ours, true],
    ["serve が切り替えを知らない", info("0.1.0", "abc"), [], ours, false],
    ["attach が名乗らない", info("0.1.0", "abc"), CAN, undefined, false],
  ])("切り替えさせるか：%s", (_, shj, capabilities, attach, want) => {
    const hello = { shj, capabilities } as unknown as Connection["hello"];
    expect(needsHandover({ hello, attach })).toBe(want);
  });

  it("断られたら理由を返し、返事の前に切れた・時間切れなら投げる", async () => {
    const ask = (reply: Promise<unknown>) => {
      const sent: unknown[] = [];
      const client = {
        request: (...rq: unknown[]) => (sent.push(rq), reply as never),
      };
      return {
        sent,
        r: requestHandover(client, { ...ours, env: { A: "1" } }, 5),
      };
    };
    const done = ask(Promise.resolve({ pid: 1 }));
    expect(await done.r).toBeUndefined();
    expect(done.sent).toStrictEqual([
      ["server.handover", { executable: "/k", env: { A: "1" } }],
    ]);
    const no = new RpcError({
      code: ErrorCode.InternalError,
      message: "exec format error",
    });
    expect(await ask(Promise.reject(no)).r).toBe(no.message);
    await expect(ask(Promise.reject(new Error("closed"))).r).rejects.toThrow(
      "closed",
    );
    await expect(ask(new Promise(() => {})).r).rejects.toThrow(/timed out/);
  });
}
