// 閉じてよいと、人が承認したこと。中身（TabRef）1 つごとに、何を失ってよいかを持つ。
// 承認は、ワークスペースや Tab の全体に 1 つではない。1 つの中身の「保存していないもの」を捨ててよいと答えても、ほかの中身が後から
// 保存していないものを持ったら、それは聞いていない。閉じる側（closing.ts・tabs/closing.ts）は、閉じる直前にここを見る。
// 画面にも Tauri にも触らない。
import { createEffect, untrack } from "solid-js";

import type { AppStates } from "../apps/states.ts";
import type { CloseForce, CloseRefusal } from "../sessions/closing.ts";
import type { Sessions } from "../sessions/controller.ts";
import {
  allHeldIn,
  CLOSE_CHECK_MS,
  heldIn,
  refusalKinds,
  type CloseLoss,
} from "./closeAsk.ts";
import { displayTabs } from "./mixed.ts";
import { gwsOfTab, type GwsState } from "./model.ts";
import { refKey, type TabRef } from "./refs.ts";

/** 中身 1 つについて承認したこと。force はターミナルで失ってよいもの、held は App が知らせた失うものを捨ててよいか */
export interface Sure {
  force: CloseForce;
  held: boolean;
}

/** 中身の key → 承認したこと。無い中身は、閉じてよいかを聞いていない */
type Approved = ReadonlyMap<string, Sure>;

/** ターミナルのタブごとの、閉じると失うもの（中身の key → 理由） */
export type Losses = ReadonlyMap<string, CloseRefusal>;

/**
 * 失うもの losses を見せて、よいと答えたあとの承認。保存していないものは、そう見せた中身だけに効く。動いているプログラムは、聞いた中身の全部に
 * 効く（問いは 1 つで、ターミナルごとには聞き直さない）。前に承認したことは減らさない。
 */
export function approveLosses(was: Approved, losses: Losses): Approved {
  if (!losses.size) return was;
  return new Map(
    [...was].map(([key, sure]) => {
      const unsaved = sure.force === "unsaved" || losses.get(key) === "unsaved";
      return [key, { ...sure, force: unsaved ? "unsaved" : "running" }];
    }),
  );
}

/** 承認した中身のうち、今も一緒にあるものを選ぶ。閉じる対象（ワークスペースか Tab）で違う */
type Scope = (s: GwsState, keys: readonly string[]) => readonly string[];

/** ワークスペース gid の中にあるもの。 */
export const inWorkspace =
  (gid: string): Scope =>
  (s, keys) => {
    const g = s.list.find((x) => x.id === gid);
    const here = new Set(g?.tabs.map(refKey));
    return keys.filter((key) => here.has(key));
  };

/**
 * 1 つの Tab に並んでいるもの。Tab が分かれたら、組（組の id は mixed）に残っているもの。組も無くなって、どちらが元の Tab かを決められなければ、
 * どれも選ばない（出したものを閉じるより、閉じずに残す）。
 */
export const inOneTab =
  (mixed?: string): Scope =>
  (s, keys) => {
    const left = keys.filter((key) => gwsOfTab(s, key));
    if (left.length <= 1) return left;
    const groups = s.list
      .flatMap((g) => displayTabs(g))
      .map((d) => ({ id: d.mixed?.id, keys: new Set(d.refs.map(refKey)) }))
      .filter((d) => left.some((key) => d.keys.has(key)));
    if (groups.length === 1) return left;
    const rest = groups.find((d) => mixed !== undefined && d.id === mixed);
    return rest ? left.filter((key) => rest.keys.has(key)) : [];
  };

