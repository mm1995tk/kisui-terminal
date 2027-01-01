import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import { closeParams, closeRefusal } from "./closing.ts";

const busy = (reason?: string) =>
  new RpcError({ code: ErrorCode.Busy, message: "busy", data: { reason } });

describe("閉じる前に確かめること", () => {
  it("動いているプログラムだけを確かめたときは、保存していないものがあれば、もう一度断ってもらう", () => {
    assert.deepEqual(closeParams("w1", false), { id: "w1" });
    assert.deepEqual(closeParams("w1", "running"), {
      id: "w1",
      force: true,
      keepUnsaved: true,
    });
    assert.deepEqual(closeParams("w1", "unsaved"), { id: "w1", force: true });

    assert.equal(closeRefusal(busy("running"), false), "running");
    assert.equal(closeRefusal(busy("unsaved"), false), "unsaved");
    assert.equal(closeRefusal(busy("unsaved"), "running"), "unsaved");
  });

  it("確かめたことを断られたとき・ほかの失敗は、理由にしない", () => {
    assert.equal(closeRefusal(busy("running"), "running"), undefined);
    assert.equal(closeRefusal(busy("unsaved"), "unsaved"), undefined);
    assert.equal(closeRefusal(busy(), false), undefined);
    assert.equal(closeRefusal(new Error("running"), false), undefined);
  });
});
