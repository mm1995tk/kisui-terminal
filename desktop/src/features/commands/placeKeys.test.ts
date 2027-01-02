import { describe, expect, it } from "vitest";

import { bookmarkKey } from "#apps/browser/ui/features/bookmarks.ts";
import { historyKey } from "../clipboard/history.ts";
import { machineKey, pickerKey } from "../sessions/machineList.ts";
import { settingsKey, shortcutsKey } from "../settings/keys.ts";
import { contextKey } from "../workspace-context/items.ts";
import { dbPickerKey } from "#apps/db-client/ui/features/pickerKeys.ts";
import {
  basicHints,
  isHelpKey,
  isWindowPlace,
  listStep,
  placeKeys,
  pickOnlyRows,
  placeOf,
  type Place,
} from "./placeKeys.ts";
import { setLang } from "../../i18n/index.ts";
import { imageKey } from "#apps/media-viewer/ui/views/imageView.ts";
import { videoKey } from "#apps/media-viewer/ui/features/media.ts";
import { proxyEditKey, proxyPanelKey } from "../proxy/keys.ts";
import {
  dbEditorKey,
  dbHistoryKey,
  dbResultKey,
  dbResultTabKey,
  dbTreeKey,
} from "#apps/db-client/ui/features/keys.ts";

const ev = (key: string, extra: object = {}) => ({
  key,
  ctrlKey: false,
  altKey: false,
  metaKey: false,
  shiftKey: false,
  ...extra,
});

describe("場所のキーの表は、使うときの言語で出る", () => {
  it("読み込んだあとに言語を日本語にすると、説明文（lead）が日本語で出る（読み込みの時点で英語に固めない）", () => {
    try {
      setLang("ja");
      expect(placeKeys().machines.lead).toBe(
        "リーダーの m で開くマシンのダイアログの中だけで効くキーです。",
      );
      // 操作の名前は、日本語の Dialog でも英語のまま
      expect(placeKeys().machines.title).toBe("Machine dialog");
    } finally {
      setLang("en");
    }
    expect(placeKeys().machines.lead ?? "").toMatch(/^Keys that work only/);
  });
});

