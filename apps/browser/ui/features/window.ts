// ブラウザの Dialog（リーダーの `a`。#459）に並べる、ページへの操作の行。Dialog の画面は apps/browser/ui/views/BrowserWindow.tsx。
// Dialog は、ブラウザのタブ 1 つ（とそのページ）を対象にし、今の状態（題・URL・読み込み・シークレット・履歴の有無）を見せて、
// そのページへの操作を 1 行ずつ並べる。今できない操作は、行にその理由を出す（押してから知るのでなく、先に見せる）。
// 操作そのものは features/commands/run.ts の runBrowserOn が行う（リーダーの Shortcut・設定の Shortcut の browser.* と同じ処理）。
// 画面にも Solid にも依存しない。

import { T, type Key } from "../i18n/index.ts";
import { isNewTab } from "./newTab.ts";
import type { PasskeyLogin } from "./os.ts";
import type { BrowserTab } from "./tabs.ts";

/** ブラウザのタブのページへの操作（コマンドの browser.<op> と同じ名前）。 */
export type BrowserOp =
  | "back"
  | "forward"
  | "reload"
  | "stop"
  | "url"
  | "copyUrl"
  | "external"
  | "login"
  | "find"
  | "zoomIn"
  | "zoomOut"
  | "zoomReset"
  | "bookmark"
  | "bookmarks"
  | "devtools";

/** ページが開いていなければ（新しいタブのページ。#238）できない操作。 */
export const NEEDS_PAGE: ReadonlySet<BrowserOp> = new Set<BrowserOp>([
  "back",
  "forward",
  "reload",
  "copyUrl",
  "external",
  "login",
  "find",
  "zoomIn",
  "zoomOut",
  "zoomReset",
  "bookmark",
  "devtools",
]);

/** Dialog の 1 行。 */
export interface BrowserWindowRow {
  op: BrowserOp;
  /** 押す字（Dialog の中のキー。apps/browser/ui/views/browserWindowKey.ts と同じ） */
  key: string;
  label: string;
  /** 今できないなら、その理由。できるなら undefined */
  why?: string;
}

/**
 * Dialog に並べる順と、押す字。字は、#459 までのリーダーの `o` のグループの字を引き継ぐ。
 * Dialog の中のキーの判定（apps/browser/ui/views/browserWindowKey.ts）も、この字から作る（字を書くのはここだけ）。
 */
export const BROWSER_WINDOW_ORDER: readonly {
  op: BrowserOp;
  key: string;
  label: Key;
}[] = [
  { op: "back", key: "h", label: "leader.browser.back" },
  { op: "forward", key: "l", label: "leader.browser.forward" },
  { op: "reload", key: "r", label: "leader.browser.reload" },
  { op: "stop", key: "c", label: "leader.browser.stop" },
  { op: "url", key: "u", label: "leader.browser.url" },
  { op: "copyUrl", key: "y", label: "leader.browser.copyUrl" },
  { op: "external", key: "e", label: "leader.browser.external" },
  { op: "login", key: "s", label: "leader.browser.login" },
  { op: "find", key: "/", label: "leader.browser.find" },
  { op: "zoomIn", key: "+", label: "leader.browser.zoomIn" },
  { op: "zoomOut", key: "-", label: "leader.browser.zoomOut" },
  { op: "zoomReset", key: "0", label: "leader.browser.zoomReset" },
  { op: "bookmark", key: "b", label: "leader.browser.bookmark" },
  { op: "bookmarks", key: "B", label: "leader.browser.bookmarks" },
  { op: "devtools", key: "i", label: "leader.browser.devtools" },
];

/** 操作 op が、タブ t で今できないなら、その理由。 */
export function whyNot(t: BrowserTab, op: BrowserOp): string | undefined {
  if (NEEDS_PAGE.has(op) && isNewTab(t)) return T("browserWindow.why.noPage");
  switch (op) {
    case "back":
      return t.history?.back ? undefined : T("browserWindow.why.noBack");
    case "forward":
      return t.history?.forward ? undefined : T("browserWindow.why.noForward");
    case "zoomReset":
      return t.zoom === undefined || t.zoom === 1
        ? T("browserWindow.why.notZoomed")
        : undefined;
    case "stop":
      return t.loading ? undefined : T("browserWindow.why.notLoading");
    case "login":
      return t.incognito ? T("cannot.browser.login.incognito") : undefined;
    default:
      return undefined;
  }
}

