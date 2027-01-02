import { expect, test } from "vitest";

import { setLang } from "../../i18n/index.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import {
  fromConfig,
  LEGACY_KEY,
  MACHINES_KEY,
  type ConfigMachine,
  type Machine,
  type MachineEditError,
} from "./machines.ts";
import { moveMachineRecords, MOVED_KEY, recordsToMove } from "./moveRecords.ts";
import type { MachineEdit } from "./native.ts";

setLang("ja");

function mem(init: Record<string, string> = {}): KeyValueStore & {
  m: Map<string, string>;
} {
  const m = new Map(Object.entries(init));
  return {
    m,
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => void m.set(k, v),
  };
}

/** native 側の代わり。config.toml（base）と config.local.toml（local）を持ち、足すと local に書く。 */
function fakeNative(
  base: ConfigMachine[],
  opts: { fail?: (e: MachineEdit) => MachineEditError | undefined } = {},
) {
  const local: ConfigMachine[] = [];
  const edits: MachineEdit[] = [];
  const list = (): ConfigMachine[] => [
    ...base.map((b) => local.find((l) => l.ssh === b.ssh) ?? b),
    ...local.filter((l) => !base.some((b) => b.ssh === l.ssh)),
  ];
  return {
    edits,
    list,
    api: {
      async editMachine(e: MachineEdit): Promise<ConfigMachine[]> {
        edits.push(e);
        const err = opts.fail?.(e);
        if (err) throw err;
        if (e.kind !== "add") throw new Error("not used");
        local.push({ ssh: e.ssh, name: e.name, local: true });
        return list();
      },
    },
  };
}

/** サイドバーに出る並び（ssh の行き先と名前）。 */
const shown = (list: Machine[]) => list.map((m) => [m.target, m.name ?? null]);

/** 前の版のサイドバー（設定ファイルのマシンのあとに、重ならない記録）。 */
function before(config: ConfigMachine[], saved: Machine[]): Machine[] {
  return [...fromConfig(config), ...recordsToMove(config, saved)];
}

test("記録のマシンを config.local.toml に移し、サイドバーの並びは起動の前と同じ", async () => {
  const config: ConfigMachine[] = [{ ssh: "dev-vm", name: "dev" }];
  const saved = [
    { target: "a", name: "エー" },
    { target: "dev-vm", name: "古い名前" }, // config.toml と同じ行き先：config.toml のものを残す
    { target: "x", name: "dev" }, // 名前が config.toml のマシンと重なる：前の版でも出ていなかった
    { target: "b" },
  ];
  const store = mem({ [MACHINES_KEY]: JSON.stringify(saved) });
  const native = fakeNative(config);
  const r = await moveMachineRecords({ api: native.api, store, config });
  expect(r.problem).toBeUndefined();
  expect(native.edits).toStrictEqual([
    { kind: "add", ssh: "a", name: "エー" },
    { kind: "add", ssh: "b", name: null },
  ]);
  expect(shown(fromConfig(r.machines))).toStrictEqual(
    shown(before(config, saved)),
  );
  expect(shown(fromConfig(r.machines))).toStrictEqual([
    ["dev-vm", "dev"],
    ["a", "エー"],
    ["b", null],
  ]);
  // 移したマシンは Dialog から変えられる（config.local.toml のもの）。config.toml のものは変えられない
  expect(fromConfig(r.machines).map((m) => m.fixed ?? false)).toStrictEqual([
    true,
    false,
    false,
  ]);
  // 印を付け、記録そのものは残す
  expect(store.m.get(MOVED_KEY)).toBe("1");
  expect(store.m.get(MACHINES_KEY)).toBe(JSON.stringify(saved));

  // 次の起動では読まない（同じ記録があっても、もう移さない）
  const again = fakeNative(native.list());
  const r2 = await moveMachineRecords({
    api: again.api,
    store,
    config: native.list(),
  });
  expect(again.edits).toStrictEqual([]);
  expect(r2.machines).toStrictEqual(native.list());
});

test("もっと前の版の記録（つなぎ先の一覧）も移す", async () => {
  const store = mem({ [LEGACY_KEY]: JSON.stringify(["@local", "dev"]) });
  const native = fakeNative([]);
  const r = await moveMachineRecords({ api: native.api, store, config: [] });
  expect(r.machines).toStrictEqual([{ ssh: "dev", name: null, local: true }]);
});

test("記録が無い・store が無いときは何もしない", async () => {
  const config: ConfigMachine[] = [{ ssh: "a" }];
  const native = fakeNative(config);
  expect(
    await moveMachineRecords({ api: native.api, store: undefined, config }),
  ).toStrictEqual({ machines: config });
  const store = mem();
  expect(
    await moveMachineRecords({ api: native.api, store, config }),
  ).toStrictEqual({ machines: config });
  expect(native.edits).toStrictEqual([]);
});

test("config.local.toml に書けなければ止めて知らせ、印を付けない（次の起動でまた移す）", async () => {
  const saved = [{ target: "a" }, { target: "b", name: "ビー" }];
  const store = mem({ [MACHINES_KEY]: JSON.stringify(saved) });
  const native = fakeNative([], {
    fail: (e) =>
      e.kind === "add" && e.ssh === "b"
        ? { kind: "file", detail: "/c/config.local.toml: 書けません" }
        : undefined,
  });
  const r = await moveMachineRecords({ api: native.api, store, config: [] });
  expect(shown(fromConfig(r.machines))).toStrictEqual([["a", null]]);
  expect(r.problem?.title).toBe(
    "ウィンドウで足したマシンを config.local.toml に移せませんでした",
  );
  expect(r.problem?.error ?? "").toMatch(/書けません/);
  expect(r.problem?.error ?? "").toMatch(/今回は出していません：ビー/);
  expect(store.m.get(MOVED_KEY)).toBeUndefined();

  // 次の起動：移したもの（a）は設定ファイルにあるので、残り（b）だけを移す
  const next = fakeNative(native.list());
  const r2 = await moveMachineRecords({
    api: next.api,
    store,
    config: native.list(),
  });
  expect(r2.problem).toBeUndefined();
  expect(next.edits).toStrictEqual([{ kind: "add", ssh: "b", name: "ビー" }]);
  expect(store.m.get(MOVED_KEY)).toBe("1");
});

test("native 側の確かめで断られた 1 台は飛ばして続け、知らせる", async () => {
  const saved = [{ target: "a", name: "Local" }, { target: "b" }];
  const store = mem({ [MACHINES_KEY]: JSON.stringify(saved) });
  const native = fakeNative([], {
    fail: (e) =>
      e.kind === "add" && e.ssh === "a"
        ? { kind: "rejected", detail: "名前 Local は使えません" }
        : undefined,
  });
  const r = await moveMachineRecords({ api: native.api, store, config: [] });
  expect(shown(fromConfig(r.machines))).toStrictEqual([["b", null]]);
  expect(r.problem?.title).toBe(
    "ウィンドウで足したマシンのうち、config.local.toml に移さなかったものがあります",
  );
  expect(r.problem?.error ?? "").toMatch(/^Local: .*名前 Local は使えません/);
  expect(store.m.get(MOVED_KEY)).toBe("1");
});
