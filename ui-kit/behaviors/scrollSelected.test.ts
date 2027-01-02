import { describe, expect, it } from "vitest";

import { scrollSelectedIntoView } from "./scrollSelected.ts";

describe("scrollSelectedIntoView", () => {
  it("行を block: nearest で見える所へ動かす", () => {
    const calls: unknown[] = [];
    scrollSelectedIntoView({ scrollIntoView: (a) => calls.push(a) });
    expect(calls).toStrictEqual([{ block: "nearest" }]);
  });

  it("行が無くても、scrollIntoView が無くても、何もしない", () => {
    scrollSelectedIntoView(undefined);
    scrollSelectedIntoView(null);
    scrollSelectedIntoView({});
  });
});