/** タブ t の Dialog に並べる行（上から順）。 */
export function browserWindowRows(t: BrowserTab): BrowserWindowRow[] {
  return BROWSER_WINDOW_ORDER.map(({ op, key, label }) => {
    const why = whyNot(t, op);
    return { op, key, label: T(label), ...(why ? { why } : {}) };
  });
}

/** 選んでいる行。want が並びに無ければ（初め）、上から見て最初の今できる行（どれもできなければ先頭）。 */
export function selectedRow(
  rows: readonly BrowserWindowRow[],
  want: BrowserOp | undefined,
): BrowserOp | undefined {
  if (want !== undefined && rows.some((r) => r.op === want)) return want;
  return (rows.find((r) => !r.why) ?? rows[0])?.op;
}

/** 選んでいる行から、step の向きに、次の今できる行。無ければ（端）今のまま。 */
export function stepRow(
  rows: readonly BrowserWindowRow[],
  current: BrowserOp | undefined,
  step: 1 | -1,
): BrowserOp | undefined {
  const at = rows.findIndex((r) => r.op === current);
  for (let i = at + step; i >= 0 && i < rows.length; i += step)
    if (!rows[i].why) return rows[i].op;
  return current;
}

/** Dialog の上に出す、タブの状態の印。 */
export interface BrowserWindowMark {
  text: string;
  /** 知らせの色で出す（読み込めなかった） */
  alert?: boolean;
}

/** タブ t の状態の印（シークレット・読み込み中・読み込めなかった・通信を記録中・表示の大きさ）。 */
export function browserWindowMarks(t: BrowserTab): BrowserWindowMark[] {
  const out: BrowserWindowMark[] = [];
  if (t.incognito) out.push({ text: T("browserWindow.incognito") });
  if (t.loading)
    out.push({
      text: T("browserWindow.loading", {
        percent: Math.round(t.loading.progress),
      }),
    });
  if (t.loadError)
    out.push({ text: T("browserWindow.loadFailed"), alert: true });
  if (t.proxy) out.push({ text: T("browserWindow.proxy") });
  if (t.zoom !== undefined && t.zoom !== 1)
    out.push({
      text: T("browserWindow.zoom", { percent: Math.round(t.zoom * 100) }),
    });
  return out;
}

/** Dialog の見出し：ページの題。無ければ URL。新しいタブのページなら「新しいタブ」。 */
export function browserWindowTitle(t: BrowserTab): string {
  if (isNewTab(t)) return T("browserWindow.newTabTitle");
  return t.title || t.url;
}

/**
 * 外のブラウザでのログイン（`s`・browser.login・`kisui browser login`）が使えなかった理由の文。r は native 側の答え（opened 以外）、url はタブの URL。
 * 答えの種類を足したら、ここに足し忘れると型で分かる。
 */
