// 今出しているタブの種類（種類の違うペインを並べたタブでは、キーを向けているペインの種類）の決め方。リーダーの `a` で開く App の Dialog は、これで決まる。
// 種類を決める規則（shownTabKind）も、今の状態を集めて当てはめる所（currentTabKind）も、ここ 1 か所。
// コマンドと画面は run.ts の shownTabKind を、Workspace context（#610）は compose.ts の shownTerminalTab を通して、currentTabKind を呼ぶ。
// どの種類に Dialog があるかを持つのは、画面の側（ui/main-window/tab-window/appWindows.tsx）。
// DOM には触らない（node --test で確かめられる）。

/** タブの種類。empty は、まだ Pane の無い空のタブ。 */
export type TabKind = "terminal" | "browser" | "db" | "empty";

/**
 * 今出しているタブの種類。タブを出していなければ（タブが無い・ワークスペースが無い）undefined。
 * ページのタブ（ブラウザ・DB・空のタブ）を出している間も、そのワークスペースのターミナルのタブは裏に残っているので、
 * ページのタブを先に見る（裏のターミナルのタブを、今のタブと取り違えない）。
 */
export function shownTabKind(shown: {
  /** ブラウザのタブを出している */
  browser: boolean;
  /** DB のタブを出している */
  db: boolean;
  /** 空のタブ（まだ Pane の無いタブ）を出している */
  empty: boolean;
  /** ターミナルのタブがある（ページのタブを出していなければ、それを出している） */
  terminal: boolean;
}): TabKind | undefined {
  if (shown.browser) return "browser";
  if (shown.db) return "db";
  if (shown.empty) return "empty";
  return shown.terminal ? "terminal" : undefined;
}

/**
 * 今の状態を集めて、今出しているタブの種類を決める（集め方を 2 か所に書かない）。
 * shownBrowserTab・shownDbTab・shownEmptyTab は、今出しているブラウザ・DB・空のタブ（出していなければ undefined）、
 * focus は、今いるワークスペースのターミナルのタブ（無ければ null）。
 */
export function currentTabKind(now: {
  shownBrowserTab: () => unknown;
  shownDbTab: () => unknown;
  shownEmptyTab: () => unknown;
  focus: () => unknown;
}): TabKind | undefined {
  return shownTabKind({
    browser: !!now.shownBrowserTab(),
    db: !!now.shownDbTab(),
    empty: !!now.shownEmptyTab(),
    terminal: !!now.focus(),
  });
}
