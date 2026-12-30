import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { approveLosses, inOneTab, type Sure } from "./closeConsent.ts";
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
    assert.deepEqual(forces(approveLosses(was, new Map())), [
      ["a", false],
      ["b", false],
    ]);
    const next = approveLosses(was, new Map([["a", "unsaved"]]));
    assert.deepEqual(forces(next), [
      ["a", "unsaved"],
      ["b", "running"],
    ]);
    // 後の答えで、前に承認したことを減らさない
    assert.deepEqual(
      forces(approveLosses(next, new Map([["b", "running"]]))),
      forces(next),
    );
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
    assert.ok(id);
    const scope = inOneTab(id);
    assert.deepEqual(scope(three, all), all);
    const two = leaveTab(three, "g", key("a"));
    assert.deepEqual(scope(two, all), [key("b"), key("c")]);
    const apart = leaveTab(two, "g", key("b"));
    assert.deepEqual(scope(apart, [key("b"), key("c")]), []);
    // 閉じて無くなったものは、分かれたことにならない
    assert.deepEqual(scope(apart, [key("c"), key("gone")]), [key("c")]);
  });
});
