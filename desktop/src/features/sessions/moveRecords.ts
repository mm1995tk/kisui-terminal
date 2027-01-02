// 前の版が webview の localStorage に記録した「Window で足したマシン」を、この版で最初に起動したときに config.local.toml に移す。
// 移したあとは記録を読まない（MOVED_KEY に印を付ける）。記録そのものは消さずに残す（前の版に戻したときに、そのまま使えるように）。
//
// 移すマシンは、前の版のサイドバーに出ていたものだけ（mergeMachines と同じ決まり）：
// - 設定ファイル（config.toml・config.local.toml）に同じ ssh の行き先のマシンがあれば、設定ファイルのものを残し、記録は移さない。
// - 名前（無ければ ssh の行き先）が設定ファイルのマシンと重なる記録は、前の版でも出ていなかったので移さない。
// 並びは記録の順で、設定ファイルのマシンの後ろに続く（前の版のサイドバーと同じ並び）。
//
// config.local.toml に書けない（読み取り専用・壊れている、など）ときは、そこで止め、印を付けない（次の起動でまた移す）。
// そのときは、移せなかったマシンを知らせに出す。native 側の確かめで断られた 1 台（使えない名前など）は飛ばして続け、知らせに出す。
// 起動のとき、Dialog を出す前に 1 度だけ呼ぶ（views/main-window/page.tsx）。

import { T } from "../../i18n/index.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import type { Problem } from "../problem.ts";
import {
  isMachineEditError,
  loadMachines,
  machineEditError,
  type ConfigMachine,
  type Machine,
} from "./machines.ts";
import type { NativeApi } from "./native.ts";
import type { MachineEditError } from "./machines.ts";
import type { MachineEdit } from "./native.ts";

/** 記録を config.local.toml に移し終えた印（localStorage のキー。値は "1"）。 */
export const MOVED_KEY = "kisui-terminal.machinesMoved";

/** 記録のうち、config.local.toml に移すマシン（前の版のサイドバーに出ていたもの）。 */
export function recordsToMove(
  config: ConfigMachine[],
  saved: Machine[],
): Machine[] {
  const labels = new Set(config.map((c) => c.name || c.ssh));
  return saved.filter(
    (m) =>
      !config.some((c) => c.ssh === m.target) &&
      !labels.has(m.name ?? m.target),
  );
}

/**
 * 前の版の記録を config.local.toml に移し、移したあとのマシンの一覧（native 側の config_gui の machines と同じ形）を返す。
 * 移せなかったマシンがあれば、知らせ（problem）も返す。移すものが無ければ、config をそのまま返す。
 */
export async function moveMachineRecords(deps: {
  api: Pick<NativeApi, "editMachine">;
  store: KeyValueStore | undefined;
  config: ConfigMachine[];
}): Promise<{ machines: ConfigMachine[]; problem?: Problem }> {
  const { api, store } = deps;
  let machines = deps.config;
  if (!store) return { machines };
  try {
    if (store.getItem(MOVED_KEY)) return { machines };
  } catch {
    return { machines };
  }
  const todo = recordsToMove(machines, loadMachines(store));
  const skipped: string[] = [];
  for (const [i, m] of todo.entries()) {
    try {
      machines = await api.editMachine({
        kind: "add",
        ssh: m.target,
        name: m.name ?? null,
      });
    } catch (e) {
      const why = machineEditError(e);
      if (isRefusedEntry(e)) {
        // この 1 台だけが使えない（名前の重なりなど）。飛ばして続ける
        skipped.push(`${m.name ?? m.target}: ${why}`);
        continue;
      }
      // ファイルに書けない。残りは次の起動でまた移す（印を付けない）
      const left = todo
        .slice(i)
        .map((x) => x.name ?? x.target)
        .join(", ");
      return {
        machines,
        problem: {
          title: T("machine.move.failed.title"),
          error: `${why}\n${T("machine.move.failed.left", { machines: left })}`,
        },
      };
    }
  }
  try {
    store.setItem(MOVED_KEY, "1");
  } catch {
    // 印を書けなくても、次の起動では移したマシンが設定ファイルにあるので、同じものは移さない
  }
  return skipped.length === 0
    ? { machines }
    : {
        machines,
        problem: {
          title: T("machine.move.skipped.title"),
          error: skipped.join("\n"),
        },
      };
}

/** その 1 台だけが断られた（ファイルは書ける）。 */
function isRefusedEntry(e: unknown): boolean {
  return (
    isMachineEditError(e) &&
    (e.kind === "exists" || e.kind === "entry" || e.kind === "rejected")
  );
}

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");
  const { fromConfig, LEGACY_KEY, MACHINES_KEY } =
    await import("./machines.ts");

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
  const shown = (list: Machine[]) =>
    list.map((m) => [m.target, m.name ?? null]);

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
}
