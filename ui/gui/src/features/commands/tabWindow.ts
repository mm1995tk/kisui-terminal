// 今出しているタブの種類（種類の違うペインを並べたタブでは、キーを向けているペインの種類）の決め方。リーダーの `a` で開く App の Dialog は、これで決まる。
// コマンドと画面は、run.ts の shownTabKind を通して、ここを呼ぶ。
// どの種類に Dialog があるかを持つのは、画面の側（ui/main-window/tab-window/appWindows.tsx）。
// DOM には触らない（node --test で確かめられる）。

import type { PageRef } from "../workspaces/model.ts";

/** タブの種類。empty は、まだ Pane の無い空のタブ。 */
export type TabKind = "terminal" | PageRef["kind"];

/**
 * 今出しているタブの種類。タブを出していなければ（タブが無い・ワークスペースが無い）undefined。
 * ページのタブ（ブラウザ・DB・空のタブ）を出している間も、そのワークスペースのターミナルのタブは裏に残っているので、
 * ページのタブを先に見る（裏のターミナルのタブを、今のタブと取り違えない）。
 */
export function currentTabKind(now: {
  /** 今出しているページのタブの種類 */
  page: PageRef["kind"] | undefined;
  /** 今いるワークスペースのターミナルのタブ */
  focus: unknown;
}): TabKind | undefined {
  return now.page ?? (now.focus ? "terminal" : undefined);
}
