import { describe, expect, it } from "vitest";

import { createUpdates, type UpdateOutcome, type UpdatesOs } from "./store.ts";

const NEW = { current: "0.1.0", version: "0.2.0", notes: null };

/** native 側の偽物。check は起動時の答え、checkNow は調べ直したときの答え。調べ直した回数と入れた回数を数える。 */
function fakeOs(opts: {
  check?: typeof NEW | null;
  checkNow?: UpdateOutcome;
  installFails?: boolean;
}) {
  const calls = { checkNow: 0, install: 0 };
  const os: UpdatesOs = {
    check: async () => opts.check ?? null,
    checkNow: async () => {
      calls.checkNow++;
      return opts.checkNow ?? { status: "latest", current: "0.1.0" };
    },
    install: async () => {
      calls.install++;
      if (opts.installFails) throw new Error("download failed");
    },
  };
  return { os, calls };
}

const tick = () => new Promise((r) => setTimeout(r, 0));

describe("新しい版の updateNow（リーダーの i u）", () => {
  it("「あとで」で知らせを閉じたあとも、調べ直して知らせを出し直し、入れる", async () => {
    const { os, calls } = fakeOs({
      check: NEW,
      checkNow: { status: "available", ...NEW },
    });
    const u = createUpdates(os);
    u.checkOnStart();
    await tick();
    u.dismiss();
    expect(u.info()).toBeNull();
    expect(await u.updateNow()).toBeNull();
    expect(calls.checkNow).toBe(1);
    expect(calls.install).toBe(1);
    expect(u.info()).toStrictEqual(NEW);
  });

  it("調べ直しても新しい版が無ければ、入れずに答えを返す", async () => {
    const { os, calls } = fakeOs({});
    const u = createUpdates(os);
    expect(await u.updateNow()).toStrictEqual({
      status: "latest",
      current: "0.1.0",
    });
    expect(calls.install).toBe(0);
    expect(u.info()).toBeNull();
  });

  it("入れるのに失敗したら、知らせに理由を出す", async () => {
    const { os } = fakeOs({
      checkNow: { status: "available", ...NEW },
      installFails: true,
    });
    const u = createUpdates(os);
    await u.updateNow();
    expect(u.info()).toStrictEqual(NEW);
    expect(u.error()).toMatch(/download failed/);
    expect(u.busy()).toBe(false);
  });
});
