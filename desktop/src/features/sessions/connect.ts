// kisui につなぐ。native 側に子プロセス（ssh か kisui attach）を起動させ、その標準入出力を Client に載せ、
// session.hello を通す。

import { Client, type Transport } from "../../infrastructure/rpc/client.ts";
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import {
  WINDOW_CAPABILITIES,
  type AttachInfo,
  type HelloResult,
} from "../../infrastructure/rpc/protocol.ts";
import {
  EXIT_CONFIG,
  EXIT_KISUI_MISSING,
  LOCAL,
  type NativeApi,
  type Unlisten,
} from "./native.ts";
import type { AskpassRequest, ClosedEvent } from "./native.ts";

export const GUI_NAME = "kisui-terminal";
export const GUI_VERSION = "0.0.0";

/** Window が話すプロトコルの版（docs/design/gui-protocol.md の 3 章）。major が違う kisui serve とは話せない。 */
export const PROTOCOL = { major: 5, minor: 0 } as const;

/**
 * 1 つ前の major。この major しか話せない kisui serve（Window より古い版が動き続けている）には、この major で session.hello を
 * 通し直す。新しい版への切り替え（server.handover）を頼むためだけで、ほかの要求は送らない（Connection.incompatible）。
 * 切り替えが済めば、新しい serve に PROTOCOL でつなぎ直す。こうしないと、major を上げた版に更新するたびに、動いている serve を
 * ユーザーが手で終わらせることになる（シェルも消える）。
 */
export const PREVIOUS_MAJOR = 4;

export interface Connection {
  id: string;
  client: Client;
  hello: HelloResult;
  /**
   * kisui attach が名乗った自分の kisui（attach.info）。GUI と同じ版の kisui なので、serve の版と違えば
   * これで引き継ぎを頼む。名乗らなかった（SHIJIMI_REMOTE_KISUI で指した古い kisui など）ときは無い。
   */
  attach?: AttachInfo;
  /**
   * つないだ kisui serve は 1 つ前の major（PREVIOUS_MAJOR）しか話せない。値は、PROTOCOL の session.hello を serve が断った理由。
   * この接続は、新しい版への切り替え（server.handover）を頼むためだけに使う。hello の workspaces などは、前の major の形なので読まない。
   */
  incompatible?: string;
  /** session.bye を送って閉じる（shj とシェルは止まらない）。 */
  close(): Promise<void>;
}

export class ConnectError extends Error {
  /** ssh / attach の標準エラー出力の最後の数行 */
  readonly stderr: string;
  constructor(message: string, stderr = "") {
    super(stderr ? `${message}\n${stderr}` : message);
    this.name = "ConnectError";
    this.stderr = stderr;
  }
}

/**
 * リモートに kisui が無い（ssh は通ったが、入れる場所に実行ファイルが無い）。
 * ユーザーに聞いてから入れる（設計書 3 章）。つなぎ直しを繰り返さず、聞く段階に進むための印。
 */
export class ShjMissingError extends ConnectError {
  constructor(stderr = "") {
    super("kisui is not installed on the remote", stderr);
    this.name = "ShjMissingError";
  }
}

/** 設定に間違いがあって kisui serve が起動できない。つなぎ直しても同じなので、繰り返さずに理由（stderr）を出すための印。 */
export class ConfigMistakeError extends ConnectError {
  constructor(stderr = "") {
    super("kisui serve did not start", stderr);
    this.name = "ConfigMistakeError";
  }
}

/** session.hello を断った理由 e が「serve は 1 つ前の major（PREVIOUS_MAJOR）を話す」か。 */
function speaksPreviousMajor(e: unknown): e is RpcError {
  if (!(e instanceof RpcError) || e.code !== ErrorCode.IncompatibleProtocol)
    return false;
  const p = (e.data as { protocol?: { major?: unknown } } | undefined)
    ?.protocol;
  return p?.major === PREVIOUS_MAJOR;
}

/**
 * session.hello を通す。今の major（PROTOCOL）で送り、serve が 1 つ前の major しか話せなければ、その major で送り直す
 * （切り替えを頼むため。incompatible は、今の major の hello を serve が断った理由。Connection.incompatible）。
 * ほかの理由で断られたら投げる。
 */
