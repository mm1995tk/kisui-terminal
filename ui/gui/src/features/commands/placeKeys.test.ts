import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { changesKey } from "../changes/keys.ts";
import { bookmarkKey } from "#apps/browser/features/bookmarks.ts";
import { historyKey } from "../clipboard/history.ts";
import { machineKey, pickerKey } from "../sessions/machineList.ts";
import { contextKey } from "../workspace-context/items.ts";
import { dbPickerKey } from "#apps/db/features/pickerKeys.ts";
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
import { imageKey } from "#apps/media/ui/imageView.ts";
import { videoKey } from "#apps/media/features/media.ts";
import { treeKey } from "../file-tree/keys.ts";
import { proxyEditKey, proxyPanelKey } from "../proxy/keys.ts";
import {
  dbEditorKey,
  dbHistoryKey,
  dbResultKey,
  dbResultTabKey,
  dbTreeKey,
} from "#apps/db/features/keys.ts";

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
      assert.equal(
        placeKeys().machines.lead,
        "リーダーの m で開くマシンのダイアログの中だけで効くキーです。",
      );
      // 操作の名前は、日本語の Dialog でも英語のまま
      assert.equal(placeKeys().machines.title, "Machine dialog");
    } finally {
      setLang("en");
    }
    assert.match(placeKeys().machines.lead ?? "", /^Keys that work only/);
  });
});

