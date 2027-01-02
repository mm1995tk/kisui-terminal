// 結合テストの下ごしらえ：機能の持ち物（compose.ts）を、偽の native 側（kisui serve と内蔵ブラウザの代わり）につないで動かす。
// 画面（.tsx）は DOM が無いと描けないので、画面の側に頼むこと（FeatureUi・CommandUi）は、呼ばれたことを覚えるだけの偽物にする。
import { createRoot } from "solid-js";
import { onTestFinished } from "vitest";

import type { StoredTabs } from "#pane-apps/browser/ui/features/tabs.ts";
import { newTermLink } from "#pane-apps/terminal/ui/features/link.ts";
import type { CommandUi } from "../../src/features/commands/run.ts";
import {
  createFeatures,
  type FeaturePorts,
  type Features,
  type FeatureUi,
} from "../../src/features/compose.ts";
import type { KeyValueStore } from "../../src/features/key_value_store.ts";
import { LOCAL } from "../../src/features/sessions/native.ts";
import type { ContextItem } from "../../src/features/workspace_context/items.ts";
import type { WorkspaceContextOs } from "../../src/features/workspace_context/store.ts";
import type { DetachedAskEvent } from "../../src/features/workspaces/detach.ts";
import { joinTab } from "../../src/features/workspaces/membership.ts";
import { paneKey } from "../../src/features/workspaces/mixed.ts";
import {
  gwsOfTerm,
  termKey,
  termsOf,
} from "../../src/features/workspaces/model.ts";
import { tabAppSetup, type TabAppParts } from "../../src/registry/tab_apps.ts";
import { fakeBrowser } from "./fake_browser.ts";
import { fakeNative, type ServeOptions, type Serves } from "./fake_serve.ts";

export type F = Features<TabAppParts>;
export type Started = ReturnType<typeof launch>;

/** 待っている処理（返事・知らせ・effect）が済むまで待つ。偽の native 側はタイマーを使わないので、時間は待たない。 */
export async function settle(): Promise<void> {
  for (let i = 0; i < 10; i++) await new Promise((r) => setImmediate(r));
}

/** 外から済ませる Promise。 */
export function gate() {
  let open!: () => void;
  let refuse!: (why: unknown) => void;
  const passed = new Promise<void>((yes, no) => {
    open = yes;
    refuse = no;
  });
  passed.catch(() => {});
  return { passed, open, refuse };
}

/** 「ローカル」の kisui serve に、ワークスペース ids がある。フォーカスは最初のもの */
export const onLocal = (
  ids: string[],
  more: Partial<ServeOptions> = {},
): Serves => ({ [LOCAL]: { ids, focus: ids[0], ...more } });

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

export function memoryStore(): KeyValueStore & { map: Map<string, string> } {
  const map = new Map<string, string>();
  return {
    map,
    getItem: (k) => map.get(k) ?? null,
    setItem: (k, v) => void map.set(k, v),
  };
}

/** Window を起動する（機能の持ち物を、偽の native 側につないで作る）。つなぎ終わるのは待たない。 */
export function launch(
  opts: {
    serves?: Serves;
    browser?: boolean;
    store?: KeyValueStore;
    stored?: StoredTabs;
    /** 設定ファイルのマシンの ssh の行き先 */
    machines?: string[];
  } = {},
) {
  const native = fakeNative(opts.serves ?? {});
  const browser = fakeBrowser(opts.stored);
  const context = fakeContext();
  const store = opts.store ?? memoryStore();
  /** 画面の側に頼まれたこと（届いた順） */
  const ui: string[] = [];
  /** 移らないまま終わった移動を受け取るもの（テストが入れる） */
  const hooks: { gaveUp?: () => void } = {};
  /** Detached Window の頼みの受け手（画面が入れる） */
  let request: (e: DetachedAskEvent) => void = () => {};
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
      onRequest: async (h) => {
        request = h;
        return () => {};
      },
    },
    clipboardHistory: async () => [],
    workspaceContext: context.os,
    updates: {
      check: async () => null,
      checkNow: async () => ({ status: "latest", current: "1" }) as never,
      install: async () => {},
    },
  };
  const { f, quit } = createRoot((dispose) => ({
    quit: dispose,
    f: createFeatures({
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
    }),
  }));
  // 接続を閉じ、タイマーを止める（残すと、テストのプロセスが終わらない）
  onTestFinished(quit);
  return {
    f,
    hooks,
    /** アプリを終える */
    quit,
    ui,
    store,
    /** config.local.toml に書いたマシン */
    machines: native.machines,
    edit: native.edit,
    localConfig: native.local,
    /** native 側が ssh の質問を Window へ渡したふりをする */
    ask: native.ask,
    serve: native.serveOf,
    browserCalls: browser.calls,
    /** 内蔵ブラウザの native 側からの知らせを送る */
    send: browser.send,
    machineHosts: browser.machineHosts,
    /** native 側が、Detached Window の頼みを Main Window に届ける */
    request: (e: DetachedAskEvent) => request(e),
    /** 覚えた Workspace context（ワークスペースの id → 項目） */
    context: context.saved,
  };
}

/** Window を起動して、つなぎ終わるのを待つ。 */
export async function start(
  opts?: Parameters<typeof launch>[0],
): Promise<Started> {
  const x = launch(opts);
  await settle();
  return x;
}

/** マシン target のターミナルのタブ ws が入っている、GUI のワークスペース */
export const workspaceOf = (f: F, ws: string, target = LOCAL) =>
  gwsOfTerm(f.workspaces.gws(), target, ws)!;

/** ターミナルのタブ ws を選ぶ */
export async function showTerm(f: F, ws: string, target = LOCAL) {
  f.tabs.selectTab(workspaceOf(f, ws, target).id, termKey(target, ws));
  await settle();
}

/** ターミナルのタブ ws の Pane の葉。初めのターミナルは 1 つ（`t-<ws>`） */
export const leafOf = (ws: string, term = `t-${ws}`) =>
  paneKey(LOCAL, ws, term);

/** ワークスペース gid で、葉 leaf の隣に、別の Tab の中身の葉 other を並べる（1 つの Tab になる） */
export async function joinPanes(
  f: F,
  gid: string,
  leaf: string,
  other: string,
  dir: "right" | "down" = "right",
) {
  f.workspaces.setGws((s) =>
    joinTab(s, gid, { leaf, plain: { pane: leaf }, dir }, { pane: other }),
  );
  await settle();
}

/** 今のワークスペースにある、ターミナルのタブ（kisui serve のワークスペースの id） */
export const termIds = (f: F) =>
  termsOf(f.workspaces.currentGws()!).map((t) => t.ws);

/** 内蔵ブラウザのタブを足して、url を渡せばそのページを開く。足したタブの id を返す */
export async function openPage(f: F, url?: string): Promise<string> {
  f.commands.runCommand({ id: "browser.new" });
  await settle();
  const { id } = f.apps.pages.shownBrowserTab()!;
  if (url !== undefined) {
    f.apps.pages.submitUrlBar(id, url);
    await settle();
  }
  return id;
}
