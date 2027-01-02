// 機能の持ち物のつなぎ（compose.ts）を、偽の native 側（kisui serve の代わり）で動かして確かめる（#313）。
// 動きは機能ごとの controller に分かれているので、controller の境目をまたぐ流れ
// （接続の知らせ → フォーカス、作る・閉じる → 移る、タブ → ブラウザのページ、ペインの中のコマンドの頼み → 画面）が、つないだあとも通ることを見る。
// 画面（.tsx）は DOM が無いと描けないので、画面の側に頼むこと（FeatureUi）は、呼ばれたことを覚えるだけの偽物にする。
import {
  afterEach,
  assert,
  describe,
  expect,
  it,
  onTestFinished,
  vi,
} from "vitest";

import type { BrowserOs } from "#apps/browser/ui/features/os.ts";
import type { StoredTabs } from "#apps/browser/ui/features/tabs.ts";
import { newTermLink } from "#apps/terminal/ui/features/link.ts";
import type { CommandUi } from "./commands/run.ts";
import type { TabAppParts } from "../registry/tabApps.ts";
import type { FeaturePorts, Features, FeatureUi } from "./compose.ts";
import { createTypeahead } from "./workspaces/typeahead.ts";
import type { KeyValueStore } from "./keyValueStore.ts";
import type { ConfigMachine } from "./sessions/machines.ts";
import type {
  AskpassRequest,
  ClosedEvent,
  NativeApi,
} from "./sessions/native.ts";
import type { TermDefaults } from "./sessions/termDefaults.ts";
import type { ContextItem } from "./workspace-context/items.ts";
import type { WorkspaceContextOs } from "./workspace-context/store.ts";
import type { ProxyFlow, Workspace } from "../infrastructure/rpc/protocol.ts";

const { createRoot } = await import("solid-js");
const { createFeatures } = await import("./compose.ts");
const { tabAppSetup } = await import("../registry/tabApps.ts");
const { closeAsks } = await import("./workspaces/closeAsk.ts");
const { LOCAL } = await import("./sessions/native.ts");
const { browserKey, dbKey, emptyKey, gwsOfTerm, refKey, termKey, termsOf } =
  await import("./workspaces/model.ts");
const { loadLastTab } = await import("./workspaces/lastTab.ts");
const { ErrorCode } = await import("../infrastructure/rpc/message.ts");
const { displayTabs, paneKey, paneOfKey } =
  await import("./workspaces/mixed.ts");
const { addPage, joinTab, leaveTab, moveTabTo } =
  await import("./workspaces/membership.ts");

/** ペインごとにプロキシに通せる kisui serve の印。 */
const PROXY = ["proxy", "proxy.pane"];

/** 待っている処理（返事・知らせ・effect）が済むまで待つ。 */
async function settle(): Promise<void> {
  for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
}

