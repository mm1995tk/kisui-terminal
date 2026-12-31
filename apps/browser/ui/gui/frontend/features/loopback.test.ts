import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { fromAlias, isLoopback, portOfUrl, toAlias } from "./loopback.ts";

/** プロキシ（Go）と同じ例。 */
const cases = JSON.parse(
  readFileSync(
    new URL(
      "../../../../../../core/proxy/testdata/loopback.json",
      import.meta.url,
    ),
    "utf8",
  ),
) as { base: string; aliases: [string, string][]; others: string[] };

describe("ループバックの別名", () => {
  it("プロキシ（Go）と同じ別名を付け、元の URL に戻す", () => {
    for (const [original, alias] of cases.aliases) {
      assert.equal(toAlias(original, cases.base), alias);
      assert.equal(fromAlias(alias, [cases.base]), original);
    }
  });

  it("ループバックでない URL・もう別名の URL は変えない", () => {
    for (const url of cases.others) assert.equal(toAlias(url, cases.base), url);
    assert.equal(toAlias("about:blank", cases.base), "about:blank");
    assert.equal(toAlias("not a url", cases.base), "not a url");
  });

  it("前に使った別名も戻す。知らない別名は変えない", () => {
    const url = "http://kold.localhost:3000/a?b=1#c";
    assert.equal(
      fromAlias(url, ["knew.localhost", "kold.localhost"]),
      "http://localhost:3000/a?b=1#c",
    );
    assert.equal(fromAlias(url, []), url);
  });

  it("ループバックの URL かを見分ける", () => {
    for (const [original] of cases.aliases)
      assert.equal(isLoopback(original), true, original);
    for (const url of ["https://example.com/", "about:blank", "", "not a url"])
      assert.equal(isLoopback(url), false, url);
  });

  it("省いたポートは、既定のポート", () => {
    assert.equal(portOfUrl("http://localhost/"), 80);
    assert.equal(portOfUrl("https://localhost/"), 443);
    assert.equal(portOfUrl("http://localhost:3000/"), 3000);
  });
});
