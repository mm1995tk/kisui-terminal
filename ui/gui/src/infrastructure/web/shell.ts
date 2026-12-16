// ShellApi のブラウザ版（kisui web。core/web）。Tauri の殻の代わりに、ページを配った kisui web と WebSocket で話す。
// 接続（kisui attach の起動と標準入出力）は kisui web の側が持ち、ここは 1 行ずつ運ぶだけ。
// まだ試作で、設定の書き込み・kisui を入れること・ssh のパスワードの質問は無い（断る）。

import type {
  AskpassRequest,
  ClosedEvent,
  ShellApi,
  Unlisten,
} from "../../features/sessions/shell.ts";

interface Reply {
  rid: number;
  result?: unknown;
  error?: string;
}
interface Event {
  ev: "line" | "closed";
  id: string;
  line?: string;
  code?: number | null;
  stderr?: string;
}

/** kisui web への 1 本の WebSocket。開く前に送ったものは、開くまで待たせる。 */
class Socket {
  private ws: WebSocket;
  private open: Promise<void>;
  private rid = 0;
  private readonly waiting = new Map<
    number,
    { resolve: (v: unknown) => void; reject: (e: Error) => void }
  >();
  readonly lines = new Set<(e: { id: string; line: string }) => void>();
  readonly closed = new Set<(e: ClosedEvent) => void>();

  constructor(url: string) {
    this.ws = new WebSocket(url);
    this.open = new Promise((resolve, reject) => {
      this.ws.addEventListener("open", () => resolve(), { once: true });
      this.ws.addEventListener(
        "error",
        () => reject(new Error("cannot reach kisui web")),
        { once: true },
      );
    });
    this.ws.addEventListener("message", (m) => this.receive(String(m.data)));
    this.ws.addEventListener("close", () => {
      for (const w of this.waiting.values())
        w.reject(new Error("connection to kisui web ended"));
      this.waiting.clear();
    });
  }

  private receive(text: string) {
    const msg = JSON.parse(text) as Reply | Event;
    if ("ev" in msg) {
      if (msg.ev === "line")
        for (const h of this.lines) h({ id: msg.id, line: msg.line ?? "" });
      else
        for (const h of this.closed)
          h({ id: msg.id, code: msg.code ?? null, stderr: msg.stderr ?? "" });
      return;
    }
    const w = this.waiting.get(msg.rid);
    if (!w) return;
    this.waiting.delete(msg.rid);
    if (msg.error !== undefined && msg.error !== "")
      w.reject(new Error(msg.error));
    else w.resolve(msg.result);
  }

  async call<T>(op: string, args: Record<string, string> = {}): Promise<T> {
    await this.open;
    const rid = ++this.rid;
    return new Promise<T>((resolve, reject) => {
      this.waiting.set(rid, {
        resolve: resolve as (v: unknown) => void,
        reject,
      });
      this.ws.send(JSON.stringify({ rid, op, ...args }));
    });
  }
}

function on<E>(set: Set<(e: E) => void>, h: (e: E) => void): Promise<Unlisten> {
  set.add(h);
  return Promise.resolve(() => set.delete(h));
}

const notYet = (what: string) => () =>
  Promise.reject(
    new Error(`${what} is not available in the browser version yet`),
  );

/** ページを配った kisui web につなぐ ShellApi。 */
export function webShell(loc: Location = location): ShellApi {
  const scheme = loc.protocol === "https:" ? "wss:" : "ws:";
  const sock = new Socket(`${scheme}//${loc.host}/ws`);
  return {
    listSshHosts: () => sock.call<string[]>("listSshHosts"),
    configGui: () => sock.call("configGui"),
    editMachine: notYet("editing machines"),
    editLocalTerminal: notYet("editing the terminal settings"),
    connect: (id, target) => sock.call("connect", { id, target }),
    send: (id, text) => sock.call("send", { id, text }),
    disconnect: (id) => sock.call("disconnect", { id }),
    askpassReply: () => Promise.resolve(),
    installPlan: notYet("installing kisui"),
    installRemote: notYet("installing kisui"),
    installCancel: () => Promise.resolve(),
    onLine: (h) => on(sock.lines, h),
    onClosed: (h) => on(sock.closed, h),
    onAskpass: (_h: (e: AskpassRequest) => void) => Promise.resolve(() => {}),
    onAskpassDone: () => Promise.resolve(() => {}),
  };
}

/** 設定ファイルの `ui-language`（kisui web が読む）。 */
export async function webUiLanguage(): Promise<string> {
  const r = await fetch("/api/ui-language");
  if (!r.ok) throw new Error(`ui-language: ${r.status}`);
  return (await r.text()).trim();
}

/** このページが Tauri の Window の中ではなく、ブラウザで開かれたか。 */
export function inBrowser(): boolean {
  return !("__TAURI_INTERNALS__" in globalThis);
}
