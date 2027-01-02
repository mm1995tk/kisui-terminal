import { describe, expect, it } from "vitest";
import { createRoot, createSignal } from "solid-js";

import {
  approveLosses,
  createCloseConsents,
  inOneTab,
  inWorkspace,
  type Sure,
} from "./closeConsent.ts";
import { joinTab, leaveTab } from "./membership.ts";
import { paneKey } from "./mixed.ts";
import { termKey, type GwsState } from "./model.ts";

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
