// 最近出したターミナルのタブの記録。画面（ContentArea）が、これに入っているタブの Pane を、別の Tab を出している間も描いたまま残し、
// 戻ったときにすぐ見せる（作り直すと、シェルの履歴や App の画面を kisui serve から取り直すので、待つ）。
import type { TermRef } from "./refs.ts";

/**
 * 出している Tab のほかに、描いたまま残す Tab の数の上限。残す Tab は、見えなくても出力を受けて描き続けるので、使うメモリと
 * CPU をここで抑える。
 */
export const MAX_KEPT_TABS = 8;

/** 残すターミナルのタブ。最近出した順。 */
export type RecentTabs = readonly Pick<TermRef, "target" | "ws">[];

const same = (
  a: Pick<TermRef, "target" | "ws">,
  b: Pick<TermRef, "target" | "ws">,
) => a.target === b.target && a.ws === b.ws;

/**
 * タブ shown を出した。先頭に入れ、MAX_KEPT_TABS + 1（出しているタブの分）を超えた古いものを外す。shown が無ければ、
 * ターミナルのタブでないもの（ブラウザのページなど）を出した。keep が偽のもの（閉じた・マシンにつながっていない）も外す：つなぎ直した
 * ときに、見えていないタブの分まで一度に取り直さないように。
 */
export function rememberTab(
  was: RecentTabs,
  shown: RecentTabs[number] | undefined,
  keep: (t: RecentTabs[number]) => boolean,
): RecentTabs {
  const rest = was.filter((t) => keep(t) && !(shown && same(t, shown)));
  const next = (shown ? [shown, ...rest] : rest).slice(0, MAX_KEPT_TABS + 1);
  return next.length === was.length && next.every((t, i) => same(t, was[i]!))
    ? was
    : next;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const tab = (ws: string, target = "vm") => ({ target, ws });
  const all = () => true;
  const ids = (r: RecentTabs) => r.map((t) => t.ws);

  describe("rememberTab", () => {
    it("出したタブを先頭に入れる。もう入っていれば、先頭へ動かす", () => {
      let r: RecentTabs = [];
      for (const ws of ["a", "b", "c", "a"]) r = rememberTab(r, tab(ws), all);
      expect(ids(r)).toStrictEqual(["a", "c", "b"]);
    });

    it("同じ名前でも、マシンが違えば別のタブ", () => {
      const r = rememberTab([tab("a")], tab("a", "local"), all);
      expect(r).toStrictEqual([tab("a", "local"), tab("a")]);
    });

    it("出しているタブのほかに MAX_KEPT_TABS 個まで残し、古いものから外す", () => {
      let r: RecentTabs = [];
      for (let i = 0; i < MAX_KEPT_TABS + 3; i++)
        r = rememberTab(r, tab(String(i)), all);
      expect(r.length).toBe(MAX_KEPT_TABS + 1);
      expect(r[0]!.ws).toBe(String(MAX_KEPT_TABS + 2));
      expect(r.at(-1)!.ws).toBe("2");
    });

    it("閉じた・マシンにつながっていないタブは外す", () => {
      const was = [tab("a"), tab("b"), tab("c")];
      expect(
        ids(rememberTab(was, tab("a"), (t) => t.ws !== "b")),
      ).toStrictEqual(["a", "c"]);
    });

    it("ターミナルのタブでないものを出しても、残しておく。変わらなければ、同じものを返す", () => {
      const was = [tab("a"), tab("b")];
      expect(rememberTab(was, undefined, all)).toBe(was);
      expect(rememberTab(was, tab("a"), all)).toBe(was);
    });
  });
}
