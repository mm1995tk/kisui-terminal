// ターミナルのタブ・ワークスペースを閉じる前に、確かめてもらうこと（kisui serve の workspace.close が busy で断る理由）。
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type {
  Requests,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";

/** 断られた理由。running：プログラムが動いている。unsaved：App に、保存していないものがある（両方なら、こちら） */
export type CloseRefusal = "running" | "unsaved";

/** 確かめてもらったところまで、終わらせて閉じる。unsaved は、running も含む。false なら、どちらも確かめていない */
export type CloseForce = false | CloseRefusal;

/** workspace.close のパラメータ。 */
export const closeParams = (
  id: WorkspaceId,
  force: CloseForce,
): Requests["workspace.close"]["params"] => ({
  id,
  ...(force ? { force: true } : {}),
  // 動いているプログラムだけを確かめたときは、保存していないものがあれば、まだ断ってもらう
  ...(force === "running" ? { keepUnsaved: true } : {}),
});

/** serve が返した理由の字を、断られた理由にする（知らない字・空なら undefined）。 */
export const refusalOf = (reason: unknown): CloseRefusal | undefined =>
  reason === "unsaved" || reason === "running" ? reason : undefined;

/** workspace.close・term.close が投げた e が、確かめてもらうことで断られたものなら、その理由。 */
export function closeRefusal(
  e: unknown,
  force: CloseForce,
): CloseRefusal | undefined {
  if (!(e instanceof RpcError) || e.code !== ErrorCode.Busy) return undefined;
  const reason = refusalOf((e.data as { reason?: unknown } | null)?.reason);
  if (reason === "unsaved") return force === "unsaved" ? undefined : reason;
  return reason === "running" && !force ? reason : undefined;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const busy = (reason?: string) =>
    new RpcError({ code: ErrorCode.Busy, message: "busy", data: { reason } });

  describe("閉じる前に確かめること", () => {
    it("動いているプログラムだけを確かめたときは、保存していないものがあれば、もう一度断ってもらう", () => {
      expect(closeParams("w1", false)).toStrictEqual({ id: "w1" });
      expect(closeParams("w1", "running")).toStrictEqual({
        id: "w1",
        force: true,
        keepUnsaved: true,
      });
      expect(closeParams("w1", "unsaved")).toStrictEqual({
        id: "w1",
        force: true,
      });

      expect(closeRefusal(busy("running"), false)).toBe("running");
      expect(closeRefusal(busy("unsaved"), false)).toBe("unsaved");
      expect(closeRefusal(busy("unsaved"), "running")).toBe("unsaved");
    });

    it("確かめたことを断られたとき・ほかの失敗は、理由にしない", () => {
      expect(closeRefusal(busy("running"), "running")).toBeUndefined();
      expect(closeRefusal(busy("unsaved"), "unsaved")).toBeUndefined();
      expect(closeRefusal(busy(), false)).toBeUndefined();
      expect(closeRefusal(new Error("running"), false)).toBeUndefined();
    });
  });
}
