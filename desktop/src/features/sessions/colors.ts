// マシンごとの色（D4）。見出しと帯の左端の線、帯のアイコン、フォーカス中の帯の地に使う。
//
// 決め方：初めて一覧に出たマシンに、いま一覧に出ているマシンが使っていない候補のうち、
// 記録全体で使っている数がいちばん少ないもの（同じなら候補の順で先）を割り当てる。ホスト名から計算すると、マシンが 2〜3 台でも同じ色になることがあり見分けられないため。
// 割り当ては webview の localStorage に残し、再起動しても同じ色にする（消えたら割り当て直すだけ）。
// 記録の形は、つなぎ先（ssh の行き先か LOCAL）→ 候補の番号の JSON オブジェクト。

import type { KeyValueStore } from "../keyValueStore.ts";

/**
 * 色の候補。最初の 3 つは親 #271 のモック（「案：フラットな一覧」）の色。
 * 残りは、暗い地（#181b21）の上で同じくらいの明るさに見えるものを足した。
 */
export const MACHINE_COLORS: readonly string[] = [
  "#8fb4ff", // 青
  "#e5b567", // 黄土
  "#c49cff", // 紫
  "#7cc4b0", // 青緑
  "#f28b82", // 赤
  "#f0a3d0", // 桃
  "#a5d6a7", // 緑
  "#6fd3e0", // 水色
];

/** localStorage のキー。値はつなぎ先 → 候補の番号の JSON オブジェクト。 */
export const COLORS_KEY = "shijimi-editor.machineColors";

/** 記録を読む。無い・壊れている・読めないときは空。範囲外の番号は捨てる。 */
export function loadMachineColors(
  store: KeyValueStore | undefined,
): Record<string, number> {
  try {
    const raw = store?.getItem(COLORS_KEY);
    if (!raw) return {};
    const v: unknown = JSON.parse(raw);
    if (typeof v !== "object" || v === null || Array.isArray(v)) return {};
    const out: Record<string, number> = {};
    for (const [k, n] of Object.entries(v)) {
      if (Number.isInteger(n) && n >= 0 && n < MACHINE_COLORS.length) {
        out[k] = n as number;
      }
    }
    return out;
  } catch {
    return {};
  }
}

/**
 * 新しいマシンに割り当てる候補。いま一覧に出ているマシンが使っていない候補（active に無いもの）のうち、
 * 記録全体で使っている数がいちばん少ないもの（同じなら番号の小さいほう）。
 * 記録は消さないので、全体の数だけで選ぶと、これまでに候補の数より多くつないだあとに、
 * いま並んでいるマシンと同じ色になってしまう。どの候補も active にあれば、全体の数だけで選ぶ。
 */
function pick(assigned: Record<string, number>, active: Set<number>): number {
  const count = MACHINE_COLORS.map(() => 0);
  for (const n of Object.values(assigned)) count[n]++;
  const all = MACHINE_COLORS.map((_, i) => i);
  const free = all.filter((i) => !active.has(i));
  const cands = free.length > 0 ? free : all;
  let best = cands[0];
  for (const i of cands) if (count[i] < count[best]) best = i;
  return best;
}

/**
 * targets の色を返す（つなぎ先 → 色）。記録に無いものには targets の順に割り当て、記録に足して保存する。
 * 記録にあるものは変えない（つないでいないマシンの割り当ても残し、次につないだとき同じ色にする）。
 */
export function machineColors(
  store: KeyValueStore | undefined,
  targets: string[],
): Record<string, string> {
  const assigned = loadMachineColors(store);
  // targets のうち、もう色があるものの色（新しいマシンはこれと重ならないようにする）
  const active = new Set(
    targets.flatMap((t) => (assigned[t] !== undefined ? [assigned[t]] : [])),
  );
  let changed = false;
  for (const t of targets) {
    if (assigned[t] !== undefined) continue;
    assigned[t] = pick(assigned, active);
    active.add(assigned[t]);
    changed = true;
  }
  if (changed) {
    try {
      store?.setItem(COLORS_KEY, JSON.stringify(assigned));
    } catch {
      // 保存できなくても、今回は色が付く
    }
  }
  return Object.fromEntries(
    targets.map((t) => [t, MACHINE_COLORS[assigned[t]]]),
  );
}

