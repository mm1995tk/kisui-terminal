import { afterEach, describe, expect, it } from "vitest";

import {
  endPaneGrant,
  grantPanes,
  grantRemainingText,
  onPaneGrantEnd,
  paneGrantActive,
  paneGrants,
  parseGrantTime,
} from "./paneGrant.ts";

describe("時間を決めた許可（手元の PC のペインの操作）", () => {
  afterEach(() => {
    for (const t of Object.keys(paneGrants())) endPaneGrant(t);
  });

  it("時間の書き方を秒にする（DB の権限の引き上げと同じ書き方）", () => {
    expect(parseGrantTime("30m")).toStrictEqual({ seconds: 1800 });
    expect(parseGrantTime(" 1h ")).toStrictEqual({ seconds: 3600 });
    expect(parseGrantTime("1H30M")).toStrictEqual({ seconds: 5400 });
    expect(parseGrantTime("90s")).toStrictEqual({ seconds: 90 });
    expect(parseGrantTime("8h")).toStrictEqual({ seconds: 28800 });
  });

  it("読めない・0・8 時間より長い時間は、理由を返す", () => {
    for (const bad of [
      "",
      "30",
      "m",
      "1d",
      "30m1h",
      "-5m",
      "0m",
      "abc",
      "1.5h",
    ])
      expect("error" in parseGrantTime(bad), bad).toBeTruthy();
    expect("error" in parseGrantTime("8h1s")).toBeTruthy();
    expect("error" in parseGrantTime("481m")).toBeTruthy();
  });

  it("残りの時間は、1 分より短ければ秒、長ければ分に切り上げる", () => {
    expect(grantRemainingText(45_000, 0)).toBe("45s");
    expect(grantRemainingText(60_000, 0)).toBe("1m");
    expect(grantRemainingText(61_000, 0)).toBe("2m");
    expect(grantRemainingText(3_600_000, 0)).toBe("1h");
    expect(grantRemainingText(3_900_000, 0)).toBe("1h5m");
    expect(grantRemainingText(0, 5000)).toBe("0s");
  });

  it("許している間だけ効く。途中で終えられ、終わりを知らせる", () => {
    const ended: string[] = [];
    const off = onPaneGrantEnd((t) => ended.push(t));
    expect(paneGrantActive("dev")).toBe(false);
    const until = grantPanes("dev", 60, 1000);
    expect(until).toBe(61_000);
    expect(paneGrantActive("dev", 1000)).toBe(true);
    expect(paneGrantActive("dev", 60_999)).toBe(true);
    // 時刻が過ぎていれば、タイマーが来る前でも効かない
    expect(paneGrantActive("dev", 61_000)).toBe(false);
    expect(paneGrantActive("build", 1000)).toBe(false);
    endPaneGrant("dev");
    expect(paneGrantActive("dev", 1000)).toBe(false);
    expect(ended).toStrictEqual(["dev"]);
    // 許していないマシンを終えても、何も起きない
    endPaneGrant("dev");
    expect(ended).toStrictEqual(["dev"]);
    off();
  });

  it("もう許しているマシンに許すと、時間を数え直す", () => {
    grantPanes("dev", 60, 0);
    grantPanes("dev", 120, 10_000);
    expect(paneGrants().dev).toBe(130_000);
  });

  it("時間が来ると、自分で終わる", async () => {
    const ended: string[] = [];
    const off = onPaneGrantEnd((t) => ended.push(t));
    grantPanes("dev", 0.01);
    await new Promise((r) => setTimeout(r, 40));
    expect(paneGrants().dev).toBeUndefined();
    expect(ended).toStrictEqual(["dev"]);
    off();
  });
});
