import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { scrollSelectedIntoView } from "./scrollSelected.ts";

describe("scrollSelectedIntoView", () => {
  it("行を block: nearest で見える所へ動かす", () => {
    const calls: unknown[] = [];
    scrollSelectedIntoView({ scrollIntoView: (a) => calls.push(a) });
    assert.deepEqual(calls, [{ block: "nearest" }]);
  });

  it("行が無くても、scrollIntoView が無くても、何もしない", () => {
    scrollSelectedIntoView(undefined);
    scrollSelectedIntoView(null);
    scrollSelectedIntoView({});
  });
});
