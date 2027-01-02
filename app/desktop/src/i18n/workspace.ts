// ワークスペース：サイドバー・switcher・作る・名前を変えるの文。
import type { Entries } from "./entry.ts";

export const workspace = {
  "sidebar.workspaces": { ja: "ワークスペース", en: "Workspaces" },
  "sidebar.rename": "Rename",
  "sidebar.newWorkspace": "New workspace",
  "sidebar.machineHealth": {
    ja: "{machine}：{health}",
    en: "{machine}: {health}",
  },
  "sidebar.nameLabel": { ja: "ワークスペースの名前", en: "Workspace name" },
  "sidebar.tabNameLabel": { ja: "タブの名前", en: "Tab name" },
  "sidebar.namePlaceholder": { ja: "空なら {auto}", en: "If empty: {auto}" },
  "sidebar.renameBand": { ja: "{title} の名前を変える", en: "Rename {title}" },
  "sidebar.closeBand": { ja: "{title} を閉じる", en: "Close {title}" },
  "sidebar.closeWorkspace": "Close workspace",
  "sidebar.switchWorkspace": {
    ja: "ワークスペースを切り替える（{leader} の後に w）",
    en: "Switch workspace ({leader}, then w)",
  },
  "sidebar.switchWorkspaceFrom": {
    ja: "{title}：ワークスペースを切り替える",
    en: "{title}: switch workspace",
  },
  "sidebar.noFocus": {
    ja: "ワークスペースを選んでいません",
    en: "No workspace selected",
  },
  "sidebar.tabsOf": { ja: "{title} のタブ", en: "Tabs of {title}" },
  "sidebar.incognito": { ja: "シークレット", en: "Private" },
  "sidebar.detached": "Detached",
  "sidebar.detached.tip": {
    ja: "このタブは Detached Window に出しています。選ぶと、その Window が前に出ます（リーダーの d で戻す）",
    en: "This tab is shown in a Detached Window. Selecting it brings that window to the front (leader d moves it back)",
  },
  "sidebar.pageAsk": { ja: "問い", en: "Question" },
  "sidebar.pageAsk.tip": {
    ja: "ページが答えを待っています（alert・confirm・prompt）。答えるまで、ページは止まっています",
    en: "The page is waiting for your answer (alert, confirm or prompt). It does not go on until you answer",
  },
  "sidebar.proxied": { ja: "プロキシ", en: "Proxy" },
  "sidebar.proxied.tip": {
    ja: "このタブに、記録するプロキシを通しているペインがあります（リーダーの x s でやめる）",
    en: "A pane of this tab goes through the recording proxy (leader x s stops it)",
  },
  "sidebar.closeTabLabel": {
    ja: "{title} のタブを閉じる",
    en: "Close the tab {title}",
  },
  "sidebar.closeTabLabelIncognito": {
    ja: "シークレットの {title} のタブを閉じる",
    en: "Close the private tab {title}",
  },
  "sidebar.closeTab": "Close tab",
  "sidebar.addTab": "Add a tab",
  "sidebar.addTabTo": {
    ja: "{title} にタブを足す",
    en: "Add a tab to {title}",
  },
  "sidebar.renameTab": "Rename tab",
  "sidebar.renameTabLabel": {
    ja: "{title} のタブの名前を変える",
    en: "Rename the tab {title}",
  },
  "sidebar.sidePane": {
    ja: "並んでいる {total} 個のペインの {n} 番目",
    en: "Pane {n} of {total}",
  },
  "sidebar.mic": "MIC",
  "sidebar.mic.tip": {
    ja: "このタブのプログラムが、このコンピュータのマイクで録音しています",
    en: "A program in this tab is recording from this computer's microphone",
  },
  "picker.label": {
    ja: "ワークスペースを作るマシン",
    en: "Machine for the new workspace",
  },
  "picker.title": "On which machine do you want to create the workspace?",
  "picker.foot.machine": {
    ja: "ワークスペースを作るマシン",
    en: "Machine for the workspace",
  },
  "kindPicker.foot.kind": {
    ja: "作るワークスペースの種類",
    en: "Kind of workspace",
  },
  "switcher.label": {
    ja: "ワークスペースを切り替える",
    en: "Switch workspace",
  },
  "switcher.title": "Workspaces",
  "switcher.tabCount": { ja: "タブ {n} 個", en: "Tabs: {n}" },
  "switcher.noTabs": { ja: "タブはありません", en: "No tabs" },
  "switcher.empty": { ja: "ワークスペースはありません", en: "No workspaces" },
  "switcher.new": "New workspace",
  "switcher.newTab": "New tab",
  "switcher.keys.holdMove": "where",
  "switcher.keys.holdCols": "column",
  "switcher.keys.holdDrop": "drop",
  "switcher.keys.newTab": "new tab",
  "switcher.keys.rename": "rename",
  "switcher.keys.close": "close",
  "switcher.keys.reorder": "reorder",
  "switcher.keys.new": "new workspace",
  "switcher.keys.hold": "grab to move",
  "switcher.keys.holdCancel": "put back",
  "switcher.foot.ws": { ja: "ワークスペース", en: "Workspace" },
  "switcher.foot.tab": { ja: "タブ", en: "Tab" },
  "switcher.foot.hold": { ja: "タブを移す", en: "Moving a tab" },
  "switcher.foot.typing": { ja: "名前を入力中", en: "Typing a name" },
  "switcher.dropHere": {
    ja: "ここの一番後ろに入る →",
    en: "goes to the end →",
  },
  "kindPicker.label": {
    ja: "ワークスペースの種類",
    en: "Kind of the new workspace",
  },
  "kindPicker.title": "What do you want to create the workspace with?",
  "kindPicker.terminal": "Terminal",
  "kindPicker.browser": "Browser",
  "rename.name": { ja: "名前", en: "Name" },
  "rename.placeholder": { ja: "空なら {fallback}", en: "If empty: {fallback}" },
  "wsCli.err.noWorkspace": {
    ja: "「{name}」という id か名前の Workspace がありません（Workspace は kisui workspace list に出ます）",
    en: 'No workspace has the id or the name "{name}" (kisui workspace list prints the workspaces)',
  },
  "wsCli.err.noWorkspaceReach": {
    ja: "{from} の Pane から届く Workspace の中に、「{name}」という id か名前の Workspace がありません（届く Workspace は kisui workspace list に出ます）。Workspace に届くのは、{from} の Pane から届く Tab を 1 つでも持つときと、Tab が 1 つも無いときです。届くのは、{from} の Tab と、{from} の [[gui.machines]] の allow_pane_to に書いた Machine の Tab です。Window の動く PC の Tab（その Terminal tab と、Browser tab・Database tab の全部）には、Window の前の人が許している間だけ届きます。Machine の Dialog で {from} を選び、p を押します。",
    en: 'No workspace has the id or the name "{name}" among the workspaces the panes of {from} may reach (kisui workspace list prints them). A workspace is reached when it has a tab the panes of {from} may reach, or no tab. They reach the tabs of {from}, and the tabs of the machines in allow_pane_to of the [[gui.machines]] entry of {from}. The tabs of the computer the window runs on (its terminal tabs, and every browser and database tab) are reached only while the person at the window allows it: in the machine dialog, choose {from} and press p.',
  },
  "wsCli.err.ambiguous": {
    ja: "「{name}」という名前か id の Workspace が {count} つあります。id で指してください（{ids}。kisui workspace list に出ます）",
    en: '{count} workspaces have the name or id "{name}"; point at one of them by its id ({ids}; kisui workspace list prints them)',
  },
  "wsCli.err.closeReach": {
    ja: "Workspace「{name}」には、{from} の Pane から届かない Tab があるので、閉じませんでした。Workspace を閉じると、中の Tab が全部閉じます。Window で閉じるよう、ユーザーに頼んでください。",
    en: 'The workspace "{name}" has tabs that the panes of {from} may not reach, so it was not closed. Closing a workspace closes all its tabs. Ask the user to close it in the window.',
  },
  "wsCli.err.unsaved": {
    ja: "Workspace「{name}」のアプリに、保存していない変更があるので、閉じませんでした。kisui workspace close --force で、変更を捨てて、Workspace と中の Tab を閉じます。",
    en: 'An app in the workspace "{name}" has unsaved changes, so it was not closed. kisui workspace close --force discards them and closes the workspace and its tabs.',
  },
  "wsCli.err.held": {
    ja: "Workspace「{name}」の Tab に、{what} があるので、閉じませんでした。kisui workspace close --force で、それを捨てて、Workspace と中の Tab を閉じます。",
    en: 'A tab of the workspace "{name}" has {what}, so it was not closed. kisui workspace close --force discards it and closes the workspace and its tabs.',
  },
  "wsCli.err.running": {
    ja: "Workspace「{name}」の Terminal tab でプログラムが動いているので、閉じませんでした。kisui workspace close --force で、プログラムを終わらせて、Workspace と中の Tab を閉じます。",
    en: 'A program is running in a terminal tab of the workspace "{name}", so it was not closed. kisui workspace close --force ends the programs and closes the workspace and its tabs.',
  },
  "wsCli.err.changed": {
    ja: "Workspace「{name}」を閉じている間に Tab が増えたので、Workspace は閉じませんでした。前からあった Tab は、もう閉じていることがあります。残りも閉じるなら、もう一度実行してください。",
    en: 'A tab was added to the workspace "{name}" while it was being closed, so the workspace was not closed. The tabs it had may already be closed. Run the command again to close the rest.',
  },
  "wsCli.err.closeFocus": {
    ja: "{from} の Pane が、Window が今いる Workspace を閉じるのは、Window のキーが今 {from} の Terminal tab に向いているときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーが隣の Workspace へ移り、{from} の Tab に向いてしまうことがあります。Workspace を閉じるよう、ユーザーに頼んでください。",
    en: "A pane of {from} may close the workspace the window is in only while the keys of the window are on a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would move to another workspace, and could end up on a tab of {from}. Ask the user to close the workspace.",
  },
  "wsCli.err.focus": {
    ja: "{from} の Pane が Workspace を表示するのは、Window のキーが今 {from} の Terminal tab に向いていて、その Workspace が {from} の Terminal tab を表示しているときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーの行き先が変わってしまいます。Workspace を表示するよう、ユーザーに頼んでください。",
    en: "A pane of {from} may show a workspace only while the keys of the window are on a terminal tab of {from} and the workspace shows a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would go to another place. Ask the user to show the workspace.",
  },
  "rename.err.tooLongMax": {
    ja: "名前が長すぎます（{max} 文字まで）",
    en: "The name is too long (at most {max} characters)",
  },
  "rename.err.tooLong": { ja: "名前が長すぎます", en: "The name is too long" },
  "rename.err.control": {
    ja: "名前に改行などの制御文字は使えません",
    en: "A name cannot contain control characters such as a line break",
  },
  "rename.err.likeWorkspaceId": {
    ja: "「{name}」はワークスペースの id の形（g と英数字 10 字）なので、ワークスペースの名前には使えません",
    en: 'A workspace cannot be named "{name}": it looks like the id of a workspace (g and 10 letters or digits)',
  },
  "sidebar.noFolder": { ja: "（フォルダ未定）", en: "(no folder yet)" },
  "sidebar.noGit": { ja: "git なし", en: "no git" },
  "emptyWorkspace.title": {
    ja: "このワークスペースにはタブがありません",
    en: "This workspace has no tabs",
  },
  "emptyWorkspace.text": {
    ja: "ワークスペースを閉じるまで、名前と並び順は残ります。タブを足すと、ここで作業を始められます。",
    en: "Its name and place in the list stay until you close the workspace. Add a tab to start working here.",
  },
  "emptyWorkspace.closeWorkspace":
    "Close this workspace (from the workspace switcher; confirm with y)",
  "emptyWorkspace.plus": {
    ja: "サイドバーの「+」からもタブを足せます。",
    en: "You can also add a tab with the + in the sidebar.",
  },
} as const satisfies Entries;
