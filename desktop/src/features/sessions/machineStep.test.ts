import { describe, expect, it } from "vitest";

import { firstMachine, machineIndex, stepMachine } from "./machineStep.ts";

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
