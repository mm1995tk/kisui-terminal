// 前の版が webview の localStorage に記録した「Window で足したマシン」を、この版で最初に起動したときに config.local.toml に移す。
// 移したあとは記録を読まない（MOVED_KEY に印を付ける）。記録そのものは消さずに残す（前の版に戻したときに、そのまま使えるように）。
//
// 移すマシンは、前の版のサイドバーに出ていたものだけ：
// - 設定ファイル（config.toml・config.local.toml）に同じ ssh の行き先のマシンがあれば、設定ファイルのものを残し、記録は移さない。
// - 名前（無ければ ssh の行き先）が設定ファイルのマシンと重なる記録は、前の版でも出ていなかったので移さない。
// 並びは記録の順で、設定ファイルのマシンの後ろに続く（前の版のサイドバーと同じ並び）。
//
// config.local.toml に書けない（読み取り専用・壊れている、など）ときは、そこで止め、印を付けない（次の起動でまた移す）。
// そのときは、移せなかったマシンを知らせに出す。native 側の確かめで断られた 1 台（使えない名前など）は飛ばして続け、知らせに出す。
// 起動のとき、Dialog を出す前に 1 度だけ呼ぶ（views/main_window/page.tsx）。

import { T } from "../../i18n/index.ts";
import type { KeyValueStore } from "../key_value_store.ts";
import type { Problem } from "../problem.ts";
import {
  isMachineEditError,
  machineEditError,
  targetProblem,
  type ConfigMachine,
  type Machine,
} from "./machines.ts";
import type { NativeApi } from "./native.ts";

/** 前の版の、Window で足したマシンの記録（localStorage のキー。値は Machine の JSON 配列）。config.local.toml に移すときだけ読む。 */
const MACHINES_KEY = "shijimi-editor.machines";
/** もっと前の版の記録のキー（つなぎ先の JSON 配列）。MACHINES_KEY が無いときだけ、移すために読む。 */
const LEGACY_KEY = "shijimi-editor.lastTargets";

/** 記録を config.local.toml に移し終えた印（localStorage のキー。値は "1"）。 */
const MOVED_KEY = "kisui-terminal.machinesMoved";

function parse(raw: string | null | undefined): Machine[] | undefined {
  if (!raw) return undefined;
  try {
    const v: unknown = JSON.parse(raw);
    return Array.isArray(v) ? parseList(v) : undefined;
  } catch {
    return undefined;
  }
}

/** 配列の中から、使える行き先のマシンだけを取り出す（重なりは先のものを残す）。 */
function parseList(v: unknown[]): Machine[] {
  const out: Machine[] = [];
  for (const x of v) {
    if (typeof x !== "object" || x === null) continue;
    const { target, name } = x as { target?: unknown; name?: unknown };
    if (typeof target !== "string" || targetProblem(target) !== undefined)
      continue;
    if (out.some((m) => m.target === target)) continue;
    out.push(
      typeof name === "string" && name !== "" ? { target, name } : { target },
    );
  }
  return out;
}

/** 前の版の記録を読む。無い・壊れている・読めないときは空（MACHINES_KEY が無ければ、LEGACY_KEY の記録を読む）。 */
function loadMachines(store: KeyValueStore | undefined): Machine[] {
  try {
    const cur = parse(store?.getItem(MACHINES_KEY));
    if (cur) return cur;
    const old = store?.getItem(LEGACY_KEY);
    if (old) {
      const v: unknown = JSON.parse(old);
      if (Array.isArray(v)) {
        return parseList(
          v
            .filter((t): t is string => typeof t === "string")
            .map((target) => ({ target })),
        );
      }
    }
  } catch {
    // 読めなければ空
  }
  return [];
}

