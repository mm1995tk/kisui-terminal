// allowedChars.ts（許す字の表の写し）が、もとの表（core/contextrule/allowed.json）と同じこと。
// 違っていたら、scripts/build-contextrule.sh で作り直す。
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

import { ALLOWED, LIMITS, SPACES, UNICODE_VERSION } from "./allowedChars.ts";

const table = JSON.parse(
  readFileSync(
    new URL("../../../../core/contextrule/allowed.json", import.meta.url),
    "utf8",
  ),
) as {
  unicode: string;
  allowed: string[];
  spaces: string[];
  limits: Record<string, number>;
};

/** "LO-HI"（16 進）の並びを、始まりと終わりを交互に並べたものにする */
const flat = (ranges: string[]): number[] =>
  ranges.flatMap((r) => r.split("-").map((x) => parseInt(x, 16)));

describe("許す字の表の写し", () => {
  it("もとの表と同じ（Unicode の版・許す字・空白の字・長さの上限）", () => {
    expect(UNICODE_VERSION).toBe(table.unicode);
    expect([...ALLOWED]).toStrictEqual(flat(table.allowed));
    expect([...SPACES]).toStrictEqual(flat(table.spaces));
    expect({ ...LIMITS }).toStrictEqual(table.limits);
  });

  it("範囲は小さい順に並び、重ならない（二分探索で引くので）", () => {
    expect(ALLOWED.length > 0 && ALLOWED.length % 2 === 0).toBeTruthy();
    for (let i = 0; i < ALLOWED.length; i += 2) {
      expect(ALLOWED[i]! <= ALLOWED[i + 1]!).toBeTruthy();
      if (i > 0) expect(ALLOWED[i - 1]! < ALLOWED[i]!).toBeTruthy();
    }
  });
});
