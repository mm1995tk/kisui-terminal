// ペイン：ペインの Dialog・大きさ・ターミナル・ほかのマシンからの操作の許可の文。
import type { Entries } from "./entry.ts";

export const pane = {
  "pane.kept.title": {
    ja: "ペインを閉じませんでした",
    en: "The pane was not closed",
  },
  "pane.kept.unsaved": {
    ja: "保存していない変更があります。もう一度閉じると、どうするかをペインの中で確かめます。",
    en: "It has unsaved changes. Close it once more, and the pane asks what to do with them.",
  },
  "pane.kept.failed": {
    ja: "マシンから返事がありません。つながってから、もう一度閉じてください。",
    en: "The machine did not answer. Try again once the window is connected.",
  },
  "termWindow.label": { ja: "このタブのペイン", en: "Panes of this tab" },
  "termWindow.title": "Panes",
  "termWindow.empty": {
    ja: "このタブのマシンにつながっていないので、ペインを出せません。",
    en: "The panes of this tab cannot be shown because its machine is not connected.",
  },
  "termWindow.kind.terminal": { ja: "ターミナル", en: "Terminal" },
  "termWindow.kind.video": { ja: "動画", en: "Video" },
  "termWindow.kind.app": { ja: "App（{app}）", en: "App ({app})" },
  "termWindow.kind.image": { ja: "画像", en: "Image" },
  "termWindow.kind.pdf": "PDF",
  "termWindow.kind.browser": { ja: "ブラウザ", en: "Browser" },
  "termWindow.kind.db": "DB",
  "termWindow.focused": { ja: "フォーカス中", en: "focused" },
  "termWindow.hidden": { ja: "隠している", en: "hidden" },
  "termWindow.floating": { ja: "浮いている", en: "floating" },
  "termWindow.keys.split": "split",
  "termWindow.keys.leave": "own tab",
  "termWindow.keys.what.terminal": "terminal",
  "termWindow.keys.what.browser": "browser",
  "termWindow.keys.what.incognito": "incognito",
  "termWindow.keys.what.db": "DB",
  "termWindow.keys.what.tab": "another tab",
  "termWindow.keys.swap": "swap",
  "termWindow.keys.float": "float",
  "termWindow.keys.dock": "dock",
  "termWindow.keys.close": "close",
  "termWindow.keys.zoom": "zoom",
  "termWindow.keys.resize": "resize",
  "termWindow.keys.detach": "detach",
  "termWindow.keys.attach": "attach",
  "termWindow.keys.splitDir": "split direction",
  "termWindow.keys.splitCancel": "cancel",
  "termWindow.foot.pane": { ja: "選んでいるペイン", en: "Selected pane" },
  "termWindow.foot.tab": { ja: "このタブ", en: "This tab" },
  "termWindow.foot.split": { ja: "分ける向き", en: "Split direction" },
  "termWindow.foot.what": { ja: "隣に出すもの", en: "What to open" },
  "termWindow.note.split": {
    ja: "分ける向きを h j k l で選びます。",
    en: "Choose the direction to split with h j k l.",
  },
  "termWindow.note.split.what": {
    ja: "{what}を隣に出します。向きを h j k l で選びます。",
    en: "Opens {what} next to the pane. Choose the direction with h j k l.",
  },
  "termWindow.what.terminal": { ja: "ターミナル", en: "a terminal" },
  "termWindow.what.browser": { ja: "ブラウザ", en: "a browser page" },
  "termWindow.what.incognito": {
    ja: "シークレットのブラウザ",
    en: "an incognito browser page",
  },
  "termWindow.what.db": { ja: "DB", en: "a database" },
  "termWindow.what.tab": { ja: "別のタブ", en: "another tab" },
  "besidePick.label": { ja: "隣に出すタブ", en: "Tab to show here" },
  "besidePick.title": "Show which tab here?",
  "besidePick.foot": { ja: "隣に出すタブ", en: "Tab to show here" },
  "resizeBar.title.panes": "Resize mode",
  "resizeBar.title.sidebar": "Sidebar resize",
  "resizeBar.keys.move": "move",
  "resizeBar.keys.width": "width",
  "resizeBar.keys.tabsHeight": "tabs height",
  "resizeBar.keys.next": "next border",
  "resizeBar.keys.reset": "reset",
  "resizeBar.keys.exit": "exit",
  "resizeBar.what.panes": {
    ja: "このタブのペインどうしの境目",
    en: "the borders between the panes of this tab",
  },
  "resizeBar.what.float": {
    ja: "浮かせたペインの大きさ",
    en: "the size of the floating pane",
  },
  "resizeBar.what.sidebar": {
    ja: "サイドバーの幅と、タブの段の境目",
    en: "the sidebar width and the border below the tabs",
  },
  "termWindow.note.leave": {
    ja: "このペインは、違う種類のペインと並んでいないので、外に出せません。",
    en: "This pane is not next to a different kind of pane, so it cannot be moved out.",
  },
  "termWindow.note.resize": {
    ja: "このタブのペインは 1 つだけなので、動かせる境目がありません。",
    en: "This tab has only one pane, so there is no border to move.",
  },
  "termWindow.note.zoom": {
    ja: "このタブのペインは 1 つだけなので、隠すペインがありません。",
    en: "This tab has only one pane, so there is no pane to hide.",
  },
  "paneRelay.err.noMachine": {
    ja: "「{machine}」という名前のマシンがありません（マシン: {machines}）",
    en: 'No machine is named "{machine}" (machines: {machines})',
  },
  "paneRelay.err.timeout": {
    ja: "{machine} が時間内に答えませんでした（頼みは、そのマシンで行われるかもしれません）",
    en: "{machine} did not answer in time (the request may still be done there)",
  },
  "paneRelay.err.localNotGranted": {
    ja: "{from} のペインは、今は手元の PC（local）に届けません。許せるのはウィンドウの前の人だけで、時間を決めて許します。マシンのダイアログで {from} を選び、p を押します。ユーザーに頼んでください。",
    en: "The panes of {from} may not reach this computer (local) now. Only the person at the window can allow it, and only for a time: in the machine dialog, choose {from} and press p. Ask the user to do that.",
  },
  "paneRelay.err.refused": {
    ja: "ウィンドウの前の人が許しませんでした。",
    en: "The person at the window did not allow it.",
  },
  "paneGrant.err.format": {
    ja: "時間は 30m・1h・1h30m のように書いてください。",
    en: "Write a time such as 30m, 1h or 1h30m.",
  },
  "paneGrant.err.max": { ja: "8 時間（8h）までです。", en: "At most 8h." },
  "paneGrant.title": "Allow panes on this computer",
  "paneGrant.lead": {
    ja: "下の時間の間、{machine} のペインの中のコマンド（kisui pane … --machine local）が、手元の PC のペインを操作できます。手元の PC にペインを作る頼みは、そのたびに聞きます。時間が来ると自分で終わり、マシンのダイアログの P で途中で終えられます。覚えているのは、このウィンドウを開いている間だけです。",
    en: "For the time below, the commands in the panes of {machine} (kisui pane … --machine local) may work on panes of this computer. Each time they ask to open a pane here, you are asked. When the time is over, this ends by itself; P in the machine dialog ends it earlier. It is kept only while this window is open.",
  },
  "paneGrant.time": {
    ja: "時間（30m・1h・1h30m。8h まで）",
    en: "Time (30m, 1h, 1h30m; at most 8h)",
  },
  "paneGrant.allow": "Allow",
  "paneGrant.end": "End now",
  "paneApproval.label": {
    ja: "別のマシンからの頼み",
    en: "A request from another machine",
  },
  "paneApproval.title.open": "Open a pane on this computer?",
  "paneApproval.title.op": "Let this through to a pane of this computer?",
  "paneApproval.lead.open": {
    ja: "{machine} のペインの中のコマンドが、手元の PC にターミナルのタブを開こうとしています。そこで動くコマンドと、あとから送られる字は、手元の PC で、あなたとして動きます。",
    en: "A command in a pane of {machine} asks to open a terminal tab on this computer. What it runs, and what is sent to it later, runs on this computer as you.",
  },
  "paneApproval.lead.op": {
    ja: "{machine} のペインの中のコマンドが、手元の PC のペイン {pane} に、次のことをしようとしています。",
    en: "A command in a pane of {machine} asks this for the pane {pane} of this computer.",
  },
  "paneApproval.field.workspace": { ja: "ワークスペース", en: "Workspace" },
  "paneApproval.field.workspaceNew": {
    ja: "ワークスペース（新しく作る）",
    en: "Workspace (new)",
  },
  "paneApproval.field.name": { ja: "ペインの名前", en: "Name of the pane" },
  "paneApproval.field.cwd": { ja: "フォルダ", en: "Folder" },
  "paneApproval.field.command": { ja: "コマンド", en: "Command" },
  "paneApproval.shell": { ja: "（シェル）", en: "(a shell)" },
  "paneApproval.startDir": {
    ja: "（手元の PC の始めのフォルダ）",
    en: "(the start folder of this computer)",
  },
  "paneApproval.op.send": {
    ja: "次の字を打って Enter を押す",
    en: "Type this text and press Enter",
  },
  "paneApproval.op.keys": { ja: "次のキーを押す", en: "Press these keys" },
  "paneApproval.op.read": {
    ja: "画面に出ている字を読む",
    en: "Read what its screen shows",
  },
  "paneApproval.op.close": {
    ja: "閉じる（中で動いているものは終わります）",
    en: "Close it (what runs in it ends)",
  },
  "paneApproval.note": {
    ja: "コマンド・名前・字は、そのマシンが決めたものです。上のマシンの名前は、このウィンドウが知っている名前です。",
    en: "The command, the names and the text were chosen on that machine. The name of the machine above is the one this window knows.",
  },
  "paneApproval.allow": "Allow",
  "paneApproval.allowQuiet": "Allow, do not ask for this pane",
  "paneApproval.allowAsk": "Allow, ask each time",
  "paneRelay.err.notAllowed": {
    ja: '{from} のペインは、--machine でマシン「{machine}」に届けません。許すには、ウィンドウの動く PC の設定ファイルで、{from} の [[gui.machines]] に allow_pane_to = ["{machine}"] と書き、kisui-terminal を起動し直してください。',
    en: 'The panes of {from} may not reach the machine "{machine}" with --machine. To allow it, write allow_pane_to = ["{machine}"] in the [[gui.machines]] entry of {from}, in the config file of the computer the window runs on, and start kisui-terminal again.',
  },
  "paneCli.err.noPane": {
    ja: "「{pane}」という id か名前の Pane が、この Pane の届く Pane の中にありません（kisui pane list に出ます）",
    en: 'No pane has the id or the name "{pane}" among the panes this pane may reach (kisui pane list prints them)',
  },
  "paneCli.err.ambiguous": {
    ja: "「{pane}」という名前か id の Pane が {count} つあります。id（{ids}。kisui pane list に出ます）で指してください",
    en: '{count} panes have the name or id "{pane}"; point at one of them by its id ({ids}; kisui pane list prints them)',
  },
  "paneCli.err.focus": {
    ja: "{from} の Pane が、キーを Pane へ向けるのは、Window のキーが今 {from} の Terminal tab に向いていて、その Pane が {from} の Terminal tab にあるときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーの行き先が変わってしまいます。その Pane へ移るよう、ユーザーに頼んでください。",
    en: "A pane of {from} may move the keys to a pane only while the keys of the window are on a terminal tab of {from} and the pane is in a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would go to another place. Ask the user to go to the pane.",
  },
  "paneCli.err.zoomed": {
    ja: "Pane「{pane}」の Tab はフォーカスしている Pane だけを表示しているので、何もしませんでした。kisui pane zoom で、全部の Pane を表示に戻します。",
    en: 'The tab of the pane "{pane}" shows only its focused pane, so nothing was done. kisui pane zoom shows all its panes again.',
  },
  "paneCli.err.noZoom": {
    ja: "Pane「{pane}」の Tab の Pane は 1 つだけなので、隠す Pane がありません",
    en: 'The tab of the pane "{pane}" has only one pane, so there is no pane to hide',
  },
  "paneOpen.err.noWorkspace": {
    ja: "「{name}」という名前か id のワークスペースがありません（--new を付けると、その名前で作ります）",
    en: 'No workspace has the name or id "{name}" (add --new to make one of that name)',
  },
  "paneOpen.err.ambiguous": {
    ja: "「{name}」という名前のワークスペースが {count} つあります。id（kisui pane list に出ます）で指すか、どれかの名前を変えてください",
    en: '{count} workspaces are named "{name}"; point at one of them by its id (kisui pane list prints it), or give one of them another name',
  },
  "paneOpen.err.hidden": {
    ja: "サイドバーに出ていないワークスペース（ブラウザのタブだけを持ち、内蔵ブラウザを使わない設定で隠れているもの）が「{name}」という名前です。別の名前にしてください",
    en: 'A workspace hidden from the sidebar (it has only browser tabs, and the built-in browser is off) is named "{name}"; use another name',
  },
  "paneOpen.err.exists": {
    ja: "「{name}」という名前のワークスペースがもうあります（そこにタブを足すなら --new を外します）",
    en: 'A workspace named "{name}" already exists (drop --new to add the tab to it)',
  },
  "terminal.label": { ja: "ターミナル", en: "Terminal" },
  "terminal.others": {
    ja: "ほかに {n} つを隠している（{key} で戻す）",
    en: "{n} more hidden ({key} to restore)",
  },
  "terminal.showFloat": {
    ja: "隠したペインを出す",
    en: "Show the hidden pane",
  },
  "terminal.offline": {
    ja: "{machine} につながっていません",
    en: "Not connected to {machine}",
  },
  "terminal.detached": {
    ja: "このタブは Detached Window に出しています",
    en: "This tab is shown in a Detached Window",
  },
  "terminal.detachedResize": {
    ja: "リサイズモード：h j k l で境目を動かし、Tab で境目を選び、= で戻し、Esc で出ます",
    en: "Resize mode: h j k l move the border, Tab picks a border, = resets it, Esc leaves",
  },
  "terminal.detachedPane": {
    ja: "このペインは Detached Window に出せません。見るには、タブを Main Window に戻してください。",
    en: "This pane cannot be shown in a Detached Window. Move the tab back to the Main Window to see it.",
  },
} as const satisfies Entries;
