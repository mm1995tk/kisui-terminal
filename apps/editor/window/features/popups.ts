// ポップアップの中の並びを、幅に合わせて並べる計算。DOM を使わない。

import { spansWidth, widthOf } from "./cells.ts";
import type { ListItem, Popup, PopupName, Span } from "./wire.ts";

/** ポップアップの外を押したとき、その押したことを下の画面にも渡すか。渡さないものは、答えるまで画面を触らせない。 */
export function pressesThrough(name: PopupName): boolean {
  switch (name) {
    case "palette":
    case "search":
    case "context":
    case "proposal":
    case "trust":
      return false;
    case "find":
    case "point":
    case "completion":
    case "hover":
    case "signature":
    case "card":
    case "composer":
    case "menu":
    case "keys":
    case "cmdline":
    case "confirm":
      return true;
    default:
      return name satisfies never;
  }
}

/** 帯の行に置くもの（ほかのものに重ねて出さない）。 */
export function onRow(name: PopupName): boolean {
  return name === "find" || name === "cmdline" || name === "confirm";
}

/** 下の画面を押したら閉じるポップアップ。一番上のものが、押したことを下に渡さないものなら無い（それの外を押したことは、PopupLayer が受ける）。 */
export function popupToDismiss(
  popups: readonly Popup[],
): PopupName | undefined {
  const top = popups.filter((p) => !onRow(p.name) && p.name !== "point").at(-1);
  return top && pressesThrough(top.name) ? top.name : undefined;
}

/** 次のキーを待つグループの名前の後に付ける印。 */
export const GROUP_MARK = " ›";

/**
 * キーの一覧 items を並べる列の数と、1 列の行の数・キーの幅・1 項目の幅（桁）。広さ maxW 桁・maxH 行に入れる。
 * 名前を切らずに入るなら 2 列。行が入りきらなければ、名前を切ってでも列を足す（行を出さないと、キーがあることも分からない）。
 */
export function keyGrid(
  items: readonly ListItem[],
  maxW: number,
  maxH: number,
): { cols: number; rows: number; keyW: number; cellW: number } {
  const n = items.length;
  const keyW = Math.max(0, ...items.map((it) => widthOf(it.key ?? "")));
  const nameW = (it: ListItem) =>
    spansWidth(it.label) + (it.group ? widthOf(GROUP_MARK) : 0);
  let cellW = Math.max(0, ...items.map((it) => keyW + 1 + nameW(it)));
  let cols = n < 6 || maxW < 60 || 2 * cellW + 4 > maxW ? 1 : 2;
  while (
    Math.ceil(n / cols) + 1 > maxH &&
    cols < n &&
    Math.floor((maxW - 2 - cols * 2) / (cols + 1)) >= keyW + 4
  )
    cols++;
  const gaps = (cols - 1) * 2 + 2;
  if (cols > 1 && cols * cellW + gaps > maxW)
    cellW = Math.max(keyW + 2, Math.floor((maxW - gaps) / cols));
  return { cols, rows: Math.ceil(n / cols), keyW, cellW };
}

/** 検索に合った最初の所が w 桁に入るように、並びの左を外に出す桁。 */
export function leftOf(spans: readonly Span[], w: number): number {
  let at = 0;
  let start = -1;
  let end = 0;
  for (const s of spans) {
    const hit = s.bg === "match";
    if (hit && start < 0) start = at;
    if (!hit && start >= 0) break;
    at += spansWidth([s]);
    if (hit) end = at;
  }
  if (start < 0 || end < w) return 0;
  return Math.max(0, start - Math.floor(w / 3));
}

/** 案内 hint（"名前: キー" を空白 2 つで並べたもの）を、名前とキーに分ける。 */
export function hintParts(hint: string): { name: string; key: string }[] {
  return hint
    .split("  ")
    .filter((p) => p)
    .map((p) => {
      const at = p.indexOf(": ");
      return at < 0
        ? { name: p, key: "" }
        : { name: p.slice(0, at), key: p.slice(at + 2) };
    });
}