describe("場所のキーの表は、その場所の判定と合っている", () => {
  it("ファイルツリー：表のキーは、どれも判定が受ける", () => {
    const closedDir = { dir: true, expanded: false };
    for (const r of placeKeys().tree.rows)
      for (const p of r.probes)
        assert.notEqual(treeKey(closedDir, ev(p)), null, `${r.keys}: ${p}`);
  });

  it("CHANGES：表のキーは、どれも判定が受ける", () => {
    const dir = { kind: "dir", expanded: false } as const;
    for (const r of placeKeys().changes.rows)
      for (const p of r.probes)
        assert.notEqual(changesKey(dir, ev(p)), null, `${r.keys}: ${p}`);
  });

  it("動画のペイン：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().video.rows)
      for (const p of r.probes)
        assert.notEqual(videoKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("画像のペイン：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().image.rows)
      for (const p of r.probes)
        assert.notEqual(imageKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("マシンのダイアログ：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().machines.rows)
      for (const p of r.probes)
        assert.notEqual(machineKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("一覧から選ぶ Dialog：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().picker.rows)
      for (const p of r.probes)
        assert.notEqual(pickerKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("DB の接続を選ぶ Dialog：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().dbPicker.rows)
      for (const p of r.probes)
        assert.notEqual(dbPickerKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("Workspace context の一覧（#607）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().workspaceContext.rows)
      for (const p of r.probes)
        assert.notEqual(contextKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("ブックマークの一覧・クリップボードの履歴：表のキーは、絞り込みが空のとき、どれも判定が受ける", () => {
    for (const r of placeKeys().bookmarks.rows)
      for (const p of r.probes)
        assert.notEqual(bookmarkKey(ev(p), true), null, `${r.keys}: ${p}`);
    for (const r of placeKeys().history.rows)
      for (const p of r.probes)
        assert.notEqual(historyKey(ev(p), true), null, `${r.keys}: ${p}`);
  });

  it("DB のタブ（#347）：表のキーは、どれも判定が受ける（Cmd+Enter / Ctrl+Enter は keys.test.ts）", () => {
    for (const r of placeKeys().db.rows)
      for (const p of r.probes)
        for (const mac of [true, false])
          assert.notEqual(dbEditorKey(ev(p), mac), null, `${r.keys}: ${p}`);
    assert.equal(dbEditorKey(ev("Enter", { metaKey: true }), true), "run");
    assert.equal(dbEditorKey(ev("Enter", { ctrlKey: true }), false), "run");
    assert.equal(
      dbEditorKey(ev("Enter", { metaKey: true, altKey: true }), true),
      "runNew",
    );
    assert.equal(
      dbEditorKey(ev("Enter", { ctrlKey: true, shiftKey: true }), false),
      "runNew",
    );
  });

  it("DB のタブの結果の表（#372・#380）：表のキーは、Cmd+C / Ctrl+C と s と [ / ]（判定は keys.test.ts）", () => {
    assert.deepEqual(
      placeKeys().dbResult.rows.map((r) => r.keys),
      ["Cmd+C / Ctrl+C", "s", "[ / ]"],
    );
    // s は修飾キー無しのキー（probes に書ける）。判定が受ける
    assert.equal(dbResultKey(ev("s"), true), "sort");
    // [ ] は結果のタブの切り替え（#404）。表でもタブの列でも受ける
    for (const p of placeKeys().dbResult.rows[2]!.probes)
      for (const onTabs of [true, false])
        assert.notEqual(dbResultTabKey(ev(p), onTabs), 0, p);
  });

  it("サイドバーの DB のタブの木（#348・#374）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().dbTree.rows)
      for (const p of r.probes)
        assert.notEqual(dbTreeKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("プロキシのパネル（#409）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().proxy.rows)
      for (const p of r.probes)
        assert.notEqual(proxyPanelKey(ev(p)), null, `${r.keys}: ${p}`);
  });

  it("プロキシの要求を書き換える欄（#410）：表のキーは、どれも判定が受ける", () => {
    for (const r of placeKeys().proxyEdit.rows)
      for (const p of r.probes)
        for (const mac of [true, false])
          assert.notEqual(proxyEditKey(ev(p), mac), null, `${r.keys}: ${p}`);
  });

  it("DB のタブの履歴の Dialog（#349）：表のキーは、絞り込みが空のとき、どれも判定が受ける", () => {
    for (const r of placeKeys().dbHistory.rows)
      for (const p of r.probes)
        assert.notEqual(dbHistoryKey(ev(p), true), null, `${r.keys}: ${p}`);
  });

  it("Dialog の表には、`?`（キーの一覧）と Esc の行がある", () => {
    for (const [place, t] of Object.entries(placeKeys()))
      if (isWindowPlace(place as Place)) {
        assert.ok(
          t.rows.some((r) => r.keys === "?"),
          `${place}: ?`,
        );
        assert.ok(
          t.rows.some((r) => r.keys.includes("Esc")),
          `${place}: Esc`,
        );
      }
  });

  it("`?` は、ファイルツリー・CHANGES・動画・画像のどれでも一覧を出す", () => {
    const f = ev("?", { shiftKey: true });
    assert.deepEqual(treeKey({ dir: false, expanded: false }, f), {
      kind: "help",
    });
    assert.deepEqual(changesKey({ kind: "file", expanded: false }, f), {
      kind: "help",
    });
    assert.deepEqual(videoKey(f), { kind: "help" });
    assert.deepEqual(imageKey(f), { kind: "help" });
  });
});

describe("ファイルツリーの新しいキー", () => {
  const file = { dir: false, expanded: false };
  const dir = { dir: true, expanded: true };

  it("c は名前をコピー（ファイルでもフォルダでも）", () => {
    for (const row of [file, dir])
      assert.deepEqual(treeKey(row, ev("c")), {
        kind: "menu",
        action: "copy-name",
      });
  });

  it("m は「ここへ移動」。フォルダの行だけ", () => {
    assert.deepEqual(treeKey(dir, ev("m")), { kind: "menu", action: "cd" });
    assert.equal(treeKey(file, ev("m")), null);
  });

  it(". と Menu キーは、右クリックのメニューを開く", () => {
    for (const key of [".", "ContextMenu"])
      for (const row of [file, dir])
        assert.deepEqual(treeKey(row, ev(key)), { kind: "contextmenu" });
  });

  it("修飾キーつき・変換中は受けない", () => {
    for (const key of ["c", "m", "."]) {
      assert.equal(treeKey(dir, ev(key, { ctrlKey: true })), null);
      assert.equal(treeKey(dir, ev(key, { metaKey: true })), null);
      assert.equal(treeKey(dir, ev(key, { isComposing: true })), null);
    }
    assert.equal(treeKey(dir, ev("?", { ctrlKey: true })), null);
  });

  it("5000 件より先の行では何もしない", () => {
    assert.equal(treeKey({ ...dir, truncated: true }, ev("?")), null);
  });
});

describe("listStep（ダイアログの一覧の Ctrl+J / Ctrl+K）", () => {
  it("Ctrl+J は次（1）、Ctrl+K は前（-1）", () => {
    assert.equal(listStep(ev("j", { ctrlKey: true })), 1);
    assert.equal(listStep(ev("k", { ctrlKey: true })), -1);
  });

  it("Caps Lock などで大文字でも同じ", () => {
    assert.equal(listStep(ev("J", { ctrlKey: true })), 1);
    assert.equal(listStep(ev("K", { ctrlKey: true })), -1);
  });

  it("Ctrl なしの j k（入力欄に打つ字）は受けない", () => {
    assert.equal(listStep(ev("j")), 0);
    assert.equal(listStep(ev("k")), 0);
  });

  it("Shift・Alt・Cmd を重ねたもの（Ctrl+Shift+K はリーダー）、変換中は受けない", () => {
    for (const extra of [
      { shiftKey: true },
      { altKey: true },
      { metaKey: true },
      { isComposing: true },
    ]) {
      assert.equal(listStep(ev("k", { ctrlKey: true, ...extra })), 0);
      assert.equal(listStep(ev("j", { ctrlKey: true, ...extra })), 0);
    }
  });

  it("ほかの Ctrl+字は受けない", () => {
    assert.equal(listStep(ev("n", { ctrlKey: true })), 0);
    assert.equal(listStep(ev("p", { ctrlKey: true })), 0);
  });
});

describe("isWindowPlace（`?` の一覧に、その Dialog のキーだけを出す場所）", () => {
  it("真ん中に出す Dialog は Dialog の場所、ペインの場所（リーダーが効く）は違う", () => {
    for (const p of [
      "machines",
      "bookmarks",
      "picker",
      "dbPicker",
      "switcher",
      "switcherTabs",
      "termWindow",
      "history",
      "dbHistory",
    ] as const)
      assert.equal(isWindowPlace(p), true, p);
    for (const p of ["tree", "changes", "video", "image", "list"] as const)
      assert.equal(isWindowPlace(p), false, p);
  });
});

describe("basicHints（Dialog の Key footer の基本操作）", () => {
  const keys = (o: Parameters<typeof basicHints>[0]) =>
    basicHints(o).map((h) => h.keys.join(" "));

  it("選ぶ → 移る → 決める → `?` → やめる・閉じる の順に並べる", () => {
    assert.deepEqual(
      keys({
        move: [{ keys: ["l"], label: "タブへ" }],
        decide: "移る",
        end: "close",
      }),
      ["j k", "l", "Enter", "?", "Esc"],
    );
  });

  it("決めるものが無い Dialog は Enter を出さず、`?` が効かない間は `?` を出さない", () => {
    assert.deepEqual(keys({ end: "close" }), ["j k", "?", "Esc"]);
    assert.deepEqual(keys({ decide: "開く", help: false, end: "close" }), [
      "j k",
      "Enter",
      "Esc",
    ]);
  });

  it("入力欄に字を打つ Dialog は、選ぶキーに ↓ ↑ を渡す", () => {
    assert.deepEqual(keys({ select: ["↓", "↑"], end: "close" })[0], "↓ ↑");
  });

  it("同じ役割には同じ字を使う（Esc は、やめるか閉じるか）", () => {
    setLang("ja");
    const label = (o: Parameters<typeof basicHints>[0], key: string) =>
      basicHints(o).find((h) => h.keys[0] === key)?.label;
    assert.equal(label({ end: "cancel" }, "j"), "select");
    assert.equal(label({ end: "cancel" }, "?"), "key list");
    assert.equal(label({ end: "cancel" }, "Esc"), "cancel");
    assert.equal(label({ end: "close" }, "Esc"), "close");
    setLang("en");
  });
});

describe("isHelpKey", () => {
  it("? を受ける。Ctrl・Alt・Cmd つき、変換中は受けない", () => {
    assert.equal(isHelpKey(ev("?", { shiftKey: true })), true);
    assert.equal(isHelpKey(ev("?", { ctrlKey: true })), false);
    assert.equal(isHelpKey(ev("?", { isComposing: true })), false);
    assert.equal(isHelpKey(ev("/")), false);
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
    for (const p of [
      "tree",
      "changes",
      "video",
      "image",
      "machines",
      "db",
      "dbTree",
    ] as const)
      assert.equal(placeOf(el(p)), p);
  });

  it("場所が無い・知らない場所・要素が無いときは undefined", () => {
    assert.equal(placeOf(el()), undefined);
    assert.equal(placeOf(el("other")), undefined);
    assert.equal(placeOf(el("list")), undefined);
    assert.equal(placeOf(null), undefined);
  });
});

describe("pickOnlyRows（選ぶだけの小さな Dialog の Key footer。#489）", () => {
  it("見出しだけの 1 行を返す（Key footer はいつも出す）", () => {
    assert.deepEqual(pickOnlyRows("Mascot"), [{ title: "Mascot", items: [] }]);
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
      assert.ok(same.has(r.keys), r.keys);
  });
});