/** マシン 1 台の kisui serve の代わり。ワークスペースの一覧と shj のフォーカスを持つ。 */
interface Serve {
  workspaces: Workspace[];
  focus: string | null;
  /** 受けた要求のメソッド名（届いた順） */
  methods: string[];
  /** GUI へ知らせを送る */
  notify(method: string, params: unknown): void;
  /** proxy.start の答えより先に送る知らせ（答えの一覧を作ったあとに変わった通信。#409） */
  lateFlow?: ProxyFlow;
  /** プロキシに通している単位（#409。scope → 待ち受け口・傍受している層・ターミナル・通信） */
  proxy: Map<
    string,
    {
      port: number;
      layers: string[];
      termId?: string;
      flows: ProxyFlow[];
      /** 要求を止めるのを入れているか（#411） */
      holding?: boolean;
    }
  >;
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

/** 偽の native 側。つなぎ先（target）ごとに Serve を 1 つ持ち、JSON-RPC の要求に答える。 */
function fakeNative(
  initial: Record<
    string,
    {
      ids: string[];
      focus?: string;
      capabilities?: string[];
      /** 閉じる前に確かめること（ワークスペースの id → 理由）。force が無ければ、これを理由に閉じるのを断る */
      busy?: Readonly<Record<string, "running" | "unsaved">>;
      /** workspace.closeCheck を知らない古い serve */
      noCloseCheck?: boolean;
      /** pane.cwd の答え（無ければ断る） */
      cwd?: string;
      /** term.create の dir を断る理由（data.why。無ければ足す） */
      refuseDir?: "form" | "missing";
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
  >,
) {
  type Line = (e: { id: string; line: string }) => void;
  const lines: Line[] = [];
  const closeds: ((e: ClosedEvent) => void)[] = [];
  // ssh の質問の受け手（テストが質問を送る）
  const askeds: ((e: AskpassRequest) => void)[] = [];
  const serves = new Map<string, Serve>();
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
  const serveOf = (target: string): Serve => {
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
          const why = initial[target]?.refuseDir;
          if (why && msg.params.dir !== undefined) {
            emit({
              jsonrpc: "2.0",
              id: msg.id,
              error: {
                code: -32602,
                message: "cannot start a terminal in the folder",
                data: { reason: "dir", why },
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
        case "proxy.list":
          reply({
            scopes: [...s.proxy].map(([scope, p]) => ({
              scope,
              port: p.port,
              layers: p.layers,
              termId: p.termId,
              holding: p.holding ?? false,
            })),
          });
          break;
        case "proxy.start": {
          const termId = msg.params.termId as string | undefined;
          const scope =
            termId === undefined ? msg.params.scope : `pane:${termId}`;
          let p = s.proxy.get(scope);
          if (!p && termId !== undefined) {
            fail(`no such terminal on a proxy: ${termId}`);
            break;
          }
          p ??= { port: 40000 + s.proxy.size, layers: [], flows: [] };
          p.layers = ["http"];
          s.proxy.set(scope, p);
          if (s.lateFlow) s.notify("proxy.flow", { scope, flow: s.lateFlow });
          reply({
            scope,
            termId,
            port: p.port,
            layers: p.layers,
            caCert: "CA",
            ...(msg.params.loopback === undefined
              ? {}
              : { loopback: `k${msg.params.loopback}.localhost` }),
            flows: p.flows,
          });
          break;
        }
        case "proxy.relay":
          s.relayed.push(msg.params);
          reply({});
          break;
        case "proxy.stop": {
          const p = s.proxy.get(msg.params.scope);
          if (!p) fail(`no such proxy: ${msg.params.scope}`);
          else {
            if (p.termId === undefined) s.proxy.delete(msg.params.scope);
            else p.layers = [];
            reply({});
          }
          break;
        }
        case "proxy.layers": {
          const p = s.proxy.get(msg.params.scope);
          if (!p) fail(`no such proxy: ${msg.params.scope}`);
          else {
            p.layers = msg.params.layers;
            if (p.layers.length === 0) p.holding = false;
            reply({ layers: p.layers, holding: p.holding ?? false });
          }
          break;
        }
        case "proxy.flows":
          reply({ flows: s.proxy.get(msg.params.scope)?.flows ?? [] });
          break;
        case "proxy.hold": {
          const p = s.proxy.get(msg.params.scope);
          if (!p) fail(`no such proxy: ${msg.params.scope}`);
          else {
            p.holding = msg.params.on;
            reply({ holding: p.holding });
          }
          break;
        }
        case "proxy.release": {
          const f = s.proxy
            .get(msg.params.scope)
            ?.flows.find((x) => x.id === msg.params.id);
          if (!f || f.state !== "held")
            fail(`the request is not held: ${msg.params.id}`);
          else {
            s.released.push(msg.params);
            // 流した・捨てた通信は、知らせで進む
            Object.assign(
              f,
              msg.params.action === "drop"
                ? { state: "failed", error: "dropped in the proxy panel" }
                : { state: "pending", edited: msg.params.action === "edit" },
            );
            s.notify("proxy.flow", {
              scope: msg.params.scope,
              flow: { ...f },
            });
            reply({});
          }
          break;
        }
        case "proxy.detail": {
          const f = s.proxy
            .get(msg.params.scope)
            ?.flows.find((x) => x.id === msg.params.id);
          if (!f) fail("no such flow");
          else
            reply({
              ...f,
              protocol: "HTTP/1.1",
              reqHeaders: [["Accept", "*/*"]],
              respHeaders: [["Content-Type", "text/plain"]],
              reqBody: { size: 0 },
              respBody: { size: 2, text: "ok" },
            });
          break;
        }
        case "session.ping":
        case "session.bye":
          reply({});
          break;
        default:
          fail(`not supported by the fake: ${msg.method}`);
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

/** 偽のブラウザの native 側。覚えているタブを返し、頼まれたことを覚える。 */
function fakeBrowser(
  stored: StoredTabs = { tabs: [] } as unknown as StoredTabs,
) {
  const calls: string[] = [];
  const off = async () => () => {};
  /** native 側からの「読み込みが失敗した」の受け手（テストが知らせを送る） */
  const loadFailed: Parameters<BrowserOs["onTabLoadFailed"]>[0][] = [];
  /** native 側からの「ページの URL が替わった」の受け手 */
  const page: Parameters<BrowserOs["onTabPage"]>[0][] = [];
  /** native 側からの「読み込み中」「Esc が押された」の受け手 */
  const loading: Parameters<BrowserOs["onTabLoading"]>[0][] = [];
  const escape: Parameters<BrowserOs["onTabEscape"]>[0][] = [];
  /** native 側からの「ページが開こうとした URL を断った」の受け手と、native 側に渡したマシンの名前 */
  const refused: Parameters<BrowserOs["onTabRefused"]>[0][] = [];
  const machineHosts: {
    hosts: Parameters<BrowserOs["tellMachineHosts"]>[0];
    aliases: Parameters<BrowserOs["tellMachineHosts"]>[1];
  }[] = [];
  const history: Parameters<BrowserOs["onTabHistory"]>[0][] = [];
  /** native 側からの「ページを持つ Window が替わった」「閉じた」の受け手 */
  const detached: Parameters<BrowserOs["onTabDetached"]>[0][] = [];
  const closed: Parameters<BrowserOs["onTabClosed"]>[0][] = [];
  /** native 側からの「ページが問いを出した」の受け手 */
  const ask: Parameters<BrowserOs["onTabAsk"]>[0][] = [];
  const os: BrowserOs = {
    openTab: async () => {},
    // native 側は、リモートのマシンの localhost を、手元の待ち受けの URL に替えて返す
    resolveTabUrl: async (target, url) =>
      target === LOCAL
        ? url
        : url.replace("//localhost:3000", "//127.0.0.1:23456"),
    tellMachineHosts: async (hosts, aliases) =>
      void machineHosts.push({ hosts, aliases }),
    moveTab: async () => {},
    showTabView: async () => {},
    focusTab: async () => {},
    goTab: async (tab, url) => void calls.push(`go ${tab} ${url}`),
    navTab: async (tab, action) => void calls.push(`nav ${tab} ${action}`),
    stopTab: async (tab) => void calls.push(`stop ${tab}`),
    answerTab: async (tab, id, a) =>
      void calls.push(`answer ${tab} ${id} ${a.ok} ${a.text} ${a.block}`),
    zoomTab: async () => {},
    findInTab: async () => false,
    openTabDevtools: async () => {},
    startPasskeyLogin: async () => "opened",
    loadBookmarks: async () => [],
    loadFirefoxBookmarks: async () => ({}),
    saveBookmarks: async () => {},
    closeTabView: async (tab) => void calls.push(`close ${tab}`),
    discardTabView: async (tab) => void calls.push(`discard ${tab}`),
    loadTabs: async () => stored,
    saveTabs: async () => {},
    onTabPage: async (h) => {
      page.push(h);
      return () => void page.splice(page.indexOf(h), 1);
    },
    onTabFocus: off,
    onTabGround: off,
    onTabTitle: off,
    onTabFavicon: off,
    onTabKey: off,
    onTabPopup: off,
    onTabClosed: async (h) => {
      closed.push(h);
      return () => void closed.splice(closed.indexOf(h), 1);
    },
    onTabDetached: async (h) => {
      detached.push(h);
      return () => void detached.splice(detached.indexOf(h), 1);
    },
    onTabLoadFailed: async (h) => {
      loadFailed.push(h);
      return () => void loadFailed.splice(loadFailed.indexOf(h), 1);
    },
    onTabLoadCleared: off,
    onTabLoading: async (h) => {
      loading.push(h);
      return () => void loading.splice(loading.indexOf(h), 1);
    },
    onTabHistory: async (h) => {
      history.push(h);
      return () => void history.splice(history.indexOf(h), 1);
    },
    onTabRefused: async (h) => {
      refused.push(h);
      return () => void refused.splice(refused.indexOf(h), 1);
    },
    onTabEscape: async (h) => {
      escape.push(h);
      return () => void escape.splice(escape.indexOf(h), 1);
    },
    onTabAsk: async (h) => {
      ask.push(h);
      return () => void ask.splice(ask.indexOf(h), 1);
    },
    onDownload: off,
    onCookieMismatch: off,
    openDownload: async () => {},
    revealDownload: async () => {},
    enableOverlay: async () => false,
    layerTab: async () => {},
  };
  return {
    os,
    calls,
    page,
    refused,
    machineHosts,
    loadFailed,
    loading,
    escape,
    history,
    detached,
    closed,
    ask,
  };
}

/** Workspace context（#607）を覚える native 側の代わり。覚えたものを saved に持つ。 */
function fakeContext() {
  const saved: Record<string, ContextItem[]> = {};
  const os: WorkspaceContextOs = {
    load: async () => ({ workspaces: structuredClone(saved) }),
    save: async (workspace, items) => {
      if (items.length > 0) saved[workspace] = [...items];
      else delete saved[workspace];
    },
    // native 側が項目を直すこと（ここでは、そのまま返す）
    fix: async (item) => ({ item }),
    memo: async () => ({ kind: "text", text: "" }),
  };
  return { os, saved };
}

function memoryStore(): KeyValueStore & { map: Map<string, string> } {
  const map = new Map<string, string>();
  return {
    map,
    getItem: (k) => map.get(k) ?? null,
    setItem: (k, v) => void map.set(k, v),
  };
}

const disposers: (() => void)[] = [];
afterEach(() => {
  // 接続を閉じ、タイマーを止める（残すと、テストのプロセスが終わらない）
  for (const d of disposers.splice(0)) d();
});

/** 機能の持ち物を、偽の native 側につないで作る。 */
function start(opts: {
  serves?: Parameters<typeof fakeNative>[0];
  browser?: boolean;
  store?: KeyValueStore;
  stored?: StoredTabs;
  /** 設定ファイルのマシンの ssh の行き先 */
  machines?: string[];
}) {
  const native = fakeNative(opts.serves ?? {});
  const browser = fakeBrowser(opts.stored);
  const context = fakeContext();
  const store = opts.store ?? memoryStore();
  /** 画面の側に頼まれたこと（届いた順） */
  const ui: string[] = [];
  /** 移らないまま終わった移動を受け取るもの（テストが入れる） */
  const hooks: { gaveUp?: () => void } = {};
  const featureUi: FeatureUi = {
    focusTerminal: () => void ui.push("focusTerminal"),
    keyInPane: () => true,
    gaveUpMoving: () => hooks.gaveUp?.(),
    forgetPageReturn: () => void ui.push("forgetPageReturn"),
    revealSidebar: () => void ui.push("revealSidebar"),
    focusFind: () => void ui.push("focusFind"),
    copyToClipboard: async (text) => void ui.push(`copy ${text}`),
    showScale: (v) => void ui.push(`showScale ${v}`),
    showToast: (text) => void ui.push(`toast ${text}`),
    focusProxyPanel: () => void ui.push("focusProxyPanel"),
    settingChanged: () => void ui.push("settingChanged"),
  };
  const commandUi: CommandUi = {
    toggleResizeMode: () => void ui.push("toggleResizeMode"),
    toggleSidebar: () => void ui.push("toggleSidebar"),
    toggleSidebarResize: () => void ui.push("toggleSidebarResize"),
    openMachines: () => void ui.push("openMachines"),
    openWorkspaceSwitcher: (start) =>
      void ui.push(`openWorkspaceSwitcher ${start}`),
    openPanes: () => void ui.push("openPanes"),
    openAppWindow: (kind) => {
      ui.push(`openAppWindow ${kind}`);
      return true;
    },
    openClipboardHistory: () => void ui.push("openClipboardHistory"),
    openMascotPicker: () => void ui.push("openMascotPicker"),
    openSettings: () => void ui.push("openSettings"),
    openKeyList: () => void ui.push("openKeyList"),
    focusUrlBar: () => void ui.push("focusUrlBar"),
    focusAppSide: () => void ui.push("focusAppSide"),
    forgetPageReturn: () => void ui.push("forgetPageReturn"),
    copyToClipboard: async (text) => void ui.push(`copy ${text}`),
    dismissLastNotice: () => void ui.push("dismissLastNotice"),
  };
  const ports: FeaturePorts = {
    native: native.api,
    store,
    openUrl: async (target, url) => {
      if (url.includes("unopenable")) throw "no browser"; // native 側の命令の失敗は文字列
      ui.push(`openUrl ${target} ${url}`);
    },
    applyScale: async () => {},
    mascot: {
      load: async () => null,
      reload: async () => null,
      commit: async () => {},
      list: async () => ({ root: "", current: null, entries: [] }),
      select: async () => {},
      frameUrl: (id) => id,
    },
    settings: {
      read: async () => ({ values: {}, shortcuts: [] }),
      write: async () => ({ values: {}, shortcuts: [] }),
      writeShortcut: async () => ({ values: {}, shortcuts: [] }),
      sounds: async () => [],
      restart: async () => {},
    },
    // どのページがどの Window にあるかは、テストが detached で知らせる
    detach: {
      detach: async () => "detached-1",
      attach: async () => {},
      closePage: async () => {},
      focusWindow: async (label) => void ui.push(`focusWindow ${label}`),
      focusMain: async () => {},
      onRequest: async () => () => {},
    },
    clipboardHistory: async () => [],
    workspaceContext: context.os,
    updates: {
      check: async () => null,
      checkNow: async () => ({ status: "latest", current: "1" }) as never,
      install: async () => {},
    },
  };
  let f!: Features<TabAppParts>;
  let quit!: () => void;
  createRoot((dispose) => {
    quit = dispose;
    disposers.push(dispose);
    f = createFeatures({
      ports,
      tabApps: tabAppSetup({
        browser: browser.os,
        saveFile: async () => null,
        dbConfig: {
          list: async () => ({ local: [], fixed: [] }),
          edit: async () => ({ local: [], fixed: [] }),
        },
      }),
      config: (opts.machines ?? []).map((ssh) => ({
        ssh,
        name: null,
        local: true,
      })),
      browser: opts.browser ?? false,
      mac: false,
      newProgram: newTermLink,
      ui: featureUi,
      commandUi,
    });
  });
  return {
    f,
    hooks,
    /** アプリを終える */
    quit,
    ui,
    store,
    machines: native.machines,
    edit: native.edit,
    local: native.local,
    ask: native.ask,
    serve: native.serveOf,
    browserCalls: browser.calls,
    loadFailed: browser.loadFailed,
    page: browser.page,
    refused: browser.refused,
    machineHosts: browser.machineHosts,
    loading: browser.loading,
    escape: browser.escape,
    history: browser.history,
    detached: browser.detached,
    closed: browser.closed,
    pageAsk: browser.ask,
    context: context.saved,
  };
}

describe("機能の持ち物のつなぎ（compose.ts）", () => {
  it("起動すると「ローカル」につなぎ、一覧が空なら、ワークスペースを 1 つ作ってフォーカスし、ターミナルにキーを向ける", async () => {
    const { f, ui, serve, store } = start({});
    await settle();
    expect(f.sessions.states()[LOCAL]?.kind).toBe("connected");
    expect(serve(LOCAL).workspaces.length).toBe(1);
    const id = serve(LOCAL).workspaces[0]!.id;
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id });
    expect(serve(LOCAL).focus).toBe(id);
    // GUI のワークスペースが 1 つでき、中にそのターミナルのタブがある。記録にも残る
    expect(f.workspaces.gws().list.length).toBe(1);
    expect(
      termsOf(f.workspaces.gws().list[0]!).map((t) => [t.target, t.ws]),
    ).toStrictEqual([[LOCAL, id]]);
    expect(f.workspaces.rows().length).toBe(1);
    expect(f.workspaces.currentGws()?.id).toBe(f.workspaces.gws().list[0]!.id);
    expect(
      [...(store as ReturnType<typeof memoryStore>).map.values()].some((v) =>
        v.includes(id),
      ),
    ).toBeTruthy();
    expect(ui.includes("focusTerminal")).toBeTruthy();
    expect(f.focusError()).toBeNull();
    // フォーカスしているワークスペースのターミナルが出る（serve の並びの順）
    expect(f.terminals.termList().length).toBe(1);
  });

  it("一覧にワークスペースがあれば作らず、shj のフォーカスに合わせる", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a", "b"], focus: "b" } },
    });
    await settle();
    expect(serve(LOCAL).workspaces.map((w) => w.id)).toStrictEqual(["a", "b"]);
    expect(!serve(LOCAL).methods.includes("workspace.create")).toBeTruthy();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "b" });
    // マシンのワークスペース 1 つが、GUI のワークスペース 1 つになる
    expect(f.workspaces.gws().list.length).toBe(2);
    expect(f.workspaces.rows().length).toBe(2);
  });

  it("フォーカスしているワークスペースを閉じると、隣のワークスペースへ移り、shj にも伝える", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a", "b"], focus: "a" } },
    });
    await settle();
    const current = f.workspaces.currentGws()!;
    await f.workspaces.closeWorkspace(current.id);
    await settle();
    expect(serve(LOCAL).workspaces.map((w) => w.id)).toStrictEqual(["b"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "b" });
    expect(serve(LOCAL).focus).toBe("b");
    expect(f.workspaces.gws().list.length).toBe(1);
    expect(f.focusError()).toBeNull();
  });

  describe("移る返事を待っている間の操作", () => {
    /** ローカルに a・b・c があり a にいる。hold(id) は id へ移る返事を待たせ、答える関数を返す。 */
    async function moving() {
      const focusWait = new Map<string, Promise<void>>();
      const x = start({
        browser: true,
        serves: { [LOCAL]: { ids: ["a", "b", "c"], focus: "a", focusWait } },
      });
      await settle();
      const { f, ui, serve } = x;
      const hold = (id: string) => {
        let resolve!: () => void;
        let reject!: (why: string) => void;
        focusWait.set(
          id,
          new Promise((yes, no) => {
            resolve = yes;
            reject = no;
          }),
        );
        return {
          reply: async () => {
            focusWait.delete(id);
            resolve();
            await settle();
          },
          refuse: async () => {
            focusWait.delete(id);
            reject("refused");
            await settle();
          },
        };
      };
      const nth = (arg: number) =>
        f.commands.runCommand({ id: "workspace.nth", arg });
      const step = (arg: "next" | "prev") =>
        f.commands.runCommand({ id: "workspace.step", arg });
      const at = () => f.workspaces.focus()?.id;
      ui.length = 0;
      return {
        f,
        ui,
        hooks: x.hooks,
        serve: () => serve(LOCAL),
        hold,
        nth,
        step,
        at,
      };
    }

    it("返事が来るまでは前のワークスペースのまま。来たら移って、キーを向ける", async () => {
      const { f, ui, hold, nth, at } = await moving();
      const b = hold("b");
      nth(1);
      await settle();
      expect(at()).toBe("a");
      expect(f.workspaces.switchingTo()).toBe(termKey(LOCAL, "b"));
      expect(ui).toStrictEqual([]);
      await b.reply();
      expect(at()).toBe("b");
      expect(f.workspaces.switchingTo()).toBeUndefined();
      expect(ui).toStrictEqual(["focusTerminal"]);
    });

    it("打ったキーの行き先は、人が選んだ移動の返事を待つ間だけ、移る先になる", async () => {
      const { f, hold, nth, step } = await moving();
      const to = () => f.workspaces.typingTo();
      expect(to()).toBeUndefined();
      const waits = { b: hold("b"), c: hold("c") };
      step("next");
      expect(to()).toBe(termKey(LOCAL, "b"));
      step("next");
      expect(to()).toBe(termKey(LOCAL, "c"));
      await waits.b.reply();
      expect(to()).toBe(termKey(LOCAL, "c"));
      await waits.c.refuse();
      expect(to()).toBeUndefined();
      const a = hold("b");
      nth(1);
      expect(to()).toBe(termKey(LOCAL, "b"));
      await a.reply();
      expect(to()).toBeUndefined();
      // kisui のコマンドなどで移るときは、打ったキーを取らない
      const c = hold("c");
      void f.workspaces.moveFocus({ target: LOCAL, id: "c" }, "app");
      expect(f.workspaces.switchingTo()).toBe(termKey(LOCAL, "c"));
      expect(to()).toBeUndefined();
      await c.reply();
    });

    // 移る前に終わった移動のために打ったキーは残さない
    for (const how of [
      "断られた",
      "ページのタブを開いてやめた",
      "kisui のコマンドの移動に代わられた",
    ] as const)
      it(`前の移動が終わった（${how}）あと、もう一度移ると、前に打ったキーは打たない`, async () => {
        const { f, hooks, hold, nth, at } = await moving();
        const typed: string[] = [];
        const t = createTypeahead<string>({
          movingTo: f.workspaces.typingTo,
          shown: () => {
            const r = f.workspaces.shownContent();
            return r?.kind === "term" ? termKey(r.target, r.ws) : undefined;
          },
          replay: (k) => typed.push(`${at()}:${k}`),
        });
        hooks.gaveUp = t.gaveUp;
        t.focusing();
        t.focused(true);
        const b = hold("b");
        nth(1);
        await settle();
        expect(t.take("x")).toBe(true);
        if (how === "断られた") await b.refuse();
        else if (how === "ページのタブを開いてやめた") {
          f.commands.runCommand({ id: "browser.new" });
          await b.reply();
        } else {
          await f.workspaces.moveFocus({ target: LOCAL, id: "c" }, "app");
          await b.reply();
        }
        expect(at()).not.toBe("b");
        const b2 = hold("b");
        nth(1);
        await settle();
        expect(t.take("y")).toBe(true);
        await b2.reply();
        expect(at()).toBe("b");
        t.focusing();
        t.focused(true);
        expect(typed).toStrictEqual(["b:y"]);
      });

    it("続けて選んだら、返事の順によらず、最後に選んだものに移る", async () => {
      for (const last of ["b", "c"]) {
        const { f, ui, hold, nth, at } = await moving();
        const waits = { b: hold("b"), c: hold("c") };
        nth(1);
        nth(2);
        await settle();
        for (const id of last === "b"
          ? (["c", "b"] as const)
          : (["b", "c"] as const))
          await waits[id].reply();
        expect(at(), `最後の返事は ${last}`).toBe("c");
        expect(f.focusError()).toBeNull();
        expect(ui.filter((c) => c === "focusTerminal").length).toBe(1);
      }
    });

    it("前に選んだものの失敗は知らせない。最後に選んだものの失敗は知らせ、元の所に留まり、次の操作はできる", async () => {
      const { f, hold, nth, at } = await moving();
      const b = hold("b");
      const c = hold("c");
      nth(1);
      nth(2);
      await settle();
      await b.refuse();
      expect(f.focusError()).toBeNull();
      expect(f.workspaces.switchingTo()).toBe(termKey(LOCAL, "c"));
      await c.refuse();
      expect(f.focusError()).not.toBeNull();
      expect(f.workspaces.switchingTo()).toBeUndefined();
      expect(at()).toBe("a");
      nth(1);
      await settle();
      expect(at()).toBe("b");
      expect(f.focusError()).toBeNull();
    });

    it("キーで続けて移ると、向かっている先から数える。返事が済めば、今いる所から数える", async () => {
      const { hold, step, at } = await moving();
      const b = hold("b");
      step("next");
      step("next");
      await settle();
      expect(at()).toBe("c");
      await b.reply();
      expect(at()).toBe("c");
      step("prev");
      await settle();
      expect(at()).toBe("b");
    });

    it("移るのをやめたら（cancelSwitch）、返事が来ても移らず、失敗も知らせない", async () => {
      for (const answer of ["reply", "refuse"] as const) {
        const { f, hold, nth, at } = await moving();
        const b = hold("b");
        nth(1);
        await settle();
        f.workspaces.cancelSwitch();
        expect(f.workspaces.switchingTo()).toBeUndefined();
        await b[answer]();
        expect(at(), answer).toBe("a");
        expect(f.focusError(), answer).toBeNull();
      }
    });

    it("ターミナルの無いワークスペースを後から選んだら、前の返事が来ても、そこにいる", async () => {
      const { f, hold, nth } = await moving();
      const made = f.workspaces.createEmptyWorkspace("empty");
      assert("id" in made);
      const b = hold("b");
      nth(1);
      await settle();
      nth(3);
      expect(f.workspaces.currentId()).toBe(made.id);
      await b.reply();
      expect(f.workspaces.currentId()).toBe(made.id);
    });

    it("今いるワークスペースのページを後から選んだら、前の返事が来ても、そのページを出している", async () => {
      const { f, hold, nth } = await moving();
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const g = f.workspaces.currentGws()!;
      const page = f.apps.pages.shownBrowserTab()!.id;
      f.tabs.selectTab(g.id, termKey(LOCAL, "a"));
      await settle();
      const b = hold("b");
      nth(1);
      await settle();
      f.tabs.selectTab(g.id, browserKey(page));
      await b.reply();
      expect(f.workspaces.currentId()).toBe(g.id);
      expect(f.apps.pages.shownBrowserTab()?.id).toBe(page);
    });

    it("待つ間にページのタブが閉じて、隣のページを出しても、頼んだ移動は続ける", async () => {
      const { f, hold, nth, at } = await moving();
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const first = f.apps.pages.shownBrowserTab()!.id;
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const page = f.apps.pages.shownBrowserTab()!.id;
      const b = hold("b");
      nth(1);
      await settle();
      f.tabs.closeContent({ kind: "browser", id: page });
      expect(f.apps.pages.shownBrowserTab()?.id).toBe(first);
      await b.reply();
      expect(at()).toBe("b");
    });

    it("待つ間に最後のページのタブが閉じて、ターミナルのタブを出しても、頼んだ移動は続ける", async () => {
      const { f, hold, nth, at } = await moving();
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const home = f.workspaces.currentId();
      const page = f.apps.pages.shownBrowserTab()!.id;
      const b = hold("b");
      nth(1);
      await settle();
      f.tabs.closeContent({ kind: "browser", id: page });
      await settle();
      expect(f.workspaces.currentId()).toBe(home);
      expect(refKey(f.workspaces.shownContent()!)).toBe(termKey(LOCAL, "a"));
      expect(f.workspaces.switchingTo()).toBe(termKey(LOCAL, "b"));
      await b.reply();
      expect(at()).toBe("b");
    });

    it("待つ間に人が新しいページを開いたら、前の返事が来ても、そのページを出している", async () => {
      const { f, serve, hold, nth } = await moving();
      const home = f.workspaces.currentId();
      const b = hold("b");
      nth(1);
      await settle();
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const page = f.apps.pages.shownBrowserTab()?.id;
      expect(page).toBeTruthy();
      expect(serve().focus).toBe("a");
      await b.reply();
      expect(f.workspaces.currentId()).toBe(home);
      expect(f.apps.pages.shownBrowserTab()?.id).toBe(page);
    });

    it("待つ間に、並べた別の Pane を人が選んだら、前の返事が来ても、そこにいる。今の Pane にキーが向き直しただけなら、頼んだ移動を続ける", async () => {
      for (const other of [true, false]) {
        const { f, hold, nth } = await moving();
        const home = f.workspaces.currentId();
        f.commands.runCommand({ id: "browser.new" });
        await settle();
        const page = browserKey(f.apps.pages.shownBrowserTab()!.id);
        const pane = paneKey(LOCAL, "a", "t-a");
        f.workspaces.setGws((s) =>
          joinTab(
            s,
            home!,
            { leaf: pane, plain: { pane }, dir: "right" },
            { pane: page },
          ),
        );
        await settle();
        expect(f.tabPanes.shown()?.active).toBe(page);
        const b = hold("b");
        nth(1);
        await settle();
        expect(f.tabPanes.activate(other ? pane : page)).toBeTruthy();
        await b.reply();
        expect(f.workspaces.currentId() === home).toBe(other);
      }
    });

    it("待つ間に、同じターミナルのタブの別の Pane を人が選んでも同じ。元の Pane にキーが戻っただけなら、頼んだ移動を続ける", async () => {
      for (const other of [true, false]) {
        const { f, serve, hold, nth, at } = await moving();
        const s = serve();
        s.workspaces = s.workspaces.map((w) =>
          w.id === "a" ? { ...w, terms: ["t-a", "t-a2"] } : w,
        );
        s.notify("workspace.changed", { updated: [s.workspaces[0]] });
        await settle();
        const upper = paneKey(LOCAL, "a", "t-a");
        const lower = paneKey(LOCAL, "a", "t-a2");
        expect(f.tabPanes.activate(upper)).toBeTruthy();
        const b = hold("b");
        nth(1);
        await settle();
        expect(f.tabPanes.activate(other ? lower : upper)).toBeTruthy();
        await b.reply();
        expect(at()).toBe(other ? "a" : "b");
        if (other) expect(f.tabPanes.shown()?.active).toBe(lower);
      }
    });

    it("移ったあとに、前のワークスペースで出していたページのタブが閉じても、今いる所に留まる", async () => {
      const { f, nth, at } = await moving();
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const home = f.workspaces.currentGws()!.id;
      const page = f.apps.pages.shownBrowserTab()!.id;
      nth(1);
      await settle();
      expect(at()).toBe("b");
      f.tabs.closeContent({ kind: "browser", id: page });
      await settle();
      expect(at()).toBe("b");
      expect(f.workspaces.currentId()).not.toBe(home);
    });

    it("移るのをやめたら、kisui serve のフォーカスも、出しているターミナルに戻す", async () => {
      const { f, serve, hold, nth } = await moving();
      const b = hold("b");
      nth(1);
      await settle();
      const asked = () =>
        serve().methods.filter((m) => m === "workspace.focus").length;
      const before = asked();
      f.workspaces.cancelSwitch();
      await settle();
      expect(asked()).toBe(before + 1);
      expect(serve().focus).toBe("a");
      await b.reply();
      expect(f.workspaces.focus()?.id).toBe("a");
    });

    it("押して移る途中でも、途中で別の所を押しても、キーで移る先は、最後に選んだ所から数える", async () => {
      const first = await moving();
      first.hold("b");
      first.nth(1);
      await settle();
      first.step("next");
      await settle();
      expect(first.at()).toBe("c");

      const second = await moving();
      second.hold("b");
      second.hold("c");
      second.step("next");
      await settle();
      second.nth(2);
      await settle();
      second.step("next");
      await settle();
      expect(second.at()).toBe("a");
      expect(second.f.workspaces.switchingTo()).toBeUndefined();
    });

    it("待つ間に URL のページを開いたら、前の返事が来ても、そのページを出している", async () => {
      const { f, serve, hold, nth } = await moving();
      const g = f.workspaces.currentGws()!;
      const b = hold("b");
      nth(1);
      await settle();
      const id = await f.tabs.newBrowserTabAt(g, "https://example.com/");
      await settle();
      expect(serve().focus).toBe("a");
      await b.reply();
      expect(f.workspaces.currentId()).toBe(g.id);
      expect(f.apps.pages.shownBrowserTab()?.id).toBe(id);
    });

    it("ページから同じワークスペースのターミナルのタブへ移れなければ、元のページに戻る", async () => {
      const { f, hold, nth, at } = await moving();
      const gid = f.workspaces.currentId()!;
      f.workspaces.setGws((s) => moveTabTo(s, termKey(LOCAL, "b"), gid, null)!);
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const page = f.apps.pages.shownBrowserTab()!.id;
      const shown = () => refKey(f.workspaces.shownContent()!);

      const b = hold("b");
      f.tabs.selectTab(gid, termKey(LOCAL, "b"));
      await settle();
      expect(shown()).toBe(termKey(LOCAL, "a")); // 待つ間は、ページを隠しておく
      await b.refuse();
      expect(shown()).toBe(browserKey(page));

      // 待つ間に別の所へ移り直して、それも断られたとき
      const waits = { b: hold("b"), c: hold("c") };
      f.tabs.selectTab(gid, termKey(LOCAL, "b"));
      await settle();
      nth(2); // b を移したあとの空のワークスペースの次
      await settle();
      await waits.c.refuse();
      expect(shown()).toBe(browserKey(page));
      await waits.b.reply();
      expect(at()).toBe("a");
      expect(shown()).toBe(browserKey(page));
    });

    it("つながっていないマシンのターミナルのタブを選んでも、出していたページのまま", async () => {
      const { f } = await moving();
      const gid = f.workspaces.currentId()!;
      f.commands.runCommand({ id: "browser.new" });
      await settle();
      const page = f.apps.pages.shownBrowserTab()!.id;
      await f.sessions.disconnect(LOCAL);
      await settle();
      f.tabs.selectTab(gid, termKey(LOCAL, "a"));
      await settle();
      expect(f.focusError()).toBeTruthy();
      expect(refKey(f.workspaces.shownContent()!)).toBe(browserKey(page));
    });

    it("キーで続けて移る途中でターミナルの無いワークスペースに着いたら、次はそこから数える", async () => {
      const { f, hold, step } = await moving();
      const made = f.workspaces.createEmptyWorkspace("empty");
      assert("id" in made);
      const c = hold("c");
      step("next");
      await settle();
      step("next");
      await settle();
      step("next");
      expect(f.workspaces.currentId()).toBe(made.id);
      step("next");
      await settle();
      expect(f.workspaces.focus()?.id).toBe("a");
      await c.reply();
      expect(f.workspaces.focus()?.id).toBe("a");
    });
  });

  it("ワークスペースを閉じる前に、失うものと一緒に 1 回だけ聞く。タブの無いワークスペースは聞かない", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: { ids: ["a", "b"], focus: "a", busy: { a: "running" } },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    const ids = () => serve(LOCAL).workspaces.map((w) => w.id);
    await f.workspaces.askCloseWorkspace(gid, "sidebar");
    const ask = f.workspaces.confirmClose();
    expect(ask?.place).toBe("sidebar");
    expect(ask?.gws).toBe(gid);
    expect(ask?.key).toBeUndefined();
    expect(ask?.losses[0]).toBe("running");
    f.workspaces.answerClose(false);
    await settle();
    expect(f.workspaces.confirmClose()).toBeNull();
    expect(ids()).toStrictEqual(["a", "b"]);
    // 閉じると答えたら、確かめたことは終わらせて閉じる（もう一度は聞かない）
    await f.workspaces.askCloseWorkspace(gid, "sidebar");
    f.workspaces.answerClose(true);
    await settle();
    expect(f.workspaces.confirmClose()).toBeNull();
    expect(ids()).toStrictEqual(["b"]);
    // 動いていなくても、タブがあれば聞く
    const rest = f.workspaces.currentGws()!.id;
    await f.workspaces.askCloseWorkspace(rest);
    expect(f.workspaces.confirmClose()?.losses[0]).toBeUndefined();
    expect(f.workspaces.confirmClose()?.place).toBe("dialog");
    f.workspaces.cancelClose();
    const made = f.workspaces.createEmptyWorkspace("empty");
    assert("id" in made);
    await f.workspaces.askCloseWorkspace(made.id);
    await settle();
    expect(f.workspaces.confirmClose()).toBeNull();
    assert(!f.workspaces.gws().list.some((g) => g.id === made.id));
  });

  describe("ワークスペースを閉じてよいかを聞いたあとに、中のタブが変わったとき", () => {
    /** ローカルの a（GUI のワークスペース ga）と b（gb）。どちらも保存していないものがある。 */
    async function two(
      opts: {
        busy?: Readonly<Record<string, "running" | "unsaved">>;
        closeWait?: Map<string, Promise<void>>;
        silentClose?: boolean;
      } = {},
    ) {
      const x = start({
        serves: {
          [LOCAL]: {
            ids: ["a", "b"],
            focus: "a",
            busy: { a: "unsaved", b: "unsaved" },
            ...opts,
          },
        },
      });
      await settle();
      const [ga, gb] = x.f.workspaces.rows().map((r) => r.gws);
      return {
        f: x.f,
        ga: ga!,
        gb: gb!,
        ids: () => x.serve(LOCAL).workspaces.map((w) => w.id),
        closes: () =>
          x.serve(LOCAL).methods.filter((m) => m === "workspace.close").length,
        /** タブ id を、ワークスペース to の一番後ろへ移す（`kisui tab move --workspace` と同じ） */
        move: (id: string, to: string) =>
          expect(
            x.f.tabs.moveTabToWorkspace(termKey(LOCAL, id), to),
          ).toBeTruthy(),
      };
    }

    it("同じ終了応答を待つ間に出て戻ったタブは閉じずに聞き直す", async () => {
      const closeWait = new Map<string, Promise<void>>();
      const busy: Record<string, "running" | "unsaved"> = { a: "unsaved" };
      const { f, ga, gb, ids, move, closes } = await two({ closeWait, busy });
      move("b", ga);
      await f.workspaces.askCloseWorkspace(ga);
      expect(f.workspaces.confirmClose()?.losses[0]).toBe("unsaved");
      let done!: () => void;
      closeWait.set("a", new Promise((r) => (done = r)));
      f.workspaces.answerClose(true);
      await settle();
      expect(closes()).toBe(1);
      move("b", gb);
      await settle();
      busy.b = "unsaved";
      move("b", ga);
      await settle();
      done();
      await settle();
      expect(ids()).toStrictEqual(["b"]);
      expect(closes()).toBe(1);
      expect(f.workspaces.confirmClose()?.gws).toBe(ga);
      expect(f.workspaces.confirmClose()?.losses[0]).toBe("unsaved");
    });

    it("閉じる返事を待つ間に、聞いていない中身が保存していないものを持ったら、捨てずに聞き直す", async () => {
      const closeWait = new Map<string, Promise<void>>();
      const busy: Record<string, "running" | "unsaved"> = { a: "unsaved" };
      const { f, ga, ids, move } = await two({ closeWait, busy });
      move("b", ga);
      await f.workspaces.askCloseWorkspace(ga);
      let done!: () => void;
      closeWait.set("a", new Promise((r) => (done = r)));
      f.workspaces.answerClose(true);
      await settle();
      busy.b = "unsaved";
      done();
      await settle();
      expect(ids()).toStrictEqual(["b"]);
    });

    it("答える前に、聞いていない中身が保存していないものを持ったら、捨てずに聞き直す", async () => {
      const busy: Record<string, "running" | "unsaved"> = { a: "unsaved" };
      const { f, ga, ids, move } = await two({ busy });
      move("b", ga);
      await f.workspaces.askCloseWorkspace(ga);
      busy.b = "unsaved";
      f.workspaces.answerClose(true);
      await settle();
      expect(ids()).toStrictEqual(["b"]);
      expect(f.workspaces.confirmClose()?.losses[0]).toBe("unsaved");
      // 聞き直しをやめたら残り、次に閉じるときは、初めから聞く
      f.workspaces.answerClose(false);
      await settle();
      expect(ids()).toStrictEqual(["b"]);
      await f.workspaces.askCloseWorkspace(ga);
      f.workspaces.answerClose(true);
      await settle();
      expect(ids()).toStrictEqual([]);
    });

    it("答える前に出て戻った中身は、前の答えでは閉じない。並べ替えただけなら、聞き直さない", async () => {
      for (const way of ["left", "sorted"] as const) {
        const { f, ga, gb, ids, move, closes } = await two();
        move("b", ga);
        await f.workspaces.askCloseWorkspace(ga);
        if (way === "left") move("b", gb);
        else
          f.workspaces.setGws((s) => ({
            ...s,
            list: s.list.map((g) =>
              g.id === ga ? { ...g, tabs: [...g.tabs].reverse() } : g,
            ),
          }));
        await settle();
        if (way === "left") move("b", ga);
        f.workspaces.answerClose(true);
        await settle();
        expect(ids()).toStrictEqual(way === "left" ? ["a", "b"] : []);
        expect(closes()).toBe(way === "left" ? 0 : 2);
        expect(f.workspaces.confirmClose()?.gws).toBe(
          way === "left" ? ga : undefined,
        );
      }
    });

    it("閉じる返事を待つ間に、DB のタブに書きかけの SQL ができたら、捨てずに聞き直す", async () => {
      const closeWait = new Map<string, Promise<void>>();
      const { f, ga, ids } = await two({ closeWait });
      f.workspaces.setGws((s) =>
        addPage(s, ga, {
          kind: "db",
          id: "d1",
          target: LOCAL,
          connection: "main",
        }),
      );
      await settle();
      await f.workspaces.askCloseWorkspace(ga);
      let done!: () => void;
      closeWait.set("a", new Promise((r) => (done = r)));
      f.workspaces.answerClose(true);
      await settle();
      f.apps.db.setDraft("d1", "select 1;");
      await settle();
      done();
      await settle();
      expect(ids()).toStrictEqual(["b"]);
      const loss = f.appStates.lossOf(dbKey("d1"));
      expect(loss).toBeTruthy();
      expect(f.workspaces.confirmClose()?.losses[0]).toBe(loss);
      f.workspaces.answerClose(true);
      await settle();
      expect(!f.workspaces.gws().list.some((g) => g.id === ga)).toBeTruthy();
    });

    for (const busy of ["running", "unsaved"] as const) {
      it(`ターミナル（${busy}）と、書きかけの SQL がある DB を一緒に閉じるとき、両方の失うものを 1 回で見せる`, async () => {
        const { f, ga, ids } = await two({ busy: { a: busy } });
        const db = {
          kind: "db",
          id: "d1",
          target: LOCAL,
          connection: "main",
        } as const;
        f.workspaces.setGws((s) => addPage(s, ga, db));
        f.apps.db.setDraft("d1", "select 1;");
        await settle();
        const held = f.appStates.lossOf(dbKey("d1"));
        expect(held).toBeTruthy();
        await f.workspaces.askCloseWorkspace(ga);
        expect(f.workspaces.confirmClose()?.losses).toStrictEqual([busy, held]);
        f.workspaces.cancelClose();
        // 1 つの Tab に並べて、Tab を閉じるときも同じ
        const a = { pane: paneKey(LOCAL, "a", "t-a") };
        f.workspaces.setGws((s) =>
          joinTab(
            s,
            ga,
            { leaf: a.pane, plain: a, dir: "right" },
            { pane: dbKey("d1") },
          ),
        );
        await settle();
        const items = f.workspaces.rows().find((r) => r.gws === ga)!.tabs.items;
        expect(items.length, "joined").toBe(1);
        await f.tabs.closeTabRow(ga, items[0].key);
        expect(f.tabs.confirmCloseTab()?.losses).toStrictEqual([busy, held]);
        f.tabs.answerCloseTab(true);
        await settle();
        expect(f.tabs.confirmCloseTab()).toBeNull();
        expect(ids()).toStrictEqual(["b"]);
      });
    }

    it("並べた中身のどれもが保存していないものを持つ Tab は、1 回だけ聞いて閉じる", async () => {
      const { f, ga, ids, move } = await two();
      move("b", ga);
      const a = { pane: paneKey(LOCAL, "a", "t-a") };
      const b = { pane: paneKey(LOCAL, "b", "t-b") };
      f.workspaces.setGws((s) =>
        joinTab(s, ga, { leaf: a.pane, plain: a, dir: "right" }, b),
      );
      await settle();
      await f.tabs.closeTabRow(ga, termKey(LOCAL, "a"));
      expect(f.tabs.confirmCloseTab()?.losses[0]).toBe("unsaved");
      f.tabs.answerCloseTab(true);
      await settle();
      expect(f.tabs.confirmCloseTab()).toBeNull();
      expect(ids()).toStrictEqual([]);
    });

    it("並べた Tab を閉じる返事を待つ間に、Tab から出した中身は、保存していないものを持っていても閉じない", async () => {
      const closeWait = new Map<string, Promise<void>>();
      const busy: Record<string, "running" | "unsaved"> = { a: "unsaved" };
      const { f, ga, gb, ids, move } = await two({ closeWait, busy });
      move("b", ga);
      f.workspaces.setGws((s) =>
        joinTab(
          s,
          ga,
          {
            leaf: paneKey(LOCAL, "a", "t-a"),
            plain: { pane: paneKey(LOCAL, "a", "t-a") },
            dir: "right",
          },
          { pane: paneKey(LOCAL, "b", "t-b") },
        ),
      );
      await settle();
      const items = f.workspaces.rows().find((r) => r.gws === ga)!.tabs.items;
      expect(items.length, "joined").toBe(1);
      await f.tabs.closeTabRow(ga, items[0].key);
      expect(f.tabs.confirmCloseTab()?.losses[0]).toBe("unsaved");
      let done!: () => void;
      closeWait.set("a", new Promise((r) => (done = r)));
      f.tabs.answerCloseTab(true);
      await settle();
      f.workspaces.setGws((s) => leaveTab(s, ga, termKey(LOCAL, "b")));
      await settle();
      expect(
        f.workspaces.rows().find((r) => r.gws === ga)!.tabs.items.length,
        "left",
      ).toBe(2);
      if (gb) move("b", gb);
      busy.b = "unsaved";
      done();
      await settle();
      expect(ids()).toStrictEqual(["b"]);
    });

    it("後から移ってきたタブは、前の答えでは閉じない。聞き直して、閉じると答えたら、全部閉じる", async () => {
      const { f, ga, ids, closes, move } = await two();
      await f.workspaces.askCloseWorkspace(ga, "sidebar");
      expect(f.workspaces.confirmClose()?.losses[0]).toBe("unsaved");
      move("b", ga);
      f.workspaces.answerClose(true);
      await settle();
      expect(ids()).toStrictEqual(["a", "b"]);
      expect(closes()).toBe(0);
      const ask = f.workspaces.confirmClose();
      expect([ask?.gws, ask?.place, ask?.losses[0]]).toStrictEqual([
        ga,
        "sidebar",
        "unsaved",
      ]);
      f.workspaces.answerClose(true);
      await settle();
      expect(ids()).toStrictEqual([]);
      expect(!f.workspaces.gws().list.some((g) => g.id === ga)).toBeTruthy();
    });

    it("聞いたあとに出ていったタブは、閉じない。残っているものだけを閉じる", async () => {
      const { f, ga, gb, ids, move } = await two();
      move("b", ga);
      await f.workspaces.askCloseWorkspace(ga);
      move("b", gb);
      f.workspaces.answerClose(true);
      await settle();
      expect(ids()).toStrictEqual(["b"]);
      expect(f.workspaces.confirmClose()).toBeNull();
      expect(f.workspaces.gws().list.map((g) => g.id)).toStrictEqual([gb]);
    });

    it("閉じる返事を待つ間に移ってきたタブがあれば、ワークスペースごと外さずに聞き直す。出ていったタブは閉じない", async () => {
      for (const way of ["in", "out"] as const) {
        const closeWait = new Map<string, Promise<void>>();
        const { f, ga, gb, ids, move } = await two({ closeWait });
        if (way === "out") move("b", ga);
        await f.workspaces.askCloseWorkspace(ga);
        let done!: () => void;
        closeWait.set("a", new Promise((r) => (done = r)));
        f.workspaces.answerClose(true);
        await settle();
        move("b", way === "in" ? ga : gb);
        done();
        await settle();
        expect(ids(), way).toStrictEqual(["b"]);
        expect(gwsOfTerm(f.workspaces.gws(), LOCAL, "b")?.id).toBe(
          way === "in" ? ga : gb,
        );
        expect(f.workspaces.confirmClose()?.gws).toBe(
          way === "in" ? ga : undefined,
        );
      }
    });

    it("聞いたあとに出ていって、閉じる返事を待つ間に戻ってきたタブは、閉じずに残して聞き直す。閉じ終えたタブには、もう頼まない", async () => {
      // before：答える前に出ていく。during：a の返事を待つ間に出ていき、c の返事を待つ間に戻る
      for (const way of ["before", "during"] as const) {
        const closeWait = new Map<string, Promise<void>>();
        const ids = way === "before" ? ["a", "b"] : ["a", "b", "c"];
        const { f, serve } = start({
          serves: {
            [LOCAL]: {
              ids,
              focus: "a",
              busy: { a: "unsaved", b: "unsaved" },
              closeWait,
            },
          },
        });
        await settle();
        const [x, y] = f.workspaces.rows().map((r) => r.gws);
        const move = (id: string, to: string) =>
          expect(
            f.tabs.moveTabToWorkspace(termKey(LOCAL, id), to),
          ).toBeTruthy();
        const hold = (id: string) => {
          let done!: () => void;
          closeWait.set(id, new Promise((r) => (done = r)));
          return done;
        };
        for (const id of ids.slice(1)) move(id, x!);
        const left = () => serve(LOCAL).workspaces.map((w) => w.id);
        const closes = () =>
          serve(LOCAL).methods.filter((m) => m === "workspace.close").length;
        await f.workspaces.askCloseWorkspace(x!);
        if (way === "before") move("b", y!);
        const a = hold("a");
        const c = hold("c");
        f.workspaces.answerClose(true);
        await settle();
        if (way === "during") {
          move("b", y!);
          a();
          await settle();
        }
        move("b", x!);
        a();
        c();
        await settle();
        expect(left(), way).toStrictEqual(["b"]);
        expect(gwsOfTerm(f.workspaces.gws(), LOCAL, "b")?.id, way).toBe(x);
        expect(f.workspaces.confirmClose()?.gws, way).toBe(x);
        const asked = closes();
        f.workspaces.answerClose(false);
        await settle();
        expect(left(), way).toStrictEqual(["b"]);
        await f.workspaces.askCloseWorkspace(x!);
        f.workspaces.answerClose(true);
        await settle();
        expect(left(), way).toStrictEqual([]);
        expect(closes(), way).toBe(asked + 1);
      }
    });

    it("途中で断られて聞き直したあとは、閉じ終えたタブをもう一度閉じようとしない。消えた知らせが遅れても同じ", async () => {
      const { f, ga, ids, closes, move } = await two({
        busy: { b: "unsaved" },
        silentClose: true,
      });
      move("b", ga);
      await f.workspaces.closeWorkspace(ga, "running", "sidebar");
      expect(ids()).toStrictEqual(["b"]);
      expect(closes()).toBe(2);
      expect(f.workspaces.confirmClose()?.losses[0]).toBe("unsaved");
      f.workspaces.answerClose(true);
      await settle();
      expect(f.focusError()).toBeNull();
      expect(ids()).toStrictEqual([]);
      expect(closes()).toBe(3);
    });
  });

  it("失うものを聞けない古い serve では、閉じると答えたあとに断られたら、同じ所で聞き直す", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          busy: { a: "unsaved" },
          noCloseCheck: true,
        },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.workspaces.askCloseWorkspace(gid, "switcher");
    expect(f.workspaces.confirmClose()?.losses[0]).toBeUndefined();
    f.workspaces.answerClose(true);
    await settle();
    expect(f.workspaces.confirmClose()?.losses[0]).toBe("unsaved");
    expect(f.workspaces.confirmClose()?.place).toBe("switcher");
    expect(serve(LOCAL).workspaces.length).toBe(1);
    f.workspaces.answerClose(true);
    await settle();
    expect(serve(LOCAL).workspaces.length).toBe(0);
  });

  it("タブの行の ✕：動いているプログラムがあるときだけ、その行で聞く。聞いている間にタブが無くなったら、やめる", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: { ids: ["a", "b"], focus: "a", busy: { a: "running" } },
      },
    });
    await settle();
    const [ga, gb] = f.workspaces.rows();
    f.tabs.closeTabRow(gb.gws, gb.tabs.items[0].key, "switcher");
    await settle();
    expect(f.tabs.confirmCloseTab()).toBeNull();
    expect(serve(LOCAL).workspaces.map((w) => w.id)).toStrictEqual(["a"]);
    const key = ga.tabs.items[0].key;
    f.tabs.closeTabRow(ga.gws, key, "switcher");
    await settle();
    const ask = f.tabs.confirmCloseTab();
    expect([
      ask?.place,
      ask?.gws,
      ask?.key,
      ask?.losses[0],
      ask?.name,
    ]).toStrictEqual([
      "switcher",
      ga.gws,
      key,
      "running",
      ga.tabs.items[0].title,
    ]);
    await f.workspaces.closeWorkspaceNow(ga.gws, "running");
    await settle();
    expect(f.tabs.confirmCloseTab()).toBeNull();
  });

  it("保存していないものを捨ててよいかを聞いている間が分かる（ワークスペースでもタブでも。動いているプログラムのことだけなら違う）", async () => {
    const { f } = start({
      serves: {
        [LOCAL]: {
          ids: ["a", "b"],
          focus: "a",
          busy: { a: "unsaved", b: "running" },
        },
      },
    });
    await settle();
    const { discarding } = closeAsks(f.workspaces, f.tabs);
    const [ga, gb] = f.workspaces.rows();
    expect(discarding()).toBe(false);
    await f.workspaces.askCloseWorkspace(ga.gws, "sidebar");
    expect(discarding()).toBe(true);
    f.workspaces.answerClose(false);
    expect(discarding()).toBe(false);
    f.tabs.closeTabRow(ga.gws, ga.tabs.items[0].key);
    await settle();
    expect(discarding()).toBe(true);
    f.tabs.answerCloseTab(false);
    expect(discarding()).toBe(false);
    await f.workspaces.askCloseWorkspace(gb.gws);
    expect(f.workspaces.confirmClose()?.losses[0]).toBe("running");
    expect(discarding()).toBe(false);
  });

  it("DB のタブは、まだ実行していない SQL があるときだけ聞いて閉じる。コメントだけなら聞かない", async () => {
    const { f } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: ["db"] } },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    const add = (id: string) =>
      f.workspaces.setGws((s) =>
        addPage(s, gid, { kind: "db", id, target: LOCAL, connection: "main" }),
      );
    const dbTabs = () =>
      f.workspaces
        .gws()
        .list[0].tabs.flatMap((r) => (r.kind === "db" ? [r.id] : []));
    add("d1");
    add("d2");
    f.apps.db.setDraft("d1", "select 1;\n-- memo");
    f.apps.db.setDraft("d2", "-- memo");
    await settle();
    // 画面に出していないタブの App も、名前と失うものを知らせている
    expect(f.appStates.titleOf(dbKey("d1"))).toBe("main");
    expect(f.appStates.lossOf(dbKey("d2"))).toBeUndefined();
    f.tabs.closeTabRow(gid, dbKey("d2"), "sidebar");
    expect(dbTabs()).toStrictEqual(["d1"]);
    f.tabs.closeTabRow(gid, dbKey("d1"), "sidebar");
    expect(f.tabs.confirmCloseTab()?.losses[0]).toBe(
      f.appStates.lossOf(dbKey("d1")),
    );
    expect(f.appStates.lossOf(dbKey("d1"))).toBeTruthy();
    f.tabs.answerCloseTab(false);
    expect(dbTabs()).toStrictEqual(["d1"]);
    // ワークスペースを閉じる問いにも添える
    await f.workspaces.askCloseWorkspace(gid);
    expect(f.workspaces.confirmClose()?.losses[0]).toBe(
      f.appStates.lossOf(dbKey("d1")),
    );
    f.workspaces.cancelClose();
    // 失敗した文は、まだ実行していないものと同じ
    f.apps.db.setDraft("d1", "select 1;\nnope");
    await f.apps.db.runSelection("d1", "select 1;\nnope", 0, 14);
    expect(f.appStates.lossOf(dbKey("d1"))).toBeTruthy();
    // 実行した文は履歴に残るので、聞かない
    f.apps.db.setDraft("d1", "select 1;\n-- memo");
    f.tabs.closeTabRow(gid, dbKey("d1"));
    expect(f.tabs.confirmCloseTab()).toBeNull();
    expect(dbTabs()).toStrictEqual([]);
  });

  it("別のワークスペースへ移ると、フォーカスと shj のフォーカスが移り、ターミナルにキーを向ける", async () => {
    const { f, ui, serve } = start({
      serves: { [LOCAL]: { ids: ["a", "b"], focus: "a" } },
    });
    await settle();
    ui.length = 0;
    f.commands.runCommand({ id: "workspace.nth", arg: 1 });
    await settle();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "b" });
    expect(serve(LOCAL).focus).toBe("b");
    expect(ui.includes("focusTerminal")).toBeTruthy();
    // 直前のワークスペースへ戻る（workspace.last）
    f.commands.runCommand({ id: "workspace.last" });
    await settle();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
  });

  /** native 側が覚えている内蔵ブラウザのタブ：出しているページ 1 つ */
  const storedPage = (f: Features<TabAppParts>): StoredTabs => {
    const t = f.apps.pages.shownBrowserTab();
    return {
      tabs: t
        ? [
            {
              id: t.id,
              target: t.target,
              workspace: t.workspace,
              url: t.url,
              title: "",
            },
          ]
        : [],
      collapsed: [],
    };
  };
  /** ssh の先のマシン dev と「ローカル」を持つ Window を、dev のタブ d2 を選んだまま終えたあとの、次の起動の材料。 */
  async function quitOnRemote(
    more?: (x: ReturnType<typeof start>) => Promise<void>,
  ) {
    const store = memoryStore();
    const serves = {
      [LOCAL]: { ids: ["a", "b"], focus: "a" },
      dev: { ids: ["d1", "d2"], focus: "d1" },
    };
    const x = start({ store, serves, machines: ["dev"], browser: true });
    await settle();
    const g = gwsOfTerm(x.f.workspaces.gws(), "dev", "d2")!;
    x.f.tabs.selectTab(g.id, termKey("dev", "d2"));
    await settle();
    await more?.(x);
    const stored = storedPage(x.f);
    x.quit();
    /** 次の起動。dev へは、connect を呼ぶとつながり、fail を呼ぶとつながらない。local は「ローカル」の様子（省くと、終えたときのまま） */
    const again = (
      dev: { ids?: string[] } = {},
      local: { ids: string[]; focus?: string } = serves[LOCAL],
      pages: StoredTabs = stored,
    ) => {
      let connect!: () => void;
      let fail!: () => void;
      const connecting = new Promise<void>((ok, no) => {
        connect = ok;
        fail = () => no(new Error("ssh"));
      });
      connecting.catch(() => {});
      const y = start({
        store,
        serves: { [LOCAL]: local, dev: { ...serves.dev, ...dev, connecting } },
        machines: ["dev"],
        browser: true,
        stored: pages,
      });
      return { ...y, connect, fail };
    };
    return { again };
  }
  const D2 = { target: "dev", id: "d2" };
  const A = { target: LOCAL, id: "a" };

  it("起動：ssh の先のタブを選んだまま終えたら、つながるまでは「ローカル」のタブを出し、つながって一覧に出たら、選んでいたタブに戻る", async () => {
    const { again } = await quitOnRemote();
    const { f, ui, serve, connect } = again();
    await settle();
    // ワークスペースも別（起動した直後は「ローカル」の kisui serve のフォーカス）
    expect(f.workspaces.focus()).toStrictEqual(A);
    ui.length = 0;
    connect();
    await settle();
    expect(f.workspaces.focus()).toStrictEqual(D2);
    expect(serve("dev").focus).toBe("d2");
    expect(ui.includes("focusTerminal")).toBeTruthy();
    // 戻ったあとは、選んだとおりに移る
    f.tabs.selectTab(
      gwsOfTerm(f.workspaces.gws(), LOCAL, "b")!.id,
      termKey(LOCAL, "b"),
    );
    await settle();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "b" });
  });

  it("起動：つながる前にもう一度終えても・つながらなくても、選んでいた ssh の先のタブは忘れず、次の起動で戻る", async () => {
    const { again } = await quitOnRemote();
    const first = again();
    await settle();
    first.quit();
    const second = again();
    await settle();
    second.fail();
    await settle();
    expect(second.f.workspaces.focus()).toStrictEqual(A);
    second.quit();
    const third = again();
    await settle();
    third.connect();
    await settle();
    expect(third.f.workspaces.focus()).toStrictEqual(D2);
  });

  it("起動：つながるのを待つ間に、人が何か操作した・別のタブが選ばれたら、戻らない。そのとき出していたタブを覚える", async () => {
    for (const act of [
      (x: Features<TabAppParts>) => x.lastTab.touched(),
      (x: Features<TabAppParts>) =>
        x.tabs.selectTab(
          gwsOfTerm(x.workspaces.gws(), LOCAL, "b")!.id,
          termKey(LOCAL, "b"),
        ),
    ]) {
      const { again } = await quitOnRemote();
      const { f, connect, quit } = again();
      await settle();
      act(f);
      await settle();
      const now = f.workspaces.focus();
      expect(now?.target).toBe(LOCAL);
      connect();
      await settle();
      expect(f.workspaces.focus()).toStrictEqual(now);
      quit();
      const next = again();
      next.connect();
      await settle();
      expect(next.f.workspaces.focus()).toStrictEqual(now);
    }
  });

  /** 「ローカル」の kisui serve がフォーカスを持たない（PC を起動し直した）。dev がつながる途中の間は、どのタブも出ない */
  const NO_FOCUS = { ids: ["a", "b"] };
  /** ターミナルのタブ ws を持つ「ローカル」のワークスペース */
  const localGws = (f: Features<TabAppParts>, ws: string) =>
    gwsOfTerm(f.workspaces.gws(), LOCAL, ws)!;
  /** 「ローカル」の Pane の中のコマンドが、Window に頼む */
  const ask = (
    x: ReturnType<typeof start>,
    command: string,
    args: Record<string, unknown>,
  ) =>
    x
      .serve(LOCAL)
      .notify("window.run", { id: "r1", pane: "t-a", tab: "a", command, args });

  /** 人がタブかワークスペースを選ぶ・作る入り口。b は、「ローカル」のタブ b へ移るもの */
  const CHOICES: {
    name: string;
    b: boolean;
    act: (x: ReturnType<typeof start>) => unknown;
  }[] = [
    {
      name: "サイドバー・Workspace switcher でタブを選ぶ",
      b: true,
      act: ({ f }) =>
        f.tabs.selectTab(localGws(f, "b").id, termKey(LOCAL, "b")),
    },
    {
      name: "Workspace switcher でワークスペースを選ぶ",
      b: true,
      act: ({ f }) =>
        f.workspaces.goRow(
          f.workspaces.rows().find((r) => r.gws === localGws(f, "b").id)!,
        ),
    },
    {
      name: "キーで n 番目のワークスペースへ",
      b: true,
      act: ({ f }) =>
        f.commands.runCommand({
          id: "workspace.nth",
          arg: f.workspaces
            .rows()
            .findIndex((r) => r.gws === localGws(f, "b").id),
        }),
    },
    {
      name: "キーで次のワークスペースへ",
      b: false,
      act: ({ f }) =>
        f.commands.runCommand({ id: "workspace.step", arg: "next" }),
    },
    {
      name: "kisui tab show",
      b: true,
      act: (x) => ask(x, "tab.show", { tab: "b" }),
    },
    {
      name: "kisui workspace show",
      b: true,
      act: (x) =>
        ask(x, "workspace.show", { workspace: localGws(x.f, "b").id }),
    },
    {
      name: "kisui tab move-to",
      b: true,
      act: (x) =>
        ask(x, "tab.moveTo", { tab: "b", workspace: localGws(x.f, "a").id }),
    },
    {
      name: "ターミナルのワークスペースを作る",
      b: false,
      act: ({ f }) => f.workspaces.createWorkspace(LOCAL),
    },
    {
      name: "ブラウザのワークスペースを作る",
      b: false,
      act: ({ f }) => f.workspaces.createBrowserWorkspace(),
    },
    {
      name: "ターミナルのタブを足す",
      b: false,
      act: ({ f }) => f.tabs.newTerminalTabOn(localGws(f, "b").id, LOCAL),
    },
    {
      name: "空のタブを足す",
      b: true,
      act: ({ f }) => f.emptyTabs.open(localGws(f, "b").id),
    },
  ];

  it("起動：どのタブもまだ出ていない間に、人がタブを選ぶ・作ると、ssh の先につながっても替わらない。それを次の起動でも出す", async () => {
    for (const { name, b, act } of CHOICES)
      // 選んだ返事が届く前につながっても、後につながっても、同じ
      for (const race of [false, true]) {
        const { again } = await quitOnRemote();
        const x = again({}, NO_FOCUS);
        await settle();
        expect(x.f.workspaces.currentId()).toBeNull();
        void act(x);
        if (!race) await settle();
        const before = race ? undefined : x.f.workspaces.currentId();
        x.connect();
        await settle();
        const now = x.f.workspaces.focus();
        const at = `${name}${race ? "（すぐつながる）" : ""}`;
        expect(now, at).not.toStrictEqual(D2);
        expect(x.f.workspaces.currentId(), at).toBeTruthy();
        if (before !== undefined)
          expect(x.f.workspaces.currentId(), at).toBe(before);
        if (b) expect(now, at).toStrictEqual({ target: LOCAL, id: "b" });
        x.quit();
        if (!b) continue;
        const next = again();
        next.connect();
        await settle();
        expect(next.f.workspaces.focus(), at).toStrictEqual(now);
      }
  });

  it("起動：仮に出しているタブを、`kisui` コマンドで選び直す・そこにページを開くと、そのワークスペースのまま", async () => {
    for (const act of [
      (x: ReturnType<typeof start>) => ask(x, "tab.show", { tab: "a" }),
      // kisui open（ページは、今いるワークスペースのタブに出る）
      ({ f }: ReturnType<typeof start>) =>
        f.apps.pages.openUrlFor(LOCAL, "https://example.com/", "a"),
    ]) {
      const { again } = await quitOnRemote();
      const x = again();
      await settle();
      expect(x.f.workspaces.focus()).toStrictEqual(A);
      void act(x);
      await settle();
      x.connect();
      await settle();
      expect(x.f.workspaces.focus(), String(act)).toStrictEqual(A);
    }
  });

  it("起動：タブを選ばない操作・できなかった操作・アプリが自分で入ったタブは、人が選んだことに数えず、選んでいたタブに戻る", async () => {
    for (const act of [
      // まだ何も出ていない画面を押した
      ({ f }: ReturnType<typeof start>) => f.lastTab.touched(),
      // つながっていないマシンのタブを押した（できないことを伝えるだけ）
      ({ f }: ReturnType<typeof start>) =>
        f.tabs.selectTab(
          gwsOfTerm(f.workspaces.gws(), "dev", "d1")!.id,
          termKey("dev", "d1"),
        ),
      // Workspace switcher で、空のワークスペースを作った（移らない）
      ({ f }: ReturnType<typeof start>) =>
        f.workspaces.createEmptyWorkspace("x"),
      // kisui open（ページのタブを足すだけで、移らない）
      ({ f }: ReturnType<typeof start>) =>
        f.apps.pages.openUrlFor(LOCAL, "https://example.com/", "b"),
      // kisui pane open（移らない）
      (x: ReturnType<typeof start>) =>
        x.serve(LOCAL).notify("pane.open", {
          id: "o1",
          workspace: localGws(x.f, "b").id,
          name: "n",
          dir: "/",
          argv: [],
        }),
    ]) {
      const { again } = await quitOnRemote();
      const x = again({}, NO_FOCUS);
      await settle();
      void act(x);
      await settle();
      expect(x.f.workspaces.currentId(), String(act)).toBeNull();
      x.connect();
      await settle();
      expect(x.f.workspaces.focus(), String(act)).toStrictEqual(D2);
    }
    // 「ローカル」の一覧が空で、アプリが、記録にあった空のワークスペースに入った
    const { again } = await quitOnRemote();
    const x = again({}, { ids: [] });
    await settle();
    expect(x.f.workspaces.currentEmpty()).toBeTruthy();
    x.connect();
    await settle();
    expect(x.f.workspaces.focus()).toStrictEqual(D2);
    // 「ローカル」の一覧も記録も空で、アプリがワークスペースを作って入った
    const none = await quitOnRemote(async ({ f }) => {
      for (const ws of ["a", "b"])
        await f.workspaces.closeWorkspace(localGws(f, ws).id);
      await settle();
    });
    const y = none.again({}, { ids: [] });
    await settle();
    expect(y.f.workspaces.focus()?.target).toBe(LOCAL);
    // 出ている Pane にキーが向いた（画面が自分で向ける。人が押したのではない）
    expect(y.f.tabPanes.activate(y.f.tabPanes.shown()!.active!)).toBeTruthy();
    y.connect();
    await settle();
    expect(y.f.workspaces.focus()).toStrictEqual(D2);
  });

  it("起動：つなぐための問い（ssh の質問）に答えるのは、操作に数えない", async () => {
    const { again } = await quitOnRemote();
    const { f, ask, connect } = again();
    await settle();
    ask({
      id: "c1",
      target: "dev",
      requestId: 1,
      prompt: "Password:",
    } as never);
    f.lastTab.touched();
    f.sessions.reply(1, "x");
    connect();
    await settle();
    expect(f.workspaces.focus()).toStrictEqual(D2);
  });

  it("起動：選んでいた ssh の先のタブが閉じられていたら、出しているタブのまま、それを覚える", async () => {
    const { again } = await quitOnRemote();
    const { f, connect, store } = again({ ids: ["d1"] });
    connect();
    await settle();
    expect(f.workspaces.focus()).toStrictEqual(A);
    expect(loadLastTab(store)).toStrictEqual({
      term: { target: LOCAL, ws: "a" },
    });
  });

  it("起動：同じワークスペースの、種類の違う Pane を並べた Tab で、ssh の先のターミナルかページにキーを向けて終えても、その Tab に戻る", async () => {
    for (const on of ["term", "page"] as const) {
      const { again } = await quitOnRemote(async ({ f }) => {
        // d2 とページを並べた Tab と、「ローカル」のタブ a を、1 つのワークスペースにまとめる
        const g = f.workspaces.currentGws()!.id;
        const leaf = paneKey("dev", "d2", "t-d2");
        await f.beside.port.add("browser", "right", leaf);
        await settle();
        const page = f.apps.pages.shownBrowserTab()!.id;
        expect(f.tabs.moveTabToWorkspace(termKey(LOCAL, "a"), g)).toBeTruthy();
        await settle();
        f.tabs.activateTab(
          g,
          on === "page"
            ? { kind: "browser", id: page }
            : { kind: "term", target: "dev", ws: "d2", title: "" },
        );
        await settle();
        expect(f.tabPanes.shown()?.refs.length).toBe(2);
      });
      const { f, connect } = again();
      await settle();
      expect(f.workspaces.focus()).toStrictEqual(A);
      connect();
      await settle();
      expect(f.workspaces.focus(), on).toStrictEqual(D2);
      // キーを向けていた Pane にも戻る
      expect(f.apps.pages.shownBrowserTab() !== undefined).toBe(on === "page");
    }
  });

  it("起動：ページのタブを出したまま終えたら、そのページを出す。ターミナルの無いワークスペースでも同じ", async () => {
    for (const alone of [false, true]) {
      const store = memoryStore();
      const serves = { [LOCAL]: { ids: ["a", "b"], focus: "a" } };
      const x = start({ store, serves, browser: true });
      await settle();
      if (alone) x.f.workspaces.createBrowserWorkspace();
      await x.f.apps.pages.openUrlFor(LOCAL, "https://example.com/", "a");
      await settle();
      const page = x.f.apps.pages.shownBrowserTab()!.id;
      const at = x.f.workspaces.currentId();
      const stored = storedPage(x.f);
      x.quit();

      const y = start({ store, serves, browser: true, stored });
      await settle();
      expect(y.f.apps.pages.shownBrowserTab()?.id).toBe(page);
      expect(y.f.workspaces.currentId()).toBe(at);
      // 覚えたままなので、その次の起動でも同じ
      y.quit();
      const z = start({ store, serves, browser: true, stored });
      await settle();
      expect(z.f.apps.pages.shownBrowserTab()?.id).toBe(page);
      z.quit();

      // 内蔵ブラウザを使わない設定にしたら、ターミナルのタブを出す
      const off = start({ store, serves, stored });
      await settle();
      expect(off.f.apps.pages.shownBrowserTab()).toBeUndefined();
      expect(off.f.workspaces.focus()).toStrictEqual({
        target: LOCAL,
        id: "a",
      });
    }
  });

  it("起動：裏のワークスペースで出していたブラウザ・DB のタブは、起動したあとも、そのワークスペースで出す", async () => {
    for (const kind of ["browser", "db"] as const) {
      const store = memoryStore();
      const serves = { [LOCAL]: { ids: ["a", "b"], focus: "a" } };
      const x = start({ store, serves, browser: true });
      await settle();
      const a = localGws(x.f, "a").id;
      const b = localGws(x.f, "b").id;
      if (kind === "browser")
        await x.f.apps.pages.openUrlFor(LOCAL, "https://example.com/", "a");
      else {
        const ref = {
          kind,
          id: "db1",
          target: LOCAL,
          connection: "main",
        } as const;
        x.f.workspaces.setGws((s) => addPage(s, a, ref));
        x.f.tabs.activateTab(a, ref);
      }
      await settle();
      const shown = x.f.workspaces.shownContent()!;
      expect(shown.kind).toBe(kind);
      const stored = storedPage(x.f);
      x.f.tabs.selectTab(b, termKey(LOCAL, "b"));
      await settle();
      x.quit();

      const y = start({ store, serves, browser: true, stored });
      await settle();
      expect(y.f.workspaces.currentId()).toBe(b);
      expect(y.f.workspaces.shownContent()?.kind).toBe("term");
      y.f.commands.runCommand({
        id: "workspace.nth",
        arg: y.f.workspaces.rows().findIndex((r) => r.gws === a),
      });
      await settle();
      expect(y.f.workspaces.currentId()).toBe(a);
      expect(refKey(y.f.workspaces.shownContent()!)).toBe(refKey(shown));
      y.quit();
    }
  });

  it("起動：ssh の先につながるのを待つ間は、仮に入ったワークスペースのページを出さず、つながったら戻す。待つ間に操作したら、ターミナルのまま", async () => {
    for (const touch of [false, true]) {
      let page = "";
      let stored: StoredTabs | undefined;
      const { again } = await quitOnRemote(async ({ f }) => {
        const d2 = f.workspaces.currentGws()!.id;
        f.tabs.selectTab(localGws(f, "a").id, termKey(LOCAL, "a"));
        await settle();
        await f.apps.pages.openUrlFor(LOCAL, "https://example.com/", "a");
        await settle();
        page = f.apps.pages.shownBrowserTab()!.id;
        stored = storedPage(f);
        f.tabs.selectTab(d2, termKey("dev", "d2"));
        await settle();
      });
      const { f, connect } = again({}, undefined, stored);
      await settle();
      expect(f.workspaces.focus()).toStrictEqual(A);
      expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
      // 出ている Pane にキーが向いた（画面が自分で向ける。人が押したのではない）
      expect(f.tabPanes.activate(f.tabPanes.shown()!.active!)).toBeTruthy();
      if (touch) f.lastTab.touched();
      connect();
      await settle();
      expect(f.workspaces.focus()).toStrictEqual(touch ? A : D2);
      if (!touch) {
        f.commands.runCommand({
          id: "workspace.nth",
          arg: f.workspaces
            .rows()
            .findIndex((r) => r.gws === localGws(f, "a").id),
        });
        await settle();
      }
      expect(f.workspaces.focus()).toStrictEqual(A);
      expect(f.apps.pages.shownBrowserTab()?.id).toBe(touch ? undefined : page);
    }
  });

  it("起動：ssh の先のワークスペースのページを出したまま終えたら、つながってから、そのページに戻る", async () => {
    let page = "";
    const { again } = await quitOnRemote(async ({ f }) => {
      await f.apps.pages.openUrlFor("dev", "https://example.com/", "d2");
      await settle();
      page = f.apps.pages.shownBrowserTab()!.id;
    });
    const { f, connect } = again();
    await settle();
    expect(f.workspaces.focus()).toStrictEqual(A);
    connect();
    await settle();
    expect(f.workspaces.focus()).toStrictEqual(D2);
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(page);
  });

  describe("空のタブ", () => {
    /** 空のタブ 1 つを、新しいタブのコマンドで作って出した所 */
    async function emptyStart(opts: Parameters<typeof start>[0] = {}) {
      const x = start({
        serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
        ...opts,
      });
      await settle();
      const g = () => x.f.workspaces.currentGws()!;
      x.f.commands.runCommand({ id: "tab.create" });
      await settle();
      return { ...x, g, id: x.f.tabs.shownEmptyTab()!.id };
    }

    it("新しいタブは、空のタブを作って出すだけで、マシンには何も作らない。ターミナルを選ぶと、同じタブがターミナルになる", async () => {
      const { f, g, id, serve } = await emptyStart();
      expect(g().tabs.map((t) => t.kind)).toStrictEqual(["term", "empty"]);
      expect(serve(LOCAL).created.length).toBe(0);
      expect(f.commands.shownTabKind()).toBe("empty");
      // 押し続けても、1 つだけ作る
      void f.emptyTabs.fill(id, "terminal");
      await f.emptyTabs.fill(id, "terminal");
      await settle();
      expect(serve(LOCAL).created.length).toBe(1);
      // 同じマシンなので、使っていたペインのフォルダで始める
      expect(serve(LOCAL).created[0]?.from).toBe("a");
      const added = serve(LOCAL).workspaces[1]!.id;
      expect(g().tabs.map(refKey)).toStrictEqual([
        termKey(LOCAL, "a"),
        termKey(LOCAL, added),
      ]);
      expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: added });
      expect(f.tabs.shownEmptyTab()).toBeUndefined();
    });

    it("ブラウザを選ぶと、同じ場所でブラウザのタブになる", async () => {
      const { f, g, id } = await emptyStart({ browser: true });
      f.emptyTabs.add(g().id);
      await f.emptyTabs.fill(id, "browser");
      await settle();
      expect(g().tabs.map((t) => t.kind)).toStrictEqual([
        "term",
        "browser",
        "empty",
      ]);
      const b = g().tabs[1]!;
      expect(b.kind === "browser" && b.id).toBe(
        f.apps.pages.shownBrowserTab()?.id,
      );
    });

    it("DB は、接続を選ぶ Dialog を出し、選ぶと DB のタブになる。やめると、空のタブのまま", async () => {
      const { f, g, id } = await emptyStart();
      await f.emptyTabs.fill(id, "db");
      expect(f.apps.db.picker()).not.toBeNull();
      f.apps.db.closePicker();
      expect(f.tabs.shownEmptyTab()?.id).toBe(id);
      await f.emptyTabs.fill(id, "db");
      f.apps.db.choose({
        target: LOCAL,
        connection: { name: "main" },
      } as Parameters<typeof f.apps.db.choose>[0]);
      await settle();
      expect(g().tabs.map((t) => t.kind)).toStrictEqual(["term", "db"]);
    });

    it("Pane のマシンは、使っていたターミナルのマシン。替えると、そのマシンに作る。作れなければ、空のタブのまま", async () => {
      const { f, g, id, serve } = await emptyStart({
        serves: {
          [LOCAL]: { ids: ["a"], focus: "a" },
          host1: { ids: ["r"], focus: "r" },
        },
      });
      f.sessions.openAdd();
      f.sessions.submitAdd("host1", "");
      await settle();
      expect(f.emptyTabs.machineOf(id)?.target).toBe(LOCAL);
      expect(f.emptyTabs.machines().map((m) => m.target)).toStrictEqual([
        LOCAL,
        "host1",
      ]);
      f.emptyTabs.setMachine(id, "gone");
      // つながっていないマシンを、黙ってほかのマシンに替えない
      expect([
        f.emptyTabs.machineOf(id)?.target,
        f.emptyTabs.machineOf(id)?.up,
      ]).toStrictEqual(["gone", false]);
      await f.emptyTabs.fill(id, "terminal");
      expect(f.focusError()).not.toBeNull();
      expect(f.tabs.shownEmptyTab()?.id).toBe(id);
      f.emptyTabs.setMachine(id, "host1");
      await f.emptyTabs.fill(id, "terminal");
      await settle();
      expect(serve("host1").created.length).toBe(1);
      expect("from" in serve("host1").created[0]!).toBe(false);
      expect(f.workspaces.focus()?.target).toBe("host1");
      expect(g().tabs.length).toBe(2);
    });

    it("初めから選んであるマシンが切れても、ほかのマシンに替えず、手元の PC に作らない", async () => {
      const { f, g } = await emptyStart({
        serves: {
          [LOCAL]: { ids: ["a"], focus: "a" },
          host1: { ids: ["r"], focus: "r" },
        },
      });
      f.sessions.openAdd();
      f.sessions.submitAdd("host1", "");
      await settle();
      await f.tabs.newTerminalTabOn(g().id, "host1");
      await settle();
      f.commands.runCommand({ id: "tab.create" });
      const id = f.tabs.shownEmptyTab()!.id;
      expect(f.emptyTabs.machineOf(id)?.target).toBe("host1");
      f.sessions.disconnect("host1");
      await settle();
      const m = f.emptyTabs.machineOf(id);
      expect([m?.target, m?.up]).toStrictEqual(["host1", false]);
      const before = g().tabs.length;
      await f.emptyTabs.fill(id, "terminal");
      await settle();
      expect(g().tabs.length).toBe(before);
      expect(f.focusError()).not.toBeNull();
    });

    it("DB の接続を選ぶ間に別のワークスペースへ移しても、選ぶと移した先で DB のタブを出す", async () => {
      const { f, g, id } = await emptyStart({
        serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      });
      const home = g().id;
      f.workspaces.setGws((s) => ({
        list: [...s.list, { id: "g-other", name: "other", num: 9, tabs: [] }],
      }));
      await f.emptyTabs.fill(id, "db");
      expect(f.tabs.moveTabToWorkspace(emptyKey(id), "g-other")).toBeTruthy();
      await settle();
      f.apps.db.choose({
        target: LOCAL,
        connection: { name: "main" },
      } as Parameters<typeof f.apps.db.choose>[0]);
      await settle();
      expect(g().id).toBe("g-other");
      expect(g().id).not.toBe(home);
      expect(g().tabs.map((t) => t.kind)).toStrictEqual(["db"]);
      expect(f.apps.db.shownDbTab()).toBeDefined();
    });

    it("空のタブに Pane の操作は無い。閉じる操作は、聞かずにタブを閉じ、前のターミナルに戻る", async () => {
      const { f, g, ui } = await emptyStart();
      ui.length = 0;
      for (const id of [
        "tab.panes",
        "tab.float",
        "app.window",
        "tab.detach",
        "pane.resize",
      ] as const) {
        const before = f.focusError();
        f.commands.runCommand({ id });
        expect(f.focusError(), id).not.toBe(before);
      }
      expect(ui).toStrictEqual([]);
      f.commands.runCommand({ id: "pane.close" });
      await settle();
      expect(g().tabs.map((t) => t.kind)).toStrictEqual(["term"]);
      expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    });

    it("終えて開き直しても、空のタブと、付けた名前と、選んだマシンは残る", async () => {
      const store = memoryStore();
      const { f, id, quit } = await emptyStart({ store });
      f.emptyTabs.setMachine(id, LOCAL);
      f.commands.runCommand({ id: "tab.rename" });
      f.tabs.submitTabRename("あとで");
      await settle();
      quit();
      const again = start({
        serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
        store,
      });
      await settle();
      expect(again.f.workspaces.currentGws()!.tabs[1]).toStrictEqual({
        kind: "empty",
        id,
        target: LOCAL,
        name: "あとで",
      });
    });
  });

  it("空のタブのワークスペースに足すターミナルのタブは、今のマシンなら、フォーカスしているペインの cwd を求める（#558）", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.tabs.newTerminalTabOn(gid, LOCAL);
    await settle();
    expect(serve(LOCAL).created.at(-1)?.from).toBe("a");
  });

  it("名前を付けて作るタブは、kisui serve が名前を断っても作って移り、付けられなかった理由の知らせを残す", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    // 偽の kisui serve は workspace.rename を断る
    await f.tabs.newTerminalTabOn(gid, LOCAL, "名前");
    await settle();
    const added = serve(LOCAL).workspaces[1]!.id;
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: added });
    expect(f.focusError()?.title ?? "").toMatch(
      /^Could not rename the tab on /,
    );
    expect(f.focusError()?.error ?? "").toMatch(/workspace\.rename/);
  });

  it("ターミナルのタブを足すと同じワークスペースに入り、閉じると隣のタブへ戻る", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.tabs.newTerminalTabOn(gid, LOCAL);
    await settle();
    expect(serve(LOCAL).workspaces.length).toBe(2);
    const added = serve(LOCAL).workspaces[1]!.id;
    // GUI のワークスペースは増えず、タブが 2 つになる。足したタブにフォーカスが移る
    expect(f.workspaces.gws().list.length).toBe(1);
    expect(termsOf(f.workspaces.gws().list[0]!).map((t) => t.ws)).toStrictEqual(
      ["a", added],
    );
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: added });

    f.commands.runCommand({ id: "tab.close" });
    await settle();
    expect(serve(LOCAL).workspaces.map((w) => w.id)).toStrictEqual(["a"]);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    expect(termsOf(f.workspaces.gws().list[0]!).map((t) => t.ws)).toStrictEqual(
      ["a"],
    );
  });

  it("Workspace context のメモを書くエディタのタブは、終われば閉じ（closeOnExit）、書く前に出していたタブへ戻る", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: [
            "workspace.create.command",
            "workspace.create.closeOnExit",
          ],
        },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.tabs.newTerminalTabOn(gid, LOCAL);
    await settle();
    const b = serve(LOCAL).workspaces[1]!.id;
    // 書く前に出していたのは、並びで最初のタブ a（閉じたタブの隣の b ではない）
    f.tabs.selectTab(gid, termKey(LOCAL, "a"));
    await settle();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    /** エディタのタブを開き、エディタが終わったことにする（serve がタブを閉じる） */
    const edit = async (beforeExit?: () => Promise<void>) => {
      const key = await f.tabs.newCommandTabAt(gid, LOCAL, ["/bin/vi"], true);
      await settle();
      expect(key).toBeTruthy();
      const id = serve(LOCAL).workspaces.at(-1)!.id;
      expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id });
      expect(serve(LOCAL).created.at(-1)?.closeOnExit).toBe(true);
      await beforeExit?.();
      const s = serve(LOCAL);
      s.workspaces = s.workspaces.filter((w) => w.id !== id);
      s.notify("workspace.changed", { removed: [id] });
      await settle();
    };
    await edit();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });

    // 書いている間にほかのタブへ移っていたら、そのタブのまま
    await edit(async () => {
      f.tabs.selectTab(gid, termKey(LOCAL, b));
      await settle();
    });
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: b });
  });

  it("closeOnExit のコマンドが返事より先に終わって閉じていたら、タブを入れない（無いタブを残さない）", async () => {
    const { f } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: [
            "workspace.create.command",
            "workspace.create.closeOnExit",
          ],
          exitAtOnce: true,
        },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    expect(
      await f.tabs.newCommandTabAt(gid, LOCAL, ["/bin/true"], true),
    ).toBeUndefined();
    await settle();
    expect(termsOf(f.workspaces.gws().list[0]!).map((t) => t.ws)).toStrictEqual(
      ["a"],
    );
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    expect(f.focusError()).toBeNull();
  });

  it("closeOnExit のコマンドが、足したタブへのフォーカスの返事より先に終わっても、書く前のタブへ戻る", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: [
            "workspace.create.command",
            "workspace.create.closeOnExit",
          ],
          exitOnFocus: true,
        },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.tabs.newTerminalTabOn(gid, LOCAL);
    await settle();
    f.tabs.selectTab(gid, termKey(LOCAL, "a"));
    await settle();
    await f.tabs.newCommandTabAt(gid, LOCAL, ["/bin/vi"], true);
    await settle();
    expect(serve(LOCAL).workspaces.length).toBe(2);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    expect(f.focusError()).toBeNull();
  });

  it("closeOnExit のコマンドが、フォーカスの返事より先に終わって、ブラウザのタブへ戻るときも、閉じたタブへの移動の失敗を知らせない", async () => {
    const { f } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: [
            "workspace.create.command",
            "workspace.create.closeOnExit",
          ],
          exitOnFocus: true,
        },
      },
      browser: true,
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const page = f.apps.pages.shownBrowserTab();
    assert(page);
    await f.tabs.newCommandTabAt(gid, LOCAL, ["/bin/vi"], true);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(page.id);
    expect(f.focusError()).toBeNull();
  });

  it("closeOnExit を知らない kisui serve には送らない（エディタのタブは今までどおり残る）", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["workspace.create.command"],
        },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.tabs.newCommandTabAt(gid, LOCAL, ["/bin/vi"], true);
    await settle();
    expect(serve(LOCAL).created.at(-1)).toStrictEqual({
      argv: ["/bin/vi"],
      name: "",
    });
  });

  it("内蔵ブラウザ：タブを足すとそのページが出て、閉じるとターミナルに戻る", async () => {
    const { f, ui, browserCalls } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    expect(f.apps.browserTabs.tabsReady()).toBe(true);
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab();
    assert(tab, "ブラウザのタブが出ていない");
    // 新しいタブのページ（URL が空）。ワークスペースの並びにも入る
    expect(f.apps.pages.newTabPageId()).toBe(tab.id);
    expect(f.workspaces.gws().list[0]!.tabs.length).toBe(2);
    expect(f.tabs.currentTabKey()?.includes(tab.id)).toBe(true);
    // URL を開くと、そのタブがページになる
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    expect(f.apps.pages.pageTabId()).toBe(tab.id);
    expect(f.apps.pages.shownBrowserTab()?.url).toBe("https://example.com/");
    expect(
      browserCalls.includes(`go ${tab.id} https://example.com/`),
    ).toBeTruthy();
    // ペインの操作は、まずターミナルのグリッドに戻す（見えないペインは動かさない）
    ui.length = 0;
    f.commands.runCommand({ id: "browser.close" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
    expect(f.workspaces.gws().list[0]!.tabs.length).toBe(1);
    expect(ui.includes("focusTerminal")).toBeTruthy();
  });

  /** ターミナル 2 つとブラウザのページ 1 つを、1 つの Tab に並べた所から始める。隣に、ふつうのターミナルのタブがある。 */
  async function mixedStart() {
    const x = start({ browser: true });
    await settle();
    const { f, serve } = x;
    const g = f.workspaces.currentGws()!.id;
    const first = f.workspaces.focus()!.id;
    f.tabs.newTerminalTabOn(g, LOCAL);
    await settle();
    const second = f.workspaces.focus()!.id;
    f.tabs.newTerminalTabOn(g, LOCAL);
    await settle();
    const plain = f.workspaces.focus()!.id;
    f.tabs.newBrowserTab(f.workspaces.currentGws()!);
    await settle();
    const page = f.apps.pages.shownBrowserTab()!.id;
    const leaf = (ws: string) => paneKey(LOCAL, ws, `t-${ws}`);
    f.workspaces.setGws((s) =>
      joinTab(
        joinTab(
          s,
          g,
          { leaf: leaf(first), plain: { pane: leaf(first) }, dir: "right" },
          { pane: browserKey(page) },
        ),
        g,
        { leaf: browserKey(page), plain: { pane: "" }, dir: "down" },
        { pane: leaf(second) },
      ),
    );
    await settle();
    return { ...x, g, first, second, plain, page, leaf, local: serve(LOCAL) };
  }

  it("1 つの Tab に並べた Pane の間を移ると、キーの行き先・サイドバーの行・使うターミナルのタブが合う（#753）", async () => {
    const { f, g, first, second, plain, page, leaf } = await mixedStart();
    const items = () => f.workspaces.rows()[0].tabs;
    expect(items().items.length).toBe(2);
    expect(items().shown).toBe(termKey(LOCAL, first));
    expect(f.tabPanes.shown()?.active).toBe(browserKey(page));
    // 下のターミナル（別のタブ）へ、左のターミナルへ
    f.commands.runCommand({ id: "pane.focus", arg: "down" });
    expect(f.tabPanes.shown()?.active).toBe(leaf(second));
    expect(f.workspaces.focus()?.id).toBe(second);
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    f.commands.runCommand({ id: "pane.focus", arg: "left" });
    expect(f.workspaces.focus()?.id).toBe(first);
    // 隣の Tab へ移って戻ると、最後にキーを向けていた Pane に戻る
    f.commands.runCommand({ id: "pane.focus", arg: "right" });
    expect(f.tabPanes.shown()?.active).toBe(browserKey(page));
    f.tabs.stepTab("next");
    await settle();
    expect(f.tabPanes.shown()?.active).toBe(leaf(plain));
    f.tabs.selectTab(g, items().items[0].key);
    await settle();
    expect(f.tabPanes.shown()?.active).toBe(browserKey(page));
  });

  it("並べた Tab の Pane が無くなっても、同じ Tab の残りを出し続ける。最後の 1 つになれば、ふつうの Tab に戻る（#753）", async () => {
    const { f, first, second, page, leaf, local } = await mixedStart();
    const g = () => f.workspaces.currentGws()!;
    // ページを閉じると、並んでいる次の中身（下のターミナル）
    f.commands.runCommand({ id: "pane.close" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    expect(f.tabPanes.shown()?.refs.length).toBe(2);
    expect(
      !f.apps.browserTabs.tabs().tabs.some((t) => t.id === page),
    ).toBeTruthy();
    // シェルが終わって、Machine の側で消えた
    f.tabPanes.activate(leaf(second));
    local.workspaces = local.workspaces.filter((w) => w.id !== second);
    local.notify("workspace.changed", { removed: [second] });
    await settle();
    expect(f.workspaces.focus()?.id).toBe(first);
    expect(g().mixed).toBeUndefined();
    expect(displayTabs(g()).length).toBe(2);
    expect(f.tabPanes.shown()?.tree).toStrictEqual({ pane: leaf(first) });
  });

  it("並べた Tab を Detached Window に出している間は、Main Window から並びを分けず、タブの Dialog の代わりにその Window を前に出す（#753）", async () => {
    const { f, ui, detached } = start({ browser: true });
    await settle();
    const ws = f.workspaces.focus()!.id;
    const one = paneKey(LOCAL, ws, `t-${ws}`);
    const page = (await f.beside.port.add("browser", "right", one))!;
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!.id;
    for (const h of detached) h({ tab, label: "detached-1" });
    await settle();
    const tree = f.tabPanes.shown()?.tree;
    expect(f.beside.port.leave(page)).toBe(false);
    expect(f.beside.port.leave(one)).toBe(false);
    expect(f.tabPanes.shown()?.tree).toStrictEqual(tree);
    expect(f.focusError()).not.toBeNull();
    // ターミナルは Window に無くても、Tab 全体を Window のものとして扱う（Cmd+W で、見えないターミナルを閉じない）
    f.tabPanes.activate(one);
    for (const id of [
      "tab.panes",
      "tab.float",
      "app.window",
      "pane.close",
    ] as const) {
      ui.length = 0;
      f.commands.runCommand({ id });
      await settle();
      expect(ui, id).toStrictEqual(["focusWindow detached-1"]);
    }
    expect(f.tabPanes.shown()?.tree).toStrictEqual(tree);
  });

  it("並べた Tab を Detached Window に出している間は、その行に印が付き、行を押すとその Window を前に出す。中身の一部だけでも同じ", async () => {
    const { f, ui, g, plain, leaf, detached } = await mixedStart();
    const items = () => f.workspaces.rows()[0].tabs.items;
    const marks = () => items().map((t) => t.detached ?? false);
    expect(marks()).toStrictEqual([false, false]);
    const page = f.apps.pages.shownBrowserTab()!.id;
    for (const h of detached) h({ tab: page, label: "detached-1" });
    expect(marks()).toStrictEqual([true, false]);
    const row = items()[0].key;
    f.tabs.selectTab(g, items()[1].key);
    await settle();
    expect(f.tabPanes.shown()?.active).toBe(leaf(plain));
    // 別のタブの隣には、Window に無い中身（ターミナル）も出せない（Tab 全体が Window のもの）
    await f.beside.port.add("tab", "left", leaf(plain));
    expect(f.beside.choices()).toStrictEqual([]);
    ui.length = 0;
    f.tabs.selectTab(g, row);
    await settle();
    expect(ui.includes("focusWindow detached-1")).toBeTruthy();
    for (const h of detached) h({ tab: page, label: null });
    expect(marks()).toStrictEqual([false, false]);
  });

  it("ペインの Dialog で、ターミナルの隣にブラウザのページを、その隣にターミナルを足す（#753）", async () => {
    const { f, serve } = start({ browser: true });
    await settle();
    const first = f.workspaces.focus()!.id;
    const one = paneKey(LOCAL, first, `t-${first}`);
    const { port } = f.beside;
    const page = await port.add("browser", "right", one);
    await settle();
    expect(page).toBe(browserKey(f.apps.pages.shownBrowserTab()!.id));
    expect(f.tabPanes.shown()?.tree).toStrictEqual({
      dir: "right",
      ratio: 0.5,
      a: { pane: one },
      b: { pane: page },
    });
    // ページの隣に足すターミナルは、同じマシンの新しいタブ。ページを開いたタブのフォルダで始める
    const added = await port.add("terminal", "down", page!);
    await settle();
    const ws = serve(LOCAL).workspaces.at(-1)!.id;
    expect(ws).not.toBe(first);
    expect(serve(LOCAL).created.at(-1)?.from).toBe(first);
    const leaf = paneKey(LOCAL, ws, `t-${ws}`);
    expect(added).toBe(leaf);
    expect(f.tabPanes.shown()?.active).toBe(leaf);
    expect(f.tabPanes.shown()?.tree).toStrictEqual({
      dir: "right",
      ratio: 0.5,
      a: { pane: one },
      b: { dir: "down", ratio: 0.5, a: { pane: page }, b: { pane: leaf } },
    });
    expect(f.workspaces.rows()[0].tabs.items.length).toBe(1);
  });

  /** 「ローカル」と dev の 2 台に、ターミナルのタブが 1 つずつ */
  const TWO = {
    serves: {
      [LOCAL]: { ids: ["a"], focus: "a" },
      dev: { ids: ["d"], focus: "d" },
    },
    machines: ["dev"],
  };

  it("隣に足すターミナルとページは、マシンを選べる。選ばなければ、その Pane と同じマシン", async () => {
    const { f, serve } = start({ ...TWO, browser: true });
    await settle();
    f.tabs.selectTab(
      gwsOfTerm(f.workspaces.gws(), LOCAL, "a")!.id,
      termKey(LOCAL, "a"),
    );
    await settle();
    const one = paneKey(LOCAL, "a", "t-a");
    const { port } = f.beside;
    expect(port.machines().map((m) => [m.target, m.label])).toStrictEqual(
      [LOCAL, "dev"].map((t) => [t, f.sessions.labelOf(t)]),
    );
    expect(port.machineOf(one)).toBe(LOCAL);
    // 同じマシンを選んだら、選ばないときと同じで、ターミナルのタブを分ける
    const ids = () => serve(LOCAL).workspaces.map((w) => w.id);
    const before = ids();
    const split = await port.add("terminal", "down", one, LOCAL);
    await settle();
    expect(paneOfKey(split!)?.ws).toBe("a");
    expect(ids()).toStrictEqual(before);
    // ほかのマシンは、そのマシンに作った新しいターミナルのタブを並べる。フォルダは引き継がない
    const added = await port.add("terminal", "right", one, "dev");
    await settle();
    const ws = serve("dev").workspaces.at(-1)!.id;
    expect(added).toBe(paneKey("dev", ws, `t-${ws}`));
    expect(serve("dev").created.at(-1)?.from).toBeUndefined();
    expect(f.tabPanes.shown()?.active).toBe(added);
    expect(port.machineOf(added!)).toBe("dev");
    // ページは、localhost 系の URL をつなぐ先が、選んだマシンになる
    const page = (await port.add("browser", "down", one, "dev"))!;
    await settle();
    expect(port.machineOf(page)).toBe("dev");
    expect(f.apps.pages.shownBrowserTab()?.target).toBe("dev");
    const here = (await port.add("incognito", "down", added!, LOCAL))!;
    await settle();
    expect(port.machineOf(here)).toBe(LOCAL);
  });

  it("つながっていないマシンは、隣に足すマシンの候補に出ず、選んだ後に切れたら足さない", async () => {
    const { f } = start(TWO);
    await settle();
    f.tabs.selectTab(
      gwsOfTerm(f.workspaces.gws(), LOCAL, "a")!.id,
      termKey(LOCAL, "a"),
    );
    await settle();
    const one = paneKey(LOCAL, "a", "t-a");
    await f.sessions.disconnect("dev");
    await settle();
    const { port } = f.beside;
    expect(port.machines().map((m) => m.target)).toStrictEqual([LOCAL]);
    const tree = f.tabPanes.shown()?.tree;
    expect(await port.add("terminal", "right", one, "dev")).toBeUndefined();
    await settle();
    expect(f.tabPanes.shown()?.tree).toStrictEqual(tree);
    expect(f.focusError()).not.toBeNull();
  });

  it("別のタブを選んで隣に出し、自分だけのタブに戻す（#753）", async () => {
    const { f, g, first, second, plain, page, leaf } = await mixedStart();
    const { port } = f.beside;
    // 選べるのは、今出していないタブ
    await port.add("tab", "left", browserKey(page));
    expect(f.beside.choices().map((t) => t.key)).toStrictEqual([
      termKey(LOCAL, plain),
    ]);
    f.beside.choose(termKey(LOCAL, plain));
    await settle();
    expect(f.beside.picking()).toBeNull();
    expect(f.tabPanes.shown()?.active).toBe(leaf(plain));
    expect(f.tabPanes.shown()?.refs.length).toBe(4);
    // もう選べるタブが無い
    await port.add("tab", "left", browserKey(page));
    expect(f.beside.picking()).toBeNull();
    // 出しても、今の Tab を出したまま。キーは残りの Pane に向く
    expect(port.canLeave(leaf(plain))).toBe(true);
    expect(port.leave(leaf(plain))).toBe(true);
    await settle();
    expect(
      f.tabPanes.shown()?.refs.map((r) => (r.kind === "term" ? r.ws : r.id)),
    ).toStrictEqual([first, page, second]);
    expect(f.tabPanes.shown()?.active).not.toBe(leaf(plain));
    expect(
      displayTabs(f.workspaces.gws().list.find((x) => x.id === g)!).length,
    ).toBe(2);
  });

  it("サイドバーの行の ✕ は、並べた中身を全部閉じ、隣の Tab を出す（#753）", async () => {
    const { f, g, plain, leaf, local } = await mixedStart();
    f.tabs.closeTabRow(g, f.workspaces.rows()[0].tabs.items[0].key);
    await settle();
    expect(local.workspaces.map((w) => w.id)).toStrictEqual([plain]);
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
    expect(f.tabPanes.shown()?.active).toBe(leaf(plain));
    expect(f.tabs.confirmCloseTab()).toBeNull();
  });

  /**
   * 上下に分けたターミナルのタブ 1 つ（split）と、ブラウザのページ 1 つを、1 つの Tab に並べ、上のターミナルにキーを向けた所から始める。
   * 隣に、ふつうのターミナルのタブ（plain）がある。busy は、閉じるのを断るターミナルのタブの id と理由（後から足せる）。
   */
  async function splitStart() {
    const busy: Record<string, "running" | "unsaved"> = {};
    const x = start({ browser: true, serves: { [LOCAL]: { ids: [], busy } } });
    await settle();
    const { f } = x;
    const local = x.serve(LOCAL);
    const g = f.workspaces.currentGws()!.id;
    const split = f.workspaces.focus()!.id;
    f.tabs.newTerminalTabOn(g, LOCAL);
    await settle();
    const plain = f.workspaces.focus()!.id;
    f.tabs.newBrowserTab(f.workspaces.currentGws()!);
    await settle();
    const page = f.apps.pages.shownBrowserTab()!.id;
    const upper = paneKey(LOCAL, split, "t-upper");
    const lower = paneKey(LOCAL, split, "t-lower");
    local.workspaces = local.workspaces.map((w) =>
      w.id === split ? { ...w, terms: ["t-upper", "t-lower"] } : w,
    );
    local.notify("workspace.changed", {
      updated: local.workspaces.filter((w) => w.id === split),
    });
    await settle();
    f.workspaces.setGws((s) =>
      joinTab(
        s,
        g,
        {
          leaf: upper,
          plain: {
            dir: "down",
            ratio: 0.5,
            a: { pane: upper },
            b: { pane: lower },
          },
          dir: "right",
        },
        { pane: browserKey(page) },
      ),
    );
    await settle();
    f.tabPanes.activate(upper);
    await settle();
    const refs = () => f.workspaces.currentGws()!.tabs.map(refKey);
    return { ...x, busy, g, split, plain, page, upper, lower, local, refs };
  }

  it("同じ並びの Tab を 3 通りに閉じる：行の ✕ は Tab の全部、CLI は指した中身だけ、pane.close は今の Pane だけ", async () => {
    // 行の ✕：上下のターミナルとページの全部。隣の Tab を出す
    {
      const { f, g, split, plain, refs } = await splitStart();
      f.tabs.closeTabRow(g, termKey(LOCAL, split));
      await settle();
      expect(refs()).toStrictEqual([termKey(LOCAL, plain)]);
      expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
      expect(f.tabs.currentTabKey()).toBe(termKey(LOCAL, plain));
    }
    // CLI（kisui tab close）でターミナルのタブを指す：上下のターミナル。同じ Tab のページを出し、最後に使ったターミナルは隣のタブ
    {
      const { f, split, plain, page, refs } = await splitStart();
      expect(await f.tabs.closeTermTabNow(LOCAL, split, false)).toBe("closed");
      await settle();
      expect(refs().sort()).toStrictEqual(
        [browserKey(page), termKey(LOCAL, plain)].sort(),
      );
      expect(f.tabs.currentTabKey()).toBe(browserKey(page));
      expect(f.workspaces.currentGws()!.term?.ws).toBe(plain);
    }
    // CLI でページを指す：ページだけ。キーは上のターミナルのまま
    {
      const { f, split, page, plain, upper, refs } = await splitStart();
      f.tabs.closeContent({ kind: "browser", id: page });
      await settle();
      expect(refs()).toStrictEqual([
        termKey(LOCAL, split),
        termKey(LOCAL, plain),
      ]);
      expect(f.tabPanes.shown()?.active).toBe(upper);
    }
    // pane.close：上のターミナルだけ。下のターミナルにキーを向ける
    {
      const { f, split, page, lower, refs } = await splitStart();
      f.commands.runCommand({ id: "pane.close" });
      await settle();
      expect(refs().length).toBe(3);
      expect(f.tabs.currentTabKey()).toBe(termKey(LOCAL, split));
      expect(f.tabPanes.shown()?.tree).toStrictEqual({
        dir: "down",
        ratio: 0.5,
        a: { pane: browserKey(page) },
        b: { pane: lower },
      });
      expect(f.tabPanes.shown()?.active).toBe(lower);
    }
  });

  it("Tab の全部を閉じる途中で断られたら、実際に残った中身を出したまま聞く。やめれば、そのまま残る", async () => {
    const { f, g, busy, split, plain, page, refs } = await splitStart();
    // 隣のターミナルのタブも、同じ Tab に並べる。それだけが断る
    f.workspaces.setGws((s) =>
      joinTab(
        s,
        g,
        { leaf: browserKey(page), plain: { pane: "" }, dir: "down" },
        { pane: paneKey(LOCAL, plain, `t-${plain}`) },
      ),
    );
    busy[plain] = "running";
    await settle();
    f.tabs.closeTabRow(g, termKey(LOCAL, split));
    await settle();
    expect(f.tabs.confirmCloseTab()?.losses[0]).toBe("running");
    const left = [browserKey(page), termKey(LOCAL, plain)];
    expect(refs()).toStrictEqual(left);
    expect(f.tabs.currentTabKey()).toBe(left[0]);
    f.tabs.answerCloseTab(false);
    await settle();
    expect(refs()).toStrictEqual(left);
    expect(f.tabs.currentTabKey()).toBe(left[0]);
    // 閉じると答えれば、残りも閉じる。最後の Tab でも、Workspace は残る
    f.tabs.closeTabRow(g, left[0]);
    await settle();
    f.tabs.answerCloseTab(true);
    await settle();
    expect(refs()).toStrictEqual([]);
    expect(f.workspaces.currentGws()?.id).toBe(g);
    expect(f.tabs.currentTabKey()).toBeUndefined();
  });

  it("閉じる返事を待つ間に人が選んだ Tab は、返事が来ても替えない", async () => {
    const { f, g, split, plain, page, refs } = await splitStart();
    const closing = f.tabs.closeTermTabNow(LOCAL, split, false);
    f.tabs.selectTab(g, termKey(LOCAL, plain));
    await closing;
    await settle();
    expect(refs().length).toBe(2);
    expect(refs().includes(browserKey(page))).toBeTruthy();
    expect(f.tabs.currentTabKey()).toBe(termKey(LOCAL, plain));
  });

  it("つながっていないマシンのターミナルと並べた Tab も、行を押すと開き、並んでいるページにキーを向ける（#753）", async () => {
    const { f, g, page, leaf, first } = await mixedStart();
    const key = f.workspaces.rows()[0].tabs.items[0].key;
    f.tabPanes.activate(leaf(first));
    f.tabs.stepTab("next");
    await settle();
    await f.sessions.disconnect(LOCAL);
    await settle();
    f.tabs.selectTab(g, key);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(page);
  });

  it("内蔵ブラウザ：ブラウザのタブの Dialog の操作（runBrowserOn）は、指したタブに行う。無いタブ・ページの無いタブには何もしない (#459)", async () => {
    const { f, browserCalls } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const first = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(first.id, "https://example.com/");
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const second = f.apps.pages.shownBrowserTab()!;
    expect(second.id).not.toBe(first.id);
    // 出しているのは 2 つ目（新しいタブのページ）。指した 1 つ目に行う
    browserCalls.splice(0);
    f.apps.browserKeys.runBrowserOn(first.id, "reload");
    f.apps.browserKeys.runBrowserOn(first.id, "back");
    await settle();
    expect(browserCalls).toStrictEqual([
      `nav ${first.id} reload`,
      `nav ${first.id} back`,
    ]);
    // ページの無いタブ（新しいタブのページ）と、無いタブには何もしない
    browserCalls.splice(0);
    f.apps.browserKeys.runBrowserOn(second.id, "reload");
    f.apps.browserKeys.runBrowserOn("gone", "reload");
    await settle();
    expect(browserCalls).toStrictEqual([]);
  });

  it("内蔵ブラウザ：browser.rename・browser.close（設定の Shortcut。#459 で木から外した）は、タブ共通の処理で、ブラウザのタブを出しているときだけ動く", async () => {
    const { f } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    // ターミナルのタブを出している間は、名前を変えない・閉じない
    f.commands.runCommand({ id: "browser.rename" });
    f.commands.runCommand({ id: "browser.close" });
    await settle();
    expect(f.tabs.renamingTab()).toBeNull();
    expect(f.workspaces.gws().list[0]!.tabs.length).toBe(1);
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.commands.runCommand({ id: "browser.rename" });
    await settle();
    expect(f.tabs.renamingTab()?.key.includes(tab.id)).toBeTruthy();
    f.tabs.cancelTabRename();
    f.commands.runCommand({ id: "browser.close" });
    await settle();
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
    expect(f.workspaces.gws().list[0]!.tabs.length).toBe(1);
  });

  it("内蔵ブラウザ：ページを Detached Window へ移した・戻した知らせで、タブに印を書き、消す。タブは Main Window の一覧に残る (#608)", async () => {
    const { f, detached } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.detached).toBeUndefined();
    for (const h of detached) h({ tab: tab.id, label: "detached-1" });
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(tab.id);
    expect(f.apps.pages.shownBrowserTab()?.detached).toBe("detached-1");
    for (const h of detached) h({ tab: tab.id, label: null });
    expect(f.apps.pages.shownBrowserTab()?.id).toBe(tab.id);
    expect(f.apps.pages.shownBrowserTab()?.detached).toBeUndefined();
    // もう無いタブの知らせは、何も変えない
    for (const h of detached) h({ tab: "nope", label: "detached-1" });
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(1);
  });

  it("内蔵ブラウザ：ページの問い（confirm など）をタブに書き、人の答えだけを native 側に返す。答えたら片付けて、キーをページに戻す", async () => {
    const { f, browserCalls, pageAsk, detached, ui } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    const ask = (id: number) => ({
      id,
      kind: "confirm" as const,
      origin: "https://example.com",
      message: "消しますか？",
      text: "",
      again: false,
    });
    const send = (a: ReturnType<typeof ask> | null, keys = false) => {
      for (const h of pageAsk) h({ tab: tab.id, ask: a, keys });
    };
    const shown = () => f.apps.pages.shownBrowserTab()?.ask;
    let focused = 0;
    f.apps.pages.setAskFocus(tab.id, () => focused++);
    browserCalls.splice(0);
    ui.length = 0;

    // ページがキーを持っていたときだけ、問いにキーを向ける。出しただけでは、何も答えない
    send(ask(1));
    expect(shown()).toStrictEqual(ask(1));
    expect(focused).toBe(0);
    send(ask(1), true);
    expect(focused).toBe(1);
    await settle();
    expect(browserCalls).toStrictEqual([]);
    // サイドバーの行に印が付く
    const rowOf = () =>
      f.workspaces
        .rows()
        .flatMap((r) => r.tabs.items)
        .find((i) => i.tab === tab.id);
    expect(rowOf()?.pageAsk).toBe(true);

    f.apps.pages.answerAsk(tab.id, { ok: false, text: "", block: false });
    expect(shown()).toBeUndefined();
    expect(rowOf()?.pageAsk).toBeUndefined();
    expect(browserCalls).toStrictEqual([`answer ${tab.id} 1 false  false`]);
    expect(ui).toStrictEqual(["focusTerminal"]);
    // もう出ていない問いには答えない（続けて押した 2 回目）
    f.apps.pages.answerAsk(tab.id, { ok: true, text: "", block: false });
    expect(browserCalls.length).toBe(1);

    // ページが替わった（native 側が、問いは無くなったと知らせる）
    send(ask(2));
    send(null);
    expect(shown()).toBeUndefined();
    // Detached Window へ移したら、Main Window には出さない
    send(ask(3));
    for (const h of detached) h({ tab: tab.id, label: "detached-1" });
    expect(shown()).toBeUndefined();
  });

  it("内蔵ブラウザ：タブを持っていた Detached Window が閉じた知らせ（「閉じた」）で、タブを閉じる (#608)", async () => {
    const { f, detached, closed } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    for (const h of detached) h({ tab: tab.id, label: "detached-1" });
    for (const h of closed) h({ tab: tab.id });
    await settle();
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    expect(f.apps.browserTabs.tabs().tabs.some((t) => t.id === tab.id)).toBe(
      false,
    );
  });

  it("内蔵ブラウザ：読み込みが失敗したままのタブの「読み込み直す」は、前のページでなく、開けなかった URL を開き直す (#432)", async () => {
    const { f, browserCalls, loadFailed } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    // 失敗していなければ、WebView の読み込み直し
    browserCalls.splice(0);
    f.commands.runCommand({ id: "browser.reload" });
    await settle();
    expect(browserCalls).toStrictEqual([`nav ${tab.id} reload`]);
    // 別の URL がページの出る前に失敗した（WebView には example.com が残っている）
    const failed = "https://self-signed.badssl.com/";
    for (const h of loadFailed)
      h({ tab: tab.id, url: failed, reason: "cert-untrusted", detail: "" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.loadError?.url).toBe(failed);
    // ブラウザのタブの Dialog の r・Cmd+R も、失敗の表示の「もう一度開く」（navPage）も、開けなかった URL を開く
    browserCalls.splice(0);
    f.commands.runCommand({ id: "browser.reload" });
    f.apps.pages.navPage(tab.id, "reload");
    await settle();
    expect(browserCalls).toStrictEqual([
      `go ${tab.id} ${failed}`,
      `go ${tab.id} ${failed}`,
    ]);
    // 戻る・進むは、失敗していてもそのまま WebView に頼む
    browserCalls.splice(0);
    f.apps.pages.navPage(tab.id, "back");
    await settle();
    expect(browserCalls).toStrictEqual([`nav ${tab.id} back`]);
  });

  it("内蔵ブラウザ：読み込み中は、ブラウザのタブの Dialog の c・URL バーの「×」・ページの Esc のどれでも止まる。読み込み中でなければ何もしない (#449)", async () => {
    const { f, browserCalls, loading, escape } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    const send = (l: boolean, progress = 0) => {
      for (const h of loading) h({ tab: tab.id, loading: l, progress });
    };
    // 読み込み中でなければ、browser.stop も Esc も何もしない（Esc はページが受けるだけ）
    browserCalls.splice(0);
    f.commands.runCommand({ id: "browser.stop" });
    for (const h of escape) h({ tab: tab.id });
    await settle();
    expect(browserCalls).toStrictEqual([]);
    // 読み込み中は進み具合が入り、止めるとすぐ印が消える
    send(true, 30);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.loading).toStrictEqual({
      progress: 30,
    });
    f.commands.runCommand({ id: "browser.stop" });
    await settle();
    expect(browserCalls).toStrictEqual([`stop ${tab.id}`]);
    expect(f.apps.pages.shownBrowserTab()?.loading).toBeUndefined();
    // 「×」（stopPage）と Esc も同じ
    for (const via of ["button", "escape"]) {
      browserCalls.splice(0);
      send(true, 50);
      await settle();
      if (via === "button") f.apps.pages.stopPage(tab.id);
      else for (const h of escape) h({ tab: tab.id });
      await settle();
      expect(browserCalls, via).toStrictEqual([`stop ${tab.id}`]);
    }
    // 読み込みが終われば印が消える
    send(true, 80);
    send(false);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.loading).toBeUndefined();
  });

  it("内蔵ブラウザ：戻る先・進む先の有無は、native 側の知らせのとおりにタブに入る。開いた直後はどちらも無い (#450)", async () => {
    const { f, history } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.history).toBeUndefined();
    const send = (back: boolean, forward: boolean) => {
      for (const h of history) h({ tab: tab.id, back, forward });
    };
    send(true, false);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.history).toStrictEqual({
      back: true,
      forward: false,
    });
    send(true, true);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.history).toStrictEqual({
      back: true,
      forward: true,
    });
    send(false, true);
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.history).toStrictEqual({
      back: false,
      forward: true,
    });
  });

  it("内蔵ブラウザ：タブの無いワークスペースで o n を押すと、そのワークスペースにタブが入り、ワークスペースは増えない (#416)", async () => {
    const { f } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    const made = f.workspaces.createEmptyWorkspace("empty");
    assert("id" in made);
    f.workspaces.showGws(made.id);
    await settle();
    expect(f.workspaces.currentId()).toBe(made.id);
    const before = f.workspaces.gws().list.length;
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const list = f.workspaces.gws().list;
    expect(list.length).toBe(before);
    const g = list.find((x) => x.id === made.id)!;
    expect(g.tabs.length).toBe(1);
    expect(g.tabs[0]!.kind).toBe("browser");
    expect(f.workspaces.currentId()).toBe(made.id);
  });

  it("内蔵ブラウザ：ブラウザのタブだけのワークスペースで o n を押しても、そのワークスペースにタブが入り、増えない (#416)", async () => {
    const { f } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    f.workspaces.createBrowserWorkspace();
    await settle();
    const gid = f.workspaces.currentId()!;
    const before = f.workspaces.gws().list.length;
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const list = f.workspaces.gws().list;
    expect(list.length).toBe(before);
    expect(list.find((x) => x.id === gid)!.tabs.length).toBe(2);
    expect(f.workspaces.currentId()).toBe(gid);
  });

  it("内蔵ブラウザ：w n のブラウザは、ブラウザのタブ 1 つのワークスペースを 1 つだけ作ってそこへ移る (#416)", async () => {
    const { f } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    const before = f.workspaces.gws().list.length;
    f.workspaces.createBrowserWorkspace();
    await settle();
    const list = f.workspaces.gws().list;
    expect(list.length).toBe(before + 1);
    const gid = f.workspaces.currentId()!;
    const g = list.find((x) => x.id === gid);
    assert(g, "移った先のワークスペースが記録に無い");
    expect(g.tabs.length).toBe(1);
    expect(g.tabs[0]!.kind).toBe("browser");
  });

  it("ssh 先の localhost は、マシンの名前の付いた URL で開く", async () => {
    const { f, serve, ui, browserCalls, page, refused, machineHosts } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY },
        dev: { ids: ["d"], focus: "d" },
      },
      machines: ["dev"],
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.browserTabs.setTabs((x) => ({
      ...x,
      tabs: x.tabs.map((t) => ({ ...t, target: LOCAL })),
    }));
    // 手元のタブからでも、名前で指せる
    f.apps.pages.submitUrlBar(tab.id, "http://dev.localhost:3000/a");
    await settle();
    expect(browserCalls.at(-1)).toBe(
      `go ${tab.id} http://dev.localhost:23456/a`,
    );
    const shown = () => f.apps.pages.shownBrowserTab()?.url;
    expect(shown()).toBe("http://dev.localhost:3000/a");
    for (const h of page)
      h({ tab: tab.id, url: "http://dev.localhost:23456/b", loading: true });
    expect(shown()).toBe("http://dev.localhost:3000/b");
    // 外部ブラウザには、名前の付かない URL と、つなぐマシンを渡す
    f.commands.runCommand({ id: "browser.external" });
    await settle();
    expect(ui.includes("openUrl dev http://localhost:3000/b")).toBeTruthy();
    // プロキシに通すと、出しているページのマシンのものだけを開ける
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    f.apps.pages.submitUrlBar(tab.id, "http://dev.localhost:3000/c");
    await settle();
    expect(browserCalls.at(-1)).toBe(
      `go ${tab.id} http://kremote.localhost:3000/c`,
    );
    for (const h of page)
      h({ tab: tab.id, url: "http://kremote.localhost:3000/d", loading: true });
    expect(shown()).toBe("http://dev.localhost:3000/d");
    // 区切りがマシンの名前と同じでも、記録しているマシンのもの
    for (const h of page)
      h({
        tab: tab.id,
        url: "http://dev.kremote.localhost:3000/e",
        loading: true,
      });
    expect(shown()).toBe("http://dev.dev.localhost:3000/e");
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    expect(f.focusError()).toBeNull();
    f.apps.pages.submitUrlBar(tab.id, "http://localhost:3000/");
    await settle();
    expect(f.focusError()?.error ?? "").toMatch(/localhost of another machine/);
    f.setFocusError(null);
    // ssh 先のプログラムの頼み：自分の localhost は名前を付けて開き、ほかのマシンのものは断る
    const tabs = () => f.apps.browserTabs.tabs().tabs;
    const was = tabs().length;
    serve("dev").notify("browser.open", {
      workspaceId: "d",
      url: "http://localhost:3000/",
    });
    await settle();
    expect(tabs().at(-1)?.url).toBe("http://dev.localhost:3000/");
    expect(tabs().length).toBe(was + 1);
    await expect(
      f.apps.pages.openUrlChecked("other", "http://dev.localhost:3000/", "x"),
    ).rejects.toThrow(/only the localhost of its own machine/);
    expect(tabs().length).toBe(was + 1);
    // ページの中のリンク：native 側が断れるよう、名前を渡してある。断られたら、URL はそのままで、理由を出す
    expect(
      machineHosts
        .at(-1)
        ?.hosts.some((h) => h.name === "dev" && h.target === "dev"),
    ).toBeTruthy();
    const before = tabs().map((x) => x.url);
    for (const h of refused)
      h({
        tab: tab.id,
        url: "http://dev.localhost:3000/",
        kind: "page",
      });
    expect(f.focusError()?.error ?? "").toMatch(/enter it in the URL bar/);
    expect(tabs().map((x) => x.url)).toStrictEqual(before);
  });

  it("native 側が断ったページの遷移は、出しているページと同じ origin なら、正しい中継で開き直す", async () => {
    onTestFinished(() => void vi.useRealTimers());
    vi.useFakeTimers({ toFake: ["Date"] });
    const { f, browserCalls, page, refused, machineHosts } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY },
        dev: { ids: ["d"], focus: "d" },
      },
      machines: ["dev"],
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const { id } = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(id, "http://dev.localhost:3000/a");
    await settle();
    const tabs = () => f.apps.browserTabs.tabs().tabs;
    const refuse = async (
      url: string,
      kind: "page" | "newWindow" | "other" = "page",
    ) => {
      f.setFocusError(null);
      vi.advanceTimersByTime(60_000);
      browserCalls.splice(0);
      for (const h of refused) h({ tab: id, url, kind });
      await settle();
      return f.focusError()?.error ?? "";
    };
    // 自分のページの中の移動
    expect(await refuse("http://dev.localhost:3000/b")).toBe("");
    expect(browserCalls).toStrictEqual([
      `go ${id} http://dev.localhost:23456/b`,
    ]);
    expect(tabs()[0]!.url).toBe("http://dev.localhost:3000/b");
    // 別のポートは断る
    expect(await refuse("http://dev.localhost:3001/")).toMatch(/3001/);
    expect(browserCalls).toStrictEqual([]);
    // iframe の中などの移動で、ページ全体を替えない
    expect(await refuse("http://dev.localhost:3000/w", "other")).toMatch(/URL/);
    expect(browserCalls).toStrictEqual([]);
    // 新しい Window は、新しいタブ
    expect(await refuse("http://dev.localhost:3000/new", "newWindow")).toBe("");
    expect(tabs().map((x) => x.url)).toStrictEqual([
      "http://dev.localhost:3000/b",
      "http://dev.localhost:3000/new",
    ]);
    // 開いたタブがまた開いても、合わせて数える
    vi.advanceTimersByTime(60_000);
    for (let i = 0; i < 8; i++) {
      const tab = tabs().at(-1)!.id;
      for (const h of refused)
        h({ tab, url: "http://dev.localhost:3000/new", kind: "newWindow" });
      await settle();
    }
    expect(tabs().length).toBe(2 + 5);
    f.apps.browserTabs.setTabs((x) => ({ ...x, tabs: x.tabs.slice(0, 1) }));
    // 開き直すたびに転送が返るサーバーでは、開き直すのをやめて理由を出す
    vi.advanceTimersByTime(60_000);
    browserCalls.splice(0);
    for (let i = 0; i < 8; i++) {
      for (const h of refused)
        h({ tab: id, url: "http://dev.localhost:3000/loop", kind: "page" });
      await settle();
    }
    expect(browserCalls.slice()).toStrictEqual(
      Array(5).fill(`go ${id} http://dev.localhost:23456/loop`),
    );
    expect(f.focusError()?.error ?? "").toMatch(/loop/);
    // ほかのサイトのページからは、同じ URL でも断る
    for (const h of page)
      h({ tab: id, url: "https://example.com/", loading: true });
    expect(await refuse("http://dev.localhost:3000/b")).toMatch(/URL bar/);

    // 記録しているタブ：native 側に別名を渡す。自分の名前は別名で開き直し、ほかの名前と、新しい Window は断る
    f.apps.pages.submitUrlBar(id, "http://dev.localhost:3000/a");
    await settle();
    f.apps.pages.shownBrowserTab();
    f.apps.browserTabs.setTabs((x) => ({
      ...x,
      tabs: x.tabs.map((y) =>
        y.id === id
          ? {
              ...y,
              proxy: {
                port: 1,
                scope: "s",
                ca: "",
                machine: "dev",
                loopback: "krec.localhost",
              },
            }
          : y,
      ),
    }));
    f.apps.pages.submitUrlBar(id, "http://dev.localhost:3000/a");
    await settle();
    expect(
      machineHosts.at(-1)?.aliases.includes("krec.localhost"),
    ).toBeTruthy();
    expect(await refuse("http://dev.krec.localhost:3000/r")).toBe("");
    expect(browserCalls).toStrictEqual([
      `go ${id} http://krec.localhost:3000/r`,
    ]);
    expect(await refuse("http://other.krec.localhost:3000/")).toMatch(
      /http:\/\/other\.localhost:3000/,
    );
    expect(
      await refuse("http://dev.krec.localhost:3000/", "newWindow"),
    ).toMatch(/URL/);
  });

  it("内蔵ブラウザを使わないときは、ブラウザのタブを読まず、URL は外部ブラウザで開く", async () => {
    const { f, ui } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    expect(f.apps.browserTabs.tabsReady()).toBe(false);
    f.apps.pages.openUrlFor(LOCAL, "https://example.com/", "a");
    await settle();
    expect(ui.includes(`openUrl ${LOCAL} https://example.com/`)).toBeTruthy();
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
  });

  it("URL を開けないとき、openUrlFor は画面に出し、openUrlChecked は画面に出さずに理由で断る", async () => {
    const { f } = start({ serves: { [LOCAL]: { ids: ["a"], focus: "a" } } });
    await settle();
    const { openUrlFor, openUrlChecked } = f.apps.pages;
    await expect(
      openUrlChecked(LOCAL, "https://unopenable.example/", "a"),
    ).rejects.toSatisfy((e) => e === "no browser");
    await expect(
      openUrlChecked(LOCAL, "file:///etc/passwd", "a"),
    ).rejects.toThrow(/Only http and https URLs can be opened: file:/);
    openUrlFor(LOCAL, "file:///etc/passwd", "a");
    await settle();
    expect(f.focusError()).toBeNull();
    openUrlFor(LOCAL, "https://unopenable.example/", "a");
    await settle();
    expect(f.focusError()?.error).toBe("no browser");
  });

  it("ペインの中のコマンドの、URL を開く頼みを、受け持つ所へ渡す", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    serve(LOCAL).notify("browser.open", {
      workspaceId: "a",
      url: "https://example.com/x",
    });
    await settle();
    // 内蔵ブラウザを使っているので、そのワークスペースの新しいタブで開く
    expect(f.apps.pages.shownBrowserTab()?.url).toBe("https://example.com/x");
  });

  it("今のタブと別のマシンにターミナルのタブを足すと、そのマシンのフォルダは使わず from を付けない（#558）", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a" },
        host1: { ids: ["r"], focus: "r" },
      },
    });
    await settle();
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "");
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    await f.tabs.newTerminalTabOn(gid, "host1");
    await settle();
    expect("from" in serve("host1").created.at(-1)!).toBe(false);
    expect(serve("host1").created.length).toBe(1);
  });

  it("リモートを足すと、つながってから config.local.toml に書き、Dialog を閉じる。外すと config.local.toml から消し、接続を切る", async () => {
    const { f, serve, machines } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a" },
        host1: { ids: ["r"], focus: "r" },
      },
    });
    await settle();
    expect(f.sessions.hosts()).toStrictEqual(["host1"]);
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "");
    expect(f.sessions.addPending()?.target).toBe("host1");
    await settle();
    expect(f.sessions.adding()).toBe(false);
    expect(f.sessions.addPending()).toBeNull();
    expect(f.sessions.machines().map((m) => m.target)).toStrictEqual(["host1"]);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
    expect(f.sessions.states().host1?.kind).toBe("connected");
    // localStorage でなく config.local.toml に書いた
    expect(machines).toStrictEqual([{ ssh: "host1", name: null, local: true }]);
    // リモートのワークスペースも並ぶ。フォーカスは「ローカル」のまま
    expect(f.workspaces.rows().length).toBe(2);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
    expect(serve("host1").workspaces.length).toBe(1);

    f.sessions.removeFromSidebar("host1");
    await settle();
    expect(machines).toStrictEqual([]);
    expect(f.sessions.targets()).toStrictEqual([LOCAL]);
    expect(f.sessions.sessions().host1).toBeUndefined();
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
  });

  it("足すマシンを config.local.toml に書いている間にやめると、書き終わったものを消し、足さない", async () => {
    const { f, machines, edit } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a" },
        host1: { ids: ["r"], focus: "r" },
      },
    });
    await settle();
    // 書き終わるのを、やめるまで止めておく
    let written = () => {};
    edit.wait = new Promise((r) => (written = r));
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "");
    await settle();
    expect(f.sessions.addPending()?.target).toBe("host1");
    expect(f.sessions.states().host1?.kind).toBe("connected");

    f.sessions.cancelAdd();
    edit.wait = undefined;
    written();
    await settle();
    expect(f.sessions.adding()).toBe(false);
    expect(machines).toStrictEqual([]);
    expect(f.sessions.targets()).toStrictEqual([LOCAL]);
    expect(f.sessions.sessions().host1).toBeUndefined();

    // やめたあとも、同じマシンを足せる
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "");
    await settle();
    expect(f.sessions.adding()).toBe(false);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
  });

  it("足す Dialog の入力を直したら、前に足せなかった理由を消す", async () => {
    const { f } = start({ serves: { [LOCAL]: { ids: ["a"], focus: "a" } } });
    await settle();
    f.sessions.openAdd();
    f.sessions.submitAdd("-host1", "");
    expect(f.sessions.addError()).toBe(
      "An ssh destination cannot start with - or @",
    );
    f.sessions.editAdd();
    expect(f.sessions.addError()).toBeUndefined();
    expect(f.sessions.adding()).toBe(true);
  });

  it("config.local.toml に書けなければ、足す Dialog に理由を出して切る。名前を変える・外すも、理由を出して変えない", async () => {
    const { f, machines, edit } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a" },
        host1: { ids: ["r"], focus: "r" },
      },
    });
    await settle();
    // 足す：書けなければ、Dialog は開いたまま理由を出し、一覧に入れず、接続を切る
    edit.fail = true;
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "");
    await settle();
    expect(f.sessions.adding()).toBe(true);
    expect(f.sessions.addPending()).toBeNull();
    expect(f.sessions.addError()).toBe(
      "Could not write config.local.toml: /c/config.local.toml: 書けません",
    );
    expect(f.sessions.targets()).toStrictEqual([LOCAL]);
    expect(f.sessions.sessions().host1).toBeUndefined();
    expect(machines).toStrictEqual([]);

    // 書けるようになれば足せる
    edit.fail = false;
    f.sessions.submitAdd("host1", "");
    await settle();
    expect(f.sessions.adding()).toBe(false);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);

    // 名前を変える：config.local.toml の名前が変わり、入力欄を閉じる
    f.sessions.openRename("host1");
    f.sessions.submitRename("host1", "ホスト");
    await settle();
    expect(f.sessions.renaming()).toBeNull();
    expect(machines).toStrictEqual([
      { ssh: "host1", name: "ホスト", local: true },
    ]);
    expect(f.sessions.labelOf("host1")).toBe("ホスト");
    // 書けなければ、入力欄に理由を出し、名前は変えない
    edit.fail = true;
    f.sessions.openRename("host1");
    f.sessions.submitRename("host1", "別");
    await settle();
    expect(f.sessions.renaming()).toBe("host1");
    expect(f.sessions.renameError() ?? "").toMatch(/書けません/);
    expect(f.sessions.labelOf("host1")).toBe("ホスト");
    f.sessions.closeRename();

    // 外す：書けなければ、右下の知らせに理由を出し、一覧にも残し、接続も切らない
    f.sessions.removeFromSidebar("host1");
    await settle();
    expect(f.focusError()?.title).toBe("Could not remove ホスト");
    expect(f.focusError()?.error ?? "").toMatch(/書けません/);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
    expect(f.sessions.states().host1?.kind).toBe("connected");
    expect(machines.length).toBe(1);
  });

  it("ssh の質問の Dialog に出すマシンは、その質問を出した接続の行き先のマシン（サイドバーの名前・ssh の行き先・色）", async () => {
    const { f, ask } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a" },
        host1: { ids: ["r"], focus: "r" },
      },
    });
    await settle();
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "本番");
    await settle();
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);

    // 質問の文は、つなぎ先のサーバーが決められる（別のマシンの名前も書ける）。Dialog に出すマシンは、native 側が渡した行き先で決まる
    ask({
      requestId: 1,
      conn: "c1",
      target: "host1",
      prompt: "(other-host) Password:",
    });
    const asked = f.sessions.asks()[0];
    expect(asked?.prompt).toBe("(other-host) Password:");
    expect(f.sessions.askMachine(asked!.target)).toStrictEqual({
      label: "本番",
      target: "host1",
      color: f.sessions.colors().host1,
    });
    expect(f.sessions.colors().host1).toBeDefined();

    // サイドバーにまだ無いマシン（足すためにつないでいる最中）の質問は、行き先をそのまま出す
    ask({ requestId: 2, conn: "c2", target: "host2", prompt: "Password:" });
    expect(f.sessions.askMachine(f.sessions.asks()[1]!.target)).toStrictEqual({
      label: "host2",
    });
  });

  it("マシンのターミナルの始め方を変えると config.local.toml に書き、次に作るターミナルから kisui serve に渡す（設定は作るたびに読み直す）", async () => {
    const cap = ["workspace.create.shell"];
    const { f, serve, machines, local, edit } = start({
      serves: {
        [LOCAL]: { ids: ["a"], focus: "a", capabilities: cap },
        host1: { ids: ["r"], focus: "r", capabilities: cap },
        old: { ids: ["o"], focus: "o" },
      },
    });
    await settle();
    for (const t of ["host1", "old"]) {
      f.sessions.openAdd();
      f.sessions.submitAdd(t, "");
      await settle();
    }
    // 何も書いていなければ、空で渡す（そのマシンの設定のまま）
    await f.workspaces.createWorkspace("host1");
    expect(serve("host1").created).toStrictEqual([{ startDir: "", shell: "" }]);

    // リモート：[[gui.machines]] の項目に書く。前後の空白は除く
    await f.sessions.openTermEdit("host1");
    expect(f.sessions.termEditing()).toStrictEqual({
      target: "host1",
      values: {},
    });
    f.sessions.submitTermEdit(" ~/work ", "/usr/bin/fish");
    await settle();
    expect(f.sessions.termEditing()).toBeNull();
    expect(machines[0]).toStrictEqual({
      ssh: "host1",
      name: null,
      local: true,
      startDir: "~/work",
      shell: "/usr/bin/fish",
    });
    await f.workspaces.createWorkspace("host1");
    expect(serve("host1").created[1]).toStrictEqual({
      startDir: "~/work",
      shell: "/usr/bin/fish",
    });
    // 開き直すと、今の値が入っている。形の違う値は書かずに、理由を出す
    await f.sessions.openTermEdit("host1");
    expect(f.sessions.termEditing()?.values).toStrictEqual({
      startDir: "~/work",
      shell: "/usr/bin/fish",
    });
    f.sessions.submitTermEdit("work", "");
    expect(f.sessions.termEditError() ?? "").toMatch(/absolute path/);
    f.sessions.submitTermEdit("", "fish -l");
    expect(f.sessions.termEditError() ?? "").toMatch(/absolute path/);
    expect(machines[0].startDir).toBe("~/work");
    // 空にすると消す
    f.sessions.submitTermEdit("", "");
    await settle();
    expect(f.sessions.termEditing()).toBeNull();
    expect([machines[0].startDir, machines[0].shell]).toStrictEqual([
      null,
      null,
    ]);

    // ローカル：[server] に書く。native 側が断れば（この PC で実行できない）、理由を出して Dialog を閉じない
    await f.sessions.openTermEdit(LOCAL);
    edit.fail = true;
    f.sessions.submitTermEdit("", "~/bin/none");
    await settle();
    expect(f.sessions.termEditing()?.target).toBe(LOCAL);
    expect(f.sessions.termEditError()).toBe(
      "~/bin/none is not a file that can be run on this computer",
    );
    edit.fail = false;
    f.sessions.submitTermEdit("~/src", "/bin/zsh");
    await settle();
    expect(f.sessions.termEditing()).toBeNull();
    expect(local.terminal).toStrictEqual({
      startDir: "~/src",
      shell: "/bin/zsh",
    });
    await f.workspaces.createWorkspace(LOCAL);
    expect(serve(LOCAL).created.at(-1)).toStrictEqual({
      startDir: "~/src",
      shell: "/bin/zsh",
    });
    // 設定ファイルを手で書き換えても、kisui serve を止めずに、次のターミナルから効く
    local.terminal = { shell: "/bin/bash" };
    await f.workspaces.createWorkspace(LOCAL);
    expect(serve(LOCAL).created.at(-1)).toStrictEqual({
      startDir: "",
      shell: "/bin/bash",
    });

    // 印の無い古い kisui serve には、設定があっても送らない
    await f.sessions.openTermEdit("old");
    f.sessions.submitTermEdit("~/work", "/bin/zsh");
    await settle();
    expect(machines[1].shell).toBe("/bin/zsh");
    await f.workspaces.createWorkspace("old");
    expect(serve("old").created).toStrictEqual([{}]);
  });

  it("コマンドは、画面の側ですること（Dialog を出す・サイドバーの開閉）を CommandUi に頼む", async () => {
    const { f, ui } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    ui.length = 0;
    f.commands.runCommand({ id: "machine.dialog" });
    f.commands.runCommand({ id: "workspace.switch" });
    f.commands.runCommand({ id: "workspace.switch", arg: "tab" });
    f.commands.runCommand({ id: "sidebar.toggle" });
    f.commands.runCommand({ id: "sidebar.resize" });
    f.commands.runCommand({ id: "pane.resize" });
    f.commands.runCommand({ id: "help.keys" });
    expect(ui).toStrictEqual([
      "openMachines",
      "openWorkspaceSwitcher ws",
      "openWorkspaceSwitcher tab",
      "toggleSidebar",
      "toggleSidebarResize",
      "toggleResizeMode",
      "openKeyList",
    ]);
    // できないことは、知らせに出す（ブラウザのタブを出していないときの o のコマンド）
    f.commands.runCommand({ id: "browser.reload" });
    expect(f.focusError()).not.toBeNull();
  });

  const flow = (id: number, over: Partial<ProxyFlow> = {}): ProxyFlow => ({
    id,
    time: 0,
    method: "GET",
    scheme: "https",
    host: "example.com",
    path: "/",
    status: 200,
    state: "done",
    reqSize: 0,
    respSize: 2,
    durationMs: 1,
    ...over,
  });

  it("プロキシ：CLI（kisui proxy。#517）が指した、出していないタブは、通し始め・止め・やめても、キーを動かさない", async () => {
    const { f, ui, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a", "b"],
          focus: "a",
          capabilities: ["proxy", "proxy.pane", "proxy.hold"],
        },
      },
    });
    await settle();
    const ref = { kind: "term", target: LOCAL, ws: "b", title: "" } as const;
    const old = f.proxy.subjectOf(ref);
    assert(old);
    const fails: unknown[] = [];
    const fail = (p: unknown) => void fails.push(p);
    // 通していないタブを止める・やめるのは、理由を返してできない
    expect(await f.proxy.holdOf(old, true, fail)).toBe(false);
    expect(await f.proxy.stopOf(old, fail)).toBe(false);
    expect(fails.length).toBe(2);
    expect(f.focusError(), "Notice には出さない").toBeNull();
    ui.length = 0;
    const s = await f.proxy.openPanelOf(old, fail);
    assert(s);
    await settle();
    expect([...serve(LOCAL).proxy.keys()]).toStrictEqual(["pane:t1"]);
    // タブを指し直すと、通しているペインに当たる（続けて呼んでも、ペインは増えない）
    expect(f.proxy.subjectOf(ref)?.scope).toBe("pane:t1");
    expect(f.proxy.stateOf(s)).toStrictEqual({
      port: 40000,
      holding: false,
      held: 0,
    });
    // 出しているのは a なので、パネルは出ず、キーも動かない
    expect(f.proxy.panel()).toBeUndefined();
    expect(await f.proxy.holdOf(s, true, fail)).toBe(true);
    expect(f.proxy.stateOf(s)?.holding).toBe(true);
    expect(f.proxy.closePanelOf(s)).toBe(true);
    await settle();
    expect(f.proxy.stateOf(s)?.holding).toBe(false);
    expect(await f.proxy.stopOf(s, fail)).toBe(true);
    expect(f.proxy.stateOf(s)).toBeUndefined();
    expect(!ui.includes("focusProxyPanel")).toBeTruthy();
    expect(!ui.includes("focusTerminal")).toBeTruthy();
    expect(fails.length).toBe(2);
    // Database tab は通せない
    expect(
      f.proxy.subjectOf({
        kind: "db",
        id: "d1",
        target: LOCAL,
        connection: "main",
      }),
    ).toBeUndefined();
  });

  it("プロキシ：ターミナルでパネルを開くと、隣に通すターミナルを足して、その通信だけが一覧に出る。閉じても通したまま、やめると外れる", async () => {
    const { f, ui, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
    });
    await settle();
    expect(f.proxy.panel()).toBeUndefined();
    ui.length = 0;
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    // 動いているシェルは、あとから通せない。下に、通すターミナルを足す
    expect(serve(LOCAL).split.at(-1)?.split).toStrictEqual({
      target: "t-a",
      dir: "down",
    });
    expect([...serve(LOCAL).proxy.keys()]).toStrictEqual(["pane:t1"]);
    const panel = f.proxy.panel();
    assert(panel, "パネルが出ていない");
    expect(panel.subject.kind).toBe("term");
    expect(panel.scope.port).toBe(40000);
    // キーは、足したターミナルに置く（すぐに打てるように）
    expect(!ui.includes("focusProxyPanel")).toBeTruthy();
    expect(f.terminals.termGroup()?.activeId).toBe("t1");
    expect(f.proxy.isProxiedPane(LOCAL, "t1")).toBe(true);
    expect(f.proxy.isProxiedPane(LOCAL, "t-a")).toBe(false);
    // サイドバーのタブの行に、通している印が出る
    const proxiedRows = () =>
      f.workspaces.rows().flatMap((r) => r.tabs.items.map((t) => !!t.proxied));
    expect(proxiedRows()).toStrictEqual([true]);
    // 通信の知らせが一覧に入り、同じ id は置き換わる
    serve(LOCAL).notify("proxy.flow", {
      scope: "pane:t1",
      flow: flow(1, { state: "pending", status: 0 }),
    });
    serve(LOCAL).notify("proxy.flow", { scope: "pane:t1", flow: flow(1) });
    // ほかの単位の知らせは入れない
    serve(LOCAL).notify("proxy.flow", { scope: "ws:zzz", flow: flow(9) });
    await settle();
    expect(
      f.proxy.panel()?.scope.flows.map((x) => [x.id, x.status]),
    ).toStrictEqual([[1, 200]]);
    // 選ぶと中身を読む
    serve(LOCAL).proxy.get("pane:t1")!.flows.push(flow(1));
    f.proxy.step("next");
    await settle();
    expect(f.proxy.panel()?.selected).toBe(1);
    expect(f.proxy.panel()?.detail?.detail?.respBody.text).toBe("ok");
    // もう開いているときは、キーを向けるだけ（通し直さない・ペインを足さない）
    const starts = () =>
      serve(LOCAL).methods.filter((m) => m === "proxy.start").length;
    expect(starts()).toBe(1);
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(starts()).toBe(1);
    expect(serve(LOCAL).split.length).toBe(1);
    expect(ui.includes("focusProxyPanel")).toBeTruthy();
    // 通していないペインに移っても、パネルは出たまま
    f.tabPanes.move("left");
    await settle();
    expect(f.proxy.proxied()).toBe(false);
    expect(f.proxy.panel()).toBeTruthy();
    f.tabPanes.move("right");
    await settle();
    // 閉じても、通したまま
    ui.length = 0;
    f.commands.runCommand({ id: "proxy.close" });
    expect(f.proxy.panel()).toBeUndefined();
    expect(f.proxy.proxied()).toBe(true);
    expect(ui.includes("focusTerminal")).toBeTruthy();
    expect(!serve(LOCAL).methods.includes("proxy.stop")).toBeTruthy();
    // やめる
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    expect(f.proxy.proxied()).toBe(false);
    expect(proxiedRows()).toStrictEqual([false]);
    expect(serve(LOCAL).proxy.get("pane:t1")?.layers).toStrictEqual([]);
    expect(f.focusError()).toBeNull();
    // 通していないタブで「やめる」は、できないと知らせる
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    expect(f.focusError()).not.toBeNull();
    // もう一度開くと、同じペインを通し直す（ペインは増えない）
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.proxy.panel()?.scope.scope).toBe("pane:t1");
    expect(serve(LOCAL).split.length).toBe(1);
  });

  it("プロキシ：種類の違う Pane を並べた Tab では、選んだ Pane の通信だけを通す。パネルは Tab に 1 つで、別の Pane で開くと替わる", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
      browser: true,
    });
    await settle();
    await f.beside.port.add("browser", "right", paneKey(LOCAL, "a", "t-a"));
    await settle();
    const page = f.apps.pages.shownBrowserTab()!;
    expect(f.tabPanes.shown()?.refs.length).toBe(2);
    // ページで開く：ページだけが通る
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect([...serve(LOCAL).proxy.keys()]).toStrictEqual([
      `browser:${page.id}`,
    ]);
    expect(f.proxy.panel()?.subject.kind).toBe("browser");
    expect(serve(LOCAL).split.length).toBe(0);
    // 隣のターミナルに移っても、パネルはページのまま
    expect(f.tabPanes.move("left")).toBeTruthy();
    await settle();
    expect(f.proxy.proxied()).toBe(false);
    expect(f.proxy.panel()?.subject.kind).toBe("browser");
    // ターミナルで開くと、足したターミナルのパネルに替わる。ページは通したまま
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.proxy.panel()?.scope.scope).toBe("pane:t1");
    expect(f.proxy.isProxiedPage(page.id)).toBe(true);
    expect(f.proxy.isProxiedPane(LOCAL, "t-a")).toBe(false);
    // やめるのは、キーを向けている Pane だけ
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    expect(f.proxy.isProxiedPane(LOCAL, "t1")).toBe(false);
    expect(f.proxy.isProxiedPage(page.id)).toBe(true);
    expect(f.proxy.panel()).toBeUndefined();
  });

  it("プロキシ：通したタブの localhost は別名で開き、タブには元の URL が残る。リモートのマシンのものは、中継をプロキシに伝える", async () => {
    const { f, serve, browserCalls, page } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    const url = "http://localhost:3000/a.html?b=1";
    f.apps.pages.submitUrlBar(tab.id, url);
    await settle();
    // 通していない間は、URL を替えない
    expect(browserCalls.at(-1)).toBe(`go ${tab.id} ${url}`);
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.proxy?.loopback).toBe(
      "klocal.localhost",
    );
    f.apps.pages.submitUrlBar(tab.id, url);
    await settle();
    const alias = "http://klocal.localhost:3000/a.html?b=1";
    expect(browserCalls.at(-1)).toBe(`go ${tab.id} ${alias}`);
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(url);
    // ページから届く URL は、元の URL に戻す。外のサイトは変えない
    for (const h of page)
      h({
        tab: tab.id,
        url: "http://klocal.localhost:3001/next",
        loading: true,
      });
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(
      "http://localhost:3001/next",
    );
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    expect(browserCalls.at(-1)).toBe(`go ${tab.id} https://example.com/`);
    expect(serve(LOCAL).relayed).toStrictEqual([]);
    // やめたあとに届いた、前のページの知らせも戻す
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    for (const h of page) h({ tab: tab.id, url: alias, loading: false });
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(url);

    // リモートのマシンのワークスペースのタブ
    f.apps.browserTabs.setTabs((s) => ({
      ...s,
      tabs: s.tabs.map((t) => ({ ...t, target: "host1" })),
    }));
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    f.apps.pages.submitUrlBar(tab.id, url);
    await settle();
    expect(browserCalls.at(-1)).toBe(
      `go ${tab.id} http://kremote.localhost:3000/a.html?b=1`,
    );
    expect(serve(LOCAL).relayed).toStrictEqual([
      { scope: `browser:${tab.id}`, port: 3000, local: 23456 },
    ]);
  });

  it("プロキシ：層 http をやめると、記録をやめて待ち受け口は残り、印が消える。入れ直すと、また記録する", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    const given = tab.proxy;
    assert(given);
    expect(f.proxy.isProxiedPage(tab.id)).toBe(true);
    f.proxy.toggleLayer("http");
    await settle();
    expect(serve(LOCAL).proxy.get(given.scope)?.layers).toStrictEqual([]);
    expect(f.proxy.panel()?.scope.layers).toStrictEqual([]);
    expect(f.proxy.isProxiedPage(tab.id)).toBe(false);
    // ページは読み直さない（待ち受け口は同じ）
    expect(f.apps.pages.shownBrowserTab()?.proxy).toStrictEqual(given);
    // 記録していない間は、要求を止められない
    f.commands.runCommand({ id: "proxy.hold" });
    await settle();
    expect(!serve(LOCAL).methods.includes("proxy.hold")).toBeTruthy();
    f.proxy.toggleLayer("http");
    await settle();
    expect(f.proxy.panel()?.scope.layers).toStrictEqual(["http"]);
    // ページが開いた新しいタブは、同じ scope を使う。そのタブにも印が出る
    const child = {
      ...f.apps.pages.shownBrowserTab()!,
      id: "tchild",
      opener: tab.id,
    };
    f.apps.browserTabs.setTabs((s) => ({ ...s, tabs: [...s.tabs, child] }));
    expect(f.proxy.isProxiedPage(child.id)).toBe(true);
    f.apps.browserTabs.setTabs((s) => ({
      ...s,
      tabs: s.tabs.filter((x) => x.id !== child.id),
    }));
    // 記録をやめてパネルを閉じたあとも、プロキシを通すのをやめられる
    f.setFocusError(null);
    f.proxy.toggleLayer("http");
    await settle();
    f.commands.runCommand({ id: "proxy.close" });
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.proxy).toBeUndefined();
    expect(serve(LOCAL).proxy.size).toBe(0);
    expect(f.focusError()).toBeNull();
  });

  it("プロキシ：要求を止めるのを入れると、止まった要求が選ばれ、流す・書き換えて流す・捨てるを kisui serve に頼む。パネルを閉じると、止めるのをやめる（#411）", async () => {
    const { f, ui, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: [...PROXY, "proxy.resend", "proxy.hold"],
        },
      },
    });
    await settle();
    // 通していないタブでは、できないと知らせる
    f.commands.runCommand({ id: "proxy.hold" });
    await settle();
    expect(f.focusError()).not.toBeNull();
    expect(!serve(LOCAL).methods.includes("proxy.hold")).toBeTruthy();

    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    f.commands.runCommand({ id: "proxy.close" });
    expect(f.proxy.panel()).toBeUndefined();
    // パネルを閉じていても、リーダーから入れられる。入れると、パネルが開く
    ui.length = 0;
    f.commands.runCommand({ id: "proxy.hold" });
    await settle();
    const sc = serve(LOCAL).proxy.get("pane:t1")!;
    expect(sc.holding).toBe(true);
    expect(f.proxy.panel()?.scope.holding).toBe(true);
    expect(ui.includes("focusProxyPanel")).toBeTruthy();

    // 止まった要求が届くと、それが選ばれる
    const held = (id: number) => flow(id, { status: 0, state: "held" });
    const arrive = (id: number) => {
      sc.flows.push(held(id));
      serve(LOCAL).notify("proxy.flow", { scope: "pane:t1", flow: held(id) });
    };
    arrive(1);
    await settle();
    expect(f.proxy.panel()?.selected).toBe(1);
    // 止めている要求を選んでいる間は、次に止まった要求に選び直さない
    arrive(2);
    arrive(3);
    await settle();
    expect(f.proxy.panel()?.selected).toBe(1);

    // そのまま流す。次に古い、止めている要求が選ばれる
    await f.proxy.releaseHeld("forward");
    await settle();
    expect(serve(LOCAL).released).toStrictEqual([
      { scope: "pane:t1", id: 1, action: "forward" },
    ]);
    expect(f.proxy.panel()?.scope.flows[0]?.state).toBe("pending");
    expect(f.proxy.panel()?.selected).toBe(2);

    // 書き換えて流す：欄を開いて送ると、送り直すのではなく、止めた要求を書き換えて流す
    await f.proxy.startEdit();
    expect(f.proxy.panel()?.edit?.held).toBe(true);
    f.proxy.editDraft({ url: "https://example.com/edited" });
    await f.proxy.sendEdit();
    await settle();
    expect(serve(LOCAL).released[1]).toStrictEqual({
      scope: "pane:t1",
      id: 2,
      action: "edit",
      method: "GET",
      url: "https://example.com/edited",
      headers: [["Accept", "*/*"]],
      body: "",
    });
    expect(!serve(LOCAL).methods.includes("proxy.resend")).toBeTruthy();
    expect(f.proxy.panel()?.edit).toBeUndefined();
    expect(f.proxy.panel()?.scope.flows[1]?.edited).toBe(true);
    expect(f.proxy.panel()?.selected).toBe(3);

    // 捨てる。ほかに止めている要求が無ければ、選んだまま
    await f.proxy.releaseHeld("drop");
    await settle();
    expect(serve(LOCAL).released[2]?.action).toBe("drop");
    expect(f.proxy.panel()?.selected).toBe(3);
    expect(f.proxy.panel()?.scope.flows[2]?.state).toBe("failed");
    // 止めていない通信は、流せないと知らせる
    const before = f.focusError();
    await f.proxy.releaseHeld("forward");
    expect(f.focusError()).not.toStrictEqual(before);
    expect(serve(LOCAL).released.length).toBe(3);

    // パネルを閉じると、止めるのをやめる
    f.commands.runCommand({ id: "proxy.close" });
    await settle();
    expect(sc.holding).toBe(false);
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.proxy.panel()?.scope.holding).toBe(false);
  });

  it("プロキシ：ブラウザのタブでパネルを開くと、そのタブに待ち受け口が付く（画面が webview を作り直す）。タブを閉じると止める", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    const tab = f.apps.pages.shownBrowserTab()!;
    f.apps.pages.submitUrlBar(tab.id, "https://example.com/");
    await settle();
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    const scope = `browser:${tab.id}`;
    expect([...serve(LOCAL).proxy.keys()]).toStrictEqual([scope]);
    // タブは、プロキシの認証局の証明書を持つ（native 側は、これに連なる証明書だけを受け入れる）
    expect(f.apps.pages.shownBrowserTab()?.proxy).toStrictEqual({
      scope,
      port: 40000,
      ca: "CA",
      loopback: "klocal.localhost",
      machine: LOCAL,
    });
    expect(f.proxy.panel()?.subject.kind).toBe("browser");
    // ターミナルのタブに移ると、そのタブのパネルは出ない（タブごとに開く）。戻ると出る
    const gid = f.workspaces.currentGws()!.id;
    f.tabs.goNthTab(0);
    await settle();
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    expect(f.proxy.panel()).toBeUndefined();
    expect(f.proxy.proxied()).toBe(false);
    f.tabs.goNthTab(1);
    await settle();
    expect(f.workspaces.currentGws()!.id).toBe(gid);
    expect(f.proxy.panel()).toBeTruthy();
    // タブを閉じると、その単位を止める
    f.commands.runCommand({ id: "browser.close" });
    await settle();
    expect(serve(LOCAL).proxy.size).toBe(0);
    expect(f.proxy.panel()).toBeUndefined();
  });

  it("プロキシ：やめると、ブラウザのタブから待ち受け口が外れる（画面がプロキシ無しで作り直す）", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.proxy).toBeTruthy();
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.proxy).toBeUndefined();
    expect(serve(LOCAL).proxy.size).toBe(0);
    expect(f.proxy.panel()).toBeUndefined();
  });

  it("プロキシ：古い kisui serve（プロキシの印が無い）・通せるタブを出していないときは、できないと知らせる", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.focusError()).not.toBeNull();
    expect(!serve(LOCAL).methods.includes("proxy.start")).toBeTruthy();
    expect(f.proxy.panel()).toBeUndefined();
  });

  it("プロキシ：つないだとき、kisui serve が通しているターミナルは通したまま戻り、前の Window のブラウザのタブの残りと、タブごとに通す版の残りは止める", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
    });
    serve(LOCAL).proxy.set("pane:t-a", {
      port: 41000,
      layers: ["http"],
      termId: "t-a",
      flows: [flow(3)],
    });
    serve(LOCAL).proxy.set("browser:gone", {
      port: 41001,
      layers: ["http"],
      flows: [],
    });
    serve(LOCAL).proxy.set("ws:a", {
      port: 41002,
      layers: ["http"],
      flows: [],
    });
    await settle();
    expect(f.proxy.proxied()).toBe(true);
    expect([...serve(LOCAL).proxy.keys()]).toStrictEqual(["pane:t-a"]);
    // パネルは閉じたまま。開くと、通し直さずに、記録が出る
    expect(f.proxy.panel()).toBeUndefined();
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(!serve(LOCAL).methods.includes("proxy.start")).toBeTruthy();
    expect(f.proxy.panel()?.scope.flows.map((x) => x.id)).toStrictEqual([3]);
  });

  it("プロキシ：記録を読んでいる間に届いた知らせは、答えの一覧より進んでいれば当てる", async () => {
    const { f, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
    });
    await settle();
    // 答えの一覧では「待っている」通信が、答えより先に届く知らせでは終わっている
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    serve(LOCAL).proxy.get("pane:t1")!.flows = [
      flow(1, { state: "pending", status: 0 }),
      flow(2),
    ];
    serve(LOCAL).lateFlow = flow(1);
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(
      f.proxy.panel()?.scope.flows.map((x) => [x.id, x.state]),
    ).toStrictEqual([
      [1, "done"],
      [2, "done"],
    ]);
    // 一覧より古い知らせ（答えより先に届いた「待っている」）では、戻さない
    f.commands.runCommand({ id: "proxy.stop" });
    await settle();
    serve(LOCAL).proxy.get("pane:t1")!.flows = [flow(1)];
    serve(LOCAL).lateFlow = flow(1, { state: "pending", status: 0 });
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(
      f.proxy.panel()?.scope.flows.map((x) => [x.id, x.state]),
    ).toStrictEqual([[1, "done"]]);
  });

  it("プロキシ：手元の kisui serve との接続が切れたら、通しているブラウザのタブをプロキシ無しに戻す", async () => {
    const { f } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", capabilities: PROXY } },
      browser: true,
    });
    await settle();
    f.commands.runCommand({ id: "browser.new" });
    await settle();
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.proxy).toBeTruthy();
    await f.sessions.disconnect(LOCAL);
    await settle();
    expect(f.sessions.states()[LOCAL]?.kind).not.toBe("connected");
    expect(f.apps.pages.shownBrowserTab()?.proxy).toBeUndefined();
    expect(f.proxy.panel()).toBeUndefined();
  });
  it("Workspace context（#607）：リーダーの r で今のワークスペースの一覧を開き、足す・消すと native 側が覚える", async () => {
    const { f, context } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    f.commands.runCommand({ id: "workspaceContext.open" });
    await settle();
    expect(f.workspaceContext.dialog()?.id).toBe(gid);
    // そのワークスペースのマシンを、パスのマシンに選んでおく
    expect(f.workspaceContext.dialog()?.machine).toBe(LOCAL);
    expect(f.workspaceContext.items()).toStrictEqual([]);
    const url = {
      kind: "url",
      url: "https://example.com/docs",
      title: "Docs",
    } as const;
    const dir = {
      kind: "path",
      machine: LOCAL,
      path: "~/work",
      title: "",
    } as const;
    expect(await f.workspaceContext.add(url)).toStrictEqual({ item: url });
    expect(await f.workspaceContext.add(dir)).toStrictEqual({ item: dir });
    expect(f.workspaceContext.items()).toStrictEqual([url, dir]);
    expect(context[gid]).toStrictEqual([url, dir]);
    expect(await f.workspaceContext.remove(url)).toBeUndefined();
    expect(context[gid]).toStrictEqual([dir]);
    // 閉じて開き直すと、覚えたものが出る
    f.workspaceContext.closeDialog();
    expect(f.workspaceContext.dialog()).toBeNull();
    f.commands.runCommand({ id: "workspaceContext.open" });
    await settle();
    expect(f.workspaceContext.items()).toStrictEqual([dir]);
  });

  it("Workspace context：URL は、内蔵ブラウザが有効ならそのワークスペースの新しい Browser tab で開き、o と、無効なときは OS のブラウザで開く。コピーは URL をクリップボードに入れる", async () => {
    const item = {
      kind: "url",
      url: "https://example.com/docs",
      title: "",
    } as const;
    const on = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    const gid = on.f.workspaces.currentGws()!.id;
    on.f.workspaceContext.openDialog();
    on.f.workspaceContext.open(item);
    await settle();
    expect(on.f.workspaceContext.dialog()).toBeNull();
    expect(on.f.apps.pages.shownBrowserTab()?.url).toBe(item.url);
    expect(
      on.f.workspaces
        .gws()
        .list.find((g) => g.id === gid)
        ?.tabs.some((t) => t.kind === "browser"),
    ).toBeTruthy();
    expect(!on.ui.some((x) => x.startsWith("openUrl "))).toBeTruthy();
    // o は、内蔵ブラウザが有効でも OS のブラウザ
    on.f.workspaceContext.openDialog();
    on.f.workspaceContext.open(item, "external");
    await settle();
    expect(on.ui.includes(`openUrl ${LOCAL} ${item.url}`)).toBeTruthy();
    on.f.workspaceContext.openDialog();
    on.f.workspaceContext.copy(item);
    await settle();
    expect(on.ui.includes(`copy ${item.url}`)).toBeTruthy();

    const off = start({ serves: { [LOCAL]: { ids: ["a"], focus: "a" } } });
    await settle();
    off.f.workspaceContext.openDialog();
    off.f.workspaceContext.open(item);
    await settle();
    expect(off.ui.includes(`openUrl ${LOCAL} ${item.url}`)).toBeTruthy();
  });

  it("Workspace context：パスは、そのマシンの新しい Terminal tab を、そのフォルダでだけ始める指定（requireDir）で開く。古い kisui serve のマシンには送らない", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["workspace.create.requireDir"],
        },
        old: { ids: ["o"], focus: "o" },
      },
    });
    await settle();
    f.sessions.openAdd();
    f.sessions.submitAdd("old", "");
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    const dir = (machine: string) =>
      ({ kind: "path", machine, path: "~/work", title: "" }) as const;

    f.workspaceContext.openDialog();
    expect(f.workspaceContext.cannotDo(dir(LOCAL), "open")).toBeNull();
    f.workspaceContext.open(dir(LOCAL));
    await settle();
    // 今のタブの cwd（from）も、今のタブのフォルダも付けない
    expect(serve(LOCAL).created).toStrictEqual([
      { dir: "~/work", requireDir: true },
    ]);
    // 作ったタブは、一覧を開いたワークスペースに入る
    expect(f.workspaces.gws().list.find((g) => g.id === gid)?.tabs.length).toBe(
      2,
    );

    // 古い kisui serve（印が無い）・今のマシンの一覧に無いマシン：開く操作ができず、何も送らない
    f.workspaceContext.openDialog();
    for (const m of ["old", "gone"]) {
      expect(f.workspaceContext.cannotDo(dir(m), "open"), m).not.toBeNull();
      f.workspaceContext.open(dir(m));
      await settle();
      expect(f.workspaceContext.dialog(), m).not.toBeNull();
    }
    expect(serve("old").created).toStrictEqual([]);
  });

  it("Workspace context（#610）：パスを、今出している Terminal tab のペインを分けて、そのフォルダでだけ始める指定（term.create の dir）で開く。違うマシンのパス・古い kisui serve では開かない", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["workspace.create.requireDir", "term.create.dir"],
        },
        other: {
          ids: ["o"],
          focus: "o",
          capabilities: ["workspace.create.requireDir", "term.create.dir"],
        },
      },
    });
    await settle();
    f.sessions.openAdd();
    f.sessions.submitAdd("other", "");
    await settle();
    const dir = (machine: string) =>
      ({ kind: "path", machine, path: "~/work", title: "" }) as const;

    f.workspaceContext.openDialog();
    expect(f.workspaceContext.cannotDo(dir(LOCAL), "pane")).toBeNull();
    f.workspaceContext.open(dir(LOCAL), "pane");
    await settle();
    expect(f.workspaceContext.dialog()).toBeNull();
    // 今のタブ（a）のペインを分け、フォルダは dir で渡す（~ は kisui serve がホームに直す）。新しいタブは作らない
    expect(serve(LOCAL).split.length).toBe(1);
    expect(serve(LOCAL).split[0]?.workspaceId).toBe("a");
    expect(serve(LOCAL).split[0]?.dir).toBe("~/work");
    expect(serve(LOCAL).created).toStrictEqual([]);
    expect(f.focusError()).toBeNull();

    // 違うマシンのパス：ペインでは開けず（1 つのタブに 1 つのマシン）、何も送らない。新しいタブでは開ける
    f.workspaceContext.openDialog();
    expect(f.workspaceContext.cannotDo(dir("other"), "pane")).not.toBeNull();
    expect(f.workspaceContext.cannotDo(dir("other"), "open")).toBeNull();
    f.workspaceContext.open(dir("other"), "pane");
    await settle();
    expect(f.workspaceContext.dialog()).not.toBeNull();
    expect(serve(LOCAL).split.length).toBe(1);
    expect(serve("other").split).toStrictEqual([]);
  });

  it("Workspace context（#610）：term.create の dir を知らない古い kisui serve には、ペインで開く操作を出さず、送らない", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["workspace.create.requireDir"],
        },
      },
    });
    await settle();
    const item = {
      kind: "path",
      machine: LOCAL,
      path: "/srv",
      title: "",
    } as const;
    f.workspaceContext.openDialog();
    expect(f.workspaceContext.cannotDo(item, "pane")).not.toBeNull();
    expect(f.workspaceContext.cannotDo(item, "open")).toBeNull();
    f.workspaceContext.open(item, "pane");
    await settle();
    expect(serve(LOCAL).split).toStrictEqual([]);
  });

  it("Workspace context（#610）：ペインで開くフォルダが無ければ、ペインを足さずに、理由を伝える", async () => {
    const { f, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["term.create.dir"],
          refuseDir: "missing",
        },
      },
    });
    await settle();
    f.workspaceContext.openDialog();
    f.workspaceContext.open(
      { kind: "path", machine: LOCAL, path: "~/gone", title: "" },
      "pane",
    );
    await settle();
    expect(serve(LOCAL).split.length).toBe(1);
    expect(f.focusError()?.title).toBe("Could not open the folder in a pane");
    expect(f.focusError()?.error ?? "").toMatch(/~\/gone is not a folder/);
  });

  it("Workspace context（#610）：Browser tab を出している間は、パスをペインで開く操作を出さない。リーダーの R は、そのページの URL と題を足す", async () => {
    const { f, context, ui, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["term.create.dir", "pane.cwd"],
          cwd: "/srv/app",
        },
      },
      browser: true,
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    f.tabs.openBrowserTab("https://example.com/docs", "Docs");
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(
      "https://example.com/docs",
    );
    f.workspaceContext.openDialog();
    expect(
      f.workspaceContext.cannotDo(
        { kind: "path", machine: LOCAL, path: "/srv", title: "" },
        "pane",
      ),
    ).not.toBeNull();
    f.workspaceContext.closeDialog();

    f.commands.runCommand({ id: "workspaceContext.addCurrent" });
    await settle();
    expect(context[gid]).toStrictEqual([
      {
        kind: "url",
        url: "https://example.com/docs",
        title: "Docs",
        titleFrom: "page",
      },
    ]);
    expect(
      ui.includes(
        "toast Added to the Workspace context: https://example.com/docs",
      ),
    ).toBeTruthy();
    // ページを出している間は、裏の Terminal tab のフォルダを聞かない
    expect(serve(LOCAL).asked).toStrictEqual([]);
  });

  it("Workspace context（#610）：シークレットのタブの URL は、リーダーの R で足さない", async () => {
    const { f, context } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a" } },
      browser: true,
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    f.commands.runCommand({ id: "browser.incognito" });
    await settle();
    const t = f.apps.pages.shownBrowserTab()!;
    expect(t.incognito).toBe(true);
    f.apps.browserTabs.setTabs((x) => ({
      ...x,
      tabs: x.tabs.map((y) =>
        y.id === t.id ? { ...y, url: "https://secret.example/" } : y,
      ),
    }));
    f.commands.runCommand({ id: "workspaceContext.addCurrent" });
    await settle();
    expect(context[gid]).toBeUndefined();
    expect(f.focusError()).not.toBeNull();
  });

  it("Workspace context（#610）：Terminal tab を出している間のリーダーの R は、キーを向けているペインの作業ディレクトリを kisui serve に聞き、そのタブのマシンと一緒に足す", async () => {
    const { f, context, ui, serve } = start({
      serves: {
        [LOCAL]: {
          ids: ["a"],
          focus: "a",
          capabilities: ["pane.cwd"],
          cwd: "/srv/app",
        },
      },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    f.commands.runCommand({ id: "workspaceContext.addCurrent" });
    await settle();
    expect(serve(LOCAL).asked).toStrictEqual([
      { workspaceId: "a", pane: "t-a" },
    ]);
    expect(context[gid]).toStrictEqual([
      { kind: "path", machine: LOCAL, path: "/srv/app", title: "" },
    ]);
    expect(
      ui.some(
        (x) =>
          x.startsWith("toast Added to the Workspace context: ") &&
          x.endsWith(": /srv/app"),
      ),
    ).toBeTruthy();
  });

  it("Workspace context（#610）：pane.cwd を知らない古い kisui serve には聞かず、足さずに理由を伝える", async () => {
    const { f, context, serve } = start({
      serves: { [LOCAL]: { ids: ["a"], focus: "a", cwd: "/srv/app" } },
    });
    await settle();
    const gid = f.workspaces.currentGws()!.id;
    f.commands.runCommand({ id: "workspaceContext.addCurrent" });
    await settle();
    expect(serve(LOCAL).asked).toStrictEqual([]);
    expect(context[gid]).toBeUndefined();
    expect(f.focusError()?.title).toBe("Cannot add to the Workspace context");
  });

  it("Workspace context：ワークスペースが無ければ、一覧を開かずに、できないことを伝える", async () => {
    const { f } = start({ serves: { [LOCAL]: { ids: ["a"], focus: "a" } } });
    await settle();
    await f.workspaces.closeWorkspace(f.workspaces.currentGws()!.id);
    await settle();
    expect(f.workspaces.currentGws()).toBeUndefined();
    f.commands.runCommand({ id: "workspaceContext.open" });
    expect(f.workspaceContext.dialog()).toBeNull();
    expect(f.focusError()).not.toBeNull();
  });
});