if (import.meta.vitest) {
  const { expect, test } = import.meta.vitest;

  function mem(init?: string): KeyValueStore & { m: Map<string, string> } {
    const m = new Map<string, string>();
    if (init !== undefined) m.set(COLORS_KEY, init);
    return {
      m,
      getItem: (k) => m.get(k) ?? null,
      setItem: (k, v) => void m.set(k, v),
    };
  }

  test("記録が無い・壊れている・store が無いときは空。範囲外の番号は捨てる", () => {
    expect(loadMachineColors(mem())).toStrictEqual({});
    expect(loadMachineColors(mem("{"))).toStrictEqual({});
    expect(loadMachineColors(mem("[1]"))).toStrictEqual({});
    expect(loadMachineColors(undefined)).toStrictEqual({});
    expect(
      loadMachineColors(
        mem(JSON.stringify({ a: 1, b: -1, c: 1.5, d: "2", e: 99 })),
      ),
    ).toStrictEqual({ a: 1 });
  });

  test("初めてのマシンには、まだ使っていない色を候補の順に割り当てる", () => {
    const s = mem();
    expect(machineColors(s, ["dev-vm", "build", "@local"])).toStrictEqual({
      "dev-vm": MACHINE_COLORS[0],
      build: MACHINE_COLORS[1],
      "@local": MACHINE_COLORS[2],
    });
  });

  test("再起動しても同じ色（記録から読む）。つないでいないマシンの割り当ても残す", () => {
    const s = mem();
    machineColors(s, ["a", "b", "c"]);
    // 再起動して b だけつないだ
    expect(machineColors(s, ["b"])).toStrictEqual({ b: MACHINE_COLORS[1] });
    // 新しいマシンは、a・c と重ならない色
    expect(machineColors(s, ["d", "c"])).toStrictEqual({
      d: MACHINE_COLORS[3],
      c: MACHINE_COLORS[2],
    });
    expect(loadMachineColors(s)).toStrictEqual({ a: 0, b: 1, c: 2, d: 3 });
  });

  test("候補を使い切ったら、使っている数がいちばん少ないもの", () => {
    const n = MACHINE_COLORS.length;
    const init: Record<string, number> = {};
    for (let i = 0; i < n; i++) init[`m${i}`] = i;
    init.extra = 0; // 0 番だけ 2 台
    const s = mem(JSON.stringify(init));
    expect(machineColors(s, ["new"]).new).toBe(MACHINE_COLORS[1]);
  });

  test("記録に候補の数だけマシンがあっても、いま並んでいるマシンとは重ならない", () => {
    const init: Record<string, number> = {};
    MACHINE_COLORS.forEach((_, i) => (init[`h${i}`] = i));
    const s = mem(JSON.stringify(init));
    const c = machineColors(s, ["h0", "new"]);
    expect(c.h0).toBe(MACHINE_COLORS[0]);
    expect(c.new).toBe(MACHINE_COLORS[1]);
    // h1 も並べると、使っている数が同じなら番号の小さいほうから、h0・h1 の色を避ける
    const s2 = mem(JSON.stringify({ ...init, extra: 2 }));
    expect(machineColors(s2, ["h1", "h0", "new"]).new).toBe(MACHINE_COLORS[3]);
  });

  test("いま並んでいるマシンが候補を全部使っていたら、記録全体でいちばん少ないもの", () => {
    const init: Record<string, number> = {};
    MACHINE_COLORS.forEach((_, i) => (init[`m${i}`] = i));
    init.extra = 0;
    const s = mem(JSON.stringify(init));
    const targets = [...Object.keys(init), "new"];
    expect(machineColors(s, targets).new).toBe(MACHINE_COLORS[1]);
  });

  test("割り当てが変わらなければ書かない。保存できなくても色は返す", () => {
    let writes = 0;
    const s = mem(JSON.stringify({ a: 2 }));
    const counted: KeyValueStore = {
      getItem: s.getItem,
      setItem: (k, v) => {
        writes++;
        s.setItem(k, v);
      },
    };
    machineColors(counted, ["a"]);
    expect(writes).toBe(0);

    const broken: KeyValueStore = {
      getItem: () => null,
      setItem: () => {
        throw new Error("full");
      },
    };
    expect(machineColors(broken, ["x"])).toStrictEqual({
      x: MACHINE_COLORS[0],
    });
    expect(machineColors(undefined, ["x"])).toStrictEqual({
      x: MACHINE_COLORS[0],
    });
  });
}