describe("場所のキーの表は、その場所の判定と合っている", () => {
  it("動画のペイン：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().video.rows)
      for (const p of r.probes)
        expect(videoKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("画像のペイン：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().image.rows)
      for (const p of r.probes)
        expect(imageKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("マシンのダイアログ：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().machines.rows)
      for (const p of r.probes)
        expect(machineKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("設定の Dialog と Shortcut の Dialog：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().settings.rows)
      for (const p of r.probes)
        expect(settingsKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
    for (const r of placeKeys().shortcuts.rows)
      for (const p of r.probes)
        expect(shortcutsKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("一覧から選ぶ Dialog：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().picker.rows)
      for (const p of r.probes)
        expect(pickerKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("DB の接続を選ぶ Dialog：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().dbPicker.rows)
      for (const p of r.probes)
        expect(dbPickerKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("Workspace context の一覧（#607）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().workspaceContext.rows)
      for (const p of r.probes)
        expect(contextKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("ブックマークの一覧・クリップボードの履歴：表のキーは、絞り込みが空のとき、どれも判定が受ける", () => {
    for (const r of placeKeys().bookmarks.rows)
      for (const p of r.probes)
        expect(bookmarkKey(ev(p), true), `${r.keys}: ${p}`).not.toBeNull();
    for (const r of placeKeys().history.rows)
      for (const p of r.probes)
        expect(historyKey(ev(p), true), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("DB のタブ（#347）：表のキーは、どれも判定が受ける（Cmd+Enter / Ctrl+Enter は keys.test.ts）", () => {
    for (const r of placeKeys().db.rows)
      for (const p of r.probes)
        for (const mac of [true, false])
          expect(dbEditorKey(ev(p), mac), `${r.keys}: ${p}`).not.toBeNull();
    expect(dbEditorKey(ev("Enter", { metaKey: true }), true)).toBe("run");
    expect(dbEditorKey(ev("Enter", { ctrlKey: true }), false)).toBe("run");
    expect(
      dbEditorKey(ev("Enter", { metaKey: true, altKey: true }), true),
    ).toBe("runNew");
    expect(
      dbEditorKey(ev("Enter", { ctrlKey: true, shiftKey: true }), false),
    ).toBe("runNew");
  });

  it("DB のタブの結果の表（#372・#380）：表のキーは、Cmd+C / Ctrl+C と s と [ / ]（判定は keys.test.ts）", () => {
    expect(placeKeys().dbResult.rows.map((r) => r.keys)).toStrictEqual([
      "Cmd+C / Ctrl+C",
      "s",
      "[ / ]",
    ]);
    // s は修飾キー無しのキー（probes に書ける）。判定が受ける
    expect(dbResultKey(ev("s"), true)).toBe("sort");
    // [ ] は結果のタブの切り替え（#404）。表でもタブの列でも受ける
    for (const p of placeKeys().dbResult.rows[2]!.probes)
      for (const onTabs of [true, false])
        expect(dbResultTabKey(ev(p), onTabs), p).not.toBe(0);
  });

  it("サイドバーの DB のタブの木（#348・#374）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().dbTree.rows)
      for (const p of r.probes)
        expect(dbTreeKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("プロキシのパネル（#409）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().proxy.rows)
      for (const p of r.probes)
        expect(proxyPanelKey(ev(p)), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("プロキシの要求を書き換える欄（#410）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().proxyEdit.rows)
      for (const p of r.probes)
        for (const mac of [true, false])
          expect(proxyEditKey(ev(p), mac), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("DB のタブの履歴の Dialog（#349）：表のキーは、絞り込みが空のとき、どれも判定が受ける", () => {
    for (const r of placeKeys().dbHistory.rows)
      for (const p of r.probes)
        expect(dbHistoryKey(ev(p), true), `${r.keys}: ${p}`).not.toBeNull();
  });

  it("Dialog の表には、`?`（キーの一覧）と Esc の行がある", () => {
    for (const [place, t] of Object.entries(placeKeys()))
      if (isWindowPlace(place as Place)) {
        expect(
          t.rows.some((r) => r.keys === "?"),
          `${place}: ?`,
        ).toBeTruthy();
        expect(
          t.rows.some((r) => r.keys.includes("Esc")),
          `${place}: Esc`,
        ).toBeTruthy();
      }
  });

  it("`?` は、動画・画像のどちらでも一覧を出す", () => {
    const f = ev("?", { shiftKey: true });
    expect(videoKey(f)).toStrictEqual({ kind: "help" });
    expect(imageKey(f)).toStrictEqual({ kind: "help" });
  });
});

describe("listStep（ダイアログの一覧の Ctrl+J / Ctrl+K）", () => {
  it("Ctrl+J は次（1）、Ctrl+K は前（-1）", () => {
    expect(listStep(ev("j", { ctrlKey: true }))).toBe(1);
    expect(listStep(ev("k", { ctrlKey: true }))).toBe(-1);
  });

  it("Caps Lock などで大文字でも同じ", () => {
    expect(listStep(ev("J", { ctrlKey: true }))).toBe(1);
    expect(listStep(ev("K", { ctrlKey: true }))).toBe(-1);
  });

  it("Ctrl なしの j k（入力欄に打つ字）は受けない", () => {
    expect(listStep(ev("j"))).toBe(0);
    expect(listStep(ev("k"))).toBe(0);
  });

  it("Shift・Alt・Cmd を重ねたもの（Ctrl+Shift+K はリーダー）、変換中は受けない", () => {
    for (const extra of [
      { shiftKey: true },
      { altKey: true },
      { metaKey: true },
      { isComposing: true },
    ]) {
      expect(listStep(ev("k", { ctrlKey: true, ...extra }))).toBe(0);
      expect(listStep(ev("j", { ctrlKey: true, ...extra }))).toBe(0);
    }
  });

  it("ほかの Ctrl+字は受けない", () => {
    expect(listStep(ev("n", { ctrlKey: true }))).toBe(0);
    expect(listStep(ev("p", { ctrlKey: true }))).toBe(0);
  });
});

describe("isWindowPlace（`?` の一覧に、その Dialog のキーだけを出す場所）", () => {
  it("真ん中に出す Dialog は Dialog の場所、ペインの場所（リーダーが効く）は違う", () => {
    for (const p of [
      "machines",
      "settings",
      "shortcuts",
      "bookmarks",
      "picker",
      "dbPicker",
      "switcher",
      "switcherTabs",
      "termWindow",
      "history",
      "dbHistory",
    ] as const)
      expect(isWindowPlace(p), p).toBe(true);
    for (const p of ["video", "image", "list"] as const)
      expect(isWindowPlace(p), p).toBe(false);
  });
});

describe("basicHints（Dialog の Key footer の基本操作）", () => {
  const keys = (o: Parameters<typeof basicHints>[0]) =>
    basicHints(o).map((h) => h.keys.join(" "));

  it("選ぶ → 移る → 決める → `?` → やめる・閉じる の順に並べる", () => {
    expect(
      keys({
        move: [{ keys: ["l"], label: "タブへ" }],
        decide: "移る",
        end: "close",
      }),
    ).toStrictEqual(["j k", "l", "Enter", "?", "Esc"]);
  });

  it("決めるものが無い Dialog は Enter を出さず、`?` が効かない間は `?` を出さない", () => {
    expect(keys({ end: "close" })).toStrictEqual(["j k", "?", "Esc"]);
    expect(keys({ decide: "開く", help: false, end: "close" })).toStrictEqual([
      "j k",
      "Enter",
      "Esc",
    ]);
  });

  it("入力欄に字を打つ Dialog は、選ぶキーに ↓ ↑ を渡す", () => {
    expect(keys({ select: ["↓", "↑"], end: "close" })[0]).toStrictEqual("↓ ↑");
  });

  it("同じ役割には同じ字を使う（Esc は、やめるか閉じるか）", () => {
    setLang("ja");
    const label = (o: Parameters<typeof basicHints>[0], key: string) =>
      basicHints(o).find((h) => h.keys[0] === key)?.label;
    expect(label({ end: "cancel" }, "j")).toBe("select");
    expect(label({ end: "cancel" }, "?")).toBe("key list");
    expect(label({ end: "cancel" }, "Esc")).toBe("cancel");
    expect(label({ end: "close" }, "Esc")).toBe("close");
    setLang("en");
  });
});

describe("isHelpKey", () => {
  it("? を受ける。Ctrl・Alt・Cmd つき、変換中は受けない", () => {
    expect(isHelpKey(ev("?", { shiftKey: true }))).toBe(true);
    expect(isHelpKey(ev("?", { ctrlKey: true }))).toBe(false);
    expect(isHelpKey(ev("?", { isComposing: true }))).toBe(false);
    expect(isHelpKey(ev("/"))).toBe(false);
  });
});

describe("placeOf", () => {
  const el = (place?: string) => ({
    closest: (s: string) =>
      s === "[data-place]" && place !== undefined
        ? { dataset: { place } }
        : null,
  });

  it("フォーカスがある要素の場所を返す", () => {
    for (const p of ["video", "image", "machines", "db", "dbTree"] as const)
      expect(placeOf(el(p))).toBe(p);
  });

  it("場所が無い・知らない場所・要素が無いときは undefined", () => {
    expect(placeOf(el())).toBeUndefined();
    expect(placeOf(el("other"))).toBeUndefined();
    expect(placeOf(el("list"))).toBeUndefined();
    expect(placeOf(null)).toBeUndefined();
  });
});

describe("pickOnlyRows（選ぶだけの小さな Dialog の Key footer。#489）", () => {
  it("見出しだけの 1 行を返す（Key footer はいつも出す）", () => {
    expect(pickOnlyRows("Mascot")).toStrictEqual([
      { title: "Mascot", items: [] },
    ]);
  });

  it("選ぶ Dialog の表（picker）のキーは、どの Dialog でも同じキーか、その別のキー（g G Home End・Ctrl+J / Ctrl+K）だけ。だから Key footer には操作が無い", () => {
    // probes が空の行（Ctrl+J / Ctrl+K・Esc）も見るので、行の書き方（keys）で比べる
    const same = new Set([
      "j k / ↓ ↑",
      "g G / Home End",
      "Ctrl+J / Ctrl+K",
      "Enter",
      "?",
      "Esc",
    ]);
    for (const r of placeKeys().picker.rows)
      expect(same.has(r.keys), r.keys).toBeTruthy();
  });
});
