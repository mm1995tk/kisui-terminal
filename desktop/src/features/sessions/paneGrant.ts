// ssh 先のマシンのペインに、手元の PC（local）のペインへの操作（kisui pane … --machine local）を、時間を決めて許す。
// 設計は docs/design/gui-protocol.md の「別のマシンのペイン」。画面にも Tauri にも触らない。
//
// 手元の PC にペインを作らせると、そのマシンは手元の PC でコマンドを動かせる。だから、設定ファイルでは許せない
// （[[gui.machines]] の allow_pane_to に local を書いても効かない。書いた許可は、書いたことを忘れても効き続けるため）。
// 許すのは、Window の前の人が、マシンのダイアログ（リーダーの m）の p で、時間を決めて始めたときだけ。時間が来ると戻り、
// P で途中で終えられる。許可は Dialog のメモリにだけ持つ（Dialog を閉じると消える。どこにも書かない）。
// 許している間も、手元の PC にペインを作る頼みは、そのたびに人に聞く（paneApproval.ts）。
import { createSignal } from "solid-js";

import { T } from "../../i18n/index.ts";

/** 時間の入力欄に、初めに入れておく値。 */
export const GRANT_DEFAULT = "30m";
/** 許せる時間の上限（秒）。8 時間。 */
export const GRANT_MAX_SECONDS = 8 * 60 * 60;

/**
 * 時間の書き方（"30m"・"1h"・"1h30m"・"90s"。DB の権限の引き上げと同じ書き方）を秒にする。
 * 読めない・0・上限（GRANT_MAX_SECONDS）より長いときは、理由を返す。
 */
export function parseGrantTime(
  text: string,
): { seconds: number } | { error: string } {
  const m = /^(?:(\d{1,4})h)?(?:(\d{1,4})m)?(?:(\d{1,6})s)?$/.exec(
    text.trim().toLowerCase(),
  );
  if (!m || (m[1] === undefined && m[2] === undefined && m[3] === undefined))
    return { error: T("paneGrant.err.format") };
  const seconds =
    Number(m[1] ?? 0) * 3600 + Number(m[2] ?? 0) * 60 + Number(m[3] ?? 0);
  if (seconds <= 0) return { error: T("paneGrant.err.format") };
  if (seconds > GRANT_MAX_SECONDS) return { error: T("paneGrant.err.max") };
  return { seconds };
}

/** 残りの時間の字：1 分より短ければ秒（"45s"）、長ければ分に切り上げる（"12m"・"1h5m"）。 */
export function grantRemainingText(deadline: number, now: number): string {
  const seconds = Math.max(0, Math.ceil((deadline - now) / 1000));
  if (seconds < 60) return `${seconds}s`;
  const minutes = Math.ceil(seconds / 60);
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return h === 0 ? `${m}m` : m === 0 ? `${h}h` : `${h}h${m}m`;
}

/** 終わる時刻の字（"23:45"。Window の時計）。Notice に出す（毎秒変わらない字にするため、残りではなく時刻）。 */
export function grantUntilText(deadline: number): string {
  const d = new Date(deadline);
  const two = (n: number) => String(n).padStart(2, "0");
  return `${two(d.getHours())}:${two(d.getMinutes())}`;
}

// 許しているマシン（ssh の行き先）と、終わる時刻（Window の時計のミリ秒）
const [grants, setGrants] = createSignal<Record<string, number>>({});
const timers = new Map<string, ReturnType<typeof setTimeout>>();
const enders = new Set<(target: string) => void>();

/** 今の許可（マシンの ssh の行き先 → 終わる時刻）。画面が読む。 */
export const paneGrants = grants;

/** マシン target に、今 (now) 許しているか。 */
export function paneGrantActive(target: string, now = Date.now()): boolean {
  const until = grants()[target];
  return until !== undefined && until > now;
}

/** 許可が終わったとき（時間が来た・途中で終えた）に呼ぶものを足す。聞いている途中の承認を取り下げるのに使う。外す関数を返す。 */
export function onPaneGrantEnd(fn: (target: string) => void): () => void {
  enders.add(fn);
  return () => enders.delete(fn);
}

/** マシン target の許可を終える（許していなければ何もしない）。 */
export function endPaneGrant(target: string): void {
  const t = timers.get(target);
  if (t !== undefined) clearTimeout(t);
  timers.delete(target);
  if (grants()[target] === undefined) return;
  setGrants((g) => {
    const { [target]: _, ...rest } = g;
    return rest;
  });
  for (const fn of [...enders]) fn(target);
}

/**
 * マシン target に、今 (now) から seconds 秒の間、手元の PC のペインへの操作を許す。もう許していれば、時間を今から数え直す。
 * 時間が来たら自分で終える。終わる時刻を返す。
 */
export function grantPanes(
  target: string,
  seconds: number,
  now = Date.now(),
): number {
  const until = now + seconds * 1000;
  const old = timers.get(target);
  if (old !== undefined) clearTimeout(old);
  timers.set(
    target,
    setTimeout(() => endPaneGrant(target), seconds * 1000),
  );
  setGrants((g) => ({ ...g, [target]: until }));
  return until;
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;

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
}
