// Pane を作るマシン（空のタブの画面の EmptyTab.tsx・MachineList.tsx と、ペインの Dialog で分けるときの PanesDialog.tsx）を target の文字列で持ち、次・前に動かすための計算。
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
  const { describe, expect, it } = import.meta.vitest;

  describe("選んでいるマシンを、target で動かす", () => {
    const ts = ["local", "devbox", "gpu"];

    it("target から位置を求める。候補に無ければ先頭、候補が 0 件でも 0", () => {
      expect(machineIndex(ts, "devbox")).toBe(1);
      expect(machineIndex(ts, "gone")).toBe(0);
      expect(machineIndex(ts, undefined)).toBe(0);
      expect(machineIndex([], "local")).toBe(0);
    });

    it("開いたときは initial。候補に無ければ先頭、候補が 0 件なら undefined", () => {
      expect(firstMachine(ts, "devbox")).toBe("devbox");
      expect(firstMachine(ts, "gone")).toBe("local");
      expect(firstMachine(ts, undefined)).toBe("local");
      expect(firstMachine([], "local")).toBeUndefined();
    });

    it("次・前に替える（端では回る）", () => {
      expect(stepMachine(ts, "local", "next")).toBe("devbox");
      expect(stepMachine(ts, "gpu", "next")).toBe("local");
      expect(stepMachine(ts, "local", "prev")).toBe("gpu");
    });

    it("ほかのマシンが切れて候補が縮んでも、選んでいたマシンのまま", () => {
      expect(stepMachine(["devbox", "gpu"], "gpu", "next")).toBe("devbox");
    });

    it("選んでいたマシンが切れて候補に無いときは、次は先頭・前は最後", () => {
      expect(stepMachine(ts, "gone", "next")).toBe("local");
      expect(stepMachine(ts, "gone", "prev")).toBe("gpu");
      expect(stepMachine(ts, undefined, "next")).toBe("local");
    });

    it("候補が 0 件なら、替えても NaN にならず undefined", () => {
      expect(stepMachine([], "local", "next")).toBeUndefined();
      expect(stepMachine([], undefined, "prev")).toBeUndefined();
    });
  });
}