/** 記録のうち、config.local.toml に移すマシン（前の版のサイドバーに出ていたもの）。 */
function recordsToMove(config: ConfigMachine[], saved: Machine[]): Machine[] {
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
  const { describe, expect, it } = import.meta.vitest;
  const { setLang } = await import("../../i18n/index.ts");
  const { memoryStore } =
    await import("../../../tests/support/memory_store.ts");
  const { LOCAL } = await import("./native.ts");
  type MachineEdit = import("./native.ts").MachineEdit;
  type MachineEditError = import("./machines.ts").MachineEditError;

  setLang("ja");

  /** native 側の代わり。config.toml（base）と config.local.toml を持ち、足すと config.local.toml に書く。fail が理由を返したら断る。 */
  function fakeConfig(
    base: ConfigMachine[],
    fail: (ssh: string) => MachineEditError | undefined = () => undefined,
  ) {
    const local: ConfigMachine[] = [];
    const edits: MachineEdit[] = [];
    const list = (): ConfigMachine[] => [...base, ...local];
    const api = {
      async editMachine(e: MachineEdit): Promise<ConfigMachine[]> {
        if (e.kind !== "add") throw new Error("not used");
        edits.push(e);
        const err = fail(e.ssh);
        if (err) throw err;
        local.push({ ssh: e.ssh, name: e.name, local: true });
        return list();
      },
    };
    return {
      edits,
      /** 起動のときに 1 度だけ呼ぶところ */
      start: (store: KeyValueStore | undefined) =>
        moveMachineRecords({ api, store, config: list() }),
    };
  }

  const saved = (...list: unknown[]) =>
    memoryStore({ [MACHINES_KEY]: JSON.stringify(list) });

  describe("前の版の記録を読む", () => {
    it.each([
      ["無い", {}, []],
      ["壊れている", { [MACHINES_KEY]: "{" }, []],
      ["配列でない", { [MACHINES_KEY]: '{"a":1}' }, []],
      [
        "もっと前の版の記録（つなぎ先の一覧）だけ",
        { [LEGACY_KEY]: JSON.stringify([LOCAL, "dev", "-x", "db"]) },
        [{ target: "dev" }, { target: "db" }],
      ],
      [
        "両方（空でも、新しい方を使う）",
        { [LEGACY_KEY]: '["dev"]', [MACHINES_KEY]: "[]" },
        [],
      ],
    ] as [string, Record<string, string>, Machine[]][])(
      "%s",
      (_, init, want) => {
        expect(loadMachines(memoryStore(init))).toStrictEqual(want);
      },
    );

    it("使えない行き先と重なりは捨てる", () => {
      const store = saved(
        { target: "a", name: "エー" },
        { target: "a", name: "x" },
        { target: "-oProxyCommand=x" },
        { target: LOCAL },
        { target: 1 },
        "b",
      );
      expect(loadMachines(store)).toStrictEqual([
        { target: "a", name: "エー" },
      ]);
    });
  });

  describe("config.local.toml に移す", () => {
    it("設定ファイルのマシンと行き先・名前が重なるもののほかを、記録の順に足す。次の起動ではもう移さず、記録は残す", async () => {
      const store = saved(
        { target: "a", name: "エー" },
        { target: "dev-vm", name: "古い名前" }, // 行き先が重なる
        { target: "x", name: "dev" }, // 名前が重なる
        { target: "b" },
      );
      const before = store.m.get(MACHINES_KEY);
      const c = fakeConfig([{ ssh: "dev-vm", name: "dev" }]);
      const moved = {
        machines: [
          { ssh: "dev-vm", name: "dev" },
          { ssh: "a", name: "エー", local: true },
          { ssh: "b", name: null, local: true },
        ],
      };
      expect(await c.start(store)).toStrictEqual(moved);
      expect(store.m.get(MACHINES_KEY)).toBe(before);
      expect(await c.start(store)).toStrictEqual(moved);
      expect(c.edits.length).toBe(2);
    });

    it("記録が無い・store が無いときは何もしない", async () => {
      const c = fakeConfig([{ ssh: "a" }]);
      for (const store of [undefined, memoryStore()])
        expect(await c.start(store)).toStrictEqual({
          machines: [{ ssh: "a" }],
        });
      expect(c.edits).toStrictEqual([]);
    });

    it("ファイルに書けなければ止めて知らせ、残りは次の起動でまた移す", async () => {
      const store = saved({ target: "a" }, { target: "b", name: "ビー" });
      let broken = true;
      const c = fakeConfig([], (ssh) =>
        broken && ssh === "b"
          ? { kind: "file", detail: "/c/config.local.toml: 書けません" }
          : undefined,
      );
      const r = await c.start(store);
      expect(r.machines.map((m) => m.ssh)).toStrictEqual(["a"]);
      expect(r.problem?.title).toBe(
        "ウィンドウで足したマシンを config.local.toml に移せませんでした",
      );
      expect(r.problem?.error).toMatch(
        /書けません[^]*今回は出していません：ビー/,
      );

      broken = false;
      const next = await c.start(store);
      expect(next.problem).toBeUndefined();
      expect(next.machines.map((m) => m.ssh)).toStrictEqual(["a", "b"]);
      expect(store.m.get(MOVED_KEY)).toBe("1");
    });

    it("native 側の確かめで断られた 1 台は飛ばして続け、知らせる", async () => {
      const store = saved({ target: "a", name: "Local" }, { target: "b" });
      const c = fakeConfig([], (ssh) =>
        ssh === "a"
          ? { kind: "rejected", detail: "名前 Local は使えません" }
          : undefined,
      );
      const r = await c.start(store);
      expect(r.machines.map((m) => m.ssh)).toStrictEqual(["b"]);
      expect(r.problem?.title).toBe(
        "ウィンドウで足したマシンのうち、config.local.toml に移さなかったものがあります",
      );
      expect(r.problem?.error).toMatch(/^Local: .*名前 Local は使えません/);
      expect(store.m.get(MOVED_KEY)).toBe("1");
    });
  });
}
