// 設定の Dialog（Cmd+,）に並べる項目と、値の決まり。値は、設定のフォルダの 2 つのファイルに書いたもの（config.toml と、上に重なる
// config.local.toml）を分けて持ち、どちらの値かを見分けられるようにする。Window が書くのは config.local.toml だけ。
// 書いてよい値かは、書くときに native 側が確かめる（native/src/config_settings.rs。読むときと同じ確かめ）。ここは画面にも Tauri にも触らない。
import { T, type Key } from "../../i18n/index.ts";

/** 設定 1 つの値。 */
export type SettingValue = string | number | boolean | readonly string[];

/** 設定の名前（設定ファイルのキー）。 */
export type SettingId =
  | "ui-language"
  | "gui.panes.gap"
  | "gui.sidebar.tabs-height"
  | "gui.window.image"
  | "gui.notification.sound"
  | "gui.context.preview"
  | "server.start_dir"
  | "server.shell"
  | "server.pane_reach"
  | "server.idle_stop_days"
  | "gui.browser.enabled"
  | "gui.browser.passkey_sites";

/** 2 つのファイルに書いてある値。書いていなければ undefined。 */
export interface Written {
  /** config.toml */
  base?: SettingValue;
  /** config.local.toml（こちらが勝つ） */
  local?: SettingValue;
}

/** 値の入れ方。choice は決まった値から選ぶ。number は整数。text は 1 行の字、list は空白で区切った字の並び。 */
export type Input =
  | { type: "choice"; values: readonly SettingValue[] }
  | { type: "number"; min: number; max: number; step: number }
  | { type: "text" }
  | { type: "list" };

/** 設定 1 つ。 */
export interface Setting {
  id: SettingId;
  name: Key;
  about: Key;
  input: Input;
  /** 再起動しないと効かないか */
  restart?: true;
  /** どちらのファイルにも書いていないときの値。無ければ undefined（show が「OS の音」などの言葉にする） */
  fallback?: SettingValue;
  /** 字で入れる設定の、空のときに出す例 */
  example?: Key;
  /** 値を、一覧に出す言葉にする */
  show: (v: SettingValue | undefined) => string;
}

/** 字で入れる設定の値。書いていなければ空（入力欄に例を出す） */
const text = (v: SettingValue | undefined) =>
  v === undefined ? "" : Array.isArray(v) ? v.join(" ") : String(v);

