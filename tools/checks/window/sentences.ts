// 画面の文の表が守ること。kisui の表（app/desktop/src/i18n/）と、各 App の表（App の画面のコードの i18n/）を確かめる。
import { describe, expect, it } from "vitest";
import { globSync } from "node:fs";

import type { Entry } from "#desktop/i18n/entry.ts";

import { root } from "./files.ts";

/** 話題ごとのファイル（引く側の index.ts と、型の entry.ts は除く） */
const files = globSync(
  "{app/desktop/src,pane-apps/*/{ui,gui/frontend}}/i18n/*.ts",
  {
    cwd: root,
  },
)
  .map((f) => f.replaceAll("\\", "/"))
  .filter((f) => !/\/(index|entry)\.ts$/.test(f))
  .sort();

const sentences: { key: string; entry: Entry; file: string }[] = [];
for (const file of files)
  for (const table of Object.values(await import(new URL(file, root).href)))
    for (const [key, entry] of Object.entries(table as Record<string, Entry>))
      sentences.push({ key, entry, file });

/**
 * キーの名前の決まりで、操作の名前になるもの。操作の名前は、日本語の画面でも英語のままにするので、文字列 1 つで書く
 * （何が操作の名前かは app/desktop/src/i18n/entry.ts）。
 */
const OPERATION_NAMES: readonly RegExp[] = [
  // リーダーの案内（`leader.foot.*` の「Esc で抜ける」は案内の説明）
  /^leader\.(?!foot\.)/,
  // `?` のキーの一覧の、場所ごとの見出しと操作の名前（`.lead` はその場所の説明）
  /^place\.(?!.*\.lead$)/,
  // `?` のキーの一覧の列の見出し
  /^keys\.col\./,
  // ボタン・右クリックのメニュー
  /^button\./,
  /^treeMenu\./,
  // 画面の下に出るキーの案内（「select」「cancel」など）
  /^basic\./,
  /\.keys\.[A-Za-z]+$/,
  /^proxy\.hint\./,
];

const holes = (s: string) =>
  [...s.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();
const inEnglish = (e: Entry) => (typeof e === "string" ? e : e.en);

describe("画面の文の表", () => {
  it("表を見つけている", () => {
    for (const dir of [
      "app/desktop/",
      "pane-apps/browser/",
      "pane-apps/editor/",
    ])
      expect(
        sentences.some((s) => s.file.startsWith(dir)),
        dir,
      ).toBeTruthy();
  });

  it("同じキーは 1 つだけ（App の表と kisui の表の間でも。どちらの文が出るか分からなくなる）", () => {
    for (const { key, file } of sentences) {
      const same = sentences.filter(
        (s) =>
          s.key === key &&
          (s.file.split("/i18n/")[0] === file.split("/i18n/")[0] ||
            s.file.startsWith("app/desktop/")),
      );
      expect(
        same.every((s) => s.file === file),
        `${key}: ${file} と ${same.map((s) => s.file).join("・")}`,
      ).toBeTruthy();
    }
  });

  it("日本語と英語で、{名前} の穴が同じ", () => {
    for (const { key, entry } of sentences)
      if (typeof entry !== "string")
        expect(holes(entry.ja), key).toStrictEqual(holes(entry.en));
  });

  it("どの文も空ではなく、英語の文に日本語の字は無い", () => {
    for (const { key, entry } of sentences) {
      if (typeof entry !== "string") expect(entry.ja.trim(), key).not.toBe("");
      expect(inEnglish(entry).trim(), key).not.toBe("");
      expect(inEnglish(entry), key).not.toMatch(/[぀-ヿ一-鿿]/);
    }
  });

  it("操作の名前のキーは、文字列 1 つで書く（日本語の画面でも英語のまま）", () => {
    for (const { key, entry, file } of sentences)
      if (OPERATION_NAMES.some((p) => p.test(key)))
        expect(typeof entry, `${file} の ${key}`).toBe("string");
  });
});
