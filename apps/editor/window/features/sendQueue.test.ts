import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { EARLY_MAX, EARLY_MS, SendQueue } from "./sendQueue.ts";

function setup() {
  const s = { up: true, now: 0, posted: [] as string[][] };
  const { send } = new SendQueue(
    (ms) => s.posted.push(ms.map((m) => m.t)),
    () => s.up,
    () => s.now,
  );
  return { s, send };
}

describe("SendQueue", () => {
  it("続けて送ったものを、順に 1 回で送る", async () => {
    const { s, send } = setup();
    send({ t: "attach" });
    send({ t: "leave" });
    assert.deepEqual(s.posted, []);
    await Promise.resolve();
    send({ t: "close" });
    await Promise.resolve();
    assert.deepEqual(s.posted, [["attach", "leave"], ["close"]]);
  });

  it("つながっていない間のものは捨て、つながった後に送らない", async () => {
    const { s, send } = setup();
    send({ t: "leave" });
    s.up = false; // 送る前に切れた
    send({ t: "leave" });
    await Promise.resolve();
    s.up = true;
    send({ t: "attach" });
    await Promise.resolve();
    assert.deepEqual(s.posted, [["attach"]]);
  });

  it("初めの attach より前に打ったものは、つながる前のものも、attach の後に送る", async () => {
    const { s, send } = setup();
    s.up = false;
    send({ t: "paste", text: "a" });
    send({ t: "leave" });
    s.up = true;
    send({ t: "text", text: "b" });
    send({ t: "size" } as never);
    await Promise.resolve();
    send({ t: "attach" });
    send({ t: "focus", on: true });
    await Promise.resolve();
    send({ t: "text", text: "c" });
    await Promise.resolve();
    s.up = false; // つなぎ直す間のものは、画面が古いので捨てる
    send({ t: "text", text: "d" });
    s.up = true;
    send({ t: "attach" });
    await Promise.resolve();
    assert.deepEqual(s.posted, [
      ["size"],
      ["attach", "focus", "paste", "text"],
      ["text"],
      ["attach"],
    ]);
  });

  it("長く待ったか、たくさん打ったら、attach の前に打ったものを全部捨てる", async () => {
    for (const [n, wait] of [
      [1, EARLY_MS + 1],
      [EARLY_MAX + 1, 0],
    ] as const) {
      const { s, send } = setup();
      for (let i = 0; i < n; i++) send({ t: "text", text: "a" });
      s.now = wait;
      send({ t: "text", text: "b" });
      send({ t: "attach" });
      await Promise.resolve();
      send({ t: "text", text: "c" });
      await Promise.resolve();
      assert.deepEqual(s.posted, [["attach"], ["text"]]);
    }
  });
});
