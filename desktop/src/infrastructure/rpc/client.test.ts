// プロトコルのクライアントのテスト。Node 組み込みのテストランナーで回す（npm test）。
import { assert, describe, expect, it } from "vitest";

import { Client, type Transport } from "./client.ts";
import {
  ConnectionClosedError,
  ErrorCode,
  MARKER,
  RpcError,
  parseMessage,
} from "./message.ts";
import { hasCapability } from "./protocol.ts";

class FakeTransport implements Transport {
  sent: Record<string, unknown>[] = [];
  closed = false;
  write(text: string): void {
    this.sent.push(JSON.parse(text) as Record<string, unknown>);
  }
  close(): void {
    this.closed = true;
  }
}

function setup(opts: { waitForMarker?: boolean } = { waitForMarker: false }) {
  const t = new FakeTransport();
  const discards: string[] = [];
  const c = new Client(t, { ...opts, onDiscard: (r) => discards.push(r) });
  return { t, c, discards };
}

const line = (o: unknown) => JSON.stringify(o) + "\n";

describe("要求と応答の対応", () => {
  it("id で対応づけ、順番が前後しても取り違えない", async () => {
    const { t, c } = setup();
    const a = c.request("server.info", {});
    const b = c.request("workspace.list", {});
    expect(t.sent.length).toBe(2);
    expect(t.sent[0].jsonrpc).toBe("2.0");
    expect(t.sent[0].method).toBe("server.info");
    expect(t.sent[1].method).toBe("workspace.list");
    expect(t.sent[0].id).not.toBe(t.sent[1].id);

    // b の返事が先に来る
    c.feed(
      line({
        jsonrpc: "2.0",
        id: t.sent[1].id,
        result: { workspaces: [], focus: null },
      }),
    );
    c.feed(line({ jsonrpc: "2.0", id: t.sent[0].id, result: { pid: 7 } }));
    expect(await b).toStrictEqual({ workspaces: [], focus: null });
    expect(await a).toStrictEqual({ pid: 7 });
  });

  it("エラー応答は RpcError で失敗する", async () => {
    const { t, c } = setup();
    const p = c.request("term.close", { termId: "t1" });
    c.feed(
      line({
        jsonrpc: "2.0",
        id: t.sent[0].id,
        error: { code: -32003, message: "no such terminal" },
      }),
    );
    await expect(p).rejects.toSatisfy((e: unknown) => {
      assert(e instanceof RpcError);
      expect(e.code).toBe(ErrorCode.NotFound);
      expect(e.codeName).toBe("not_found");
      return true;
    });
  });

  it("待っていない id の応答は捨てる", async () => {
    const { c, discards } = setup();
    c.feed(line({ jsonrpc: "2.0", id: 999, result: {} }));
    c.feed(
      line({
        jsonrpc: "2.0",
        id: null,
        error: { code: -32700, message: "parse error" },
      }),
    );
    expect(discards.length).toBe(2);
  });

  it("接続が閉じたら待っていた要求は ConnectionClosedError で失敗し、以後の要求も失敗する", async () => {
    const { c, t } = setup();
    const p = c.request("session.ping", {});
    let closedWith: string | undefined;
    c.onClose((r) => (closedWith = r));
    c.close("eof");
    await expect(p).rejects.toThrow(ConnectionClosedError);
    await expect(c.request("session.ping", {})).rejects.toThrow(
      ConnectionClosedError,
    );
    expect(closedWith).toBe("eof");
    expect(t.closed).toBe(true);
  });

  it("要求の形は JSON-RPC 2.0", () => {
    const { c, t } = setup();
    void c.request("workspace.rename", { id: "w1", name: "a" });
    expect(t.sent[0]).toStrictEqual({
      jsonrpc: "2.0",
      id: t.sent[0].id,
      method: "workspace.rename",
      params: { id: "w1", name: "a" },
    });
  });
});

describe("通知", () => {
  it("通知を種類ごとに受け取り、外すと届かない", () => {
    const { c } = setup();
    const got: unknown[] = [];
    const off = c.on("pane.show", (p) => got.push(p));
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "pane.show",
        params: { workspaceId: "hi" },
      }),
    );
    off();
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "pane.show",
        params: { workspaceId: "later" },
      }),
    );
    expect(got).toStrictEqual([{ workspaceId: "hi" }]);
  });

  it("知らない通知は無視する（onAny には見える）", () => {
    const { c, discards } = setup();
    const seen: string[] = [];
    c.onAny((m) => seen.push(m));
    c.feed(line({ jsonrpc: "2.0", method: "future.thing", params: { x: 1 } }));
    expect(seen).toStrictEqual(["future.thing"]);
    expect(discards).toStrictEqual([]);
  });

  it("受け取る側が例外を投げても、続きの通知を処理する", () => {
    const { c, discards } = setup();
    const got: string[] = [];
    c.on("pane.show", () => {
      throw new Error("boom");
    });
    c.on("notify", (p) => got.push(p.text));
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "pane.show",
        params: { workspaceId: "w1" },
      }),
    );
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "notify",
        params: { level: "info", text: "ok" },
      }),
    );
    expect(got).toStrictEqual(["ok"]);
    expect(discards.length).toBe(1);
  });

  it("kisui-terminal からの通知は id を付けずに送る", () => {
    const { c, t } = setup();
    c.notify("term.ack", { termId: "t1", seq: 5 });
    expect(t.sent[0]).toStrictEqual({
      jsonrpc: "2.0",
      method: "term.ack",
      params: { termId: "t1", seq: 5 },
    });
  });

  it("shj からの要求には method_not_found を返す", () => {
    const { c, t } = setup();
    c.feed(line({ jsonrpc: "2.0", id: 1, method: "future.ask", params: {} }));
    expect(t.sent[0].id).toBe(1);
    expect((t.sent[0].error as { code: number }).code).toBe(
      ErrorCode.MethodNotFound,
    );
  });
});

