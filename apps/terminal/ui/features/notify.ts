import type { NotificationSupport, TerminalNotification } from "coneko-term";

import type { OsNotification } from "#desktop/features/osNotify.ts";

/**
 * `p=?` への返事。押されたとき欄を前に出す（a=focus）と、押されたの返事（a=report）は 3 つの OS とも対応する。
 * 閉じられたの返事（c=1）は macOS だけ対応しない（NSUserNotification は閉じられたと期限切れを区別できず取れない）。
 * p=alive と p=close は、通知を後から調べる・閉じる口が無いので対応しないと答え、緊急度（u）も渡せないので対応しないと答える。
 * 音（s）は、OS の既定の音（system）と鳴らさない（silent）だけに対応する。ほかの名前は kitty の決まりどおり system として扱う。
 * ここで省いた項目は coneko-term の既定（対応する）になる。
 * `userAgent` は navigator.userAgent。
 */
export function notificationSupportFor(userAgent: string): NotificationSupport {
  const mac = /Mac/i.test(userAgent);
  return {
    actions: ["focus", "report"],
    payloads: ["title", "body", "?"],
    urgencies: [],
    closeReport: !mac,
    sounds: ["system", "silent"],
  };
}

/**
 * 通知を出すかどうか（`o`）。kitty の決まりの window は、kisui では Pane に当たる。
 * - always：常に出す
 * - unfocused：この欄にキーが向いていないとき（Window が前に出ていても、別の Pane やタブ、サイドバーにキーがあれば出す）
 * - invisible：欄が見えていないとき（別のタブを出している、Window が隠れている）
 */
export function shouldNotify(
  when: TerminalNotification["when"],
  state: { cellFocused: boolean; cellVisible: boolean; pageVisible: boolean },
): boolean {
  switch (when) {
    case "always":
      return true;
    case "unfocused":
      return !state.cellFocused;
    case "invisible":
      return !state.cellVisible || !state.pageVisible;
  }
}

/**
 * OS の通知に渡す題名と本文。公式プラグインのデスクトップ版には緊急度（u）を渡す口が無いので渡せない。
 * 題名が空なら本文を題名にする。音は `s=silent` のときだけ鳴らさない。
 */
export function toOsNotification(n: TerminalNotification): OsNotification {
  const title = n.title || n.body || n.appName || "shijimi-editor";
  const body = n.title && n.body ? n.body : undefined;
  return { title, body, silent: n.sound === "silent" };
}
