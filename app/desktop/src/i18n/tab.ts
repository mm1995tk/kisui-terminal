// タブ：空のタブ・移す・種類の名前の文。
import type { Entries } from "./entry.ts";

export const tab = {
  "tabMove.foot.to": {
    ja: "タブを移す先のワークスペース",
    en: "Workspace to move the tab to",
  },
  "tabMove.label": {
    ja: "タブを移すワークスペース",
    en: "Workspace to move the tab to",
  },
  "tabMove.title": "Move “{title}” to which workspace?",
  "tabCli.err.noTab": {
    ja: "「{tab}」という id か名前の Tab がありません（Tab は kisui tab list に出ます）",
    en: 'No tab has the id or the name "{tab}" (kisui tab list prints the tabs)',
  },
  "tabCli.err.noTabReach": {
    ja: "{from} の Pane から届く Tab の中に、「{tab}」という id か名前の Tab がありません（届く Tab は kisui tab list に出ます）。届くのは、{from} の Tab と、{from} の [[gui.machines]] の allow_pane_to に書いた Machine の Tab です。Window の動く PC の Tab（その Terminal tab と、Browser tab・Database tab の全部）には、Window の前の人が許している間だけ届きます。Machine の Dialog で {from} を選び、p を押します。",
    en: 'No tab has the id or the name "{tab}" among the tabs the panes of {from} may reach (kisui tab list prints them). They reach the tabs of {from}, and the tabs of the machines in allow_pane_to of the [[gui.machines]] entry of {from}. The tabs of the computer the window runs on (its terminal tabs, and every browser and database tab) are reached only while the person at the window allows it: in the machine dialog, choose {from} and press p.',
  },
  "tabCli.err.ambiguous": {
    ja: "「{tab}」という名前か id の Tab が {count} つあります。id で指してください（{ids}。kisui tab list に出ます）",
    en: '{count} tabs have the name or id "{tab}"; point at one of them by its id ({ids}; kisui tab list prints them)',
  },
  "tabCli.err.noWorkspace": {
    ja: "「{name}」という名前か id の Workspace がありません",
    en: 'No workspace has the name or id "{name}"',
  },
  "tabCli.err.unsaved": {
    ja: "Tab「{tab}」のアプリに、保存していない変更があるので、閉じませんでした。kisui tab close --force で、変更を捨てて閉じます。",
    en: 'An app in the tab "{tab}" has unsaved changes, so it was not closed. kisui tab close --force discards them and closes the tab.',
  },
  "tabCli.err.held": {
    ja: "Tab「{tab}」に、{what} があるので、閉じませんでした。kisui tab close --force で、それを捨てて閉じます。",
    en: 'The tab "{tab}" has {what}, so it was not closed. kisui tab close --force discards it and closes the tab.',
  },
  "tabCli.err.running": {
    ja: "Tab「{tab}」でプログラムが動いているので、閉じませんでした。kisui tab close --force で、プログラムを終わらせて閉じます。",
    en: 'A program is running in the tab "{tab}", so it was not closed. kisui tab close --force ends the program and closes the tab.',
  },
  "tabCli.err.askEach": {
    ja: "この PC に、操作のたびに人に聞くと決めた Pane があるので、リモートの Machine からは、この PC の Terminal tab を閉じられません。Window で閉じるよう、ユーザーに頼んでください。",
    en: "A pane of this computer is set to ask the person every time, so a remote machine may not close terminal tabs of this computer. Ask the user to close the tab in the window.",
  },
  "tabCli.err.focus": {
    ja: "{from} の Pane が Tab を表示する・別の Workspace へ移すのは、Window のキーが今 {from} の Terminal tab に向いているときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーの行き先が変わってしまいます。Tab を表示するよう、ユーザーに頼んでください。",
    en: "A pane of {from} may show a tab, or move one to another workspace, only while the keys of the window are on a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would go to another place. Ask the user to show the tab.",
  },
  "tabCli.err.sameWorkspace": {
    ja: "Tab「{tab}」は、もう Workspace「{workspace}」にあります",
    en: 'The tab "{tab}" is already in the workspace "{workspace}"',
  },
  "emptyTab.name": { ja: "空のタブ", en: "Empty tab" },
  "emptyTab.title": {
    ja: "このタブで開くものを選んでください",
    en: "Choose what to open in this tab",
  },
  "emptyTab.kind.terminal": "Terminal",
  "emptyTab.kind.browser": "Browser",
  "emptyTab.kind.incognito": "Private browser",
  "emptyTab.kind.db": "Database",
  "emptyTab.machine": { ja: "マシン", en: "Machine" },
  "emptyTab.machineGone": {
    ja: "{machine} の接続が切れました。ほかのマシンを選ぶか、つなぎ直してください。",
    en: "{machine} is no longer connected. Choose another machine, or reconnect it.",
  },
  "emptyTab.keys.close": "close tab",
  "emptyTab.keys.help": "key list",
  "termTab.tip": { ja: "{machine}：{folder}", en: "{machine}: {folder}" },
  "dbTab.tip": {
    ja: "{machine} の {connection}",
    en: "{connection} on {machine}",
  },
} as const satisfies Entries;
