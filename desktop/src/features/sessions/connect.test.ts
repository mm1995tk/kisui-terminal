import { describe, expect, it } from "vitest";

import type { AskpassRequest, ClosedEvent, NativeApi } from "./native.ts";
import {
  connectShj,
  ConnectError,
  PREVIOUS_MAJOR,
  PROTOCOL,
  ConfigMistakeError,
  ShjMissingError,
} from "./connect.ts";

type Handlers = {
  line: ((e: { id: string; line: string }) => void)[];
  closed: ((e: ClosedEvent) => void)[];
  askpass: ((e: AskpassRequest) => void)[];
};

function fakeApi(
  onConnect: (h: Handlers, id: string, target: string) => void,
  /** serve が話す major（既定は Window と同じ）。違う major の session.hello は incompatible_protocol で断る */
  serveMajor: number = PROTOCOL.major,
) {
  const h: Handlers = { line: [], closed: [], askpass: [] };
  const sent: { id: string; text: string }[] = [];
  const connects: { id: string; target: string }[] = [];
  const disconnects: string[] = [];
  const reg = <T>(list: T[], f: T) => {
    list.push(f);
    return Promise.resolve(() => {
      list.splice(list.indexOf(f), 1);
    });
  };
  const api: NativeApi = {
    listSshHosts: async () => [],
    configGui: async () => ({
      machines: [],
      browser: false,
      shortcuts: [],
      passkeyRejected: [],
    }),
    editMachine: async () => [],
    editLocalTerminal: async () => ({}),
    connect: async (id, target) => {
      connects.push({ id, target });
      onConnect(h, id, target);
    },
    send: async (id, text) => {
      sent.push({ id, text });
      const msg = JSON.parse(text);
      if (msg.method === "session.bye") {
        queueMicrotask(() =>
          h.line.forEach((f) =>
            f({
              id,
              line: JSON.stringify({ jsonrpc: "2.0", id: msg.id, result: {} }),
            }),
          ),
        );
      }
      if (
        msg.method === "session.hello" &&
        msg.params.protocol.major !== serveMajor
      ) {
        queueMicrotask(() =>
          h.line.forEach((f) =>
            f({
              id,
              line: JSON.stringify({
                jsonrpc: "2.0",
                id: msg.id,
                error: {
                  code: -32001,
                  message: `incompatible protocol: server speaks major ${serveMajor}`,
                  data: { protocol: { major: serveMajor, minor: 1 } },
                },
              }),
            }),
          ),
        );
      } else if (msg.method === "session.hello") {
        queueMicrotask(() =>
          h.line.forEach((f) =>
            f({
              id,
              line: JSON.stringify({
                jsonrpc: "2.0",
                id: msg.id,
                result: {
                  protocol: { major: serveMajor, minor: 0 },
                  encoding: "json",
                  shj: { version: "1", commit: "x", channel: "stable" },
                  serverId: "s",
                  startedAt: "now",
                  capabilities: [],
                  workspaces: [],
                  rev: 0,
                },
              }),
            }),
          ),
        );
      }
    },
    disconnect: async (id) => {
      disconnects.push(id);
    },
    askpassReply: async () => {},
    onLine: (f) => reg(h.line, f),
    onClosed: (f) => reg(h.closed, f),
    onAskpass: (f) => reg(h.askpass, f),
    installPlan: async () => ({
      version: "0.0.0",
      path: "p",
      release_url: "u",
    }),
    installRemote: async () => ({ path: "p", asset: "a", sha256: "h" }),
    installCancel: async () => {},
    onAskpassDone: async () => () => {},
  };
  return { api, h, sent, connects, disconnects };
}

