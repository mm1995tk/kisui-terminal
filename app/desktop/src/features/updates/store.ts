// 新しい版の知らせの持ち物（C8・#94）。起動時の調べと `kisui update`（手で調べ直す）が同じ知らせ（notice.tsx の UpdateBar）を出す。
// native 側への頼みは UpdatesOs にまとめる（本物は infrastructure/tauri/updates.ts）。
import { createSignal, type Accessor } from "solid-js";

import type { UpdateReport } from "../../infrastructure/rpc/protocol.ts";

/** native 側（native/src/update.rs の UpdateInfo）が返す新しい版。 */
export type UpdateInfo = {
  current: string;
  version: string;
  notes: string | null;
};

/** native 側（update.rs の Outcome）が手で調べたときに返す答え。`kisui update` に返すもの（serve の panecmd.UpdateResult）と同じ形（UpdateReport） */
export type UpdateOutcome = UpdateReport;

/** 新しい版について、外（Tauri の native 側。update.rs）に頼むこと。 */
export interface UpdatesOs {
  /** 起動したときの調べ。新しい版があれば返す */
  check(): Promise<UpdateInfo | null>;
  /** 手で調べ直す */
  checkNow(): Promise<UpdateOutcome>;
  /** 入れ替えて起動し直す（うまくいけば戻らない） */
  install(): Promise<void>;
}

/** 新しい版の知らせの持ち物（createUpdates が返す）。 */
export interface Updates {
  /** いま知らせている新しい版。無ければ null。 */
  info: Accessor<UpdateInfo | null>;
  /** 入れ替えている最中か。 */
  busy: Accessor<boolean>;
  /** 入れ替えに失敗した理由（無ければ ""）。 */
  error: Accessor<string>;
  /**
   * 起動したときの調べ。新しい版があれば知らせる。見つけたときだけ書く（先に `kisui update` が出した知らせを消さない）。
   * 調べられないのはネットにつながっていないだけのことが多いので、黙る。
   */
  checkOnStart(): void;
  /**
   * `kisui update`（serve の update.check）が頼んだ調べ直し。新しい版があれば、「あとで」で閉じていても知らせを出し直し、
   * どの答えかを返す（serve が `kisui update` に渡す）。調べている最中に来た頼みは、その調べの答えを返す（問い合わせを重ねない）。
   */
  checkNow(): Promise<UpdateOutcome>;
  /**
   * 「更新して再起動」。入れ替えて起動し直す。失敗したら理由を error に出す。
   * 知らせのボタン（notice.tsx の UpdateBar）と、リーダーの `i u`（features/commands/run.ts）が同じものを呼ぶ。
   */
  install(): Promise<void>;
  /**
   * リーダーの `i u` と `kisui notice update`。`kisui update` と同じ調べ直し（checkNow）をして、新しい版があれば知らせを出して入れる。
   * 「あとで」で知らせを閉じていても、起動時に調べられなかったときも効く。入れなかったときは調べた答えを返す（入れに進んだときは null）。
   */
  updateNow(): Promise<UpdateOutcome | null>;
  /** 「あとで」。知らせを閉じる（入れ替えている最中は閉じない）。 */
  dismiss(): void;
}

/** 新しい版の知らせの持ち物を作る。os は native 側への頼み（index.tsx が本物を渡す）。 */
export function createUpdates(os: UpdatesOs): Updates {
  const [info, setInfo] = createSignal<UpdateInfo | null>(null);

  function checkOnStart(): void {
    os.check().then(
      (u) => {
        if (u) setInfo(u);
      },
      () => {},
    );
  }

  let running: Promise<UpdateOutcome> | null = null;

  function checkNow(): Promise<UpdateOutcome> {
    running ??= run().finally(() => {
      running = null;
    });
    return running;
  }

  async function run(): Promise<UpdateOutcome> {
    try {
      const r = await os.checkNow();
      if (r.status === "available")
        setInfo({
          current: r.current,
          version: r.version,
          notes: r.notes ?? null,
        });
      // 最新（か自動更新を持たない版）なら、前に出した知らせは native 側の pending と一緒に無くなっているので消す
      else if (r.status === "latest" || r.status === "manual") setInfo(null);
      return r;
    } catch (e) {
      return { status: "failed", error: String(e) };
    }
  }

  const [busy, setBusy] = createSignal(false);
  const [error, setError] = createSignal("");

  async function install(): Promise<void> {
    if (busy()) return;
    setBusy(true);
    setError("");
    try {
      // うまくいけば起動し直すので、ここには戻らない
      await os.install();
    } catch (e) {
      setError(String(e));
      setBusy(false);
    }
  }

  async function updateNow(): Promise<UpdateOutcome | null> {
    const r = await checkNow();
    if (r.status !== "available") return r;
    await install();
    return null;
  }

  function dismiss(): void {
    if (!busy()) setInfo(null);
  }

  return {
    info,
    busy,
    error,
    checkOnStart,
    checkNow,
    install,
    updateNow,
    dismiss,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
}
