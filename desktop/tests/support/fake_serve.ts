// 機能の持ち物（compose.ts）をつなぐ、偽の native 側。つなぎ先（target）ごとに kisui serve の代わりを 1 つ持ち、JSON-RPC の要求に答える。
import { ErrorCode } from "../../src/infrastructure/rpc/message.ts";
import type {
  ProxyFlow,
  Workspace,
} from "../../src/infrastructure/rpc/protocol.ts";
import type { ConfigMachine } from "../../src/features/sessions/machines.ts";
import type {
  AskpassRequest,
  ClosedEvent,
  NativeApi,
} from "../../src/features/sessions/native.ts";
import type { TermDefaults } from "../../src/features/sessions/term_defaults.ts";
import { answerProxy, type ProxyScope } from "./fake_serve-proxy.ts";

/** マシン 1 台の kisui serve の代わり。ワークスペースの一覧と shj のフォーカスを持つ。 */
export interface FakeServe {
  workspaces: Workspace[];
  focus: string | null;
  /** 受けた要求のメソッド名（届いた順） */
  methods: string[];
  /** GUI へ知らせを送る */
  notify(method: string, params: unknown): void;
  /** proxy.start の答えより先に送る知らせ（答えの一覧を作ったあとに変わった通信。#409） */
  lateFlow?: ProxyFlow;
  /** プロキシに通している単位（#409。scope → 中身） */
  proxy: Map<string, ProxyScope>;
  /** 受けた proxy.release のパラメータ（#411。届いた順） */
  released: Record<string, unknown>[];
  /** 受けた proxy.relay のパラメータ（届いた順） */
  relayed: Record<string, unknown>[];
  /** 受けた workspace.create のパラメータ（届いた順） */
  created: Record<string, unknown>[];
  /** 受けた term.create のパラメータ（届いた順） */
  split: Record<string, unknown>[];
  /** 受けた pane.cwd のパラメータ（届いた順） */
  asked: Record<string, unknown>[];
}

/** 閉じると失うもの（ワークスペースの id → 理由）。force が無ければ、これを理由に閉じるのを断る */
export type Busy = Record<string, "running" | "unsaved">;

/** マシン 1 台の kisui serve の、初めの様子と答え方。 */
export interface ServeOptions {
  /** ワークスペースの id。ターミナルは 1 つずつ（`t-<id>`） */
  ids: string[];
  focus?: string;
  capabilities?: string[];
  busy?: Readonly<Busy>;
  /** workspace.closeCheck を知らない古い serve */
  noCloseCheck?: boolean;
  /** pane.cwd の答え（無ければ断る） */
  cwd?: string;
  /** term.create の dir を、無いフォルダだと断る */
  noDir?: boolean;
  /** closeOnExit のコマンドがすぐ終わる（返事より先に、できた知らせと消えた知らせを送る） */
  exitAtOnce?: boolean;
  /** つながるのを待たせる（済めばつながる。断れば、つながらない） */
  connecting?: Promise<void>;
  /** closeOnExit のコマンドが、作った返事のあと、そのタブへのフォーカスの返事より先に終わる */
  exitOnFocus?: boolean;
  /** workspace.focus の返事を待たせる（ワークスペースの id → 済めば返事をする。断れば、返事も断る） */
  focusWait?: Map<string, Promise<void>>;
  /** workspace.close の返事を待たせる（ワークスペースの id → 済めば閉じて返事をする） */
  closeWait?: Map<string, Promise<void>>;
  /** 閉じたワークスペースが一覧から消えた知らせを送らない（知らせが返事より遅れているとき） */
  silentClose?: boolean;
}

/** つなぎ先（target）ごとの ServeOptions */
export type Serves = Record<string, ServeOptions>;

