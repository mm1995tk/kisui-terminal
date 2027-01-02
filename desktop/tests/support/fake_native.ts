// 接続（Session）を通すテストで使う、偽の native 側（ssh と kisui serve の代わり）と、状態を待つ道具。
import type { AttachInfo } from "../../src/infrastructure/rpc/protocol.ts";
import type {
  ClosedEvent,
  NativeApi,
} from "../../src/features/sessions/native.ts";
import type {
  Session,
  SessionState,
} from "../../src/features/sessions/session.ts";

type Line = (e: { id: string; line: string }) => void;
type Refusal = { code: number; message: string; data?: unknown };

/** serverIds に書く、つながらない接続の終了コード */
const EXITS: Record<string, number> = { fail: 255, missing: 97, mistake: 78 };

/** 接続ごとに挙動を決められる偽の native 側。 */
export function fakeNative(opts: {
  serverIds: string[]; // n 回目の接続の serverId。"fail" なら ssh が終わる、"missing" なら kisui が無い（97）、"mistake" なら設定の誤り（78）
  /** 始まりの目印より前に出る行（ログインのときの挨拶など） */
  motd?: string[];
  installFails?: string; // 入れるのがこの理由で失敗する
  installHangs?: boolean; // 入れる処理が終わらない（取り消されるまで）
  pingReply?: () => boolean;
  /** ping にこのエラーで答える（引き継がれた後の not_owner など） */
  pingError?: () => Refusal | undefined;
  /** workspace.list で返すフォーカス */
  focus?: string | null;
  /** workspace.list が失敗する */
  listFails?: boolean;
  /** workspace.list の返事を、これが済むまで遅らせる（中身は、受けたときのもの） */
  listWait?: Promise<void>;
  /** kisui attach が目印のあとに名乗る自分の kisui（attach.info） */
  attach?: AttachInfo;
  /** serve の版。既定は version "1"・commit "x" */
  shj?: { version: string; commit: string };
  /** hello の capabilities */
  capabilities?: string[];
  /**
   * 引き継ぐ前の serve が話す major（既定は今の 5）。ほかの major の session.hello は incompatible_protocol で断る。
   * 引き継いだあとの serve は、今の major を話す
   */
  major?: number;
  /**
   * server.handover への答え。"ok" なら返事をして接続を閉じ、serve の版を attach の版にする。
   * エラーなら断る（serve の版は変わらない）。"drop" なら返事をせずに接続を閉じる、"silent" なら何も返さない
   */
  handover?: "ok" | "drop" | "silent" | Refusal;
  /** workspace.create・term.create・term.restart を、このシェルは実行できないと断る（invalid_params。data.reason は "shell"） */
  refuseShell?: string;
}) {
  const lines: Line[] = [];
  const closeds: ((e: ClosedEvent) => void)[] = [];
  const sent: { id: string; msg: any }[] = [];
  let n = 0;
  const targets: string[] = [];
  const disconnects: string[] = [];
  const installs: string[] = [];
  const cancels: string[] = [];
  const installIds: string[] = [];
  const hang: (() => void)[] = [];
  const serverOf = new Map<string, string>();
  let shj = opts.shj ?? { version: "1", commit: "x" };
  let handedOver = false;
  const say = (id: string, line: string) =>
    lines.forEach((f) => f({ id, line }));
  const emit = (id: string, obj: unknown) => say(id, JSON.stringify(obj));
  const exit = (id: string, code: number, stderr = "") =>
    closeds.forEach((f) => f({ id, code, stderr }));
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
      targets.push(target);
      const sid = opts.serverIds[Math.min(n, opts.serverIds.length - 1)];
      n++;
      const code = EXITS[sid];
      if (code !== undefined) {
        queueMicrotask(() => exit(id, code, "refused"));
        return;
      }
      serverOf.set(id, sid);
      for (const line of [...(opts.motd ?? []), "@@shj-rpc 1@@"]) say(id, line);
      if (opts.attach)
        emit(id, {
          jsonrpc: "2.0",
          method: "attach.info",
          params: opts.attach,
        });
    },
    send: async (id, text) => {
      const msg = JSON.parse(text);
      sent.push({ id, msg });
      const answer = (r: { result: unknown } | { error: Refusal }) =>
        queueMicrotask(() => emit(id, { jsonrpc: "2.0", id: msg.id, ...r }));
      const reply = (result: unknown) => answer({ result });
      const refuse = (error: Refusal) => answer({ error });
      switch (msg.method) {
        case "session.hello": {
          const speaks = handedOver ? 5 : (opts.major ?? 5);
          const asked = msg.params.protocol.major;
          if (asked !== speaks) {
            refuse({
              code: -32001,
              message: `incompatible protocol: server speaks major ${speaks}, client major ${asked}`,
              data: { protocol: { major: speaks, minor: 0 } },
            });
            break;
          }
          reply({
            protocol: { major: speaks, minor: 0 },
            encoding: "json",
            shj: { ...shj, channel: "stable" },
            serverId: serverOf.get(id),
            startedAt: "now",
            capabilities: opts.capabilities ?? [],
            workspaces: [{ id: `w-${serverOf.get(id)}` }],
            rev: 3,
          });
          break;
        }
        case "workspace.list":
          if (opts.listFails) {
            refuse({ code: -32000, message: "list failed" });
            break;
          }
          void Promise.resolve(opts.listWait).then(() =>
            reply({
              workspaces: [{ id: `w-${serverOf.get(id)}` }],
              focus: opts.focus ?? null,
            }),
          );
          break;
        case "workspace.focus":
          if (msg.params.id === "nope")
            refuse({ code: -32001, message: "no such workspace: nope" });
          else reply({ rev: 9 });
          break;
        case "session.ping": {
          const error = opts.pingError?.();
          if (error) refuse(error);
          else if (opts.pingReply?.() ?? true) reply({});
          break;
        }
        case "server.handover": {
          const h = opts.handover ?? "ok";
          if (h === "drop") queueMicrotask(() => exit(id, 0));
          else if (h === "ok") {
            reply({ pid: 42 });
            handedOver = true;
            // 古い serve は返事のあと接続を閉じる。新しい serve は attach と同じ版
            if (opts.attach)
              shj = {
                version: opts.attach.version,
                commit: opts.attach.commit,
              };
            setTimeout(() => exit(id, 0));
          } else if (h !== "silent") refuse(h);
          break;
        }
        case "workspace.create":
        case "term.create":
        case "term.restart":
          if (opts.refuseShell !== undefined)
            refuse({
              code: -32602,
              message: `the shell is not a file that can be run: ${opts.refuseShell}`,
              data: { reason: "shell", shell: opts.refuseShell },
            });
          else
            reply(
              msg.method === "workspace.create"
                ? { id: "w-new", termId: "t-new" }
                : { termId: "t-new", pid: 1, cwd: "/" },
            );
          break;
        case "app.send":
        case "gws.set":
        case "session.bye":
          reply({});
          break;
      }
    },
    disconnect: async (id) => void disconnects.push(id),
    askpassReply: async () => {},
    onLine: async (f) => {
      lines.push(f);
      return () => void lines.splice(lines.indexOf(f), 1);
    },
    onClosed: async (f) => {
      closeds.push(f);
      return () => void closeds.splice(closeds.indexOf(f), 1);
    },
    onAskpass: async () => () => {},
    installPlan: async () => ({
      version: "0.0.0",
      path: "~/.cache/kisui-terminal/0.0.0/kisui",
      release_url: "https://example.invalid/r",
    }),
    installCancel: async (id) => void cancels.push(id),
    installRemote: async (id, target) => {
      if (opts.installHangs) {
        installIds.push(id);
        return new Promise((_, rej) =>
          hang.push(() => rej(new Error("cancelled"))),
        );
      }
      installs.push(target);
      if (opts.installFails) throw new Error(opts.installFails);
      // 入れたので、次からは kisui がある
      opts.serverIds.splice(0, opts.serverIds.length, "A");
      n = 0;
      return { path: "p", asset: "a", sha256: "h" };
    },
    onAskpassDone: async () => () => {},
  };
  return {
    api,
    sent,
    /** 送った要求・通知 method の params（送った順） */
    params: (method: string) =>
      sent.filter((x) => x.msg.method === method).map((x) => x.msg.params),
    /** つないだ行き先（つないだ順） */
    targets,
    disconnects,
    installs,
    cancels,
    installIds,
    hang,
    say,
    emit,
    /** kisui serve からの知らせが、最後につないだ接続に届く */
    notify(method: string, params: unknown) {
      emit(connectedId({ sent }), { jsonrpc: "2.0", method, params });
    },
    /** ssh が切れた。id を省くと、最後につないだもの */
    drop: (id = connectedId({ sent })) => exit(id, 255),
    /** 行と切断を聞いている数 */
    listeners: () => lines.length + closeds.length,
    get connects() {
      return n;
    },
  };
}