/** 進んでいる「閉じる」1 回分の承認。済んだら end を呼ぶ。 */
export interface CloseConsent {
  /** 中身 key を閉じてよいと聞いたか。聞いたあとに一度でも外へ出たものは、戻ってきても false */
  has: (key: string) => boolean;
  /** 中身 key のターミナルで、失ってよいもの */
  forceOf: (key: string) => CloseForce;
  /** refs の App が知らせた失うもののうち、まだ承認していないものがあるか */
  unasked: (refs: readonly TabRef[]) => boolean;
  /**
   * ターミナルの失うもの losses と、refs の App が今知らせている失うものを、承認したことにして、その全部を返す。閉じる側は、返した
   * ものを全部見せて聞く（見せていないものを承認しないように、見せるものはここでだけ決める）。やめると答えたら end で捨てる。
   */
  approve: (losses: Losses, refs: readonly TabRef[]) => CloseLoss[];
  end: () => void;
}

/** 承認の持ち主を作る。Solid の所有者の中で呼ぶ。 */
export function createCloseConsents(deps: {
  gws: () => GwsState;
  sessions: Pick<Sessions, "serveOf" | "states">;
  appStates: Pick<AppStates, "lossOf">;
}) {
  const { gws, appStates } = deps;
  const { serveOf, states } = deps.sessions;
  /** 進んでいる承認の見直し。中身が外へ出たのを、戻ってくる前に見る */
  const live = new Set<(s: GwsState) => void>();
  createEffect(() => {
    const s = gws();
    for (const sync of live) sync(s);
  });

  return {
    /** 中身 refs を閉じる承認を始める。sure は、全部の中身について初めから承認してあること（CLI の --force）。 */
    open(
      refs: readonly TabRef[],
      scope: Scope,
      sure: Sure = { force: false, held: false },
    ): CloseConsent {
      let approved: Approved = new Map(refs.map((r) => [refKey(r), sure]));
      /** 最後に見直した記録。同じ記録なら結果も同じなので、見直さない（承認はタブを閉じるたびに、中のタブの数だけ読まれる） */
      let seen: GwsState | undefined;
      const sync = (s: GwsState) => {
        if (s === seen) return;
        seen = s;
        const here = new Set(scope(s, [...approved.keys()]));
        if (here.size < approved.size)
          approved = new Map([...approved].filter(([key]) => here.has(key)));
      };
      const now = () => {
        sync(untrack(gws));
        return approved;
      };
      live.add(sync);
      return {
        has: (key) => now().has(key),
        forceOf: (key) => now().get(key)?.force ?? false,
        unasked: (list) => {
          const was = now();
          return !!heldIn(
            list.filter((r) => !was.get(refKey(r))?.held),
            appStates,
          );
        },
        approve(losses, list) {
          const was = now();
          // 承認の外へ出たものは、見せない
          const here = new Map([...losses].filter(([key]) => was.has(key)));
          const holding = list.filter(
            (r) => was.has(refKey(r)) && heldIn([r], appStates),
          );
          const held = new Set(holding.map(refKey));
          approved = new Map(
            [...approveLosses(was, here)].map(([key, sure]) => [
              key,
              held.has(key) ? { ...sure, held: true } : sure,
            ]),
          );
          return [
            ...refusalKinds([...here.values()]),
            ...allHeldIn(holding, appStates),
          ];
        },
        end: () => void live.delete(sync),
      };
    },

    /**
     * 中身 refs のターミナルを閉じると失うものを、閉じずに調べる。時間の上限（CLOSE_CHECK_MS）を過ぎたら、分からないことにする
     * （閉じるときに断られて、理由が分かる）。
     */
    async losses(refs: readonly TabRef[]): Promise<Losses> {
      const checks = refs.flatMap((r) =>
        r.kind === "term" && states()[r.target]?.kind === "connected"
          ? [
              serveOf(r.target)!
                .closeCheck(r.ws)
                .then((loss) => [refKey(r), loss] as const),
            ]
          : [],
      );
      let timer: ReturnType<typeof setTimeout> | undefined;
      const got = await Promise.race([
        Promise.all(checks),
        new Promise<never[]>((done) => {
          timer = setTimeout(() => done([]), CLOSE_CHECK_MS);
        }),
      ]);
      clearTimeout(timer);
      return new Map(
        got.flatMap(([key, loss]) => (loss ? [[key, loss] as const] : [])),
      );
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot, createSignal } = await import("solid-js");
  const { joinTab, leaveTab } = await import("./membership.ts");
  const { paneKey } = await import("./mixed.ts");
  const { termKey } = await import("./model.ts");

  const NONE: Sure = { force: false, held: false };
  const pane = (ws: string) => ({ pane: paneKey("local", ws, `t-${ws}`) });
  const key = (ws: string) => termKey("local", ws);

  describe("閉じる承認（closeConsent.ts）", () => {
    it("保存していないものは、そう見せた中身だけに効く。動いているプログラムは、聞いた中身の全部に効く", () => {
      const was = new Map([
        ["a", NONE],
        ["b", NONE],
      ]);
      const forces = (m: ReadonlyMap<string, Sure>) =>
        [...m].map(([k, s]) => [k, s.force]);
      expect(forces(approveLosses(was, new Map()))).toStrictEqual([
        ["a", false],
        ["b", false],
      ]);
      const next = approveLosses(was, new Map([["a", "unsaved"]]));
      expect(forces(next)).toStrictEqual([
        ["a", "unsaved"],
        ["b", "running"],
      ]);
      // 後の答えで、前に承認したことを減らさない
      expect(
        forces(approveLosses(next, new Map([["b", "running"]]))),
      ).toStrictEqual(forces(next));
    });

    it("Tab が分かれたら、組に残ったものだけを選ぶ。どちらが元の Tab かを決められなければ、選ばない", () => {
      const tabs = ["a", "b", "c"].map((ws) => ({
        kind: "term" as const,
        target: "local",
        ws,
      }));
      const start: GwsState = { list: [{ id: "g", tabs } as never] };
      const join = (s: GwsState, at: string, ws: string) =>
        joinTab(
          s,
          "g",
          { leaf: pane(at).pane, plain: pane(at), dir: "right" },
          pane(ws),
        );
      const all = ["a", "b", "c"].map(key);
      const three = join(join(start, "a", "b"), "b", "c");
      const id = three.list[0]!.mixed?.[0]?.id;
      expect(id).toBeTruthy();
      const scope = inOneTab(id);
      expect(scope(three, all)).toStrictEqual(all);
      const two = leaveTab(three, "g", key("a"));
      expect(scope(two, all)).toStrictEqual([key("b"), key("c")]);
      const apart = leaveTab(two, "g", key("b"));
      expect(scope(apart, [key("b"), key("c")])).toStrictEqual([]);
      // 閉じて無くなったものは、分かれたことにならない
      expect(scope(apart, [key("c"), key("gone")])).toStrictEqual([key("c")]);
    });

    it("承認を何度読んでも、所属を見直すのは、記録が変わったときの 1 回だけ", () =>
      createRoot((dispose) => {
        const tabs = Array.from({ length: 50 }, (_, i) => ({
          kind: "term" as const,
          target: "local",
          ws: `w${i}`,
          title: "",
        }));
        const [gws, setGws] = createSignal<GwsState>({
          list: [{ id: "g", tabs } as never],
        });
        const consents = createCloseConsents({
          gws,
          sessions: { sessions: () => ({}), states: () => ({}) } as never,
          appStates: { lossOf: () => undefined },
        });
        let looked = 0;
        const scope = inWorkspace("g");
        const consent = consents.open(tabs, (s, keys) => {
          looked++;
          return scope(s, keys);
        });
        const readAll = () => {
          for (const r of tabs) {
            consent.has(key(r.ws));
            consent.forceOf(key(r.ws));
          }
          consent.unasked(tabs);
        };
        readAll();
        expect(looked).toBe(1);
        setGws({ list: [{ id: "g", tabs: tabs.slice(1) } as never] });
        readAll();
        expect(looked).toBe(2);
        expect(consent.has(key("w0"))).toBe(false);
        expect(consent.has(key("w1"))).toBe(true);
        dispose();
      }));
  });
}
