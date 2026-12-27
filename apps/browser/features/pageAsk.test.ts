import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { T } from "#gui/i18n/index.ts";
import { askedBy, withOrigin, type PageAsk } from "./pageAsk.ts";

describe("askedBy", () => {
  it("問いを出したオリジンを書く。知らせるだけの alert は、問いと書き分ける", () => {
    const origin = "https://example.com";
    const says = askedBy({ kind: "alert", origin });
    const asks = askedBy({ kind: "confirm", origin });
    assert.match(says, /https:\/\/example\.com/);
    assert.match(asks, /https:\/\/example\.com/);
    assert.notEqual(says, asks);
    assert.equal(askedBy({ kind: "prompt", origin }), asks);
  });

  it("オリジンが分からなくても、だれの問いかを空のままにしない", () => {
    const got = askedBy({ kind: "confirm", origin: "" });
    assert.equal(
      got,
      askedBy({ kind: "confirm", origin: T("pageAsk.unknown") }),
    );
    assert.notEqual(T("pageAsk.unknown"), "");
  });
});

describe("withOrigin", () => {
  const ask: PageAsk = {
    id: 1,
    kind: "confirm",
    origin: "http://127.0.0.1:23456",
    message: "消しますか？",
    text: "",
    again: false,
  };

  it("中継の URL を、元のオリジンに直す", () => {
    const got = withOrigin(ask, () => "http://localhost:3000/");
    assert.deepEqual(got, { ...ask, origin: "http://localhost:3000" });
  });

  it("オリジンが分からない問いは、そのまま", () => {
    const unknown = { ...ask, origin: "" };
    assert.deepEqual(
      withOrigin(unknown, (url) => url),
      unknown,
    );
  });
});