export const fast = { delays: [5], pingIntervalMs: 1000, pingTimeoutMs: 1000 };

/** s の状態が pred に合うまで待つ。pred は、状態の種類か、判定の関数。 */
export function waitFor<K extends SessionState["kind"]>(
  s: Session,
  pred: K | ((st: SessionState) => boolean),
): Promise<Extract<SessionState, { kind: K }>> {
  const ok = (st: SessionState): st is Extract<SessionState, { kind: K }> =>
    typeof pred === "string" ? st.kind === pred : pred(st);
  return new Promise((resolve, reject) => {
    if (ok(s.state)) return resolve(s.state);
    const t = setTimeout(
      () => reject(new Error(`timeout; state=${JSON.stringify(s.state)}`)),
      2000,
    );
    const off = s.onState((st) => {
      if (ok(st)) {
        clearTimeout(t);
        off();
        resolve(st);
      }
    });
  });
}

/** 切れて、つなぎ直すまで待つ。 */
export async function reconnected(s: Session): Promise<void> {
  await waitFor(s, "reconnecting");
  await waitFor(s, "connected");
}

/** 最後に session.hello を送った接続の id */
export const connectedId = (f: {
  sent: readonly { id: string; msg: any }[];
}): string => f.sent.filter((x) => x.msg.method === "session.hello").at(-1)!.id;
