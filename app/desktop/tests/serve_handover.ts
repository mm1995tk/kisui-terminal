// 新しい版の kisui serve への切り替え（#8）を、つなぐ → 頼む → つなぎ直すまで通して確かめる（偽の native 側と kisui serve の上で）。
import { describe, expect, it } from "vitest";

import {
  Session,
  type SessionOptions,
  type SessionState,
} from "../src/features/sessions/session.ts";
import type { AttachInfo } from "../src/infrastructure/rpc/protocol.ts";
import {
  fakeNative,
  fast,
  reconnected,
  waitFor,
} from "./support/fake_native.ts";

/** Window と同じ版の kisui（serve は version "1"・commit "x"） */
const attach: AttachInfo = {
  executable: "/opt/kisui-2/kisui",
  version: "2",
  commit: "y",
  channel: "stable",
  env: { KISUI_SHJ_DIR: "/opt/kisui-2/shj" },
};
const can = { attach, capabilities: ["server.handover"] };

/** serve につなぎ、状態が want になるまで待つ。states は、通った状態の全部。 */
async function start<K extends "connected" | "failed">(
  want: K,
  serve: Omit<Parameters<typeof fakeNative>[0], "serverIds">,
  opts: SessionOptions = {},
) {
  const f = fakeNative({ serverIds: ["A"], ...serve });
  const s = new Session(f.api, "h", { ...fast, ...opts });
  const states: SessionState[] = [];
  s.onState((st) => states.push(st));
  s.start();
  const state = await waitFor(s, want);
  return { f, s, states, state, asked: () => f.params("server.handover") };
}
const count = (states: SessionState[], kind: SessionState["kind"]) =>
  states.filter((x) => x.kind === kind).length;

describe("serve の版が、Window の kisui と違うとき", () => {
  it("聞かずに切り替えを頼み、resume でつなぎ直す。古い serve では connected にならない", async () => {
    const { f, s, states, state, asked } = await start("connected", can);
    expect(state.hello.shj.version).toBe("2");
    expect(state.handoverError).toBeUndefined();
    expect(asked()).toStrictEqual([
      { executable: attach.executable, env: attach.env },
    ]);
    expect(
      states.some((x) => x.kind === "connecting" && x.switching === true),
    ).toBe(true);
    expect(count(states, "connected")).toBe(1);
    expect(f.params("session.hello").map((p) => p.resume)).toStrictEqual([
      undefined,
      { serverId: "A", rev: 3 },
    ]);
    await s.close();
  });

  it("断られたら、理由を持って、古い serve のまま使う。切れてつなぎ直しても、もう一度は頼まない", async () => {
    const { f, s, state, asked } = await start("connected", {
      ...can,
      handover: { code: -32603, message: "exec format error" },
    });
    expect(state.hello.shj.version).toBe("1");
    expect(state.handoverError).toMatch(/exec format error/);
    expect(
      await s.request("app.send", {
        workspaceId: "w-A",
        id: "a",
        messages: [],
      }),
    ).toStrictEqual({});
    f.drop();
    await reconnected(s);
    expect(asked().length).toBe(1);
    expect(f.connects).toBe(2);
    await s.close();
  });

  it.each([
    ["返事の前に切れた", "drop"],
    ["返事が来ないまま時間切れになった", "silent"],
  ] as const)(
    "%sら、切り替え中の表示を外して普通につなぎ直し、もう一度は頼まない",
    async (_, handover) => {
      const { f, s, states, state, asked } = await start(
        "connected",
        { ...can, handover },
        { handoverTimeoutMs: 20 },
      );
      expect(state.hello.shj.version).toBe("1");
      expect(state.handoverError).toBeUndefined();
      expect(asked().length).toBe(1);
      expect(f.connects).toBe(2);
      const after = states.filter((x) => "reason" in x && x.reason !== "");
      expect(after.length).toBeGreaterThan(0);
      for (const x of after) expect(x).not.toHaveProperty("switching");
      await s.close();
    },
  );
});

describe("serve が 1 つ前の major しか話せないとき（#552）", () => {
  it("その major で通し直して切り替えだけを頼み、新しい serve に今の major でつなぐ", async () => {
    const { f, s, states, state } = await start("connected", {
      ...can,
      major: 4,
    });
    expect(state.hello.shj.version).toBe("2");
    expect(
      f.params("session.hello").map((p) => p.protocol.major),
    ).toStrictEqual([5, 4, 5]);
    expect(count(states, "connected")).toBe(1);
    expect(
      f.sent.filter((x) => x.id === f.sent[0]!.id).map((x) => x.msg.method),
    ).toStrictEqual(["session.hello", "session.hello", "server.handover"]);
    await s.close();
  });

  it.each([
    [
      "断られた",
      { ...can, handover: { code: -32603, message: "exec format error" } },
      /incompatible protocol[^]*exec format error/,
    ],
    [
      "serve が頼みを知らない",
      { attach, capabilities: [] },
      /incompatible protocol/,
    ],
    [
      "attach が名乗らない",
      { capabilities: can.capabilities },
      /incompatible protocol/,
    ],
  ])(
    "切り替えられなければ（%s）、その serve は使わず、理由を出して failed になり、つなぎ直しを繰り返さない",
    async (_, serve, want) => {
      const { f, s, states, state } = await start("failed", {
        ...serve,
        major: 4,
      });
      expect(state.message).toMatch(want);
      expect(count(states, "connected")).toBe(0);
      expect(s.connection).toBeUndefined();
      expect(f.connects).toBe(1);
      await s.close();
    },
  );
});
