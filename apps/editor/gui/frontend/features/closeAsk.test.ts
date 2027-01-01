import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { CLOSE_WAIT_MS, CloseAsk } from "./closeAsk.ts";

function setup() {
  const s = { sent: 0, at: 0 };
  const c = new CloseAsk(
    () => s.sent++,
    () => s.at,
  );
  return { c, s };
}

describe("CloseAsk", () => {
  it("つながる前は、shj に聞けていないので、閉じてよいとは言わない", () => {
    const { c, s } = setup();
    assert.equal(c.ask(false), "unready");
    s.at += CLOSE_WAIT_MS + 1;
    assert.equal(c.ask(false), "unready");
    assert.equal(s.sent, 0);
    assert.equal(c.ask(true), "asked");
    assert.equal(s.sent, 1);
  });

  it("頼んで待っても返事が無いときだけ、返事が無いと言う", () => {
    const { c, s } = setup();
    assert.equal(c.ask(true), "asked");
    s.at += CLOSE_WAIT_MS;
    assert.equal(c.ask(true), "asked");
    s.at += 1;
    assert.equal(c.ask(true), "silent");
    c.reset(); // 何か届いた
    assert.equal(c.ask(true), "asked");
  });

  it("返事を待つ間に切れたら、つなぎ直した後に、もう一度頼む", () => {
    const { c, s } = setup();
    assert.equal(c.ask(true), "asked");
    c.reset(); // 切れた
    s.at += CLOSE_WAIT_MS + 1;
    assert.equal(c.ask(false), "unready");
    assert.equal(c.ask(true), "asked");
    assert.equal(s.sent, 2);
  });
});