/** 一覧の区画と、その中の設定（並べる順）。sounds は、この OS で選べる通知の音の名前。 */
export function settingSections(
  sounds: readonly string[],
): { title: Key; items: Setting[] }[] {
  return [
    {
      title: "settings.section.screen",
      items: [
        {
          id: "ui-language",
          name: "settings.name.uiLanguage",
          about: "settings.about.uiLanguage",
          input: { type: "choice", values: ["en", "ja"] },
          restart: true,
          fallback: "en",
          show: (v) => (v === "ja" ? "日本語" : "English"),
        },
        {
          id: "gui.panes.gap",
          name: "settings.name.gap",
          about: "settings.about.gap",
          input: { type: "number", min: 0, max: 40, step: 1 },
          fallback: 6,
          show: (v) => `${v} px`,
        },
        {
          id: "gui.sidebar.tabs-height",
          name: "settings.name.tabsHeight",
          about: "settings.about.tabsHeight",
          input: { type: "number", min: 10, max: 90, step: 5 },
          fallback: 40,
          show: (v) => `${v} %`,
        },
        {
          id: "gui.window.image",
          name: "settings.name.image",
          about: "settings.about.image",
          input: { type: "text" },
          example: "settings.example.image",
          show: text,
        },
        {
          id: "gui.notification.sound",
          name: "settings.name.sound",
          about: "settings.about.sound",
          input: { type: "choice", values: ["", ...sounds] },
          show: (v) =>
            v === undefined
              ? T("settings.value.osSound")
              : v === ""
                ? T("settings.value.silent")
                : String(v),
        },
        {
          id: "gui.context.preview",
          name: "settings.name.preview",
          about: "settings.about.preview",
          input: { type: "text" },
          example: "settings.example.preview",
          show: text,
        },
      ],
    },
    {
      title: "settings.section.terminal",
      items: [
        {
          id: "server.start_dir",
          name: "settings.name.startDir",
          about: "settings.about.startDir",
          input: { type: "text" },
          example: "settings.example.startDir",
          show: text,
        },
        {
          id: "server.shell",
          name: "settings.name.shell",
          about: "settings.about.shell",
          input: { type: "text" },
          example: "settings.example.shell",
          show: text,
        },
        {
          id: "server.pane_reach",
          name: "settings.name.paneReach",
          about: "settings.about.paneReach",
          input: { type: "choice", values: ["own", "all"] },
          fallback: "own",
          show: (v) =>
            T(
              v === "all"
                ? "settings.value.allPanes"
                : "settings.value.ownPane",
            ),
        },
        {
          id: "server.idle_stop_days",
          name: "settings.name.idleStop",
          about: "settings.about.idleStop",
          input: { type: "number", min: 0, max: 36500, step: 1 },
          fallback: 7,
          show: (v) =>
            v === 0
              ? T("settings.value.never")
              : T("settings.value.days", { n: Number(v) }),
        },
      ],
    },
    {
      title: "settings.section.browser",
      items: [
        {
          id: "gui.browser.enabled",
          name: "settings.name.browser",
          about: "settings.about.browser",
          input: { type: "choice", values: [false, true] },
          restart: true,
          fallback: false,
          show: (v) => T(v ? "settings.value.on" : "settings.value.off"),
        },
        {
          id: "gui.browser.passkey_sites",
          name: "settings.name.passkey",
          about: "settings.about.passkey",
          input: { type: "list" },
          restart: true,
          example: "settings.example.passkey",
          show: text,
        },
      ],
    },
  ];
}

/** 今効く値（config.local.toml、無ければ config.toml、無ければ既定）。 */
export function valueOf(s: Setting, w: Written): SettingValue | undefined {
  return w.local ?? w.base ?? s.fallback;
}

/** この画面で変えてあるか（config.local.toml に書いてあるか）。 */
export const changed = (w: Written): boolean => w.local !== undefined;

/** 2 つの値が同じか（並びは中身で比べる）。 */
export function sameValue(
  a: SettingValue | undefined,
  b: SettingValue | undefined,
): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

/** 1 つ前・次の値（h・l）。動かせないもの（字で入れる設定・端の値）は undefined。 */
export function stepValue(
  s: Setting,
  w: Written,
  by: 1 | -1,
): SettingValue | undefined {
  const now = valueOf(s, w);
  if (s.input.type === "number") {
    const { min, max, step } = s.input;
    const next = Math.min(max, Math.max(min, Number(now) + by * step));
    return next === now ? undefined : next;
  }
  if (s.input.type !== "choice") return undefined;
  const values = s.input.values;
  const at = values.findIndex((v) => sameValue(v, now));
  return values[at + by];
}

/** 打った字を値にする。空なら null（書いた値を消す）。読めなければ error に理由。 */
export function readInput(
  s: Setting,
  typed: string,
): { value: SettingValue | null } | { error: string } {
  const t = typed.trim();
  if (t === "") return { value: null };
  if (s.input.type === "number") {
    const { min, max } = s.input;
    const n = /^\d+$/.test(t) ? Number(t) : NaN;
    return n >= min && n <= max
      ? { value: n }
      : { error: T("settings.err.number", { min, max }) };
  }
  return { value: s.input.type === "list" ? t.split(/[\s,]+/) : t };
}

/** 入力欄の初めの字。 */
export function inputText(v: SettingValue | undefined): string {
  return Array.isArray(v) ? v.join(" ") : v === undefined ? "" : String(v);
}