describe("1 行 1 メッセージ", () => {
  it("途中で切れた入力をためて、改行でつなぐ", () => {
    const { c } = setup();
    const got: string[] = [];
    c.on("notify", (p) => got.push(p.text));
    const l = line({
      jsonrpc: "2.0",
      method: "notify",
      params: { level: "info", text: "日本語\nの中の改行" },
    });
    const bytes = l.length;
    c.feed(l.slice(0, 10));
    c.feed(l.slice(10, bytes - 1));
    expect(got).toStrictEqual([]);
    c.feed("\n");
    expect(got).toStrictEqual(["日本語\nの中の改行"]);
  });

  it("1 回に複数行来ても、CRLF でも、空行があっても読む", () => {
    const { c } = setup();
    const got: string[] = [];
    c.on("notify", (p) => got.push(p.text));
    const m = (text: string) =>
      JSON.stringify({
        jsonrpc: "2.0",
        method: "notify",
        params: { level: "i", text },
      });
    c.feed(`${m("a")}\r\n\n${m("b")}\n${m("c")}`);
    expect(got).toStrictEqual(["a", "b"]);
  });

  it("読めない行は捨てて、続きを読む", () => {
    const { c, discards } = setup();
    const got: string[] = [];
    c.on("notify", (p) => got.push(p.text));
    c.feed("not json\n");
    c.feed(line({ jsonrpc: "1.0", method: "notify" }));
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "notify",
        params: { level: "i", text: "ok" },
      }),
    );
    expect(got).toStrictEqual(["ok"]);
    expect(discards.length).toBe(2);
  });
});

describe("始まりの目印", () => {
  it("目印より前の行は、JSON に見えるものも含めて捨てる", async () => {
    const { c, t } = setup({ waitForMarker: true });
    const got: string[] = [];
    c.on("notify", (p) => got.push(p.text));
    expect(c.isReady).toBe(false);

    c.feed("Welcome to host (motd)\n");
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "notify",
        params: { level: "i", text: "before" },
      }),
    );
    expect(got).toStrictEqual([]);
    expect(c.isReady).toBe(false);

    c.feed(MARKER + "\n");
    expect(c.isReady).toBe(true);
    c.feed(
      line({
        jsonrpc: "2.0",
        method: "notify",
        params: { level: "i", text: "after" },
      }),
    );
    expect(got).toStrictEqual(["after"]);

    const p = c.request("session.ping", {});
    c.feed(line({ jsonrpc: "2.0", id: t.sent[0].id, result: {} }));
    await p;
  });

  it("目印が途中で切れて届いても、CRLF でも見つける", () => {
    const { c } = setup({ waitForMarker: true });
    c.feed("motd\r\n@@shj-");
    expect(c.isReady).toBe(false);
    c.feed("rpc 1@@\r\n");
    expect(c.isReady).toBe(true);
  });

  it("目印と同じ塊に続きが付いていても、続きは読む", () => {
    const { c } = setup({ waitForMarker: true });
    const got: string[] = [];
    c.on("notify", (p) => got.push(p.text));
    c.feed(
      `junk\n${MARKER}\n` +
        line({
          jsonrpc: "2.0",
          method: "notify",
          params: { level: "i", text: "x" },
        }),
    );
    expect(got).toStrictEqual(["x"]);
  });

  it("目印が来ないまま閉じたら、要求は失敗する", async () => {
    const { c } = setup({ waitForMarker: true });
    const p = c.request("session.hello", {
      protocol: { major: 5, minor: 0 },
      client: { name: "t", version: "0", kind: "web" },
      encoding: ["json"],
    });
    c.close("eof before marker");
    await expect(p).rejects.toThrow(ConnectionClosedError);
  });
});

describe("メッセージの読み取り", () => {
  it("id が null の要求は通知として読む", () => {
    const m = parseMessage('{"jsonrpc":"2.0","id":null,"method":"x"}');
    expect("id" in m).toBe(false);
  });

  it("形が標準に合わないものは断る", () => {
    expect(() => parseMessage("[]")).toThrow();
    expect(() => parseMessage('{"jsonrpc":"2.0"}')).toThrow();
    expect(() =>
      parseMessage('{"jsonrpc":"2.0","id":{},"method":"x"}'),
    ).toThrow();
    expect(() =>
      parseMessage('{"jsonrpc":"2.0","id":1,"error":{"code":"x"}}'),
    ).toThrow();
  });
});

describe("capabilities", () => {
  it("あるものだけ true", () => {
    const hello = { capabilities: ["term", "tree"] };
    expect(hasCapability(hello, "tree")).toBe(true);
    expect(hasCapability(hello, "msgpack")).toBe(false);
  });
});
