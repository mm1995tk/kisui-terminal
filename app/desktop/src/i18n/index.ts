// 画面の文の表を引く。文は、日本語と英語を並べて、話題ごとのファイル（このフォルダ）に書く（Go 側の app/dict/ と同じ考え方。書き方は entry.ts）。
// App だけが使う文は、App の表（App の画面のコードの `i18n/`）にある。言語は起動時に 1 度だけ、手元の設定ファイルの `ui-language`（"en" か "ja"）で決める
// （index.tsx が Tauri の `ui_language` を読んで setLang を呼ぶ）。無い・分からない値は英語。
// 文は、コードに日本語や英語を直に書かず、必ずこの表のキーで引く。

import type { Entries, Entry } from "./entry.ts";
import { app } from "./app.ts";
import { button } from "./button.ts";
import { clipboard } from "./clipboard.ts";
import { closing } from "./closing.ts";
import { keys } from "./keys.ts";
import { leader } from "./leader.ts";
import { machine } from "./machine.ts";
import { mascot } from "./mascot.ts";
import { mic } from "./mic.ts";
import { notice } from "./notice.ts";
import { pane } from "./pane.ts";
import { place } from "./place.ts";
import { proxy } from "./proxy.ts";
import { settings } from "./settings.ts";
import { tab } from "./tab.ts";
import { transfer } from "./transfer.ts";
import { workspace } from "./workspace.ts";
import { workspaceContext } from "./workspace_context.ts";

export type { Entries };

const entries = {
  ...app,
  ...button,
  ...clipboard,
  ...closing,
  ...keys,
  ...leader,
  ...machine,
  ...mascot,
  ...mic,
  ...notice,
  ...pane,
  ...place,
  ...proxy,
  ...settings,
  ...tab,
  ...transfer,
  ...workspace,
  ...workspaceContext,
} as const satisfies Entries;

/** 表のキー。`T` に渡す。 */
export type Key = keyof typeof entries;

/** 対応する言語の名前。 */
export type Lang = "en" | "ja";

/** `ui-language` が無い・分からない値のときの言語。 */
const DEFAULT_LANG: Lang = "en";

let current: Lang = DEFAULT_LANG;

/** 値が対応する言語の名前か。 */
export function isLang(code: unknown): code is Lang {
  return code === "en" || code === "ja";
}

/** 言語を選ぶ。空・分からない値は英語。 */
export function setLang(code: unknown): void {
  current = isLang(code) ? code : DEFAULT_LANG;
}

/** 今の言語の名前。 */
export function lang(): Lang {
  return current;
}

const inLang = (entry: Entry, l: Lang): string =>
  typeof entry === "string" ? entry : entry[l];

/** `{name}` の形の穴に値を入れる。 */
function fill(s: string, params?: Record<string, string | number>): string {
  if (!params) return s;
  return s.replace(/\{(\w+)\}/g, (m, k: string) =>
    k in params ? String(params[k]) : m,
  );
}

/** キーの文を、今の言語で返す。`{name}` の穴は params で埋める。 */
export function T(key: Key, params?: Record<string, string | number>): string {
  const entry: Entry | undefined = entries[key];
  return fill(entry === undefined ? key : inLang(entry, current), params);
}

/** App の文の表 own（App の画面のコードの `i18n/`）と、ここの表の両方から引く `T` を作る。App は、これで作った `T` だけを使う。 */
export function textOf<K extends string>(
  own: Readonly<Record<K, Entry>>,
): (key: K | Key, params?: Record<string, string | number>) => string {
  const isOwn = (key: K | Key): key is K => Object.hasOwn(own, key);
  return (key, params) =>
    isOwn(key) ? fill(inLang(own[key], current), params) : T(key, params);
}

/** キーの文を、すべての言語で返す（言語を切り替えても同じものとして扱いたい名前を照らすとき）。 */
export function inAllLangs(key: Key): string[] {
  return [inLang(entries[key], "en"), inLang(entries[key], "ja")];
}

if (import.meta.vitest) {
  const { afterEach, expect, it } = import.meta.vitest;
  afterEach(() => setLang(undefined));

  it("言語が無い・分からない値は英語、ja で日本語", () => {
    for (const code of [undefined, "", "fr", "en"]) {
      setLang("ja");
      setLang(code);
      expect(lang(), code).toBe("en");
    }
    setLang("ja");
    expect(lang()).toBe("ja");
  });

  it("textOf は、App の表のキーを App の表から、ほかのキーをここの表から引く", () => {
    const t = textOf({
      "app.hello": { ja: "こんにちは {name}", en: "Hello {name}" },
    });
    expect(t("app.hello", { name: "a" })).toBe("Hello a");
    expect(t("button.cancel")).toBe(T("button.cancel"));
    setLang("ja");
    expect(t("app.hello", { name: "a" })).toBe("こんにちは a");
  });
}