async function helloWithFallback(
  client: Client,
  resume: { serverId: string; rev: number } | undefined,
): Promise<{ hello: HelloResult; incompatible?: string }> {
  const sayHello = (major: number) =>
    client.request("session.hello", {
      protocol: { major, minor: major === PROTOCOL.major ? PROTOCOL.minor : 0 },
      client: { name: GUI_NAME, version: GUI_VERSION, kind: "web" },
      encoding: ["json"],
      capabilities: [...WINDOW_CAPABILITIES],
      ...(resume ? { resume } : {}),
    });
  try {
    return { hello: await sayHello(PROTOCOL.major) };
  } catch (e) {
    if (!speaksPreviousMajor(e)) throw e;
    // 断られた hello は、serve の状態を変えていない
    return { hello: await sayHello(PREVIOUS_MAJOR), incompatible: e.message };
  }
}

let counter = 0;
/** 接続（と入れる処理）の id。native 側のイベントと、askpass の質問の宛先になる。 */
export function newId(): string {
  counter += 1;
  return `c${Date.now().toString(36)}-${counter}`;
}

/** native 側への書き込みを順番どおりにする（invoke は並べ替わりうる）。 */
function makeTransport(api: NativeApi, id: string): Transport {
  let tail: Promise<void> = Promise.resolve();
  return {
    write(text) {
      tail = tail.then(() => api.send(id, text)).catch(() => {});
    },
    close() {
      void api.disconnect(id).catch(() => {});
    },
  };
}

/**
 * target（ssh のホスト名か LOCAL）につなぎ、session.hello の結果まで進める。
 * 失敗したら ConnectError（ssh が出した標準エラー付き）。
 */
export async function connectShj(
  api: NativeApi,
  target: string,
  opts: {
    id?: string;
    /** つなぎ直し。同じ serverId なら shj の状態が残っている（設計書 3 章） */
    resume?: { serverId: string; rev: number };
    onDiscard?: (reason: string, line: string) => void;
  } = {},
): Promise<Connection> {
  const id = opts.id ?? newId();
  const unlisten: Unlisten[] = [];
  const cleanup = () => {
    for (const u of unlisten.splice(0)) u();
  };
  const transport = makeTransport(api, id);
  const client = new Client(transport, { onDiscard: opts.onDiscard });

  // 先に聞き始める（起動直後の出力を取りこぼさない）
  unlisten.push(
    await api.onLine((e) => {
      if (e.id === id) client.feed(e.line + "\n");
    }),
  );
  let stderr = "";
  let exitCode = null as number | null;
  unlisten.push(
    await api.onClosed((e) => {
      if (e.id !== id) return;
      stderr = e.stderr;
      exitCode = e.code;
      client.close(
        e.code == null
          ? "connection ended"
          : `connection ended (exit ${e.code})`,
      );
    }),
  );
  client.onClose(cleanup);
  // attach は目印のすぐあと（hello の返事より前）に名乗る
  let attach: AttachInfo | undefined;
  const offAttach = client.on("attach.info", (p) => {
    if (typeof p?.executable === "string" && p.executable !== "") attach = p;
  });

  try {
    await api.connect(id, target);
    const { hello, incompatible } = await helloWithFallback(
      client,
      opts.resume,
    );
    offAttach();
    return {
      id,
      client,
      hello,
      ...(attach ? { attach } : {}),
      ...(incompatible !== undefined ? { incompatible } : {}),
      async close() {
        try {
          await Promise.race([
            client.request("session.bye", {}),
            new Promise((r) => setTimeout(r, 1000)), // 返事が来なくても閉じる
          ]);
        } catch {
          // すでに切れている
        }
        client.close("closed by GUI");
      },
    };
  } catch (e) {
    // 閉じる通知より先に失敗が来ることがあるので、標準エラーが届くのを少し待つ
    if (!client.isClosed) client.close();
    await new Promise((r) => setTimeout(r, 0));
    const msg = e instanceof Error ? e.message : String(e);
    cleanup();
    // 終了コード 97 は、リモートのシェルが「kisui が無い」と返したとき。ssh 自身の失敗（255 など）とは別。
    // LOCAL は ssh を挟まないので対象外
    if (target !== LOCAL && exitCode === EXIT_KISUI_MISSING) {
      throw new ShjMissingError(stderr);
    }
    if (exitCode === EXIT_CONFIG) throw new ConfigMistakeError(stderr);
    throw new ConnectError(msg, stderr);
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
                line: JSON.stringify({
                  jsonrpc: "2.0",
                  id: msg.id,
                  result: {},
                }),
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
            e instanceof ConnectError &&
            /incompatible protocol/.test(e.message),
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
      await expect(
        connectShj(f.api, "badhost", { id: "t2" }),
      ).rejects.toSatisfy(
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
        (e: unknown) =>
          e instanceof ShjMissingError && e instanceof ConnectError,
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
}
