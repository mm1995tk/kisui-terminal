import { describe, expect, it } from "vitest";

import { T } from "../i18n/index.ts";
import { askedBy, withOrigin, type PageAsk } from "./pageAsk.ts";

describe("askedBy", () => {
  it("問いを出したオリジンを書く。知らせるだけの alert は、問いと書き分ける", () => {
    const origin = "https://example.com";
    const says = askedBy({ kind: "alert", origin });
    const asks = askedBy({ kind: "confirm", origin });
    expect(says).toMatch(/https:\/\/example\.com/);
    expect(asks).toMatch(/https:\/\/example\.com/);
    expect(says).not.toBe(asks);
    expect(askedBy({ kind: "prompt", origin })).toBe(asks);
  });

  it("オリジンが分からなくても、だれの問いかを空のままにしない", () => {
    const got = askedBy({ kind: "confirm", origin: "" });
    expect(got).toBe(
      askedBy({ kind: "confirm", origin: T("pageAsk.unknown") }),
    );
    expect(T("pageAsk.unknown")).not.toBe("");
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
    expect(got).toStrictEqual({ ...ask, origin: "http://localhost:3000" });
  });

  it("オリジンが分からない問いは、そのまま", () => {
    const unknown = { ...ask, origin: "" };
    expect(withOrigin(unknown, (url) => url)).toStrictEqual(unknown);
  });
});
