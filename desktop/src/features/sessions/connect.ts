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
