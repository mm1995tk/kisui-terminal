// 画面のアプリの文（日本語）。キーは en.ts と ja.ts で同じでなければならない（i18n.test.ts）。
// {名前} の形の穴は、T(key, { 名前: 値 }) で埋める。
import type { Key } from "./en.ts";

/** 画面のアプリの文の表（日本語）。キーは `en` と同じ。 */
export const ja: Record<Key, string> = {
  "leader.pane.focus.left": "Go to the pane on the left",
  "leader.pane.focus.down": "Go to the pane below",
  "leader.pane.focus.up": "Go to the pane above",
  "leader.pane.focus.right": "Go to the pane on the right",
  "leader.ws.next": "Go to the workspace below",
  "leader.ws.prev": "Go to the workspace above",
  "leader.ws.moveDown": "Move this workspace down by one",
  "leader.ws.moveUp": "Move this workspace up by one",
  "leader.ws.last": "Go to the previous workspace",
  "leader.ws.nth": "Go to number {n} from the top",
  "leader.ws.new": "New workspace",
  "leader.ws.switch": "Open the workspace switcher",
  "leader.ws.close": "Close workspace",
  "leader.ws.rename": "Rename",
  "leader.tab.switch":
    "Open the Workspace switcher on the tabs of this workspace",
  "leader.tab.create": "New tab",
  "leader.tab.new": "New terminal tab (same machine and folder)",
  "leader.tab.newPick": "New terminal tab on another machine",
  "leader.tab.close": "Close this tab",
  "leader.tab.next": "Go to the next tab",
  "leader.tab.prev": "Go to the previous tab",
  "leader.tab.moveDown": "Move this tab down by one",
  "leader.tab.moveUp": "Move this tab up by one",
  "leader.tab.nth": "Go to number {n} from the top",
  "leader.tab.rename": "Rename this tab",
  "leader.tab.moveTo": "Move this tab to another workspace",
  "leader.tab.panes": "Panes of this tab",
  "leader.app.window": "Actions for this app",
  "leader.layer.window": "Window",
  "leader.layer.workspace": "Workspace",
  "leader.layer.tab": "Tab",
  "leader.layer.app": "App",
  "leader.globalContext": "Global context",
  "leader.tab.detach":
    "Move this tab to a Detached Window / back to the Main Window",
  "leader.tab.attach": "Move this tab back to the Main Window",
  "cannot.beside.title": "並べられません",
  "cannot.beside.detached":
    "別の Window に出しているタブには、ほかのペインを並べられません。先に Main Window へ戻してください（リーダーの d）。",
  "cannot.leave.title": "タブに出せません",
  "cannot.leave.detached":
    "別の Window に出しているタブのペインは、分けられません。先に Main Window へ戻してください（リーダーの d）。",
  "cannot.beside.noTab":
    "このワークスペースには、並べられるほかのタブがありません。",
  "cannot.detach.title": "このタブは移せません",
  "cannot.detach.noTab":
    "タブを出していません。タブは、リーダーの n で作れます。",
  "cannot.detach.offline":
    "このタブのマシンにつながっていないので、別の Window には出せません。先につないでください。",
  "err.detach": "タブを Detached Window に移せませんでした",
  "err.attach": "タブを Main Window に戻せませんでした",
  "leader.direct.group": "Shortcuts only",
  "cannot.appWindow.title": "この App の Dialog はありません",
  "cannot.appWindow.text": "ペインの操作は、リーダーの p で開きます。",
  "cannot.tabPanes.title": "ペインがありません",
  "cannot.tabPanes.noTab":
    "タブを出していません。タブは、リーダーの n で作れます。",
  "cannot.pane.none.title": "ここにはペインがありません",
  "cannot.pane.none.text":
    "このワークスペースにはターミナルのタブが無いので、ペインがありません。ターミナルのタブは、リーダーの n で作れます。",
  "cannot.pane.emptyTab":
    "空のタブには、まだペインがありません。先に、開くものを選んでください。",
  "leader.machine": "Open the machine list",
  "leader.pane.split.left": "Split to the left",
  "leader.pane.split.down": "Split downward",
  "leader.pane.split.up": "Split upward",
  "leader.pane.split.right": "Split to the right",
  "leader.pane.swap.left": "Swap with the pane on the left",
  "leader.pane.swap.down": "Swap with the pane below",
  "leader.pane.swap.up": "Swap with the pane above",
  "leader.pane.swap.right": "Swap with the pane on the right",
  "leader.pane.close": "Close pane",
  "leader.pane.zoom": "Show only the focused pane / restore",
  "leader.pane.resize": "Resize mode",
  "leader.browser.new": "Open a new tab",
  "leader.browser.incognito": "Open a private tab",
  "leader.browser.url": "Edit the URL",
  "leader.browser.back": "Back",
  "leader.browser.forward": "Forward",
  "leader.browser.reload": "Reload",
  "leader.browser.stop": "Stop loading",
  "leader.browser.close": "Close tab",
  "leader.browser.external": "Open in the external browser",
  "leader.browser.bookmark": "Bookmark this page",
  "leader.browser.bookmarks": "Bookmarks",
  "leader.browser.find": "Find in page",
  "leader.browser.zoomIn": "Larger page",
  "leader.browser.zoomOut": "Smaller page",
  "leader.browser.zoomReset": "Original page size",
  "leader.browser.copyUrl": "Copy the URL",
  "leader.browser.devtools": "Open DevTools",
  "leader.browser.login": "Log in from the external browser",
  "leader.browser.rename": "Rename this tab",
  "leader.sidebar": "Toggle the sidebar",
  "leader.sidebar.resize": "Sidebar resize",
  "leader.clipboard": "Clipboard history",
  "leader.scale.group": "Display size",
  "leader.scale.in": "Larger",
  "leader.scale.out": "Smaller",
  "leader.scale.reset": "Back to the original size",
  "leader.notice.group": "Notices",
  "leader.notice.update": "Update to the new version",
  "leader.notice.dismiss": "Dismiss the notice",
  "leader.notice.focusNotified": "Go to the pane that notified",
  "leader.notice.openDownload": "Open the downloaded file",
  "leader.notice.revealDownload": "Show the downloaded folder",
  "leader.settings": "Settings",
  "leader.mascot.group": "Character",
  "leader.mascot.select": "Choose a character",
  "leader.mascot.reload": "Reload the characters",
  "help.keys": "Key list",
  "shortcut.err.noKey": "キーがありません",
  "shortcut.err.modifier": "修飾キー {m} は使えません（Cmd・Ctrl・Shift・Alt）",
  "shortcut.err.key":
    "キー {key} は使えません（1 文字、Enter・Tab・Escape・Backspace・Space・矢印（Left など）・F1〜F12）",
  "shortcut.err.needModifier":
    "Cmd・Ctrl・Alt のどれかが要ります（字だけのキーはターミナルに届かなくなるため）",
  "shortcut.err.leader": "リーダーのキーと同じです",
  "shortcut.err.noCommand": "コマンド {command} はありません",
  "shortcut.err.twice": "同じキーを 2 回書いています",
  "place.row.nextPrev": "Next / previous row",
  "place.row.firstLast": "First / last row",
  "place.row.rename": "Rename",
  "place.row.keyList": "Key list",
  "place.video.title": "Video",
  "place.video.lead": "動画の中だけで効くキーです。",
  "place.video.play": "Play / pause",
  "place.video.seek5": "Back / forward 5 seconds",
  "place.video.seek10": "Back / forward 10 seconds",
  "place.video.mute": "Mute / unmute",
  "place.video.backTerminal": "Back to the terminal",
  "place.image.title": "Image",
  "place.image.lead": "画像の中だけで効くキーです。",
  "place.image.zoomIn": "Zoom in",
  "place.image.zoomOut": "Zoom out",
  "place.image.reset": "Back to the original size",
  "place.image.pan": "Move the visible area",
  "place.image.backTerminal": "Back to the terminal",
  "place.machines.title": "Machine dialog",
  "place.machines.lead":
    "リーダーの m で開くマシンのダイアログの中だけで効くキーです。",
  "place.machines.nextPrev": "Next / previous machine",
  "place.machines.firstLast": "First / last machine",
  "place.machines.add": "Add a machine",
  "place.machines.rename":
    "Rename (a machine from the config file cannot be renamed)",
  "place.machines.remove":
    "Remove from the list (a machine from the config file cannot be removed)",
  "place.machines.disconnect": "Disconnect",
  "place.machines.reconnect": "Reconnect / connect now",
  "place.machines.terminal":
    "Terminal settings: the start folder and the shell of new terminals (a machine from the config file cannot be changed)",
  "place.machines.newTab":
    "Create an empty tab in the current workspace, with the selected machine chosen for its pane",
  "place.row.close": "Close",
  "place.list.title": "Candidate / history list",
  "place.list.lead": "候補・履歴の一覧の中だけで効くキーです。",
  "place.list.step": "Select the next / previous row",
  "place.bookmarks.title": "Bookmarks",
  "place.bookmarks.lead":
    "ブックマークの一覧（ブラウザのタブでリーダーの a → B）の中で効くキーです。字を打つと、題か URL で絞り込みます。",
  "place.bookmarks.open":
    "Open the bookmark in a new tab of this workspace, or open / close the folder",
  "place.bookmarks.delete": "Delete the selected bookmark",
  "place.bookmarks.help": "Key list (when the filter is empty)",
  "basic.select": "select",
  "basic.decide": "confirm",
  "basic.help": "key list",
  "basic.cancel": "cancel",
  "basic.close": "close",
  "bookmarks.keys.delete": "delete",
  "bookmarks.foot.selected": "選んでいるブックマーク",
  "history.keys.paste": "paste",
  "history.keys.copy": "copy",
  "place.settings.title": "Settings",
  "place.settings.lead":
    "設定の Dialog（リーダーの , で開く）の中だけで効くキーです。",
  "place.settings.section": "Go to the 1st–4th section",
  "place.settings.step": "Previous / next value",
  "place.settings.choose": "Next value, edit, or open",
  "place.settings.reset": "Back to the value before the change",
  "place.settings.restart": "Restart kisui-terminal (when a change needs it)",
  "place.shortcuts.title": "Shortcuts",
  "place.shortcuts.lead":
    "設定から開く Shortcut の Dialog の中だけで効くキーです。",
  "place.shortcuts.add": "Add a Shortcut",
  "place.shortcuts.choose": "Change its operation",
  "place.shortcuts.remove": "Remove / turn off / back to the default",
  "place.picker.title": "Selection dialog",
  "place.picker.lead":
    "一覧から 1 つ選ぶダイアログ（マシン・ワークスペース・種類・キャラクター）の中で効くキーです。",
  "place.picker.choose": "Choose the selected row",
  "place.picker.cancel": "Cancel without choosing",
  "place.dbPicker.title": "DB connection dialog",
  "place.dbPicker.lead":
    "つないでいる全部のマシンの DB の接続を並べるダイアログのキー。足す・直す・消すは、この PC の config.local.toml に書きます。",
  "place.dbPicker.open": "Open a DB tab on the selected connection",
  "place.dbPicker.add": "Add a connection to this PC",
  "place.dbPicker.edit": "Edit the selected connection",
  "place.dbPicker.remove": "Delete the selected connection",
  "place.switcher.title": "Workspace switcher: workspace column",
  "place.switcher.lead":
    "左のワークスペースの列にキーがある間に効くキーです。行の左端のつかむ所をドラッグしても並べ替えられます。",
  "place.switcher.nextPrev": "Select the next / previous workspace",
  "place.switcher.toTabs": "Move to the tab column (when there are tabs)",
  "place.switcher.go": "Switch to the selected workspace",
  "place.switcher.number": "Switch to the workspace with that number",
  "place.switcher.new": "Create a workspace",
  "place.switcher.newTab":
    "Create an empty tab in the selected workspace (choose what to open after you go to it)",
  "place.switcher.close":
    "Close the selected workspace (y closes, n or Esc cancels)",
  "place.switcher.reorder": "Move the selected workspace down / up by one",
  "place.switcherTabs.title": "Workspace switcher: tab column",
  "place.switcherTabs.lead":
    "右のタブの列にキーがある間に効くキーです。タブの行のつかむ所をドラッグして、左のワークスペースの上へ運んでも移せます。",
  "place.switcherTabs.nextPrev": "Select the next / previous tab",
  "place.switcherTabs.toWorkspaces": "Move to the workspace column",
  "place.switcherTabs.show": "Show the selected tab",
  "place.switcherTabs.number": "Show the tab with that number",
  "place.switcherTabs.new":
    "Create an empty tab (choose what to open after you show it)",
  "place.switcherTabs.close": "Close the selected tab",
  "place.switcherTabs.reorder": "Move the selected tab down / up by one",
  "place.switcherTabs.hold":
    "Pick up the selected tab (choose where with j k and h l, drop with Enter, cancel with Esc)",
  "place.history.title": "Clipboard history",
  "place.history.lead":
    "クリップボードの履歴のダイアログの中で効くキーです。字を打つと絞り込みます。",
  "place.history.paste":
    "Paste the selected entry (or put it back on the clipboard when there is nowhere to paste)",
  "place.history.putBack": "Put the selected entry back on the clipboard",
  "status.disconnected": "つながっていません",
  "err.workspace.focus": "{machine} のワークスペースに移れませんでした",
  "err.workspace.create": "{machine} にワークスペースを作れませんでした",
  "err.workspace.close": "{name} を閉じられませんでした",
  "err.workspace.rename": "{machine} のタブの名前を変えられませんでした",
  "err.cd.send": "ターミナルに cd を送れませんでした: {error}",
  "err.cd.running": "cd しません：プログラムの実行中",
  "err.url.open": "URL を開けませんでした",
  "err.url.scheme": "開けるのは http と https の URL だけです: {url}",
  "err.url.otherMachine":
    "リモートのマシンのプログラムが開けるのは、そのマシンの localhost だけです: {url}",
  "err.url.fromPage":
    "ページの中からは、リモートのマシンの localhost を開けません: {url}（開くなら、URL バーに入れてください）",
  "err.url.proxyMachine":
    "このタブは自分のマシンの通信を記録しているので、ほかのマシンの localhost は開けません: {url}（新しいタブで開いてください）",
  "err.url.openWindow": "URL を Detached Window で開けませんでした",
  "err.download.open": "{name} を開けませんでした",
  "err.download.reveal": "{name} のフォルダを表示できませんでした",
  "err.browser.cookieMismatch":
    "外のブラウザから写した Cookie の一部が、届いたとおりの属性で内蔵ブラウザに入りませんでした",
  "button.close": "Close",
  "download.done.title": "ダウンロードしました",
  "download.done.text":
    "{name}（{dir}）。{leader} i o で開く、i f でフォルダを表示",
  "download.reveal": "Show the folder",
  "download.open": "Open",
  "download.failed.title": "ダウンロードできませんでした",
  "cannot.browser.noTab.title": "ブラウザのタブを出していません",
  "cannot.browser.noTab.text":
    "リーダーの t でタブを出すか、n で新しいタブを開いてください。",
  "cannot.browser.newTab.title": "このタブにはまだページがありません",
  "cannot.browser.newTab.text":
    "新しいタブのページのままです。先にページを開いてください。",
  "cannot.browser.login.title": "外のブラウザでログインできません",
  "cannot.browser.login.notAllowed":
    "{host} は [gui.browser] passkey_sites にありません。外のブラウザでログインするには、そこにサイトを書いて kisui-terminal を起動し直してください。",
  "cannot.browser.login.noSites":
    "[gui.browser] passkey_sites にサイトがありません。外のブラウザでログインするには、そこにサイトを書いて kisui-terminal を起動し直してください。",
  "cannot.browser.login.incognito":
    "シークレットのタブでは、外のブラウザでログインできません（写した Cookie が外のブラウザに残るため）。",
  "cannot.browser.open.title": "タブを開けません",
  "cannot.browser.open.text":
    "ワークスペースがありません。タブはワークスペースの下に開きます。",
  "err.page.open": "ページを開けませんでした",
  "cannot.workspace.title": "ワークスペースを作れません",
  "cannot.tabMove.title": "タブを移せません",
  "cannot.tabMove.noTab": "このワークスペースには、移すタブがありません。",
  "cannot.tabMove.noWorkspace":
    "移す先のワークスペースがありません。Workspace switcher（リーダーの w）の n で作れます。",
  "cannot.tab.disconnected":
    "{machine} につながっていません。マシンのダイアログ（リーダーの m）で、つなぎ直してください。",
  "cannot.workspace.text":
    "つながっているマシンがありません。マシンのダイアログ（リーダーの m）で、つなぎ直してください。",
  "cannot.update.title": "新しい版はありません",
  "cannot.update.text": "更新できる新しい版は、今ありません。",
  "cannot.update.checkFailed": "新しい版を調べられませんでした: {error}",
  "cannot.download.title": "ダウンロードしたファイルはありません",
  "cannot.download.text":
    "内蔵ブラウザでダウンロードすると、右下の Notice に出ます。",
  "err.machine.connect": "{machine} につなげませんでした\n{message}",
  "err.machine.usedByOther": "{machine} は別の kisui-terminal が使っています",
  "notice.shortcuts.title": "ショートカットの設定に間違いがあります",
  "notice.shortcuts.text":
    "間違いのあるショートカットだけを使いません。ほかは効きます。",
  "notice.localMachine.title": "マシンの名前 local は予約語です",
  "notice.localMachine.text":
    "kisui pane の --machine では、local は常に手元の PC を指すので、{machines} を --machine で選べません。別の名前を付けてください。config.toml で決めたマシンは config.toml の [[gui.machines]] で、ほかのマシンはマシンのダイアログ（{leader} m）の r で変えます。",
  "notice.allowPaneTo.title":
    "allow_pane_to に、どのマシンの名前でもない項目があります",
  "notice.allowPaneTo.text":
    "この名前のマシンが無いので、何も許しません。マシンの名前（[[gui.machines]] の name、無ければ ssh の行き先）か、手元の PC を指す local を書いてください。",
  "notice.windowImage.title": "[gui.window] image の画像を使えません",
  "notice.passkeySites.title": "passkey_sites に使えない項目があります",
  "notice.passkeySites.text":
    "次の項目は公開サフィックス（.com・.github.io のように、誰でもその下にサブドメインを持てる名前）で、他人のサイトの Cookie まで写す対象になるため使いません。ほかの項目は使います。",
  "button.disconnect": "Disconnect",
  "notice.machine.keys":
    "{leader} m でマシンのダイアログを開き、このマシンを j・k で選んで、c でつなぎ直す、x で切る",
  "notice.machine.failed": "{machine} につながりません",
  "button.reconnect": "Reconnect",
  "notice.superseded.titleBy":
    "{machine} は別の kisui-terminal に移りました（{who}）",
  "notice.superseded.title": "{machine} は別の kisui-terminal に移りました",
  "notice.superseded.text":
    "{machine} の作業は、あとからつないだ別の kisui-terminal に移りました。取り合いにならないよう、自動ではつなぎ直しません。「つなぎ直す」を押すとこちらに戻し、あちらの kisui-terminal が切れます。（{keys}）",
  "status.attempt": "（{n} 回目）",
  "status.connectFailed": "つなげませんでした{attempt}",
  "status.retryNow": "{n} 秒後にもう一度",
  "status.connecting": "つないでいます…{attempt}",
  "status.connected.old": "つながっています（古い版の kisui {version} のまま）",
  "status.connected": "つながっています（kisui {version}）",
  "status.reconnecting": "再接続中{attempt}",
  "status.in": "{n} 秒後",
  "status.noKisui": "kisui がありません",
  "status.installing": "kisui を入れています…",
  "status.cannotConnect": "つながりません",
  "status.superseded": "別の kisui-terminal に移りました",
  "status.superseded.by": "別の kisui-terminal に移りました（{who}）",
  "status.switching": "新しい版に切り替えています",
  "status.label.connected": "接続中",
  "status.label.connecting": "つないでいます",
  "status.label.reconnecting": "再接続中",
  "status.label.installing": "kisui を入れています",
  "client.since": "{time} から",
  "client.join": "、",
  "status.handover.title":
    "{machine} の kisui を新しい版に切り替えられませんでした",
  "status.handover.text":
    "古い版の kisui（{version}）のまま使い続けます。ペインのシェルと画面はそのままです。",
  "health.up": "つながっています",
  "health.pending": "つないでいます",
  "health.down": "つながっていません",
  "sidebar.workspaces": "ワークスペース",
  "sidebar.rename": "Rename",
  "sidebar.newWorkspace": "New workspace",
  "sidebar.machineHealth": "{machine}：{health}",
  "sidebar.nameLabel": "ワークスペースの名前",
  "sidebar.tabNameLabel": "タブの名前",
  "sidebar.namePlaceholder": "空なら {auto}",
  "sidebar.renameBand": "{title} の名前を変える",
  "sidebar.closeBand": "{title} を閉じる",
  "sidebar.closeWorkspace": "Close workspace",
  "sidebar.switchWorkspace": "ワークスペースを切り替える（{leader} の後に w）",
  "sidebar.switchWorkspaceFrom": "{title}：ワークスペースを切り替える",
  "sidebar.noFocus": "ワークスペースを選んでいません",
  "sidebar.tabsOf": "{title} のタブ",
  "sidebar.incognito": "シークレット",
  "sidebar.detached": "Detached",
  "sidebar.detached.tip":
    "このタブは Detached Window に出しています。選ぶと、その Window が前に出ます（リーダーの d で戻す）",
  "sidebar.pageAsk": "問い",
  "sidebar.pageAsk.tip":
    "ページが答えを待っています（alert・confirm・prompt）。答えるまで、ページは止まっています",
  "sidebar.proxied": "プロキシ",
  "sidebar.proxied.tip":
    "このタブに、記録するプロキシを通しているペインがあります（リーダーの x s でやめる）",
  "sidebar.closeTabLabel": "{title} のタブを閉じる",
  "sidebar.closeTabLabelIncognito": "シークレットの {title} のタブを閉じる",
  "sidebar.closeTab": "Close tab",
  "sidebar.addTab": "Add a tab",
  "sidebar.addTabTo": "{title} にタブを足す",
  "sidebar.renameTab": "Rename tab",
  "sidebar.renameTabLabel": "{title} のタブの名前を変える",
  "err.tab.add": "{machine} にターミナルのタブを足せませんでした",
  "app.detachedUrl":
    "この Window からは、ブラウザで開けません。Tab を Main Window に戻すと開けます。",
  "pane.kept.title": "ペインを閉じませんでした",
  "pane.kept.unsaved":
    "保存していない変更があります。もう一度閉じると、どうするかをペインの中で確かめます。",
  "pane.kept.failed":
    "マシンから返事がありません。つながってから、もう一度閉じてください。",
  // ---- 確かめる問い（ConfirmInline・ConfirmCard。ui-kit/components/confirmKey.ts）----
  "confirm.no": "Cancel",
  "confirm.deny": "Do not allow",
  "confirm.close": "閉じますか？",
  "confirm.closeLabel": "{name} を閉じますか。y：閉じる、n：やめる",
  "confirm.delete": "消しますか？",
  "confirm.deleteLabel": "{name} を消しますか。y：消す、n：やめる",
  "confirm.remove": "外しますか？",
  "confirm.removeLabel": "{name} を一覧から外しますか。y：外す、n：やめる",
  "confirm.keys.close": "close",
  "confirm.keys.delete": "delete",
  "confirm.keys.remove": "remove",
  "confirm.keys.no": "keep",
  "confirm.foot.asking": "確認中",
  "closeCard.workspace": "Close the workspace?",
  "closeCard.tab": "Close the tab?",
  "closeCard.pane": "Close the pane?",
  "closeCard.running": "End the running programs?",
  "closeCard.unsaved": "Discard unsaved changes?",
  "closeCard.held": "Discard the {what}?",
  "closeCard.yes": "Close",
  "closeCard.yes.end": "End them and close",
  "closeCard.yes.discard": "Discard and close",
  "closeCard.text": "{name} の中のタブを全部閉じ、ターミナルも終わらせます。",
  "closeCard.running.unnamed":
    "このペインでプログラムが動いています。閉じると、プログラムも終わります。",
  "closeCard.running.text":
    "{name} でプログラムが動いています。閉じると、プログラムも終わります。",
  "closeCard.unsaved.text":
    "{name} のアプリに、保存していない変更があります。閉じると変更は消え、動いているプログラムも終わります。",
  "closeCard.held.text": "{name} に、{what} があります。閉じると消えます。",
  "closeLoss.running": "動いているプログラムも終わります",
  "closeLoss.unsaved": "保存していない変更が消えます",
  "closeLoss.held": "{what} が消えます",
  "transfer.kind.regular": "ファイル",
  "transfer.kind.directory": "ディレクトリ",
  "transfer.kind.symlink": "リンク",
  "transfer.label": "ファイルの転送",
  "transfer.write.title": "Receive files?",
  "transfer.write.direction":
    "向き：ターミナルのプログラム → 手元（手元に書く）",
  "transfer.write.ask":
    "ターミナルの中のプログラムが、手元の次のディレクトリにファイルを書こうとしています。ssh 先のプログラムでも同じ頼みができます。心当たりがなければ許さないでください。",
  "transfer.write.destination": "書き込み先：{path}",
  "transfer.write.note":
    "どのファイルが来るかは、許したあとに分かります。ここより外には書きません。同じ名前のファイルは上書きせず、リンクも作りません。",
  "transfer.read.title": "Send files from this machine?",
  "transfer.read.direction":
    "向き：手元 → ターミナルのプログラム（手元から読む）",
  "transfer.read.ask":
    "ターミナルの中のプログラムが、手元の次のファイルを読もうとしています。ssh 先のプログラムでも同じ頼みができます。心当たりがなければ許さないでください。",
  "transfer.read.item": "{path}（{kind}）",
  "transfer.read.itemSize": "{path}（{kind}、{size}）",
  "transfer.read.list": "送るファイルの一覧",
  "transfer.read.total": "ファイル {files} 件、合計 {size}",
  "mic.label": "Microphone",
  "mic.title": "Use the microphone?",
  "mic.ask":
    "マシン {machine} のタブ「{tab}」で動いているプログラム{program}が、このコンピュータのマイクで録音しようとしています。",
  "mic.program": "（{name}）",
  "mic.send":
    "許すと、録音している間だけマイクの音を {machine} に送ります。録っている間は、タブに MIC の印が出ます。",
  "mic.alwaysNote":
    "「Always allow on {machine}」を選ぶと、次からは {machine} では聞きません。Machine Dialog で取り消せます。",
  "mic.once": "Allow once",
  "mic.always": "Always allow on {machine}",
  "mic.err.unavailable": "この Window はマイクで録れません",
  "mic.err.declined": "ユーザーがマイクを許しませんでした",
  "mic.err.open": "マイクを開けませんでした: {reason}",
  "sidebar.mic": "MIC",
  "sidebar.mic.tip":
    "このタブのプログラムが、このコンピュータのマイクで録音しています",
  "machineDialog.keys.micForget": "forget mic",
  "machineDialog.micAlways": "マイク：いつも許可",
  "place.machines.micForget":
    "Ask again before the machine uses the microphone of this computer",
  "machine.cant.micForget.none": "{label} には、マイクをいつも許していません。",
  "transfer.allow": "Allow",
  "keys.label": "Key list",
  "keys.lead":
    "{leader} を押してから、左のキーを順に押します（Esc で出る、Backspace で一段戻る）。右のショートカットは、{leader} を通さずに 1 回で押せます。",
  "keys.col.after": "After {leader}",
  "keys.col.action": "Action",
  "keys.col.shortcut": "Shortcut",
  "keys.outside":
    "{key} は、kisui-terminal の外から、クリップボードの履歴の小さなウィンドウを出します。",
  "mascot.unusable": "{name} は使えません。{error}",
  "mascot.label": "キャラクター",
  "mascot.title": "Choose a character",
  "mascot.loading": "読んでいます",
  "mascot.none":
    "キャラクターがありません。{root} の中に、キャラクターごとのフォルダ（mascot.toml と画像）を置いてください。",
  "mascot.listLabel": "キャラクターの一覧",
  "mascot.current": "（使用中）",
  "mascot.rowUnusable": "使えません",
  "button.cancel": "Cancel",
  "button.cancelAlt": "Cancel",
  "addMachine.title": "Add a remote",
  "addMachine.target": "ssh の行き先",
  "addMachine.targetPlaceholder": "~/.ssh/config のホスト、または user@host",
  "addMachine.candidates": "~/.ssh/config の候補",
  "addMachine.name": "名前",
  "addMachine.namePlaceholder": "空なら ssh の行き先",
  "addMachine.connecting": "つないでいます",
  "addMachine.busy": "{state}……つながったら足します。",
  "addMachine.add": "Add",
  "installCard.label": "kisui を入れるか",
  "installCard.title": "Install kisui on {target}?",
  "installCard.text":
    "{target} に kisui がありません。kisui-terminal と同じ版（{version}）の kisui を GitHub Releases（{url}）から取り、{target} の {path} に入れます。",
  "installCard.verify":
    "取った実行ファイルは SHA-256 を確かめてから使い、合わなければ入れません。PATH の kisui には触りません。",
  "installCard.no": "Do not install",
  "installCard.yes": "Install",
  "history.label": "Clipboard history",
  "history.filterPlaceholder": "文字を打って絞り込む",
  "history.filter": "絞り込み",
  "history.copied": "コピーしました",
  "history.list": "履歴",
  "machineDialog.fixed": "（config.toml）",
  "machineDialog.terminalTabs": "ターミナルのタブ {n}",
  "machineDialog.label": "Machines",
  "machineDialog.list": "マシンの一覧",
  "machine.cant.rename.local":
    "{label} は名前を変えられません（「ローカル」です）",
  "machine.cant.rename.fixed":
    "{label} は名前を変えられません（config.toml の [[gui.machines]] で決めたマシンです）",
  "machine.cant.remove.local": "{label} は外せません（「ローカル」です）",
  "machine.cant.remove.fixed":
    "{label} は外せません（config.toml の [[gui.machines]] で決めたマシンです）",
  "machine.cant.disconnect.local": "{label} は切れません（「ローカル」です）",
  "machine.cant.disconnect.none": "{label} はつながっていません",
  "machine.cant.reconnect.up": "{label} はつながっています",
  "machine.cant.reconnect.pending": "{label} は今つないでいる最中です",
  "machine.cant.terminal.fixed":
    "{label} の始めるフォルダとシェルは、ここでは変えられません（config.toml の [[gui.machines]] で決めたマシンです。そこに start_dir と shell を書いてください）",
  "termSettings.title": "Terminal settings",
  "termSettings.save": "Save",
  "termSettings.lead":
    "{machine} の新しいターミナルが始まるフォルダと、そのシェルです。どちらも、そのマシンでのパスを書きます（~ は、そのマシンのホーム）。空の欄は、そのマシン自身の設定のままにします。次に開くターミナルから使います。",
  "termSettings.startDir": "始めるフォルダ",
  "termSettings.startDirPlaceholder":
    "~/work（空なら、そのマシンの start_dir。無ければホーム）",
  "termSettings.shell": "シェル",
  "termSettings.shellPlaceholder":
    "/usr/bin/fish（空なら、そのマシンのシェル。$SHELL）",
  "termSettings.err.startDir":
    "始めるフォルダは、絶対パスか、~ で始まるパスで書いてください",
  "termSettings.err.shell":
    "シェルは、そのファイルの絶対パスか、~/ で始まるパスで書いてください（引数は書けません）",
  "termSettings.err.control": "パスに制御文字は書けません",
  "termSettings.err.notDir": "{path} というフォルダは、この PC にありません",
  "termSettings.err.notExec":
    "{path} は、この PC で実行できるファイルではありません",
  "err.term.shell":
    "シェル {shell} は、そのマシンで実行できるファイルではありません。マシンのダイアログ（t）か設定ファイル（shell）で、そのマシンのシェルを直してください。",
  "machine.cant.newTab.down":
    "{label} はつながっていないので、タブを作れません（c でつなぎ直せます）",
  "machine.cant.newTab.pending":
    "{label} は今つないでいる最中なので、まだタブを作れません。つながってから Enter を押してください",
  "machine.cant.newTab.noWorkspace":
    "タブを作るワークスペースがありません。Workspace switcher（リーダーの w）の n で作れます。",
  "machineDialog.keys.newTab": "new tab",
  "machineDialog.keys.rename": "rename",
  "machineDialog.keys.remove": "remove",
  "machineDialog.keys.disconnect": "disconnect",
  "machineDialog.keys.reconnect": "reconnect",
  "machineDialog.keys.terminal": "terminal",
  "machineDialog.keys.add": "add",
  "machineDialog.foot.selected": "選んでいるマシン",
  "machineDialog.foot.list": "マシンの一覧",
  "machineDialog.foot.typing": "名前を入力中",
  "machine.local": "ローカル",
  "machine.fixedReason":
    "config.toml の [[gui.machines]] で決めたマシンです。ウィンドウは config.toml に書かないので、変えるには config.toml を直してください",
  "machine.err.empty": "ssh の行き先を入れてください",
  "machine.err.reserved": "その行き先は使えません",
  "machine.err.long": "ssh の行き先が長すぎます",
  "machine.err.start": "ssh の行き先は - や @ で始められません",
  "machine.err.space": "ssh の行き先に空白や制御文字は使えません",
  "machine.err.added": "{label} はもう足してあります",
  "machine.err.nameTaken": "名前 {name} はほかのマシンで使っています",
  "machine.err.localName":
    "名前 local は手元の PC を指す予約語です（kisui pane --machine local）。別の名前を付けてください",
  "machine.err.connecting":
    "{label} には、今つないでいる最中です（足す Dialog か kisui machine add から）。もう一度は足しませんでした",
  "machine.err.addCancelled":
    "つながる前に足すのをやめたので、足しませんでした",
  "machineCli.err.noMachine":
    "「{machine}」という名前か ssh の行き先の Machine がありません（Machine は {names}。kisui machine list に出ます）",
  "machineCli.err.setAndUnset":
    "始めるフォルダとシェルは、それぞれ、値か --unset のどちらか 1 つだけを付けてください",
  "machine.edit.exists": "{ssh} は config.local.toml にもうあります",
  "machine.edit.missing":
    "{ssh} は config.local.toml にありません（config.toml にだけあるマシンは、ウィンドウからは変えられません）",
  "machine.edit.failed": "config.local.toml に書けませんでした：{error}",
  "machine.remove.failed": "{label} を外せませんでした",
  "machine.move.failed.title":
    "ウィンドウで足したマシンを config.local.toml に移せませんでした",
  "machine.move.failed.left":
    "今回は出していません：{machines}。次に起動したときに、また移します。config.local.toml の [[gui.machines]] に自分で書いてもかまいません。",
  "machine.move.skipped.title":
    "ウィンドウで足したマシンのうち、config.local.toml に移さなかったものがあります",
  "treeMenu.copyName": "Copy the name",
  "treeMenu.copyRel": "Copy the relative path",
  "treeMenu.copyAbs": "Copy the absolute path",
  "treeMenu.newFile": "New file",
  "treeMenu.newDir": "New folder",
  "treeMenu.rename": "Rename",
  "treeMenu.delete": "Delete",
  "treeMenu.cd": "cd here in the terminal",
  "clipboardAsk.label": "クリップボードの読み取り",
  "clipboardAsk.title": "Allow reading the clipboard?",
  "clipboardAsk.text":
    "ターミナルの中のプログラムが、手元のクリップボードの中身を読もうとしています。ssh 先のプログラムでも同じ頼みができます。心当たりがなければ許さないでください。",
  "clipboardAsk.kinds": "頼まれた種類：{kinds}",
  "clipboardAsk.allow": "Allow reading",
  "clipboardAsk.history.title": "Allow reading the clipboard history?",
  "clipboardAsk.history.text":
    "この PC の Tab「{tab}」の Pane の中のコマンド（kisui clipboard history）が、クリップボードの履歴（前にコピーした文字。パスワードが入っていることもあります）を読もうとしています。頼んだ覚えがなければ許さないでください。",
  "clipboardAsk.history.range":
    "履歴に残っている文（新しいものから最大 20 件）を、それぞれ全部渡します。",
  "history.ago.now": "たった今",
  "history.ago.minutes": "{n} 分前",
  "history.ago.hours": "{n} 時間前",
  "history.empty.failed": "履歴を読めませんでした",
  "history.empty.loading": "読み込んでいます",
  "history.empty.none": "履歴はまだありません",
  "history.empty.noMatch": "当てはまるものがありません",
  "picker.label": "ワークスペースを作るマシン",
  "picker.title": "On which machine do you want to create the workspace?",
  "picker.foot.machine": "ワークスペースを作るマシン",
  "kindPicker.foot.kind": "作るワークスペースの種類",
  "tabMove.foot.to": "タブを移す先のワークスペース",
  "mascot.foot.mascot": "キャラクター",
  "db.export.foot.format": "書き出す形と先",
  "switcher.label": "ワークスペースを切り替える",
  "switcher.title": "Workspaces",
  "switcher.tabCount": "タブ {n} 個",
  "switcher.noTabs": "タブはありません",
  "switcher.empty": "ワークスペースはありません",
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
  "switcher.foot.ws": "ワークスペース",
  "switcher.foot.tab": "タブ",
  "switcher.foot.hold": "タブを移す",
  "switcher.foot.typing": "名前を入力中",
  "switcher.dropHere": "ここの一番後ろに入る →",
  "termWindow.label": "このタブのペイン",
  "termWindow.title": "Panes",
  "termWindow.empty":
    "このタブのマシンにつながっていないので、ペインを出せません。",
  "termWindow.kind.terminal": "ターミナル",
  "termWindow.kind.video": "動画",
  "termWindow.kind.app": "App（{app}）",
  "termWindow.kind.image": "画像",
  "termWindow.kind.pdf": "PDF",
  "termWindow.kind.browser": "ブラウザ",
  "termWindow.kind.db": "DB",
  "termWindow.focused": "フォーカス中",
  "termWindow.hidden": "隠している",
  "termWindow.keys.split": "split",
  "termWindow.keys.leave": "own tab",
  "termWindow.keys.what.terminal": "terminal",
  "termWindow.keys.what.browser": "browser",
  "termWindow.keys.what.incognito": "incognito",
  "termWindow.keys.what.db": "DB",
  "termWindow.keys.what.tab": "another tab",
  "termWindow.keys.swap": "swap",
  "termWindow.keys.close": "close",
  "termWindow.keys.zoom": "zoom",
  "termWindow.keys.resize": "resize",
  "termWindow.keys.detach": "detach",
  "termWindow.keys.attach": "attach",
  "termWindow.keys.splitDir": "split direction",
  "termWindow.keys.splitCancel": "cancel",
  "termWindow.foot.pane": "選んでいるペイン",
  "termWindow.foot.tab": "このタブ",
  "termWindow.foot.split": "分ける向き",
  "termWindow.foot.what": "隣に出すもの",
  "termWindow.note.split": "分ける向きを h j k l で選びます。",
  "termWindow.note.split.what":
    "{what}を隣に出します。向きを h j k l で選びます。",
  "termWindow.what.terminal": "ターミナル",
  "termWindow.what.browser": "ブラウザ",
  "termWindow.what.incognito": "シークレットのブラウザ",
  "termWindow.what.db": "DB",
  "termWindow.what.tab": "別のタブ",
  "besidePick.label": "隣に出すタブ",
  "besidePick.title": "Show which tab here?",
  "besidePick.foot": "隣に出すタブ",
  "resizeBar.title.panes": "Resize mode",
  "resizeBar.title.sidebar": "Sidebar resize",
  "resizeBar.keys.move": "move",
  "resizeBar.keys.width": "width",
  "resizeBar.keys.tabsHeight": "tabs height",
  "resizeBar.keys.next": "next border",
  "resizeBar.keys.reset": "reset",
  "resizeBar.keys.exit": "exit",
  "resizeBar.what.panes": "このタブのペインどうしの境目",
  "resizeBar.what.sidebar": "サイドバーの幅と、タブの段の境目",
  "termWindow.note.leave":
    "このペインは、違う種類のペインと並んでいないので、外に出せません。",
  "termWindow.note.resize":
    "このタブのペインは 1 つだけなので、動かせる境目がありません。",
  "termWindow.note.zoom":
    "このタブのペインは 1 つだけなので、隠すペインがありません。",
  "place.termWindow.title": "Panes dialog",
  "place.termWindow.lead":
    "リーダーの p で開きます。どの App にキーがあっても同じです。地図でペインを選んでから操作します。",
  "place.termWindow.select": "Select the neighbor pane",
  "place.termWindow.focus": "Focus the selected pane and close the dialog",
  "place.termWindow.split":
    "Split the selected pane (then t b B d m for what to open, a terminal if omitted, Tab for the machine, and h j k l for the direction)",
  "place.termWindow.leave":
    "Move the selected pane out to its own tab (when different kinds of panes are side by side)",
  "place.termWindow.swap": "Swap the selected pane with its neighbor",
  "place.termWindow.close": "Close the selected pane",
  "place.termWindow.zoom": "Show only the focused pane / restore",
  "place.termWindow.detach":
    "Move this tab to a Detached Window / back to the Main Window",
  "place.termWindow.resize": "Close the dialog and enter resize mode",
  "dbWindow.label": "この DB のタブの結果のタブ",
  "dbWindow.list": "結果のタブ",
  "dbWindow.keys.close": "close",
  "dbWindow.keys.view": "data / structure",
  "dbWindow.keys.page": "page",
  "dbWindow.keys.export": "export",
  "dbWindow.keys.cancel": "cancel SQL",
  "dbWindow.keys.tree": "schema tree",
  "dbWindow.keys.refresh": "reload",
  "dbWindow.keys.history": "history",
  "dbWindow.keys.elevate": "elevate",
  "dbWindow.keys.elevateEnd": "end elevation",
  "dbWindow.foot.selected": "選んでいるタブ",
  "dbWindow.foot.tab": "この DB のタブ",
  "dbPicker.keys.add": "add",
  "dbPicker.keys.edit": "edit",
  "dbPicker.keys.remove": "delete",
  "dbPicker.foot.selected": "選んでいる接続",
  "dbPicker.foot.list": "この PC の接続",
  "dbWindow.offline": "つながっていません",
  "dbWindow.running": "SQL を実行しています",
  "dbWindow.treeLoading": "スキーマの木を読み込んでいます…",
  "dbWindow.treeError": "スキーマの木を読めませんでした：{error}",
  "dbWindow.empty":
    "結果のタブはまだありません。SQL の入力欄で {key} を押して実行すると、結果のタブに出ます。",
  "dbWindow.shown": "出している",
  "dbWindow.preview": "仮",
  "dbWindow.state.running": "実行中",
  "dbWindow.state.cancelled": "取り消した",
  "dbWindow.state.error": "失敗",
  "dbWindow.state.errorCode": "失敗（{code}）",
  "dbWindow.state.none": "まだ結果がありません",
  "dbWindow.note.noResult": "結果のタブがありません。",
  "dbWindow.note.notRunning": "実行している SQL はありません。",
  "place.dbWindow.title": "Database tab dialog",
  "place.dbWindow.lead":
    "DB のペインにキーがあるときに、リーダーの a で開きます。結果のタブを選んでから操作するか、タブ全体に操作します。",
  "place.dbWindow.select": "Select the next or previous result tab",
  "place.dbWindow.show": "Show the selected result tab and close the dialog",
  "place.dbWindow.close":
    "Close the selected result tab (cancels its SQL if it is running)",
  "place.dbWindow.view":
    "Show the selected result tab and switch between Data and Structure",
  "place.dbWindow.page":
    "Show the selected result tab and its next / previous page",
  "place.dbWindow.cancel": "Cancel the SQL that is running",
  "place.dbWindow.export": "Export the selected result tab (CSV, TSV or JSON)",
  "place.dbWindow.tree": "Move the keys to the schema tree in the sidebar",
  "place.dbWindow.refresh": "Reload the schema tree and the table structures",
  "place.dbWindow.history": "Pick a SQL from this connection's history",
  "place.dbWindow.elevate": "Elevate a permission for a time",
  "place.dbWindow.elevateEnd": "End the elevated permissions now",
  "browserWindow.label": "このブラウザのタブ",
  "browserWindow.list": "このページへの操作",
  "browserWindow.keys.back": "back",
  "browserWindow.keys.forward": "forward",
  "browserWindow.keys.reload": "reload",
  "browserWindow.keys.stop": "stop loading",
  "browserWindow.keys.url": "edit URL",
  "browserWindow.keys.copyUrl": "copy URL",
  "browserWindow.keys.external": "external browser",
  "browserWindow.keys.login": "login",
  "browserWindow.keys.find": "find",
  "browserWindow.keys.zoomIn": "larger",
  "browserWindow.keys.zoomOut": "smaller",
  "browserWindow.keys.zoomReset": "original size",
  "browserWindow.keys.bookmark": "bookmark",
  "browserWindow.keys.bookmarks": "bookmarks",
  "browserWindow.keys.devtools": "DevTools",
  "browserWindow.foot.nav": "移動",
  "browserWindow.foot.page": "このページ",
  "browserWindow.newTabTitle": "新しいタブ",
  "browserWindow.incognito": "シークレット",
  "browserWindow.loading": "読み込み中 {percent}%",
  "browserWindow.loadFailed": "読み込めませんでした",
  "browserWindow.proxy": "通信を記録中",
  "browserWindow.zoom": "表示 {percent}%",
  "browserWindow.why.noPage": "まだページがありません",
  "browserWindow.why.noBack": "戻る先がありません",
  "browserWindow.why.noForward": "進む先がありません",
  "browserWindow.why.notZoomed": "元の大きさです",
  "browserWindow.why.notLoading": "読み込み中ではありません",
  "place.browserWindow.title": "Browser tab dialog",
  "place.browserWindow.lead":
    "ブラウザのペインにキーがあるときに、リーダーの a で開きます。ページの状態を見て、操作を選んで Enter を押すか、その字を押します。",
  "place.browserWindow.select":
    "Select the next or previous action (skips the ones that cannot be done now)",
  "place.browserWindow.run": "Do the selected action",
  "tabMove.label": "タブを移すワークスペース",
  "tabMove.title": "Move “{title}” to which workspace?",
  "kindPicker.label": "ワークスペースの種類",
  "kindPicker.title": "What do you want to create the workspace with?",
  "kindPicker.terminal": "Terminal",
  "kindPicker.browser": "Browser",
  "deleteDialog.title": "Delete {path}?",
  "deleteDialog.yes": "Delete",
  "newTab.name": "新しいタブ",
  "newTab.title": "New tab",
  "newTab.incognito": "New private tab",
  "newTab.incognito.note":
    "このタブで開いたページは、ログインもデータもディスクに残りません。",
  "newTab.search": "検索語か URL を入力",
  "newTab.hint":
    "Enter で開く（URL か、Google の検索。フォルダは開け閉め）· ↓ ↑（Ctrl+J/K）でブックマークを選ぶ · 打つとブックマークを絞り込む",
  "newTab.bookmarks": "ブックマーク",
  "newTab.empty.none":
    "ブックマークはまだありません。見ているページを {leader} a b で足せます。",
  "urlBar.label": "アドレスバー",
  "urlBar.loading": "読み込み中",
  "urlBar.placeholder": "検索語か URL を入力",
  "urlBar.invalid":
    "開けるのは http と https の URL だけです（ユーザー名やパスワードを含むものは開けません）",
  "rename.name": "名前",
  "rename.placeholder": "空なら {fallback}",
  "err.session.notConnected": "{machine} につながっていません",
  "err.session.badReply":
    "{machine} の kisui serve の答えが、この Window の分かる形ではありませんでした",
  "err.session.tooOld":
    "{machine} の kisui serve が古く、この操作に対応していません。そのマシンの kisui-terminal を新しくしてください",
  "paneRelay.err.noMachine":
    "「{machine}」という名前のマシンがありません（マシン: {machines}）",
  "paneRelay.err.timeout":
    "{machine} が時間内に答えませんでした（頼みは、そのマシンで行われるかもしれません）",
  "paneRelay.err.localNotGranted":
    "{from} のペインは、今は手元の PC（local）に届けません。許せるのはウィンドウの前の人だけで、時間を決めて許します。マシンのダイアログで {from} を選び、p を押します。ユーザーに頼んでください。",
  "paneRelay.err.refused": "ウィンドウの前の人が許しませんでした。",
  "paneGrant.err.format": "時間は 30m・1h・1h30m のように書いてください。",
  "paneGrant.err.max": "8 時間（8h）までです。",
  "paneGrant.title": "Allow panes on this computer",
  "paneGrant.lead":
    "下の時間の間、{machine} のペインの中のコマンド（kisui pane … --machine local）が、手元の PC のペインを操作できます。手元の PC にペインを作る頼みは、そのたびに聞きます。時間が来ると自分で終わり、マシンのダイアログの P で途中で終えられます。覚えているのは、このウィンドウを開いている間だけです。",
  "paneGrant.time": "時間（30m・1h・1h30m。8h まで）",
  "paneGrant.allow": "Allow",
  "paneGrant.end": "End now",
  "machineDialog.granted": "手元の PC のペインの操作を許可中：残り {time}",
  "machineDialog.keys.grant": "allow panes here",
  "machineDialog.keys.grantEnd": "end allowing",
  "place.machines.grant":
    "Allow the panes of the machine to work on panes of this computer, for a time",
  "place.machines.grantEnd": "End that before the time",
  "machine.cant.grant.local":
    "{label} は手元の PC です。許す相手には、リモートのマシンを選んでください。",
  "machine.cant.grantEnd.none":
    "{label} には、今は手元の PC のペインの操作を許していません。",
  "paneApproval.label": "別のマシンからの頼み",
  "paneApproval.title.open": "Open a pane on this computer?",
  "paneApproval.title.op": "Let this through to a pane of this computer?",
  "paneApproval.lead.open":
    "{machine} のペインの中のコマンドが、手元の PC にターミナルのタブを開こうとしています。そこで動くコマンドと、あとから送られる字は、手元の PC で、あなたとして動きます。",
  "paneApproval.lead.op":
    "{machine} のペインの中のコマンドが、手元の PC のペイン {pane} に、次のことをしようとしています。",
  "paneApproval.field.workspace": "ワークスペース",
  "paneApproval.field.workspaceNew": "ワークスペース（新しく作る）",
  "paneApproval.field.name": "ペインの名前",
  "paneApproval.field.cwd": "フォルダ",
  "paneApproval.field.command": "コマンド",
  "paneApproval.shell": "（シェル）",
  "paneApproval.startDir": "（手元の PC の始めのフォルダ）",
  "paneApproval.op.send": "次の字を打って Enter を押す",
  "paneApproval.op.keys": "次のキーを押す",
  "paneApproval.op.read": "画面に出ている字を読む",
  "paneApproval.op.close": "閉じる（中で動いているものは終わります）",
  "paneApproval.note":
    "コマンド・名前・字は、そのマシンが決めたものです。上のマシンの名前は、このウィンドウが知っている名前です。",
  "paneApproval.allow": "Allow",
  "paneApproval.allowQuiet": "Allow, do not ask for this pane",
  "paneApproval.allowAsk": "Allow, ask each time",
  "notice.paneGrant.title":
    "{machine} に、手元の PC のペインの操作を {until} まで許しています",
  "notice.paneGrant.text":
    "手元の PC にペインを作る頼みは、そのたびに聞きます。その時刻になると自分で終わります。",
  "notice.allowPaneToLocal.title": "allow_pane_to の local は効きません",
  "notice.allowPaneToLocal.text":
    "手元の PC のペインの操作は、設定ファイルでは許せません。代わりに、時間を決めて許します。マシンのダイアログ（{leader} m）でマシンを選び、p を押します。",
  "paneRelay.err.notAllowed":
    '{from} のペインは、--machine でマシン「{machine}」に届けません。許すには、ウィンドウの動く PC の設定ファイルで、{from} の [[gui.machines]] に allow_pane_to = ["{machine}"] と書き、kisui-terminal を起動し直してください。',
  "windowRun.err.unknown":
    "この版の Window は {command} を行えません。kisui-terminal を更新してください。",
  "windowRun.err.arg": "頼みに、使える引数 {name} がありません。",
  "windowRun.err.localOnly":
    "{command} は、Window の動く PC の Pane からだけ頼めます。リモートの Machine の Pane からは頼めません。",
  "globalCli.err.noNotified":
    "まだ通知を出した Pane がありません（または、その Pane はもうありません）",
  "globalCli.err.otherDownload":
    "最後にダウンロードしたファイルは「{last}」で、「{name}」ではないので、開きませんでした。名前を確かめて、もう一度指してください。",
  "clipboardCli.err.denied":
    "kisui-terminal で許されなかったので、クリップボードの履歴を読みませんでした",
  "proxyCli.err.kind":
    "Tab「{tab}」は Database tab です。プロキシに通せるのは Terminal tab と Browser tab だけです。",
  "proxyCli.err.held":
    "Tab「{tab}」に、止めている要求が {count} 件あります。パネルを閉じる・止めるのをやめると、そのまま行き先に送られるので、断りました。プロキシのパネルで流すか捨てるよう、ユーザーに頼んでください。",
  "proxyCli.err.busy":
    "その Tab は今、プロキシに通し始めているところです。少し待ってから、もう一度試してください。",
  "tabCli.err.noTab":
    "「{tab}」という id か名前の Tab がありません（Tab は kisui tab list に出ます）",
  "tabCli.err.noTabReach":
    "{from} の Pane から届く Tab の中に、「{tab}」という id か名前の Tab がありません（届く Tab は kisui tab list に出ます）。届くのは、{from} の Tab と、{from} の [[gui.machines]] の allow_pane_to に書いた Machine の Tab です。Window の動く PC の Tab（その Terminal tab と、Browser tab・Database tab の全部）には、Window の前の人が許している間だけ届きます。Machine の Dialog で {from} を選び、p を押します。",
  "tabCli.err.ambiguous":
    "「{tab}」という名前か id の Tab が {count} つあります。id で指してください（{ids}。kisui tab list に出ます）",
  "tabCli.err.noWorkspace":
    "「{name}」という名前か id の Workspace がありません",
  "tabCli.err.unsaved":
    "Tab「{tab}」のアプリに、保存していない変更があるので、閉じませんでした。kisui tab close --force で、変更を捨てて閉じます。",
  "tabCli.err.held":
    "Tab「{tab}」に、{what} があるので、閉じませんでした。kisui tab close --force で、それを捨てて閉じます。",
  "tabCli.err.running":
    "Tab「{tab}」でプログラムが動いているので、閉じませんでした。kisui tab close --force で、プログラムを終わらせて閉じます。",
  "tabCli.err.askEach":
    "この PC に、操作のたびに人に聞くと決めた Pane があるので、リモートの Machine からは、この PC の Terminal tab を閉じられません。Window で閉じるよう、ユーザーに頼んでください。",
  "tabCli.err.focus":
    "{from} の Pane が Tab を表示する・別の Workspace へ移すのは、Window のキーが今 {from} の Terminal tab に向いているときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーの行き先が変わってしまいます。Tab を表示するよう、ユーザーに頼んでください。",
  "tabCli.err.sameWorkspace":
    "Tab「{tab}」は、もう Workspace「{workspace}」にあります",
  "dbCli.err.notDb":
    'タブ "{tab}" は Database tab ではありません（kisui tab list で各タブの種類が分かります）',
  "dbCli.err.reach":
    "{from} の Pane が Database tab を開けるのは、Window の前の人が {from} を許している間だけです（Machine の Dialog で {from} を選び p を押す）。ユーザーに開いてもらってください。",
  "dbCli.err.askEach":
    "この PC の Pane に「操作のたびに聞く」が設定されているので、リモートの Machine は、この PC の Database tab の結果と履歴を読めません。ユーザーに Window で行ってもらってください。",
  "dbCli.err.agentNone":
    "この接続でのコーディングエージェントの権限は SQL の実行を許していない（kisui db connections の RUN が none）ので、このタブの結果と履歴は渡しません。結果と履歴は、人が人の権限で実行したものです。",
  "dbCli.err.agentUser":
    "この接続では、コーディングエージェントは別の DB のユーザー（agent-user）でログインするので、このタブの結果と履歴は渡しません。人は接続の user で実行したので、エージェントのユーザーが読めない行を読んでいることがあります。",
  "dbCli.err.noOwnWorkspace":
    "この Pane の Workspace が見つかりません。--workspace で Workspace を指してください。",
  "dbCli.err.running":
    "この Database tab は文を実行している間です。終わってからもう一度実行してください。",
  "dbCli.err.noResult":
    "この Database tab には、閉じる結果のタブがありません。",
  "browserCli.err.disabled":
    "内蔵ブラウザが無効なので、Browser tab はありません。使うには、Window が動いている PC の設定ファイルの [gui.browser] に enabled = true を書き、kisui-terminal を起動し直します（人に頼みます）。",
  "browserCli.err.reach":
    "{from} の Pane が、Window が動いている PC の Browser tab を使えるのは、Window の前の人が {from} を許している間だけです（Machine の Dialog で {from} を選び、p を押す）。人に頼んでください。",
  "browserCli.err.askEach":
    "この PC に、操作のたびに人に聞くと決めた Pane があるので、リモートの Machine は、この PC のブラウザで URL を開く・外のブラウザ・DevTools・ログインを開くことも、ページの URL・ページ内検索・ブックマークを受け取ることもできません。Window で人に頼んでください。",
  "browserCli.err.notBrowser":
    "Tab「{tab}」は Browser tab ではありません（kisui tab list に Tab の種類が出ます）",
  "browserCli.err.noView":
    "Tab「{tab}」には、まだページがありません。起動してから Window がその Tab を表示していない（ページは、Tab を初めて表示するときに作られる）か、まだ開いている途中です。人に Tab を表示してもらい（kisui tab show）、もう一度試してください。",
  "browserCli.err.noWorkspace":
    "この Pane の Workspace が Window に無いので、Browser tab を足せません。",
  "browserCli.err.url":
    "開けるのは、ホストのある http か https の URL だけです（ユーザー名とパスワードは含めない。4096 バイトまで）：「{url}」",
  "wsCli.err.noWorkspace":
    "「{name}」という id か名前の Workspace がありません（Workspace は kisui workspace list に出ます）",
  "wsCli.err.noWorkspaceReach":
    "{from} の Pane から届く Workspace の中に、「{name}」という id か名前の Workspace がありません（届く Workspace は kisui workspace list に出ます）。Workspace に届くのは、{from} の Pane から届く Tab を 1 つでも持つときと、Tab が 1 つも無いときです。届くのは、{from} の Tab と、{from} の [[gui.machines]] の allow_pane_to に書いた Machine の Tab です。Window の動く PC の Tab（その Terminal tab と、Browser tab・Database tab の全部）には、Window の前の人が許している間だけ届きます。Machine の Dialog で {from} を選び、p を押します。",
  "wsCli.err.ambiguous":
    "「{name}」という名前か id の Workspace が {count} つあります。id で指してください（{ids}。kisui workspace list に出ます）",
  "wsCli.err.closeReach":
    "Workspace「{name}」には、{from} の Pane から届かない Tab があるので、閉じませんでした。Workspace を閉じると、中の Tab が全部閉じます。Window で閉じるよう、ユーザーに頼んでください。",
  "wsCli.err.unsaved":
    "Workspace「{name}」のアプリに、保存していない変更があるので、閉じませんでした。kisui workspace close --force で、変更を捨てて、Workspace と中の Tab を閉じます。",
  "wsCli.err.held":
    "Workspace「{name}」の Tab に、{what} があるので、閉じませんでした。kisui workspace close --force で、それを捨てて、Workspace と中の Tab を閉じます。",
  "wsCli.err.running":
    "Workspace「{name}」の Terminal tab でプログラムが動いているので、閉じませんでした。kisui workspace close --force で、プログラムを終わらせて、Workspace と中の Tab を閉じます。",
  "wsCli.err.closeFocus":
    "{from} の Pane が、Window が今いる Workspace を閉じるのは、Window のキーが今 {from} の Terminal tab に向いているときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーが隣の Workspace へ移り、{from} の Tab に向いてしまうことがあります。Workspace を閉じるよう、ユーザーに頼んでください。",
  "wsCli.err.focus":
    "{from} の Pane が Workspace を表示するのは、Window のキーが今 {from} の Terminal tab に向いていて、その Workspace が {from} の Terminal tab を表示しているときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーの行き先が変わってしまいます。Workspace を表示するよう、ユーザーに頼んでください。",
  "contextCli.err.noWorkspace":
    "この Pane の Terminal tab が、Window のどの Workspace にも入っていないので、読める Workspace context がありません。",
  "contextCli.err.noWorkspaceGlobal":
    "この Pane の Terminal tab は、Window のどのワークスペースにも入っていないので、Global context を使えません。",
  "contextCli.err.read": "{context} を読めませんでした：{error}",
  "contextCli.err.noWorkspaceAdd":
    "この Pane の Terminal tab は、Window のどのワークスペースにも入っていないので、足す先の Workspace context がありません。",
  "contextCli.err.machine":
    "この Pane の Machine の名前を出せないので、フォルダを足しませんでした。",
  "contextCli.err.busy":
    "この Machine から足す頼みを、もう人に聞いているところなので、足しませんでした。聞いている分に答えが出てから、もう一度頼んでください。",
  "contextCli.err.denied":
    "kisui-terminal で許されなかったので、{context} に何も足しませんでした",
  "contextAsk.label": "Workspace context に足す",
  "contextAsk.title": "Add to the Workspace context?",
  "contextAsk.lead":
    "{machine} の Terminal tab「{tab}」の Pane の中のコマンド（kisui workspace context add）が、ワークスペース「{workspace}」の Workspace context に、下のものを足そうとしています。足したものは、あとでコーディングエージェントが作業の資料として読むことがあります。頼んだ覚えがなければ許さないでください。",
  "contextAsk.global.label": "Global context に足す",
  "contextAsk.global.title": "Add to the Global context?",
  "contextAsk.global.lead":
    "{machine} の Terminal tab「{tab}」の Pane の中のコマンド（kisui global-context add）が、Global context に、下のものを足そうとしています。足したものは、すべてのワークスペースのコーディングエージェントが、作業の資料として読むことがあります。頼んだ覚えがなければ許さないでください。",
  "contextAsk.field.machine": "頼んだ Machine",
  "contextAsk.field.tab": "頼んだ Terminal tab",
  "contextAsk.field.workspace": "ワークスペース",
  "contextAsk.field.title": "題",
  "contextAsk.field.url": "URL",
  "contextAsk.field.pathMachine": "フォルダのある Machine",
  "contextAsk.field.path": "フォルダ",
  "contextAsk.noTitle": "（無し）",
  "contextAsk.unshown": "（許す字でない字か、続く空白を含むので出せません）",
  "contextAsk.waiting": "このあとに、ほかの頼みが {count} 件待っています。",
  "contextAsk.allow": "Add",
  "paneCli.err.noPane":
    "「{pane}」という id か名前の Pane が、この Pane の届く Pane の中にありません（kisui pane list に出ます）",
  "paneCli.err.ambiguous":
    "「{pane}」という名前か id の Pane が {count} つあります。id（{ids}。kisui pane list に出ます）で指してください",
  "paneCli.err.focus":
    "{from} の Pane が、キーを Pane へ向けるのは、Window のキーが今 {from} の Terminal tab に向いていて、その Pane が {from} の Terminal tab にあるときか、Window の前の人が {from} に許している間（Machine の Dialog で {from} を選び、p を押す）だけです。そうでないと、人が打っているキーの行き先が変わってしまいます。その Pane へ移るよう、ユーザーに頼んでください。",
  "paneCli.err.zoomed":
    "Pane「{pane}」の Tab はフォーカスしている Pane だけを表示しているので、何もしませんでした。kisui pane zoom で、全部の Pane を表示に戻します。",
  "paneCli.err.noZoom":
    "Pane「{pane}」の Tab の Pane は 1 つだけなので、隠す Pane がありません",
  "paneOpen.err.noWorkspace":
    "「{name}」という名前か id のワークスペースがありません（--new を付けると、その名前で作ります）",
  "paneOpen.err.ambiguous":
    "「{name}」という名前のワークスペースが {count} つあります。id（kisui pane list に出ます）で指すか、どれかの名前を変えてください",
  "paneOpen.err.hidden":
    "サイドバーに出ていないワークスペース（ブラウザのタブだけを持ち、内蔵ブラウザを使わない設定で隠れているもの）が「{name}」という名前です。別の名前にしてください",
  "paneOpen.err.exists":
    "「{name}」という名前のワークスペースがもうあります（そこにタブを足すなら --new を外します）",
  "err.session.noKisui": "kisui が {machine} にありません（入れませんでした）",
  "file.pdfUnsupported": "この環境の WebView は PDF を表示できません（{path}）",
  "file.imageUnsupported": "この画像は表示できません（形式に対応していません）",
  "file.kind.video": "動画",
  "file.kind.image": "画像",
  "file.kind.pdf": "PDF",
  "file.kind.text": "文字",
  "file.kind.other": "ファイル",
  "file.closePane": "{what}のペインを閉じる",
  "file.loading": "{what}を取っています… {percent}%",
  "file.tooLarge": "{what}が大きすぎて開けません（{size}。上限は {max}）",
  "file.fetchFailed": "{what}を取れませんでした：{reason}",
  "file.wrongType":
    "{what}を開けません：このペインが扱う形式のファイルではありません（{path}）",
  "app.failed": "{app} が途中で終わりました。",
  "editor.label": "エディタ",
  "editor.popup": "エディタのポップアップ",
  "editor.version":
    "このマシンのエディタの版が、このアプリと違います。マシンの kisui を更新してから、このペインを閉じて開き直してください。",
  "editor.reconnecting": "再接続中…",
  "button.restartApp": "Restart",
  "video.closePane": "動画のペインを閉じる",
  "video.unsupported": "この動画は再生できません（形式に対応していません）",
  "video.loading": "動画を取っています… {percent}%",
  "update.label": "新しい版",
  "update.title": "新しい版 {version} があります",
  "update.text":
    "今は {current} です。更新すると、入れ替えて起動し直します（{leader} i u でも更新できます）。",
  "update.later": "Later",
  "update.busy": "更新しています…",
  "update.install": "Update and restart",
  "askpass.label": "ssh question",
  "askpass.machine": "接続の行き先",
  "askpass.prompt": "ssh が出した文（つなぎ先のサーバーが決められます）",
  "askpass.reveal": "表示する（host key の確認は yes / no と打つ）",
  "askpass.cancel": "Cancel",
  "browser.opening": "{url} を開いています…",
  "browser.failed":
    "{url} を開けませんでした。リーダーの a u で URL を書き換えられます",
  "browser.hidden":
    "ダイアログ・Notice・案内を出している間は、ページを隠しています",
  "browser.tooLow":
    "ペインが低すぎて、ページを出せません。ペインを高くすると出ます",
  "browser.detached": "このページは Detached Window に出しています",
  "pageAsk.asks": "{from} からの問い",
  "pageAsk.says": "{from} からの知らせ",
  "pageAsk.unknown": "このページ",
  "pageAsk.input": "ページへの答え",
  "pageAsk.ok": "OK",
  "pageAsk.block": "Stop questions",
  "browser.loadFailed.title": "このページを開けませんでした",
  "browser.loadFailed.retry": "Try again",
  "browser.loadFailed.certNote":
    "kisui-terminal は、証明書を信頼できないページは開きません。エラーを無視して開く方法もありません。",
  "browser.loadFailed.cert-untrusted":
    "サイトの証明書を信頼できません（自己署名・知らない発行元・別の名前に出した証明書など）。",
  "browser.loadFailed.cert-expired": "サイトの証明書の期限が切れています。",
  "browser.loadFailed.cert-not-yet-valid":
    "サイトの証明書は、まだ有効になっていません。このコンピューターの時計を確かめてください。",
  "browser.loadFailed.cert-name":
    "サイトの証明書は、開こうとした名前とは別の名前に出されています。",
  "browser.loadFailed.cert-other":
    "サイトとの安全な接続を作れませんでした（証明書の問題）。",
  "browser.loadFailed.host-not-found": "サーバーの名前が見つかりません。",
  "browser.loadFailed.refused": "サーバーが接続を断りました。",
  "browser.loadFailed.timed-out": "サーバーが時間内に答えませんでした。",
  "browser.loadFailed.offline":
    "このコンピューターはネットワークにつながっていません。",
  "browser.loadFailed.lost": "読み込みの途中で接続が切れました。",
  "browser.loadFailed.other": "ページを読み込めませんでした。",
  "mascot.err.noneTitle": "キャラクターを選んでいません",
  "mascot.err.noneText":
    "リーダーの c → s で、使うキャラクターを選んでください。",
  "mascot.err.reload": "キャラクターを読み直せません",
  "mascot.err.choose": "キャラクターを選べません",
  "mascot.err.image": "画像を読み込めませんでした",
  "clipboardAsk.text.kind": "テキスト",
  "clipboardAsk.image.kind": "画像",
  "clipboardAsk.other.kind": "ほかの種類",
  "clipboardAsk.join": "、",
  "clipboardAsk.none": "（指定なし）",
  "rename.err.tooLongMax": "名前が長すぎます（{max} 文字まで）",
  "rename.err.tooLong": "名前が長すぎます",
  "rename.err.control": "名前に改行などの制御文字は使えません",
  "rename.err.likeWorkspaceId":
    "「{name}」はワークスペースの id の形（g と英数字 10 字）なので、ワークスペースの名前には使えません",
  "terminal.label": "ターミナル",
  "terminal.others": "ほかに {n} つを隠している（{key} で戻す）",
  "terminal.offline": "{machine} につながっていません",
  "terminal.detached": "このタブは Detached Window に出しています",
  "terminal.detachedResize":
    "リサイズモード：h j k l で境目を動かし、Tab で境目を選び、= で戻し、Esc で出ます",
  "terminal.detachedPane":
    "このペインは Detached Window に出せません。見るには、タブを Main Window に戻してください。",
  "leader.label": "Leader",
  "leader.foot.esc": "Esc で出る",
  "leader.foot.escBack": "Esc で出る ・ Backspace で一段戻る",
  "configError.title": "設定ファイルに間違いがあります",
  "configError.hint": "直してから、kisui-terminal を起動し直してください。",
  "sidebar.noFolder": "（フォルダ未定）",
  "sidebar.noGit": "git なし",
  "terminal.commandExited":
    "[コマンドかシェルが終わりました。Enter でシェルを開きます]",
  "terminal.drop.failed": "ファイルをターミナルに渡せませんでした",
  "terminal.drop.folder": "フォルダは渡せません。ファイルを落としてください。",
  "terminal.drop.tooLarge": "{name} は大きすぎます（1 つ {max} MB まで）",
  "terminal.drop.oldServe":
    "このマシンの kisui serve は、ファイルを受け取れない古い版です。kisui-terminal と同じ版に入れ替わってから渡せます。",
  "toast.copied": "コピーしました",
  "toast.workspaceContext.added": "Workspace context に足しました: {what}",
  "toast.workspaceContext.had": "Workspace context に、もうあります: {what}",
  "toast.bookmarked": "ブックマークに足しました",
  "toast.browser.login":
    "外のブラウザで開きました。ログインしたら、kisui-terminal の拡張機能のボタンを押してください",
  "toast.bookmarks.firefoxKept":
    "Firefox のブックマークはここでは消せません（Firefox で消してください）",
  "bookmarks.title": "Bookmarks",
  "bookmarks.filter": "ブックマークを絞り込む",
  "bookmarks.filterPlaceholder": "題か URL で絞り込む",
  "bookmarks.list": "ブックマーク",
  "bookmarks.firefox": "Firefox",
  "bookmarks.root.toolbar": "ブックマークツールバー",
  "bookmarks.root.menu": "ブックマークメニュー",
  "bookmarks.root.unfiled": "他のブックマーク",
  "bookmarks.root.mobile": "モバイルのブックマーク",
  "bookmarks.empty.loading": "読み込んでいます…",
  "bookmarks.empty.failed": "ブックマークを読めませんでした",
  "bookmarks.empty.none":
    "ブックマークはまだありません。見ているページを {leader} a b で足せます。",
  "bookmarks.empty.noMatch": "当てはまるものがありません",
  "err.bookmarks.read": "kisui-terminal のブックマークを読めませんでした",
  "err.bookmarks.firefox":
    "Firefox のブックマークを読めませんでした: {reason}（{path}）",
  "err.bookmarks.firefoxPermission":
    "Firefox のブックマークを読めませんでした: {reason}（{path}）。「システム設定」→「プライバシーとセキュリティ」→「フルディスクアクセス」に kisui-terminal を足してください。",
  "err.bookmarks.save": "ブックマークを保存できませんでした",
  // Workspace context（#607）
  "leader.workspaceContext": "Workspace context",
  "leader.workspaceContext.addCurrent":
    "Add this page or pane folder to Workspace context",
  "cannot.workspaceContext.add.title": "Workspace context に足せません",
  "cannot.workspaceContext.add.nothing":
    "足すものがありません。ブラウザのタブ（その URL を足します）か、ターミナルのタブ（キーを向けているペインのフォルダを足します）を出してから、もう一度行ってください。",
  "cannot.workspaceContext.title": "Workspace context を開けません",
  "cannot.workspaceContext.noWorkspace":
    "ワークスペースがありません。Workspace context は、ワークスペースごとに持ちます。",
  "place.workspaceContext.title": "Workspace context",
  "place.workspaceContext.lead":
    "リーダーの r と g で開く一覧（今のワークスペースと Global context に登録した URL・フォルダ・メモ）の中だけで効くキーです。r はワークスペース、g は Global context の行から始まり、足すキーは、選んでいる行の側に足します。",
  "place.workspaceContext.open":
    "Open: a URL in a new browser tab of this workspace (the OS browser when the built-in browser is off), a folder in a new terminal tab on its machine, a memo in its preview",
  "place.workspaceContext.pane":
    "Open the folder in a new pane of the current terminal tab (only a folder on the machine of that tab)",
  "place.workspaceContext.external": "Open the URL in the OS browser",
  "place.workspaceContext.window":
    "Open the URL in a new browser tab and show it in a Detached Window (only while the built-in browser is on)",
  "place.workspaceContext.edit":
    "Edit: a URL or a folder in the entry fields (the URL or path, the title, the machine); for a memo, its title, then the memo with $EDITOR in a new terminal tab on this computer",
  "place.workspaceContext.copy": "Copy the URL or the path",
  "place.workspaceContext.add": "Add a URL or a folder",
  "place.workspaceContext.addMemo":
    "Add a memo (Markdown) and start editing it",
  "place.workspaceContext.remove": "Delete the selected item",
  "workspaceContext.title": "Workspace context",
  "workspaceContext.lead":
    "ワークスペース {name} で使う URL・フォルダ・メモです。どのマシンのエージェントも読めるので、秘密（パスワード・トークン・署名付きの URL）は書かないでください。",
  "workspaceContext.name.workspace": "Workspace context",
  "workspaceContext.name.global": "Global context",
  "workspaceContext.section.workspace": "このワークスペース（{name}）",
  "workspaceContext.section.global":
    "Global context（どのワークスペースからも読める）",
  "workspaceContext.list": "Workspace context の項目",
  "workspaceContext.kind.url": "URL",
  "workspaceContext.kind.path": "フォルダ",
  "workspaceContext.kind.memo": "メモ",
  "workspaceContext.memo.untitled": "題の無いメモ",
  "workspaceContext.memo.hint":
    'Markdown として描かずに、そのまま出しています。コマンドでプレビューするには、config.toml に書いてください。例：[gui.context] preview = "glow {file}"',
  "workspaceContext.memo.truncated": "初めの {max} 字だけを出しています。",
  "workspaceContext.memo.text": "メモの中身",
  "workspaceContext.memo.lead":
    "メモの題を入れてください。Enter で登録し、この PC の新しいターミナルのタブで $EDITOR が開きます。Esc でやめます。",
  "workspaceContext.machineGone": "{machine}（マシンの一覧にありません）",
  "workspaceContext.empty.none": "まだ何も登録していません",
  "workspaceContext.empty.loading": "読み込んでいます…",
  "workspaceContext.empty.failed": "Workspace context を読めませんでした",
  "workspaceContext.confirmRemoveGlobal":
    "すべてのワークスペースから消えます。",
  "workspaceContext.confirmRemoveMemo": "書いた中身のファイルも消えます。",
  "workspaceContext.keys.open": "open",
  "workspaceContext.keys.pane": "open in pane",
  "workspaceContext.keys.external": "open in OS browser",
  "workspaceContext.keys.window": "open in Detached Window",
  "workspaceContext.keys.edit": "edit",
  "workspaceContext.keys.copy": "copy",
  "workspaceContext.keys.remove": "delete",
  "workspaceContext.keys.add": "add",
  "workspaceContext.keys.addMemo": "add memo",
  "workspaceContext.foot.selected": "選んでいる項目",
  "workspaceContext.foot.workspace": "このワークスペース",
  "workspaceContext.foot.global": "Global context",
  "workspaceContext.foot.addingGlobal": "Global context に足す項目を入力中",
  "workspaceContext.foot.addingGlobalMemo": "Global context に足すメモを入力中",
  "workspaceContext.foot.adding": "項目を入力中",
  "workspaceContext.foot.addingMemo": "メモを入力中",
  "workspaceContext.foot.editing": "項目を直す入力中",
  "workspaceContext.foot.editingMemo": "メモを直す入力中",
  "workspaceContext.foot.viewing": "メモの中身",
  "workspaceContext.add.lead":
    "URL（http:// か https://）か、フォルダのパス（絶対パスか、~/ で始まるパス）を入れてください。Enter で登録し、Esc でやめます。",
  "workspaceContext.add.entry": "URL かパス",
  "workspaceContext.add.entryPlaceholder":
    "https://example.com/docs  または  ~/work/another-repo",
  "workspaceContext.add.title": "題（省けます）",
  "workspaceContext.add.titlePlaceholder": "一覧に出す名前",
  "workspaceContext.add.machine": "フォルダのあるマシン",
  "workspaceContext.edit.lead":
    "URL かパス・題・マシンを直してください。Enter で一覧の同じ場所に覚え、Esc でやめます。",
  "workspaceContext.editMemo.lead":
    "要ればメモの題を直してください（空にすると題を外します）。Enter で覚えて、この PC の新しいターミナルのタブで $EDITOR でメモを開きます。Esc でやめます。",
  "workspaceContext.err.goneItem": "その項目は、もう一覧にありません",
  "workspaceContext.err.dup": "同じものが、もう一覧にあります",
  "workspaceContext.err.memoBusy":
    "ほかのメモを開いているところです。少し待ってから、もう一度 Enter を押してください。",
  "workspaceContext.err.memoKind":
    "メモは、同じメモ（題を替えたもの）にだけ置き換えられます",
  "workspaceContext.err.empty": "URL かパスを入れてください",
  "workspaceContext.err.chars":
    "URL・パス・題に書けるのは、描かれる文字・数字・句読点・記号と、ふつうの空白だけです（制御文字・見えない字・文字の向きを変える字・ほかの種類の空白は書けません）",
  "workspaceContext.err.spaces":
    "パスと題に、続く空白は書けません。パスの末尾の空白も書けません",
  "workspaceContext.err.form": "この項目は登録できません",
  "workspaceContext.err.fix": "項目を確かめられませんでした：{error}",
  "workspaceContext.err.fixAnswer":
    "項目を確かめられませんでした：Window の殻の答えを読めませんでした",
  "workspaceContext.tidied.title": "Workspace context を片付けました",
  "workspaceContext.tidied.done":
    "覚えていた項目に、Workspace context の決まりに合わないものがありました。{dropped} 件を外し、{untitled} 件は題だけを外しました。元の値は {file} に残してあります",
  "workspaceContext.tidied.pending":
    "覚えている項目に、Workspace context の決まりに合わないものがあります（外すもの {dropped} 件、題を外すもの {untitled} 件）。元の値を控えのファイルに書けなかったので、覚えたファイルはそのままです。書けるようになるまで、Workspace context は変えられません",
  "workspaceContext.err.long": "URL かパスが長すぎます",
  "workspaceContext.err.url":
    "http:// か https:// で始まる URL か、/ か ~/ で始まるパスを入れてください",
  "workspaceContext.err.userinfo":
    "ユーザー名やパスワードの入った URL は登録できません",
  "workspaceContext.err.path":
    "パスは、絶対パスか、~/ で始まるパスで書いてください（相対パスと ~user の形は登録できません）",
  "workspaceContext.err.titleLong": "題が長すぎます（{max} 字まで）",
  "workspaceContext.err.noMachine": "フォルダのあるマシンを選んでください",
  "workspaceContext.err.full":
    "1 つのワークスペースに登録できるのは {max} 個までです。先にどれかを消してください。",
  "workspaceContext.err.save": "{context} を保存できませんでした：{error}",
  "workspaceContext.err.gone": "そのワークスペースは、もう閉じられています",
  "workspaceContext.err.private":
    "シークレットのタブの URL は、Workspace context に足しません",
  "workspaceContext.err.noPage": "このタブは、まだページを開いていません",
  "workspaceContext.err.cwd": "ペインのフォルダを読めませんでした: {error}",
  "workspaceContext.err.memo": "メモを開けませんでした：{error}",
  "workspaceContext.err.memoAnswer":
    "メモを開けませんでした：Window の殻の答えを読めませんでした",
  "workspaceContext.cant.memo":
    "メモは、プレビュー（Enter）・書く（e）・消す（d）だけができます",
  "workspaceContext.cant.paneUrl":
    "URL はペインでは開けません。Enter で、ブラウザのタブに開けます。",
  "workspaceContext.cant.paneNoTab":
    "フォルダをペインで開けるのは、このワークスペースのターミナルのタブを出している間だけです。Enter で、新しいターミナルのタブに開けます。",
  "workspaceContext.cant.paneOtherMachine":
    "フォルダは {machine} にありますが、今のタブは {tab} のものです。1 つのタブには 1 つのマシンのペインだけを置きます。Enter で、新しいターミナルのタブに開けます。",
  "workspaceContext.cant.paneOldServe":
    "{machine} の kisui serve が古く、フォルダをペインで開けません。そのマシンの kisui-terminal を新しくするか、Enter で、新しいターミナルのタブに開いてください。",
  "workspaceContext.cant.windowPath":
    "フォルダは Detached Window では開けません。Enter で、ターミナルのタブに開けます。",
  "workspaceContext.cant.windowNotShown":
    "ブラウザのタブは足しましたが、今見ているタブではない（別のワークスペースに移った）ので、Detached Window には移していません。そのタブを出して、リーダーの d で移してください。",
  "workspaceContext.cant.windowOff":
    "内蔵ブラウザが無効なので、URL を Detached Window では開けません。o で、OS のブラウザに開けます。",
  "workspaceContext.cant.externalPath":
    "フォルダは OS のブラウザでは開けません。Enter で、ターミナルのタブに開けます。",
  "workspaceContext.cant.noMachine":
    "{machine} がマシンの一覧に無いので、フォルダを開けません。マシンのダイアログ（リーダーの m）でマシンを足してください。",
  "workspaceContext.cant.disconnected":
    "{machine} はつながっていないので、フォルダを開けません",
  "workspaceContext.cant.oldServe":
    "{machine} の kisui serve が古く、フォルダを開けません。そのマシンの kisui-terminal を新しくしてください",
  "err.pane.open": "フォルダをペインで開けませんでした",
  "err.memo.open": "メモを開けませんでした",
  "err.pane.dirMissing":
    "{dir} は、そのマシンのフォルダではないので、ペインを開きませんでした",
  "err.pane.dirForm":
    "{dir} は、そのマシンで開けるパス（絶対パスか、~・~/…）ではないので、ペインを開きませんでした",
  "err.term.dirMissing":
    "{dir} は、そのマシンのフォルダではないので、ターミナルのタブを開きませんでした",
  "err.term.dirForm":
    "{dir} は、そのマシンで開けるパス（絶対パスか、~・~/…）ではないので、ターミナルのタブを開きませんでした",
  "err.devtools": "DevTools を開けませんでした",
  "find.label": "ページ内を検索",
  "find.placeholder": "ページ内を検索",
  "find.notFound": "見つかりません",
  "find.hint": "Enter で次・Shift+Enter で前・Esc で閉じる",
  "keyspec.err": "キーの書き方が読めません: {key}",
  "machineDialog.countdownSep": "・",
  "boot.error":
    "ターミナルの部品（coneko-term）を読み込めませんでした: {error}",
  "emptyWorkspace.title": "このワークスペースにはタブがありません",
  "emptyWorkspace.text":
    "ワークスペースを閉じるまで、名前と並び順は残ります。タブを足すと、ここで作業を始められます。",
  "emptyWorkspace.closeWorkspace":
    "Close this workspace (from the workspace switcher; confirm with y)",
  "emptyWorkspace.plus": "サイドバーの「+」からもタブを足せます。",
  // ---- 空のタブ ----
  "emptyTab.name": "空のタブ",
  "emptyTab.title": "このタブで開くものを選んでください",
  "emptyTab.kind.terminal": "Terminal",
  "emptyTab.kind.browser": "Browser",
  "emptyTab.kind.incognito": "Private browser",
  "emptyTab.kind.db": "Database",
  "emptyTab.machine": "マシン",
  "emptyTab.machineGone":
    "{machine} の接続が切れました。ほかのマシンを選ぶか、つなぎ直してください。",
  "emptyTab.keys.close": "close tab",
  "emptyTab.keys.help": "key list",
  "place.emptyTab.title": "Empty tab",
  "place.emptyTab.lead":
    "空のタブを出している間に効くキーです。選んだ種類のペインが、このタブにできます。",
  "place.emptyTab.nextPrev": "Select the next / previous kind",
  "place.emptyTab.open": "Open the selected kind",
  "place.emptyTab.terminal": "Open a terminal",
  "place.emptyTab.browser": "Open a browser page",
  "place.emptyTab.incognito": "Open a private browser page",
  "place.emptyTab.db": "Open a database (choose a connection)",
  "place.emptyTab.machine":
    "Switch to the next / previous machine (when two or more are connected)",
  "place.emptyTab.close": "Close this tab",
  // ---- DB のタブ（#347）----
  "leader.db.open": "Open a database tab",
  "termTab.tip": "{machine}：{folder}",
  "dbTab.tip": "{machine} の {connection}",
  "place.db.title": "Database tab",
  "place.db.lead":
    "DB のタブの、SQL の入力欄のキー。結果は入力欄の下に出ます。",
  "place.db.run":
    "Run the SQL (the result replaces the result tab that is shown; a tab is added when there is none)",
  "place.db.runNew": "Run the SQL and show the result in a new result tab",
  "place.db.cancel": "Cancel the SQL that is running",
  "place.dbResult.title": "Result table of a database tab",
  "place.dbResult.lead":
    "結果の表にフォーカスがあるときのキー。セルをクリックで選び、Shift+クリックかドラッグで範囲に広げます。",
  "place.dbResult.copy":
    "Copy the selected cells (one cell as it is, more as TSV)",
  "place.dbResult.sort":
    "Sort by the column of the selected cell (each press: ascending, descending, none)",
  "place.dbResult.step":
    "Show the next or previous result tab (also on the row of result tabs above the result, where ← → work too)",
  "cannot.db.title": "DB のタブを開けません",
  "cannot.dbSchema.title": "既定のスキーマを選べません",
  "cannot.dbSchema.oldServe":
    "このマシンの kisui serve は既定のスキーマを知らない古い版です（選んでも無視され、DB の既定のスキーマで実行されます）。kisui-terminal と同じ版に入れ替わってから選んでください。",
  "cannot.dbSchema.dropped":
    "この接続に選んでいた既定のスキーマ（{schema}）を外しました。このマシンの kisui serve が、既定のスキーマを知らない古い版に替わっています（選んでも無視され、DB の既定のスキーマで実行されます）。",
  "cannot.dbSchema.droppedNotRun":
    "この接続に選んでいた既定のスキーマ（{schema}）を外し、SQL は実行しませんでした。このマシンの kisui serve が、既定のスキーマを知らない古い版に替わっています（選んでも無視され、DB の既定のスキーマで実行されます）。もう一度実行すると、DB の既定のスキーマで実行します。",
  "leader.db.tree": "Move the keys to the schema tree in the sidebar",
  "leader.db.refresh": "Reload the schema tree",
  "cannot.dbTree.title": "DB のタブを出していません",
  "cannot.dbTree.text": "先に DB のタブを出してください。",
  "place.dbTree.title": "Schema tree of a database tab",
  "place.dbTree.lead":
    "サイドバーのスキーマの木（DB のタブを出している間に出る）のキー。テーブルを選ぶと、その中身（先頭の 100 行）を SELECT * で見ます。",
  "place.dbTree.expand": "Open the branch (or go into it)",
  "place.dbTree.collapse": "Close the branch (or go up)",
  "place.dbTree.enter": "Open or close a schema, show the rows of a table",
  "place.dbTree.filter":
    "Filter the tables by name (Enter, Esc or ↓ in the box goes back to the tree)",
  "place.dbTree.schema":
    "Choose the default schema of the connection (the list opens in place: type to filter, ↓ ↑ choose, Enter makes it the default, Esc closes)",
  "place.dbTree.back": "Back to the SQL input",
  "db.tree.label": "スキーマ・テーブル",
  "db.tree.keys.enter": "open",
  "db.tree.keys.filter": "filter",
  "db.tree.keys.schema": "schema",
  "db.tree.keys.back": "back to SQL",
  "db.tree.filter.placeholder": "テーブルを絞り込む",
  "db.tree.filter.label": "テーブル名で絞り込む",
  "db.tree.noMatch": "合うテーブルがありません",
  "db.tree.reload": "Reload",
  "db.tree.loading": "スキーマを読んでいます…",
  "db.tree.empty": "スキーマがありません",
  "db.tree.view": "ビュー",
  "db.tree.defaultBadge": "既定",
  "db.tree.schema.label": "既定のスキーマ",
  "db.tree.schema.hint":
    "既定のスキーマ（ s ）：スキーマを書かないテーブルは、このスキーマで探します。この接続に覚えます。",
  "db.tree.schema.dbDefault": "（DB の既定）",
  "db.schemaPicker.filter": "スキーマを絞り込む",
  "db.schemaPicker.list": "スキーマ",
  "db.schemaPicker.current": "今の既定",
  "db.schemaPicker.noMatch": "合うスキーマがありません",
  "db.tree.noTables": "このスキーマにテーブルがありません",
  "db.tree.otherSchemas": "ほかのスキーマ",
  "db.tree.truncated": "列が多すぎるので、一覧を途中で切っています。",
  "db.tree.passwordCancelled":
    "パスワードを入れなかったので、一覧を読んでいません。「読み直す」でもう一度試せます。",
  "db.tree.passwordNeeded":
    "パスワードが要るので、まだ一覧を読んでいません。この DB のペインに移るか「読み直す」を押すと、聞きます。",
  "cannot.db.noWorkspace": "開く先のワークスペースがありません。",
  "db.picker.label": "DB の接続",
  "db.picker.title": "Choose a connection",
  "db.picker.loading": "マシンに聞いています…",
  "db.picker.empty": "接続がありません",
  "db.picker.emptyHint":
    "接続するマシンの config.toml の [[db.connections]] に書きます。",
  "db.picker.readOnly": "読み取り専用",
  "db.picker.problem": "{machine}：{problem}",
  "db.picker.failed": "{machine}：接続の一覧を取れませんでした（{error}）",
  "dbConn.title.add": "Add a connection",
  "dbConn.title.edit": "Edit connection",
  "dbConn.save": "Save",
  "dbConn.lead":
    "この PC の config.local.toml に書きます（config.toml には書きません）。パスワードは書きません。つなぐときに聞きます。環境の変種と権限は、設定ファイルに書きます。",
  "dbConn.removeVariants": "{name} の変種が、全部一緒に消えます。",
  "dbConn.removeLead":
    "この PC の config.local.toml から消えます。この接続で開いている DB のタブは、SQL を実行できなくなります。",
  "dbConn.removeLeadOverride":
    "この PC の config.local.toml から消えます。config.toml の同じ名前の接続に戻ります。",
  "dbConn.mark.local": "config.local.toml で登録",
  "dbConn.field.name": "名前",
  "dbConn.field.kind": "種類",
  "dbConn.field.host": "ホスト",
  "dbConn.field.port": "ポート",
  "dbConn.field.user": "ユーザー",
  "dbConn.field.database": "データベース",
  "dbConn.field.tls": "TLS",
  "dbConn.field.tlsCa": "証明書の認証局（PEM のファイル）",
  "dbConn.field.readOnly":
    "読み取り専用：すべての文を読み取り専用のトランザクションで実行する",
  "dbConn.placeholder.host": "localhost か、/run/postgresql のようなソケット",
  "dbConn.placeholder.port": "種類の既定（5432 / 3306）",
  "dbConn.placeholder.database":
    "空なら、PostgreSQL はユーザーと同じ名前のもの、MySQL は選ばない",
  "dbConn.placeholder.tlsCa": "絶対パスか ~/…。空なら OS の認証局",
  "dbConn.tls.prefer": "prefer：DB が出せば TLS。証明書は確かめない",
  "dbConn.tls.disable": "disable：TLS を使わない",
  "dbConn.tls.require": "require：いつも TLS。証明書は確かめない",
  "dbConn.tls.verify": "verify：いつも TLS。証明書を確かめる",
  "dbConn.note.fileOnly":
    "この接続には、ダイアログで直さないキーか値（環境の変種・権限・パスワード・ダイアログの知らないキー・型の違う値）があります。config.local.toml で直してください（消すことはここでできます）。",
  "dbConn.note.fixed":
    "この接続は config.toml に書いてあり、ダイアログからは変えません。config.toml で直してください。",
  "dbConn.note.remote":
    "この接続は、そのマシンの設定にあります。ダイアログが書くのはこの PC の設定だけです。そのマシンの config.local.toml で直してください。",
  "dbConn.note.unknown":
    "この PC の設定を読めなかったので、この接続はここでは変えられません。",
  "dbConn.note.listFailed": "この PC の設定を読めませんでした：{error}",
  "dbConn.err.problem": "{key}：{why}",
  "dbConn.err.required": "省けません",
  "dbConn.err.string": "文字列で書いてください",
  "dbConn.err.int": "整数で書いてください",
  "dbConn.err.bool": "true か false で書いてください",
  "dbConn.err.control": "制御文字は使えません",
  "dbConn.err.toolong": "{arg} 文字までで書いてください",
  "dbConn.err.port": "1 から 65535 までで書いてください",
  "dbConn.err.oneof":
    "値が正しくないか、この版の kisui では使えない値です。次のどれかで書いてください: {arg}",
  "dbConn.err.abspath": "絶対パスか、~ で始めて書いてください",
  "dbConn.err.tlssocket":
    "Unix ソケット（/ で始まる host）では TLS を使わないので、次のどれかで書いてください: {arg}",
  "dbConn.err.tlsca":
    "証明書を確かめるときにだけ使います。TLS の「{arg}」と一緒に入れてください",
  "dbConn.err.password":
    "パスワードは設定に書きません。config.local.toml でこのキーを消し、パスワードは聞かれたときに入力してください",
  "dbConn.err.unknown": "接続のキーではありません。使えるキー: {arg}",
  "dbConn.err.fileonly":
    "ダイアログでは直さないキーです。この接続は config.local.toml で直してください",
  "dbConn.err.hosturl":
    "ホスト名・アドレス・ソケットだけを書きます。URL・user@host・接続の文字列は書けません（中のパスワードがファイルに書かれるため）",
  "dbConn.err.url":
    "値だけを書きます。URL は書けません（中のパスワードがファイルに書かれるため）",
  "dbConn.err.exists": "{name} は config.local.toml にもうあります",
  "dbConn.err.missing": "{name} は config.local.toml にありません",
  "dbConn.err.fixed":
    "{name} は config.toml の接続で、ダイアログからは変えません。ほかの名前にするか、config.toml で直してください",
  "dbConn.err.failed": "config.local.toml に書けませんでした：{error}",
  "db.err.noConnection": "この接続は、そのマシンの設定にもうありません。",
  "db.err.busy":
    "このマシンで実行中の SQL が多すぎます。どれかが終わってから、もう一度実行してください。",
  "db.err.disconnected": "{machine} につながっていません。",
  "db.err.noDb":
    "{machine} の kisui serve は古く、DB を扱えません。つなぎ直すと新しい版になります。",
  "db.err.noDbShort": "この kisui serve は古く、DB を扱えません",
  "db.err.password": "パスワードが通りませんでした。",
  "db.err.denied":
    "この接続の権限では、ここから SQL を実行できません。権限は、そのマシンの設定（human-permission）で決まります。",
  "db.err.loginClosed":
    "SET の値を持っていた DB へのログインが切れたので、この SQL は実行していません。SET から実行し直してください。",
  "db.elapsed.ms": "{n} ms",
  "db.elapsed.s": "{n} 秒",
  "db.summary.rows": "{n} 行",
  "db.summary.truncated": "これより後の行は読んでいません",
  "db.summary.affected": "{n} 行を変えました",
  "db.summary.done": "実行しました",
  "db.summary.truncatedCells": "長い値の一部を切りました",
  "db.summary.range": "{from}〜{to} 行目",
  "db.summary.more": "続きは次のページ",
  "db.unrun.name": "unexecuted SQL",
  "db.unrun": "まだ実行していない SQL",
  "db.detachedCopyFailed":
    "コピーできませんでした。タブを Main Window に戻すとコピーできます。",
  "db.view.label": "DB のタブ：{connection}",
  "db.view.sql": "SQL",
  "db.view.sqlResize": "ドラッグで SQL の入力欄の高さを変える",
  "db.view.placeholder":
    "SQL を打ち、{key} で選んだ部分（無ければカーソルのある文）を実行します",
  "db.view.run": "Run",
  "db.view.cancel": "Cancel",
  "db.view.running": "実行中…",
  "db.view.cancelled": "取り消しました。",
  "db.view.empty": "SQL を実行すると、ここに結果が出ます。",
  "db.view.noRows": "行はありません。",
  "db.view.sqlState": "SQLSTATE {code}",
  "db.view.result": "結果",
  "db.view.results": "結果のタブ",
  "db.view.closeResult": "結果のタブを閉じる：{sql}",
  "db.view.noTable": "この文は行を返しません。",
  "db.view.pages": "結果のページ",
  "db.view.prevPage": "Previous",
  "db.view.nextPage": "Next",
  "db.view.switch": "結果の場所に出すもの",
  "db.view.data": "Data",
  "db.view.structure": "Structure",
  "db.complete.keys.select": "select",
  "db.complete.keys.close": "close",
  "db.complete.kind.table": "table",
  "db.complete.kind.column": "column",
  "db.complete.kind.keyword": "keyword",
  "db.structure.label": "{table} の構造",
  "db.structure.loading": "構造を読んでいます…",
  "db.structure.oldServe":
    "このマシンの kisui serve はテーブルの構造を出せない古い版です。kisui-terminal と同じ版に入れ替わってから出せます。",
  "db.structure.truncated": "長すぎるので、途中で切った一覧があります。",
  "db.structure.columns": "列",
  "db.structure.indexes": "インデックス",
  "db.structure.foreignKeys": "外部キー",
  "db.structure.none": "ありません。",
  "db.structure.name": "名前",
  "db.structure.type": "型",
  "db.structure.nullable": "NULL",
  "db.structure.default": "既定値",
  "db.structure.keys": "列",
  "db.structure.kind": "種類",
  "db.structure.method": "方式",
  "db.structure.references": "参照先",
  "db.structure.onUpdate": "更新時",
  "db.structure.onDelete": "削除時",
  "db.structure.yes": "YES",
  "db.structure.no": "NO",
  "db.structure.primary": "PRIMARY KEY",
  "db.structure.unique": "UNIQUE",
  "leader.db.view": "Switch the result area between Data and Structure",
  "cannot.dbView.title": "テーブルを選んでいません",
  "cannot.dbView.text":
    "出している結果のタブは、テーブルを選んで出したものではありません。先にサイドバーのスキーマの木でテーブルを選んでください。「データ」と「Structure」は、そのテーブルのものです。",
  "db.password.label": "Database password",
  "db.password.missing": "{machine} の {connection} のパスワード",
  "db.password.rejected":
    "{machine} の {connection} のパスワードを DB が断りました。もう一度入れてください。",
  "db.password.rejectedKeychain":
    "{machine} の {connection} の、キーチェーンにあったパスワードを DB が断りました。代わりに使うパスワードを入れてください。",
  "db.password.rejectedFile":
    "{machine} の {connection} の、~/.pgpass か ~/.my.cnf にあったパスワードを DB が断りました。代わりに使うパスワードを入れてください。",
  "db.password.note":
    "パスワードはファイルに書きません。ログインが通ると、このダイアログと、そのマシンの kisui serve が、ダイアログを閉じるまでメモリに覚えます。",
  "db.password.reveal": "表示する",
  "db.password.ok": "Run",
  // ---- コーディングエージェントが入力欄に SQL を書く頼み（kisui db propose。#382）----
  "db.propose.label": "コーディングエージェントの SQL",
  "db.propose.title": "Replace the SQL in the input of {connection}?",
  "db.propose.text":
    "コーディングエージェントが、{machine} の {connection} の DB のタブの入力欄に SQL を書こうとしています。上書きすると、今の入力欄の SQL は消えます。どちらを選んでも、SQL は実行しません。",
  "db.propose.new": "エージェントの SQL",
  "db.propose.current": "今の入力欄",
  "db.propose.yes": "Replace",
  "db.propose.written":
    "コーディングエージェントが {connection}（{machine}）の入力欄に SQL を書きました",
  "db.propose.err.noWorkspace":
    "ウィンドウに、DB のタブを開くワークスペースがありません",
  "db.propose.err.closed": "SQL を書く前に、DB のタブが閉じられました",
  "db.propose.err.withdrawn": "頼みは取り下げられました",
  // ---- DB のタブの、結果の書き出しとクエリの履歴（#349）----
  "leader.db.export": "Export the result (CSV, TSV or JSON)",
  "leader.db.history": "Pick a SQL from this connection's history",
  "leader.db.nextPage": "Next page of the result",
  "leader.db.prevPage": "Previous page of the result",
  "leader.db.nextResult": "Next result tab",
  "leader.db.prevResult": "Previous result tab",
  "leader.db.closeResult": "Close the result tab that is shown",
  "leader.db.elevate": "Elevate a permission for a time",
  "leader.db.elevateEnd": "End the elevated permissions now",
  "cannot.dbElevate.title": "権限を強められません",
  "cannot.dbElevate.old":
    "このマシンの kisui serve は古く、権限を強められません。つなぎ直すと新しい版になります。",
  "cannot.dbElevate.none":
    "この接続には、強められる権限がありません。強められるようにするには、そのマシンの設定の権限（[db.permissions]）に elevate-to と elevate-max を書きます。",
  "cannot.dbElevateEnd.title": "元に戻せません",
  "cannot.dbElevateEnd.none": "この接続で、今強めている権限はありません。",
  "db.elevate.label": "権限を強める",
  "db.elevate.title": "Elevate a permission of {connection} for a time",
  "db.elevate.text":
    "時間が過ぎると、元の権限に戻ります。kisui serve が止まったとき・新しい版に替わったときも戻ります。",
  "db.elevate.loading": "読み込み中",
  "db.elevate.list": "強める権限",
  "db.elevate.row.human": "自分の権限",
  "db.elevate.row.agent": "コーディングエージェントの権限",
  "db.elevate.row.detail": "{from} → {to}（実行は {run}）",
  "db.elevate.row.on": "強めています（残り {time}）",
  "db.elevate.row.max": "上限 {max}",
  "db.elevate.time": "強める時間（30m・1h・1h30m のように書く）",
  "db.elevate.timePlaceholder": "30m",
  "db.elevate.do": "Elevate",
  "db.elevate.human": "自分の権限",
  "db.elevate.agent": "エージェントの権限",
  "db.elevate.and": "と",
  "db.elevate.badge": "強めています：{who} → {permission}（残り {time}）",
  "db.elevate.done": "{who}を {permission} に強めました（{time}）",
  "db.elevate.ended": "{who}を元に戻しました",
  "db.elevate.err.overMax": "一度に強められるのは {max} までです。",
  "db.elevate.err.notElevatable":
    "この権限は、強められるように設定されていません。",
  "db.elevate.err.time":
    "時間は 30m・1h・1h30m のように、数と h・m・s で書いてください。",
  "cannot.dbPage.title": "ページを切り替えられません",
  "cannot.dbPage.none":
    "この結果にはほかのページがありません。ページを送れるのは、1 ページ（1000 行）より多くの行を返した SELECT だけです。",
  "cannot.dbPage.noNext": "結果の最後のページです。",
  "cannot.dbPage.noPrev": "結果の最初のページです。",
  "cannot.dbExport.title": "書き出せるものがありません",
  "cannot.dbExport.text":
    "先に、この DB のタブで行を返す SQL を実行してください。",
  "db.export.label": "結果の書き出し",
  "db.export.title": "Export the result ({n} rows)",
  "db.export.clipboard": "Copy to the clipboard",
  "db.export.file": "Save to a file…",
  "db.export.saved": "{path} に保存しました",
  "db.export.failed": "ファイルを保存できませんでした",
  "db.export.truncated":
    "これより後ろの行は読んでいないので、書き出しには入りません。",
  "db.export.truncatedCells": "長い値は切れたまま書き出します。",
  "place.dbHistory.title": "SQL history of a database tab",
  "place.dbHistory.lead":
    "履歴のダイアログのキー。字を打つと絞り込めます。この接続の履歴だけを出します。",
  "place.dbHistory.choose": "Put the selected SQL in the input (it is not run)",
  "db.history.label": "SQL の履歴",
  "db.history.title": "SQL history of {connection}",
  "db.history.filter": "履歴の絞り込み",
  "db.history.filterPlaceholder": "字を打って絞り込む",
  "db.history.list": "履歴",
  "db.history.use": "put in the input",
  "db.history.failedMark": "失敗",
  "db.history.agentMark": "エージェント",
  "db.history.empty.loading": "読み込み中",
  "db.history.empty.none": "この接続の履歴はまだありません",
  "db.history.empty.noMatch": "当てはまるものがありません",
  // プロキシのパネル（#409）
  "leader.proxy.group": "Proxy",
  "leader.proxy.panel":
    "Open the proxy panel of this pane (a terminal gets a new pane that goes through the proxy)",
  "leader.proxy.close": "Close the proxy panel (the pane stays on the proxy)",
  "leader.proxy.stop": "Stop sending this pane through the proxy",
  "leader.proxy.hold":
    "Hold the requests of this pane before they are sent, or stop holding them",
  "place.proxy.title": "Proxy panel",
  "place.proxy.lead":
    "このペインの HTTP・HTTPS の通信の一覧と、選んだ通信の要求と応答。",
  "place.proxy.side": "Switch between the request and the response",
  "place.proxy.back": "Back to the pane (the panel stays open)",
  "place.proxy.close": "Close the panel (the pane stays on the proxy)",
  "cannot.proxy.title": "ここではプロキシを使えません",
  "cannot.proxy.noTab": "先に、ターミナルかブラウザのペインを選んでください。",
  "cannot.proxy.disconnected":
    "プロキシは {machine} の kisui serve が動かしますが、つながっていません。",
  "cannot.proxy.old":
    "{machine} の kisui serve は、ペインごとにプロキシに通せない古い版です。先に更新してください。",
  "cannot.proxy.notOn": "このペインは、プロキシに通していません。",
  "err.proxy.start": "プロキシを始められませんでした",
  "err.proxy.stop": "プロキシを止められませんでした",
  "err.proxy.layers": "プロキシが記録する通信を切り替えられませんでした",
  "err.proxy.addPane":
    "プロキシに通すターミナルのペインを足せませんでした（分けるには小さすぎることがあります）。",
  "proxy.title": "Proxy",
  "proxy.mark.hint":
    "このペインの HTTP・HTTPS は、記録するプロキシを通っています（リーダーの x s でやめる）",
  "proxy.layer.http": "HTTP",
  "proxy.layer.http.hint":
    "このペインの HTTP・HTTPS を記録する。やめている間は、プロキシを通るだけで、何も記録しない（t）",
  "proxy.layer.sql": "SQL",
  "proxy.layer.tcp": "TCP",
  "proxy.layer.later": "まだ使えません",
  "proxy.where.term": "{machine} · 127.0.0.1:{port} · このペイン",
  "proxy.where.browser": "127.0.0.1:{port} · このペイン（ログインは別）",
  "proxy.empty.term":
    "まだ何も通っていません。このペインで curl などを動かしてください。HTTPS_PROXY の変数を読まないプログラムは通りません。",
  "proxy.empty.browser":
    "まだ何も通っていません。ページは、このタブだけのデータで、プロキシを通して読み直しました。ほかのタブのログインは、ここでは見えません。ページを開くか、読み込み直してください。",
  "proxy.empty.off":
    "HTTP を切っているので、何も記録しません。このペインの通信は、プロキシを通り続けます。記録するには、HTTP を入れてください。",
  "proxy.col.method": "メソッド",
  "proxy.col.status": "状態",
  "proxy.col.url": "ホストとパス",
  "proxy.col.size": "大きさ",
  "proxy.col.time": "時間",
  "proxy.detail.none": "通信を選ぶと、要求と応答が出ます。",
  "proxy.detail.loading": "読んでいます…",
  "proxy.side.request": "要求",
  "proxy.side.response": "応答",
  "proxy.headers": "ヘッダー",
  "proxy.body": "本文",
  "proxy.body.empty": "本文はありません。",
  "proxy.body.binary": "本文は字ではありません（{size}）。",
  "proxy.body.encoded":
    "本文は {encoding} で圧縮されていて、出せません（{size}）。",
  "proxy.body.truncated": "本文は {size} あり、先頭だけを残しています。",
  "proxy.hint.side": "request / response",
  "proxy.hint.back": "back to the pane",
  "proxy.hint.edit": "edit and resend",
  "proxy.hint.send": "send",
  "proxy.hint.cancelEdit": "stop editing",
  "place.proxy.edit":
    "Edit the request of the selected exchange and send it again (a held request: edit it and forward it)",
  "place.proxy.hold":
    "Hold the requests of this tab before they are sent, or stop holding them (the held requests then go on as they are)",
  "place.proxy.forward": "Forward the selected held request as it is",
  "place.proxy.drop":
    "Drop the selected held request (it is not sent; the page or the program gets 502)",
  "place.proxy.http":
    "Stop recording the HTTP and HTTPS of this pane, or record them again",
  "place.proxyEdit.title": "Editing a request",
  "place.proxyEdit.lead":
    "メソッド・URL・ヘッダー・本文を書き換えて、プロキシから送り直します。応答はパネルの一覧に出ます。ページやシェルには返りません。止めている要求のときは、ここで送ったものが元の要求の代わりに流れ、応答はページやシェルに返ります。",
  "place.proxyEdit.send":
    "Send the request (a held request goes on with your changes)",
  "place.proxyEdit.cancel": "Stop editing (nothing is sent)",
  "cannot.proxy.noFlow": "先に、通信を選んでください。",
  "cannot.proxy.notHeld":
    "先に、止めている要求（状態が || の行）を選んでください。",
  "err.proxy.hold": "要求を止めるかを切り替えられませんでした",
  "err.proxy.release": "止めている要求を流せませんでした",
  "proxy.hold.start": "Hold requests",
  "proxy.hold.stop": "Stop holding",
  "proxy.hold.hint":
    "このタブの要求を、送る前に止めて、1 つずつ流す・書き換える・捨てる（i）",
  "proxy.hold.count": "要求を止めています · {count} 件",
  "proxy.held.note": "止めています。この要求は、まだ送っていません。",
  "proxy.held.forward": "Forward",
  "proxy.held.edit": "Edit",
  "proxy.held.drop": "Drop",
  "proxy.edited": "送る前に、パネルで書き換えたもの",
  "proxy.body.unread":
    "止めている間、本文は読んでいません（大きさが分からないか、記録に残せる大きさを超えています）。そのまま送ります。",
  "proxy.hint.hold": "hold requests",
  "proxy.hint.holdOff": "stop holding",
  "proxy.hint.forward": "forward",
  "proxy.hint.editHeld": "edit and forward",
  "proxy.hint.drop": "drop",
  "proxy.hint.http": "record HTTP",
  "proxy.hint.httpOff": "stop HTTP",
  "proxy.edit.heldTitle": "Edit and forward #{id}",
  "proxy.edit.forward": "Forward",
  "proxy.edit.body.unread":
    "止めている要求の本文は読んでいない（大きさが分からないか、記録に残せる大きさを超えています）ので、ここでは書き換えられません。そのまま送ります。",
  "cannot.proxy.noDetail":
    "この通信は、プロキシがもう覚えていないので、書き換えられません。",
  "proxy.resentFrom": "#{id} を送り直したもの",
  "proxy.edit.title": "Edit and resend #{id}",
  "proxy.edit.method": "メソッド",
  "proxy.edit.url": "URL",
  "proxy.edit.connectTo": "つなぐ先",
  "proxy.edit.connectToHint":
    "元の通信は、URL のホストではなく、ここ（host:port）につないでいました（curl --connect-to と同じ）。要求はここに送り、URL の名前を Host にします。空にすると、URL のホストに送ります。",
  "proxy.edit.headersHint":
    "1 行に 1 つ、「名前: 値」の形で書きます。Host は URL から、Content-Length は本文から決まります。",
  "proxy.edit.body.binary":
    "本文は字ではありません（{size}）。元のまま送ります。",
  "proxy.edit.body.encoded":
    "本文は圧縮されています（{size}）。元のまま送ります。",
  "proxy.edit.body.cut":
    "本文は先頭だけを残しているので（{size}）、元のままでは送れません。ここに書いた本文を送ります。",
  "proxy.edit.send": "Send",
  "proxy.edit.sending": "送っています…",
  "proxy.edit.cancel": "Cancel",
  "proxy.edit.badHeader":
    "ヘッダーの {line} 行目が「名前: 値」の形ではありません。",
  "settings.title": "Settings",
  "settings.lead": "変えたものは config.local.toml に書きます",
  "settings.example.image": "例：~/Pictures/wall.jpg",
  "settings.example.preview": "例：glow {file}",
  "settings.example.startDir": "ホームのフォルダ",
  "settings.example.shell": "例：/bin/zsh",
  "settings.example.passkey": "例：github.com",
  "settings.changed": "変更済み",
  "settings.was": "元の値：{value}",
  "settings.unset": "空",
  "settings.restartNeeded": "再起動すると効きます",
  "settings.pendingAll": "{names}は、再起動すると新しい値になります。",
  "settings.nameSep": "・",
  "settings.keys.edit": "edit",
  "settings.keys.type": "type a number",
  "settings.list": "設定の一覧",
  "settings.section.screen": "画面",
  "settings.section.terminal": "ターミナル",
  "settings.section.browser": "ブラウザ",
  "settings.section.others": "ほか",
  "settings.name.uiLanguage": "表示の言語",
  "settings.name.gap": "ペインの間のすき間",
  "settings.name.tabsHeight": "タブの一覧の高さ",
  "settings.name.image": "背景の画像",
  "settings.name.sound": "通知の音",
  "settings.name.preview": "メモのプレビュー",
  "settings.name.startDir": "始めるフォルダ",
  "settings.name.shell": "シェル",
  "settings.name.paneReach": "kisui pane で操作できるペイン",
  "settings.name.idleStop": "ターミナルを残す日数",
  "settings.name.browser": "内蔵ブラウザ",
  "settings.name.passkey": "パスキーでログインするサイト",
  "settings.name.shortcuts": "Shortcut",
  "settings.name.machines": "マシン",
  "settings.name.mascot": "キャラクター",
  "settings.name.db": "DB の接続",
  "settings.about.uiLanguage": "画面と kisui コマンドの文",
  "settings.about.gap": "0 にすると、すき間なしで並びます",
  "settings.about.tabsHeight":
    "ファイルツリーが出ているときに、サイドバーの何 % まで使うか",
  "settings.about.image":
    "後ろに敷く画像のパス（Mac ではフルスクリーンのとき）",
  "settings.about.sound": "ターミナルの中のプログラムが通知を出したときの音",
  "settings.about.preview":
    "メモを表示するコマンド。{file} がメモのパスになります",
  "settings.about.startDir": "新しいワークスペースが始まる場所",
  "settings.about.shell": "シェルのパス。次に作るターミナルから使います",
  "settings.about.paneReach":
    "コーディングエージェントが、どのペインに打てるか",
  "settings.about.idleStop":
    "Window を開かない日がこれだけ続くと止めます。0 なら止めません",
  "settings.about.browser": "Web のページを kisui-terminal のタブで開きます",
  "settings.about.passkey": "サイトの名前を、空白で区切って書きます",
  "settings.about.shortcuts": "リーダーを通さずに、1 回で押せるキー",
  "settings.about.machines": "足す・名前を変える・外す",
  "settings.about.mascot": "リーダーの案内を運ぶキャラクターを選ぶ",
  "settings.about.db": "足す・直す・消す",
  "settings.value.on": "使う",
  "settings.value.off": "使わない",
  "settings.value.ownPane": "自分が開いたもの",
  "settings.value.allPanes": "全部",
  "settings.value.osSound": "OS の音",
  "settings.value.silent": "鳴らさない",
  "settings.value.days": "{n} 日",
  "settings.value.never": "止めない",
  "settings.restartAsk":
    "kisui-terminal を再起動しますか？ ターミナルは動いたまま残ります。",
  "settings.err.image": "/ か ~/ で始まるパスを書いてください。",
  "settings.err.notFile": "{path} というファイルはありません。",
  "settings.err.preview":
    "コマンドとして読めません。glow {file} のように書いてください。",
  "settings.err.passkey":
    "github.com のような名前を書いてください。https:// やパスは書きません。",
  "settings.err.suffix":
    "{site} は使えません。その下には、だれでもサイトを持てるためです。サイトの名前そのものを書いてください。",
  "settings.err.write": "変えられませんでした：{error}",
  "settings.err.read": "設定を読めませんでした",
  "settings.err.restart": "再起動できませんでした",
  "settings.now.shortcuts": "足したもの {n}",
  "settings.now.machines": "{n} 台",
  "settings.now.db": "{n} 個",
  "settings.now.none": "なし",
  "settings.err.number": "{min}〜{max} の整数を書いてください。",
  "settings.foot.selected": "選んでいる設定",
  "settings.foot.typing": "入力中",
  "settings.keys.change": "change",
  "settings.keys.open": "open",
  "settings.keys.reset": "reset",
  "settings.keys.restart": "restart",
  "settings.keys.save": "save",
  "settings.keys.cancel": "cancel",
  "settings.shortcuts.title": "Shortcuts",
  "settings.shortcuts.list": "Shortcut の一覧",
  "settings.shortcuts.off": "消しています",
  "settings.shortcuts.press": "使うキーを押してください（Esc でやめる）",
  "settings.shortcuts.choose": "{key} で行う操作",
  "settings.shortcuts.filter": "絞り込む",
  "settings.shortcuts.noMatch": "当てはまる操作がありません",
  "settings.shortcuts.replaces":
    "{key} は今「{label}」です。選ぶと入れ替わります。",
  "settings.shortcuts.fixed":
    "これは config.toml に書いてあります。操作はここで変えられます。消すのは config.toml でします。",
  "settings.shortcuts.foot.selected": "選んでいる Shortcut",
  "settings.shortcuts.foot.list": "Shortcut の一覧",
  "settings.shortcuts.keys.add": "add",
  "settings.shortcuts.keys.remove": "remove",
  "settings.shortcuts.keys.off": "turn off",
};
