import { describe, expect, it } from "vitest";

import { T } from "../i18n/index.ts";
import type { BrowserTab } from "./tabs.ts";
import {
  browserWindowMarks,
  browserWindowRows,
  browserWindowTitle,
  selectedRow,
  stepRow,
} from "./window.ts";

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
    expect(browserWindowTitle(tab({ title: "" }))).toBe("https://example.com/");
    expect(browserWindowTitle(tab({ url: "", title: "" }))).toBe(
      T("browserWindow.newTabTitle"),
    );
  });
});
