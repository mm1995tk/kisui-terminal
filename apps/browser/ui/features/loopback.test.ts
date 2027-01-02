import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

import { fromAlias, isLoopback, portOfUrl, toAlias } from "./loopback.ts";

/** プロキシ（Go）と同じ例。 */
const cases = JSON.parse(
  readFileSync(
    new URL("../../../../core/proxy/testdata/loopback.json", import.meta.url),
    "utf8",
  ),
) as { base: string; aliases: [string, string][]; others: string[] };

describe("ループバックの別名", () => {
  it("プロキシ（Go）と同じ別名を付け、元の URL に戻す", () => {
    for (const [original, alias] of cases.aliases) {
      expect(toAlias(original, cases.base)).toBe(alias);
      expect(fromAlias(alias, [cases.base])).toBe(original);
    }
  });

  it("ループバックでない URL・もう別名の URL は変えない", () => {
    for (const url of cases.others) expect(toAlias(url, cases.base)).toBe(url);
    expect(toAlias("about:blank", cases.base)).toBe("about:blank");
    expect(toAlias("not a url", cases.base)).toBe("not a url");
  });

  it("前に使った別名も戻す。知らない別名は変えない", () => {
    const url = "http://kold.localhost:3000/a?b=1#c";
    expect(fromAlias(url, ["knew.localhost", "kold.localhost"])).toBe(
      "http://localhost:3000/a?b=1#c",
    );
    expect(fromAlias(url, [])).toBe(url);
  });

  it("ループバックの URL かを見分ける", () => {
    for (const [original] of cases.aliases)
      expect(isLoopback(original), original).toBe(true);
    for (const url of ["https://example.com/", "about:blank", "", "not a url"])
      expect(isLoopback(url), url).toBe(false);
  });

  it("省いたポートは、既定のポート", () => {
    expect(portOfUrl("http://localhost/")).toBe(80);
    expect(portOfUrl("https://localhost/")).toBe(443);
    expect(portOfUrl("http://localhost:3000/")).toBe(3000);
  });
});