export function loginRefusal(
  r: Exclude<PasskeyLogin, "opened">,
  url: string,
): string {
  let host = url;
  try {
    host = new URL(url).hostname;
  } catch {
    // URL の形でなければそのまま出す
  }
  const reasons: Record<Exclude<PasskeyLogin, "opened">, () => string> = {
    incognito: () => T("cannot.browser.login.incognito"),
    "no-sites": () => T("cannot.browser.login.noSites"),
    "not-allowed": () => T("cannot.browser.login.notAllowed", { host }),
  };
  return reasons[r]();
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const tab = (over: Partial<BrowserTab> = {}): BrowserTab => ({
    id: "b1",
    target: "@local",
    workspace: "w1",
    url: "https://example.com/",
    title: "Example",
    ...over,
  });

  /** 行の字と、できない理由（できる行は ""）。 */
  const why = (t: BrowserTab) =>
    Object.fromEntries(browserWindowRows(t).map((r) => [r.key, r.why ?? ""]));

  describe("ブラウザのタブの Dialog の行（#459）", () => {
    it("行は o のグループの字を引き継ぎ、上から 戻る・進む・読み込み直す・止める・URL・コピー・外部・ログイン・検索・ページの大きさ・足す・一覧・開発者ツール", () => {
      expect(browserWindowRows(tab()).map((r) => r.key)).toStrictEqual([
        "h",
        "l",
        "r",
        "c",
        "u",
        "y",
        "e",
        "s",
        "/",
        "+",
        "-",
        "0",
        "b",
        "B",
        "i",
      ]);
    });

    it("ふつうのページ：履歴が無ければ戻る・進むができず、読み込み中でなければ止められない。ほかはできる", () => {
      const w = why(tab());
      expect(w.h).toBe(T("browserWindow.why.noBack"));
      expect(w.l).toBe(T("browserWindow.why.noForward"));
      expect(w.c).toBe(T("browserWindow.why.notLoading"));
      expect(w["0"]).toBe(T("browserWindow.why.notZoomed"));
      for (const k of ["r", "u", "y", "e", "s", "/", "+", "-", "b", "B", "i"])
        expect(w[k], k).toBe("");
      expect(why(tab({ zoom: 1.5 }))["0"]).toBe("");
    });

    it("履歴があれば戻る・進むができ、読み込み中なら止められる", () => {
      const w = why(
        tab({
          history: { back: true, forward: true },
          loading: { progress: 40 },
        }),
      );
      expect(w.h).toBe("");
      expect(w.l).toBe("");
      expect(w.c).toBe("");
    });

    it("新しいタブのページ：URL（検索欄へ）とブックマークの一覧のほかは、まだページが無い", () => {
      const w = why(tab({ url: "", title: "" }));
      expect(w.u).toBe("");
      expect(w.B).toBe("");
      for (const k of ["h", "l", "r", "y", "e", "s", "/", "b", "i"])
        expect(w[k], k).toBe(T("browserWindow.why.noPage"));
    });

    it("シークレットのタブは、外部ブラウザでログインできない（理由は今の文と同じ）", () => {
      expect(why(tab({ incognito: true })).s).toBe(
        T("cannot.browser.login.incognito"),
      );
    });
  });

  describe("選ぶ行", () => {
    const rows = browserWindowRows(tab());

    it("初めは、上から見て最初のできる行（履歴が無ければ読み込み直す）", () => {
      expect(selectedRow(rows, undefined)).toBe("reload");
      expect(
        selectedRow(
          browserWindowRows(tab({ history: { back: true, forward: false } })),
          undefined,
        ),
      ).toBe("back");
      // 新しいタブのページは URL
      expect(selectedRow(browserWindowRows(tab({ url: "" })), undefined)).toBe(
        "url",
      );
    });

    it("選んだ行を覚える（できない行も、字で選んだなら）", () => {
      expect(selectedRow(rows, "stop")).toBe("stop");
    });

    it("j k は、できない行を飛ばし、端で止まる", () => {
      expect(stepRow(rows, "reload", 1)).toBe("url");
      expect(stepRow(rows, "url", -1)).toBe("reload");
      expect(stepRow(rows, "reload", -1)).toBe("reload");
      expect(stepRow(rows, "devtools", 1)).toBe("devtools");
    });
  });

  describe("Dialog の上の印と見出し", () => {
    it("シークレット・読み込み中・読み込めなかった・通信を記録中・表示の大きさ", () => {
      expect(browserWindowMarks(tab())).toStrictEqual([]);
      expect(
        browserWindowMarks(
          tab({
            incognito: true,
            loading: { progress: 42.4 },
            loadError: {
              url: "https://x.example/",
              reason: "refused",
              detail: "",
            },
            proxy: { scope: "s", port: 1, machine: "local" },
            zoom: 1.25,
          }),
        ),
      ).toStrictEqual([
        { text: T("browserWindow.incognito") },
        { text: T("browserWindow.loading", { percent: 42 }) },
        { text: T("browserWindow.loadFailed"), alert: true },
        { text: T("browserWindow.proxy") },
        { text: T("browserWindow.zoom", { percent: 125 }) },
      ]);
    });

    it("見出しはページの題。無ければ URL、新しいタブのページは「新しいタブ」", () => {
      expect(browserWindowTitle(tab())).toBe("Example");
      expect(browserWindowTitle(tab({ title: "" }))).toBe(
        "https://example.com/",
      );
      expect(browserWindowTitle(tab({ url: "", title: "" }))).toBe(
        T("browserWindow.newTabTitle"),
      );
    });
  });
}
