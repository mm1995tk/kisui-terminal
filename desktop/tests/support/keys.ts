// キーの判定と、Key footer（共通フッタ）のテストで使う、押したキーと、出ているキー。
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import type { FooterRow } from "#desktop/features/commands/place_keys.ts";

/** "Ctrl+Shift+Tab"・"Ctrl++"・"Space" のように書いたキーを押す。大文字と `?` は、Shift も押している。more は、変換中・押したままなど */
export function press(keys: string, more: Partial<KeyLike> = {}): KeyLike {
  const parts = keys.replace(/\+\+$/, "+plus").split("+");
  const name = parts.pop() || "plus";
  const key = name === "plus" ? "+" : name === "Space" ? " " : name;
  return {
    key,
    code: /^[a-z]$/i.test(key)
      ? `Key${key.toUpperCase()}`
      : /^\d$/.test(key)
        ? `Digit${key}`
        : name,
    ctrlKey: parts.includes("Ctrl"),
    shiftKey: parts.includes("Shift") || /^[A-Z?]$/.test(key),
    altKey: parts.includes("Alt"),
    metaKey: parts.includes("Cmd"),
    ...more,
  };
}

/** keys（空白で区切る）を 1 つずつ押す */
export const presses = (keys: string): [string, KeyLike][] =>
  keys.split(" ").map((k) => [k, press(k)]);

/** かな漢字変換の間と、変換を決めた直後（macOS は keyCode の 229 だけで分かる）に来るキー */
export const composing = (key: string): KeyLike[] => [
  press(key, { isComposing: true }),
  press(key, { keyCode: 229 }),
];

/** Key footer の、行ごとの見出しと、出ているキー */
export const footerKeys = (rows: readonly FooterRow[]) =>
  rows.map((r) => [r.title, r.items.map((i) => i.keys.join(" "))]);

/** Key footer に出ている操作を、確かめるときに押すキー */
export const footerProbes = (rows: readonly FooterRow[]) =>
  rows.flatMap((r) => r.items.flatMap((i) => i.probes));
