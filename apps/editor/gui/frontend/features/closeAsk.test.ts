import { describe, expect, it } from "vitest";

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
    expect(c.ask(false)).toBe("unready");
    s.at += CLOSE_WAIT_MS + 1;
    expect(c.ask(false)).toBe("unready");
    expect(s.sent).toBe(0);
    expect(c.ask(true)).toBe("asked");
    expect(s.sent).toBe(1);
  });

  it("頼んで待っても返事が無いときだけ、返事が無いと言う", () => {
    const { c, s } = setup();
    expect(c.ask(true)).toBe("asked");
    s.at += CLOSE_WAIT_MS;
    expect(c.ask(true)).toBe("asked");
    s.at += 1;
    expect(c.ask(true)).toBe("silent");
    c.reset(); // 何か届いた
    expect(c.ask(true)).toBe("asked");
  });

  it("返事を待つ間に切れたら、つなぎ直した後に、もう一度頼む", () => {
    const { c, s } = setup();
    expect(c.ask(true)).toBe("asked");
    c.reset(); // 切れた
    s.at += CLOSE_WAIT_MS + 1;
    expect(c.ask(false)).toBe("unready");
    expect(c.ask(true)).toBe("asked");
    expect(s.sent).toBe(2);
  });
});
