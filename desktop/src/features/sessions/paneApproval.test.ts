import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { ALLOW_DELAY_MS } from "../allowDelay.ts";
import {
  anyAskEach,
  askPaneOp,
  askPaneOpen,
  cancelPaneApproval,
  cancelPaneApprovalsFrom,
  canAllowPaneApproval,
  currentPaneApproval,
  markAskEach,
  mustAskEach,
  resetPaneApprovals,
} from "./paneApproval.ts";

const open = (id: string, from: string) =>
  askPaneOpen({
    kind: "open",
    id,
    from,
    workspace: "w",
    isNew: false,
    name: "a",
    cwd: "",
    argv: [],
  });

describe("別のマシンからの頼みを、人に聞く", () => {
  beforeEach(() =>
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
  );
  afterEach(() => {
    resetPaneApprovals();
    vi.useRealTimers();
  });

  it("頼みは 1 つずつ、来た順に出す。答えたら次を出す", async () => {
    const a = open("r1", "dev");
    const b = askPaneOp({
      kind: "op",
      id: "r2",
      from: "dev",
      cmd: "send",
      pane: "a",
      text: "ls",
    });
    const first = currentPaneApproval();
    expect(first?.id).toBe("r1");
    vi.advanceTimersByTime(ALLOW_DELAY_MS);
    if (first?.kind === "open") first.resolve("allow-ask");
    expect(await a).toBe("allow-ask");
    const second = currentPaneApproval();
    expect(second?.id).toBe("r2");
    vi.advanceTimersByTime(ALLOW_DELAY_MS);
    if (second?.kind === "op") second.resolve(true);
    expect(await b).toBe(true);
    expect(currentPaneApproval()).toBeUndefined();
  });

  it("出したばかりの頼み（取り下げで替わった直後を含む）を許す答えは効かず、断る答えは効く", async () => {
    const a = open("r1", "dev");
    const b = open("r2", "dev");
    vi.advanceTimersByTime(ALLOW_DELAY_MS);
    expect(canAllowPaneApproval()).toBe(true);
    cancelPaneApproval("dev", "r1");
    expect(await a).toBe("deny");
    const shown = currentPaneApproval();
    expect(shown?.id).toBe("r2");
    expect(canAllowPaneApproval()).toBe(false);
    if (shown?.kind === "open") shown.resolve("allow");
    expect(currentPaneApproval()).toBe(shown);
    vi.advanceTimersByTime(ALLOW_DELAY_MS - 1);
    if (shown?.kind === "open") shown.resolve("allow-ask");
    expect(currentPaneApproval()).toBe(shown);
    vi.advanceTimersByTime(1);
    expect(canAllowPaneApproval()).toBe(true);
    if (shown?.kind === "open") shown.resolve("allow");
    expect(await b).toBe("allow");

    const c = askPaneOp({
      kind: "op",
      id: "r3",
      from: "dev",
      cmd: "keys",
      pane: "a",
      keys: ["Enter"],
    });
    const op = currentPaneApproval();
    if (op?.kind === "op") op.resolve(true);
    expect(currentPaneApproval()).toBe(op);
    if (op?.kind === "op") op.resolve(false);
    expect(await c).toBe(false);
  });

  it("取り下げた頼みは、断ったことにして片付ける（同じマシンの、その id だけ）", async () => {
    const a = open("r1", "dev");
    const b = open("r1", "build");
    const c = open("r2", "dev");
    cancelPaneApproval("dev", "r1");
    expect(await a).toBe("deny");
    expect(currentPaneApproval()?.from).toBe("build");
    cancelPaneApprovalsFrom("dev");
    expect(await c).toBe("deny");
    vi.advanceTimersByTime(ALLOW_DELAY_MS);
    const left = currentPaneApproval();
    if (left?.kind === "open") left.resolve("allow");
    expect(await b).toBe("allow");
  });

  it("「毎回聞く」は、そのペインと、そこから作られたペインに当たる", () => {
    expect(anyAskEach()).toBe(false);
    markAskEach("sid", "t8");
    expect(anyAskEach()).toBe(true);
    expect(mustAskEach("sid", "t8", [])).toBe(true);
    expect(mustAskEach("sid", "t9", ["t8"])).toBe(true);
    expect(mustAskEach("sid", "t10", ["t3", "t8", "t9"])).toBe(true);
    expect(mustAskEach("sid", "t5", [])).toBe(false);
    expect(mustAskEach("sid", "t5", ["t3"])).toBe(false);
    // serve が替われば（id が同じでも）別のペイン
    expect(mustAskEach("other", "t8", [])).toBe(false);
  });
});
