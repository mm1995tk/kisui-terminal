import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { SendQueue } from "./sendQueue.ts";

function setup() {
  const s = { up: true, posted: [] as string[][] };
  const { send } = new SendQueue(
    (ms) => s.posted.push(ms.map((m) => m.t)),
    () => s.up,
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
});
