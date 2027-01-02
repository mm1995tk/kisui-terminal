import { describe, expect, it } from "vitest";

import { copyAndNotify } from "./copiedNotice.ts";

describe("copyAndNotify", () => {
  it("書けたら知らせる", async () => {
    let n = 0;
    await copyAndNotify(
      async () => true,
      () => n++,
    );
    expect(n).toBe(1);
  });

  it("書けなかったら知らせない", async () => {
    let n = 0;
    await copyAndNotify(
      async () => false,
      () => n++,
    );
    expect(n).toBe(0);
  });
});