/** 偽の native 側を作る。initial は、つなぎ先ごとの kisui serve の初めの様子（無いつなぎ先は、空の kisui serve）。 */
export function fakeNative(initial: Serves) {
  type Line = (e: { id: string; line: string }) => void;
  const lines: Line[] = [];
  const closeds: ((e: ClosedEvent) => void)[] = [];
  // ssh の質問の受け手（テストが質問を送る）
  const askeds: ((e: AskpassRequest) => void)[] = [];
  const serves = new Map<string, FakeServe>();
  const connOf = new Map<string, string>(); // 接続の id -> target
  let seq = 0;
  /** closeOnExit で作ったワークスペース */
  const closing = new Set<string>();
  const workspace = (id: string): Workspace => ({
    id,
    folder: null,
    kind: null,
    name: null,
    terms: [`t-${id}`],
    extras: [],
  });
  const serveOf = (target: string): FakeServe => {
    let s = serves.get(target);
    if (!s) {
      const init = initial[target] ?? { ids: [] };
      const emit = (obj: unknown) => {
        for (const [id, t] of connOf)
          if (t === target)
            lines.forEach((f) => f({ id, line: JSON.stringify(obj) }));
      };
      s = {
        workspaces: init.ids.map(workspace),
        focus: init.focus ?? null,
        methods: [],
        notify: (method, params) => emit({ jsonrpc: "2.0", method, params }),
        proxy: new Map(),
        released: [],
        relayed: [],
        created: [],
        split: [],
        asked: [],
      };
      serves.set(target, s);
    }
    return s;
  };
  // config.local.toml のマシン（Dialog で足す・名前を変える・外すと書き換わる）
  const machines: ConfigMachine[] = [];
  // config.local.toml に書けない（読み取り専用など）ふりをするか、書き終わるのを待たせるか
  const edit: { fail: boolean; wait?: Promise<void> } = { fail: false };
  // 設定ファイルの [server] の start_dir と shell（Dialog で変えると書き換わる。手で書き換えるふりもできる）
  const local: { terminal: TermDefaults } = { terminal: {} };
  const api: NativeApi = {
    listSshHosts: async () => ["host1"],
    configGui: async () => ({
      machines: machines.map((m) => ({ ...m })),
      browser: false,
      shortcuts: [],
      passkeyRejected: [],
      localTerminal: { ...local.terminal },
    }),
    editMachine: async (e) => {
      await edit.wait;
      if (edit.fail)
        throw { kind: "file", detail: "/c/config.local.toml: 書けません" };
      const at = machines.findIndex((m) => m.ssh === e.ssh);
      if (e.kind === "add")
        machines.push({ ssh: e.ssh, name: e.name, local: true });
      else if (e.kind === "rename")
        machines[at] = { ...machines[at], name: e.name };
      else if (e.kind === "terminal")
        machines[at] = {
          ...machines[at],
          startDir: e.startDir,
          shell: e.shell,
        };
      else machines.splice(at, 1);
      return machines.map((m) => ({ ...m }));
    },
    editLocalTerminal: async (e) => {
      if (edit.fail) throw { kind: "notexec", detail: e.shell };
      local.terminal = { ...e };
      return { ...e };
    },
    connect: async (id, target) => {
      await initial[target]?.connecting;
      connOf.set(id, target);
      serveOf(target);
      lines.forEach((f) => f({ id, line: "@@shj-rpc 1@@" }));
    },
    send: async (id, text) => {
      const target = connOf.get(id);
      if (target === undefined) return;
      const s = serveOf(target);
      const msg = JSON.parse(text);
      s.methods.push(msg.method);
      if (msg.id === undefined) return; // 通知
      const emit = (obj: unknown) =>
        queueMicrotask(() =>
          lines.forEach((f) => f({ id, line: JSON.stringify(obj) })),
        );
      const reply = (result: unknown) =>
        emit({ jsonrpc: "2.0", id: msg.id, result });
      const fail = (message: string) =>
        emit({ jsonrpc: "2.0", id: msg.id, error: { code: -32001, message } });
      switch (msg.method) {
        case "session.hello":
          reply({
            protocol: { major: 5, minor: 0 },
            encoding: "json",
            shj: { version: "1", commit: "x", channel: "stable" },
            serverId: `serve-${target}`,
            startedAt: "now",
            capabilities: initial[target]?.capabilities ?? [],
            workspaces: s.workspaces,
            rev: 1,
          });
          break;
        case "workspace.list":
          reply({ workspaces: s.workspaces, focus: s.focus });
          break;
        case "workspace.create": {
          s.created.push(msg.params);
          const w = workspace(`w${++seq}`);
          s.workspaces = [...s.workspaces, w];
          // 本物と同じく、一覧の知らせは返事と前後しうる。ここでは知らせを先に送る
          s.notify("workspace.changed", { added: [w] });
          if (msg.params.closeOnExit) closing.add(w.id);
          if (initial[target]?.exitAtOnce && msg.params.closeOnExit) {
            s.workspaces = s.workspaces.filter((x) => x.id !== w.id);
            s.notify("workspace.changed", { removed: [w.id] });
          }
          reply({ id: w.id });
          break;
        }
        case "term.create": {
          s.split.push(msg.params);
          if (initial[target]?.noDir && msg.params.dir !== undefined) {
            emit({
              jsonrpc: "2.0",
              id: msg.id,
              error: {
                code: -32602,
                message: "cannot start a terminal in the folder",
                data: { reason: "dir", why: "missing" },
              },
            });
            break;
          }
          const termId = `t${++seq}`;
          if (msg.params.proxy) {
            s.proxy.set(`pane:${termId}`, {
              port: 40000 + s.proxy.size,
              layers: ["http"],
              termId,
              flows: [],
            });
            const w = s.workspaces.find((x) => x.id === msg.params.workspaceId);
            if (w) {
              const next = { ...w, terms: [...w.terms, termId] };
              s.workspaces = s.workspaces.map((x) => (x === w ? next : x));
              s.notify("workspace.changed", { updated: [next] });
            }
          }
          reply({ termId, pid: 1, cwd: "/" });
          break;
        }
        case "pane.cwd": {
          s.asked.push(msg.params);
          const cwd = initial[target]?.cwd;
          if (cwd === undefined) fail("no such terminal pane");
          else reply({ cwd });
          break;
        }
        case "workspace.focus": {
          const answer = () => {
            if (
              initial[target]?.exitOnFocus &&
              closing.has(msg.params.id) &&
              s.workspaces.some((w) => w.id === msg.params.id)
            ) {
              s.workspaces = s.workspaces.filter((w) => w.id !== msg.params.id);
              s.notify("workspace.changed", { removed: [msg.params.id] });
            }
            if (!s.workspaces.some((w) => w.id === msg.params.id)) {
              fail(`no such workspace: ${msg.params.id}`);
              return;
            }
            s.focus = msg.params.id;
            reply({ rev: 2 });
          };
          const wait = initial[target]?.focusWait?.get(msg.params.id);
          // 待たせている間も、次の頼みは受ける（送る側は、前の send が済むまで次を送らない）
          if (wait) void wait.then(answer, (e) => fail(String(e)));
          else answer();
          break;
        }
        case "db.connections":
          reply({ connections: [], problems: [] });
          break;
        case "db.query":
          if (msg.params.sql.includes("nope")) fail("syntax error");
          else reply({ columns: [], rows: [], affected: 0, elapsedMs: 1 });
          break;
        case "workspace.closeCheck":
          if (initial[target]?.noCloseCheck) fail("no such method");
          else reply({ reason: initial[target]?.busy?.[msg.params.id] ?? "" });
          break;
        case "term.close": {
          const at = s.workspaces.find((w) =>
            w.terms.includes(msg.params.termId),
          );
          if (!at) {
            fail(`no such terminal: ${msg.params.termId}`);
            break;
          }
          const next = {
            ...at,
            terms: at.terms.filter((t) => t !== msg.params.termId),
          };
          s.workspaces = s.workspaces.map((w) => (w === at ? next : w));
          s.notify("workspace.changed", { updated: [next] });
          reply({});
          break;
        }
        case "workspace.close": {
          await initial[target]?.closeWait?.get(msg.params.id);
          if (!s.workspaces.some((w) => w.id === msg.params.id)) {
            fail(`no such workspace: ${msg.params.id}`);
            break;
          }
          const why = initial[target]?.busy?.[msg.params.id];
          if (
            why &&
            (!msg.params.force || (msg.params.keepUnsaved && why === "unsaved"))
          ) {
            emit({
              jsonrpc: "2.0",
              id: msg.id,
              error: {
                code: ErrorCode.Busy,
                message: "not closed",
                data: { reason: why },
              },
            });
            break;
          }
          s.workspaces = s.workspaces.filter((w) => w.id !== msg.params.id);
          if (s.focus === msg.params.id) s.focus = null;
          if (!initial[target]?.silentClose)
            s.notify("workspace.changed", { removed: [msg.params.id] });
          reply({});
          break;
        }
        case "session.ping":
        case "session.bye":
          reply({});
          break;
        default:
          if (msg.method.startsWith("proxy.")) answerProxy(s, msg, reply, fail);
          else fail(`not supported by the fake: ${msg.method}`);
      }
    },
    disconnect: async (id) => {
      connOf.delete(id);
    },
    askpassReply: async () => {},
    installPlan: async () => ({ version: "0", path: "p", release_url: "u" }),
    installRemote: async () => ({ path: "p", asset: "a", sha256: "h" }),
    installCancel: async () => {},
    onLine: async (f) => {
      lines.push(f);
      return () => void lines.splice(lines.indexOf(f), 1);
    },
    onClosed: async (f) => {
      closeds.push(f);
      return () => void closeds.splice(closeds.indexOf(f), 1);
    },
    onAskpass: async (f) => {
      askeds.push(f);
      return () => void askeds.splice(askeds.indexOf(f), 1);
    },
    onAskpassDone: async () => () => {},
  };
  /** native 側が ssh の質問を Window へ渡したふりをする。 */
  const ask = (e: AskpassRequest) => askeds.forEach((f) => f(e));
  return { api, serveOf, machines, edit, local, ask };
}
