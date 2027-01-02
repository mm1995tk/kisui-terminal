import { describe, expect, it } from "vitest";

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import { closeParams, closeRefusal } from "./closing.ts";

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