describe("connectShj", () => {
  it("目印より前（motd）を捨てて session.hello が通る", async () => {
    const f = fakeApi((h, id) => {
      for (const line of ["Welcome to host", "@@shj-rpc 1@@"])
        h.line.forEach((fn) => fn({ id, line }));
    });
    const c = await connectShj(f.api, "myhost", { id: "t1" });
    expect(f.connects[0].target).toBe("myhost");
    expect(c.hello.serverId).toBe("s");
    expect(JSON.parse(f.sent[0].text).method).toBe("session.hello");
    // 受けられる通知の印を名乗る（serve は、印の無い Window には window.run・mic.start を送らない）
    expect(JSON.parse(f.sent[0].text).params.capabilities).toStrictEqual([
      "window.run",
      "mic",
      "app.over",
      "workspace.noTerminal",
    ]);
    // 他の接続の行は無視する
    f.h.line.forEach((fn) => fn({ id: "other", line: "{garbage" }));
    await c.close();
    expect(f.disconnects.includes("t1")).toBeTruthy();
    expect(f.h.line.length, "聞くのをやめている").toBe(0);
  });

  it("1 つ前の major の serve には、その major で session.hello を通し直し、切り替え用の接続の印を付ける（#552）", async () => {
    const mark = (h: Handlers, id: string) =>
      h.line.forEach((fn) => fn({ id, line: "@@shj-rpc 1@@" }));
    const same = fakeApi(mark);
    const c0 = await connectShj(same.api, "h", { id: "s0" });
    expect(c0.incompatible).toBeUndefined();
    expect(JSON.parse(same.sent[0].text).params.protocol).toStrictEqual(
      PROTOCOL,
    );
    await c0.close();

    const old = fakeApi(mark, PREVIOUS_MAJOR);
    const c1 = await connectShj(old.api, "h", { id: "s1" });
    const hellos = old.sent
      .map((x) => JSON.parse(x.text))
      .filter((m) => m.method === "session.hello");
    expect(hellos.map((m) => m.params.protocol.major)).toStrictEqual([
      PROTOCOL.major,
      PREVIOUS_MAJOR,
    ]);
    expect(c1.incompatible ?? "").toMatch(/incompatible protocol/);
    expect(c1.hello.protocol.major).toBe(PREVIOUS_MAJOR);
    await c1.close();

    // それより古い major・新しい major の serve には、つながらない
    for (const major of [PREVIOUS_MAJOR - 1, PROTOCOL.major + 1]) {
      const f = fakeApi(mark, major);
      await expect(
        connectShj(f.api, "h", { id: `s${major}` }),
      ).rejects.toSatisfy(
        (e: unknown) =>
          e instanceof ConnectError && /incompatible protocol/.test(e.message),
      );
      expect(
        f.sent.filter((x) => JSON.parse(x.text).method === "session.hello")
          .length,
      ).toBe(1);
    }
  });

  it("ssh が終わって失敗したら標準エラー付きの ConnectError", async () => {
    const f = fakeApi((h, id) => {
      queueMicrotask(() =>
        h.closed.forEach((fn) =>
          fn({ id, code: 255, stderr: "Permission denied (publickey)." }),
        ),
      );
    });
    await expect(connectShj(f.api, "badhost", { id: "t2" })).rejects.toSatisfy(
      (e: unknown) =>
        e instanceof ConnectError && e.stderr.includes("Permission denied"),
    );
    expect(f.h.line.length).toBe(0);
    expect(f.h.closed.length).toBe(0);
  });

  it("ローカルも同じ流れ", async () => {
    const f = fakeApi((h, id) =>
      h.line.forEach((fn) => fn({ id, line: "@@shj-rpc 1@@" })),
    );
    const c = await connectShj(f.api, "@local", { id: "t3" });
    expect(f.connects[0].target).toBe("@local");
    await c.close();
  });

  it("リモートのシェルが 97 で終わったら ShjMissingError（ssh の 255 とは別）", async () => {
    const f = fakeApi((h, id) => {
      queueMicrotask(() =>
        h.closed.forEach((fn) => fn({ id, code: 97, stderr: "" })),
      );
    });
    await expect(connectShj(f.api, "nohost", { id: "t4" })).rejects.toSatisfy(
      (e: unknown) => e instanceof ShjMissingError && e instanceof ConnectError,
    );
  });

  it("ローカルの 97 は ShjMissingError にしない（入れる先がない）", async () => {
    const f = fakeApi((h, id) => {
      queueMicrotask(() =>
        h.closed.forEach((fn) => fn({ id, code: 97, stderr: "" })),
      );
    });
    await expect(connectShj(f.api, "@local", { id: "t5" })).rejects.toSatisfy(
      (e: unknown) =>
        e instanceof ConnectError && !(e instanceof ShjMissingError),
    );
  });

  it("設定に誤りがあって終わったら（78）、理由を持つ ConfigMistakeError", async () => {
    const f = fakeApi((h, id) => {
      queueMicrotask(() =>
        h.closed.forEach((fn) => fn({ id, code: 78, stderr: "idle: 誤り" })),
      );
    });
    await expect(connectShj(f.api, "@local", { id: "t6" })).rejects.toSatisfy(
      (e: unknown) =>
        e instanceof ConfigMistakeError && e.stderr.includes("idle: 誤り"),
    );
  });
});
