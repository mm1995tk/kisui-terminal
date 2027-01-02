// Pane を作るマシン（空のタブの画面の empty.tsx の EmptyTab・machine_list.tsx と、ペインの Dialog で分けるときの panes_dialog.tsx）を target の文字列で持ち、次・前に動かすための計算。
// 選んでいる間に、ほかのマシンが切れて候補が縮んでも、選んでいたマシンのままにするため、位置では持たない。
// 選んでいたマシンそのものが切れても、ほかのマシンには替えない（#461。替えるのはユーザーが Tab や一覧で選んだときだけ）。

/** target の位置。候補に無ければ 0（先頭）。候補が 0 件でも 0 を返す（そのときは machines[0] が無い） */
export function machineIndex(
  targets: readonly string[],
  target: string | undefined,
): number {
  return Math.max(0, targets.indexOf(target ?? ""));
}

/** 開いたときに選んでおくマシン。initial が候補にあればそれ、無ければ先頭（候補が 0 件なら undefined） */
export function firstMachine(
  targets: readonly string[],
  initial: string | undefined,
): string | undefined {
  return initial !== undefined && targets.includes(initial)
    ? initial
    : targets[0];
}

/**
 * target の次（next）・前（prev）のマシンの target（端では回る）。候補が 0 件なら undefined。
 * target が候補に無い（切れた）ときは、next は先頭、prev は最後
 */
export function stepMachine(
  targets: readonly string[],
  target: string | undefined,
  to: "next" | "prev",
): string | undefined {
  const n = targets.length;
  if (n === 0) return undefined;
  const at = targets.indexOf(target ?? "");
  if (at < 0) return to === "next" ? targets[0] : targets[n - 1];
  const i = at + (to === "prev" ? -1 : 1);
  return targets[(i + n) % n];
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const ts = ["local", "devbox", "gpu"];

  it("target から位置を求める。候補に無ければ先頭、候補が 0 件でも 0", () => {
    expect(
      ["devbox", "gone", undefined].map((t) => machineIndex(ts, t)),
    ).toStrictEqual([1, 0, 0]);
    expect(machineIndex([], "local")).toBe(0);
  });

  it("開いたときは initial。候補に無ければ先頭、候補が 0 件なら undefined", () => {
    expect(
      ["devbox", "gone", undefined].map((t) => firstMachine(ts, t)),
    ).toStrictEqual(["devbox", "local", "local"]);
    expect(firstMachine([], "local")).toBeUndefined();
  });

  it.each([
    [ts, "local", "devbox", "gpu"],
    [ts, "gpu", "local", "devbox"],
    // 選んでいたマシンが切れて候補に無い
    [ts, "gone", "local", "gpu"],
    [ts, undefined, "local", "gpu"],
    // 候補が 0 件
    [[], "local", undefined, undefined],
  ] as const)("%j で %s の次と前", (targets, target, next, prev) => {
    expect(stepMachine(targets, target, "next")).toBe(next);
    expect(stepMachine(targets, target, "prev")).toBe(prev);
  });
}
