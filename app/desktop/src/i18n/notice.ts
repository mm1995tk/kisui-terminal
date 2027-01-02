// Notice：できないこととエラーの文。
import type { Entries } from "./entry.ts";

export const notice = {
  "cannot.beside.title": {
    ja: "並べられません",
    en: "Cannot place it side by side",
  },
  "cannot.beside.detached": {
    ja: "別の Window に出しているタブには、ほかのペインを並べられません。先に Main Window へ戻してください（リーダーの d）。",
    en: "This tab is in its own window, so no other pane can be added to it. Move it back to the Main Window first (leader, d).",
  },
  "cannot.leave.title": {
    ja: "タブに出せません",
    en: "Cannot move the pane to its own tab",
  },
  "cannot.leave.detached": {
    ja: "別の Window に出しているタブのペインは、分けられません。先に Main Window へ戻してください（リーダーの d）。",
    en: "The panes of a tab that is in its own window cannot be split off. Bring it back to the main window first (leader, d).",
  },
  "cannot.beside.noTab": {
    ja: "このワークスペースには、並べられるほかのタブがありません。",
    en: "This workspace has no other tab that can be placed side by side.",
  },
  "cannot.detach.title": {
    ja: "このタブは移せません",
    en: "Cannot move this tab",
  },
  "cannot.detach.noTab": {
    ja: "タブを出していません。タブは、リーダーの n で作れます。",
    en: "No tab is shown. Press n after the leader to create one.",
  },
  "cannot.detach.offline": {
    ja: "このタブのマシンにつながっていないので、別の Window には出せません。先につないでください。",
    en: "The machine of this tab is not connected, so the tab cannot be shown in another window. Connect it first.",
  },
  "err.detach": {
    ja: "タブを Detached Window に移せませんでした",
    en: "Could not move the tab to a Detached Window",
  },
  "err.attach": {
    ja: "タブを Main Window に戻せませんでした",
    en: "Could not move the tab back to the Main Window",
  },
  "cannot.appWindow.title": {
    ja: "この App の Dialog はありません",
    en: "This app has no dialog",
  },
  "cannot.appWindow.text": {
    ja: "ペインの操作は、リーダーの p で開きます。",
    en: "Press p after the leader for the panes.",
  },
  "cannot.tabPanes.title": { ja: "ペインがありません", en: "No panes here" },
  "cannot.tabPanes.noTab": {
    ja: "タブを出していません。タブは、リーダーの n で作れます。",
    en: "No tab is shown. Press n after the leader to create one.",
  },
  "cannot.float.title": {
    ja: "浮かせたペインがありません",
    en: "No floating pane",
  },
  "cannot.float.text": {
    ja: "リーダーの p でペインを選び、f で浮かせられます。",
    en: "Press p after the leader, choose a pane, then f to float it.",
  },
  "cannot.pane.none.title": {
    ja: "ここにはペインがありません",
    en: "No panes here",
  },
  "cannot.pane.none.text": {
    ja: "このワークスペースにはターミナルのタブが無いので、ペインがありません。ターミナルのタブは、リーダーの n で作れます。",
    en: "This workspace has no terminal tabs, so it has no panes. Open a terminal tab with n in the leader.",
  },
  "cannot.pane.emptyTab": {
    ja: "空のタブには、まだペインがありません。先に、開くものを選んでください。",
    en: "This tab has no pane yet. Choose what to open in it first.",
  },
  "err.workspace.focus": {
    ja: "{machine} のワークスペースに移れませんでした",
    en: "Could not switch to a workspace on {machine}",
  },
  "err.workspace.create": {
    ja: "{machine} にワークスペースを作れませんでした",
    en: "Could not create a workspace on {machine}",
  },
  "err.workspace.close": {
    ja: "{name} を閉じられませんでした",
    en: "Could not close {name}",
  },
  "err.workspace.rename": {
    ja: "{machine} のタブの名前を変えられませんでした",
    en: "Could not rename the tab on {machine}",
  },
  "err.cd.send": {
    ja: "ターミナルに cd を送れませんでした: {error}",
    en: "Could not send cd to the terminal: {error}",
  },
  "err.cd.running": {
    ja: "cd しません：プログラムの実行中",
    en: "No cd: a program is running",
  },
  "err.url.open": {
    ja: "URL を開けませんでした",
    en: "Could not open the URL",
  },
  "err.url.openWindow": {
    ja: "URL を Detached Window で開けませんでした",
    en: "Could not open the URL in a Detached Window",
  },
  "err.download.open": {
    ja: "{name} を開けませんでした",
    en: "Could not open {name}",
  },
  "err.download.reveal": {
    ja: "{name} のフォルダを表示できませんでした",
    en: "Could not show the folder of {name}",
  },
  "cannot.workspace.title": {
    ja: "ワークスペースを作れません",
    en: "Cannot create a workspace",
  },
  "cannot.tabMove.title": { ja: "タブを移せません", en: "Cannot move the tab" },
  "cannot.tabMove.noTab": {
    ja: "このワークスペースには、移すタブがありません。",
    en: "This workspace has no tab to move.",
  },
  "cannot.tabMove.noWorkspace": {
    ja: "移す先のワークスペースがありません。Workspace switcher（リーダーの w）の n で作れます。",
    en: "There is no other workspace to move it to. Create one with n in the Workspace switcher (leader w).",
  },
  "cannot.tab.disconnected": {
    ja: "{machine} につながっていません。マシンのダイアログ（リーダーの m）で、つなぎ直してください。",
    en: "Not connected to {machine}. Reconnect it in the machine dialog (m in the leader).",
  },
  "cannot.workspace.text": {
    ja: "つながっているマシンがありません。マシンのダイアログ（リーダーの m）で、つなぎ直してください。",
    en: "No machine is connected. Reconnect one in the machine dialog (m in the leader).",
  },
  "cannot.update.title": { ja: "新しい版はありません", en: "No new version" },
  "cannot.update.text": {
    ja: "更新できる新しい版は、今ありません。",
    en: "There is no new version to update to right now.",
  },
  "cannot.update.checkFailed": {
    ja: "新しい版を調べられませんでした: {error}",
    en: "Could not look for a new version: {error}",
  },
  "cannot.download.title": {
    ja: "ダウンロードしたファイルはありません",
    en: "No downloaded file",
  },
  "cannot.download.text": {
    ja: "内蔵ブラウザでダウンロードすると、右下の Notice に出ます。",
    en: "Files downloaded in the built-in browser appear in the notice at the bottom right.",
  },
  "err.machine.connect": {
    ja: "{machine} につなげませんでした\n{message}",
    en: "Could not connect to {machine}\n{message}",
  },
  "err.machine.usedByOther": {
    ja: "{machine} は別の kisui-terminal が使っています",
    en: "{machine} is used by another kisui-terminal",
  },
  "notice.shortcuts.title": {
    ja: "ショートカットの設定に間違いがあります",
    en: "The shortcut settings have mistakes",
  },
  "notice.shortcuts.text": {
    ja: "間違いのあるショートカットだけを使いません。ほかは効きます。",
    en: "Only the shortcuts with mistakes are ignored. The others work.",
  },
  "notice.localMachine.title": {
    ja: "マシンの名前 local は予約語です",
    en: "The machine name local is reserved",
  },
  "notice.localMachine.text": {
    ja: "kisui pane の --machine では、local は常に手元の PC を指すので、{machines} を --machine で選べません。別の名前を付けてください。config.toml で決めたマシンは config.toml の [[gui.machines]] で、ほかのマシンはマシンのダイアログ（{leader} m）の r で変えます。",
    en: "In kisui pane --machine, local always means this computer, so --machine cannot choose {machines}. Give it another name: in [[gui.machines]] of config.toml for a machine set there, or with r in the machine dialog ({leader} m) for the others.",
  },
  "notice.allowPaneTo.title": {
    ja: "allow_pane_to に、どのマシンの名前でもない項目があります",
    en: "Some allow_pane_to entries name no machine",
  },
  "notice.allowPaneTo.text": {
    ja: "この名前のマシンが無いので、何も許しません。マシンの名前（[[gui.machines]] の name、無ければ ssh の行き先）か、手元の PC を指す local を書いてください。",
    en: "No machine has these names, so they allow nothing. Write the name of a machine ([[gui.machines]] name, or the ssh destination when it has no name), or local for this computer.",
  },
  "notice.windowImage.title": {
    ja: "[gui.window] image の画像を使えません",
    en: "Could not use the [gui.window] image",
  },
  "notice.passkeySites.title": {
    ja: "passkey_sites に使えない項目があります",
    en: "Some passkey_sites entries are not used",
  },
  "notice.passkeySites.text": {
    ja: "次の項目は公開サフィックス（.com・.github.io のように、誰でもその下にサブドメインを持てる名前）で、他人のサイトの Cookie まで写す対象になるため使いません。ほかの項目は使います。",
    en: "These entries are public suffixes (names under which anyone can have a subdomain, such as .com or .github.io), so they would copy the cookies of other people's sites too. kisui-terminal does not use them; the other entries work.",
  },
  "notice.machine.keys": {
    ja: "{leader} m でマシンのダイアログを開き、このマシンを j・k で選んで、c でつなぎ直す、x で切る",
    en: "{leader} m opens the machine dialog; select this machine with j / k, then c to reconnect or x to disconnect",
  },
  "notice.machine.failed": {
    ja: "{machine} につながりません",
    en: "Cannot connect to {machine}",
  },
  "notice.superseded.titleBy": {
    ja: "{machine} は別の kisui-terminal に移りました（{who}）",
    en: "{machine} moved to another kisui-terminal ({who})",
  },
  "notice.superseded.title": {
    ja: "{machine} は別の kisui-terminal に移りました",
    en: "{machine} moved to another kisui-terminal",
  },
  "notice.superseded.text": {
    ja: "{machine} の作業は、あとからつないだ別の kisui-terminal に移りました。取り合いにならないよう、自動ではつなぎ直しません。「つなぎ直す」を押すとこちらに戻し、あちらの kisui-terminal が切れます。（{keys}）",
    en: 'The work on {machine} moved to another kisui-terminal that connected later. It is not reconnected automatically, so that the two do not fight over it. "Reconnect" brings it back here and disconnects the other kisui-terminal. ({keys})',
  },
  "err.tab.add": {
    ja: "{machine} にターミナルのタブを足せませんでした",
    en: "Could not add a terminal tab on {machine}",
  },
  "err.term.shell": {
    ja: "シェル {shell} は、そのマシンで実行できるファイルではありません。マシンのダイアログ（t）か設定ファイル（shell）で、そのマシンのシェルを直してください。",
    en: "The shell {shell} is not a file that can be run on that machine. Fix the shell of that machine in the machine dialog (t), or in the config file (shell).",
  },
  "err.session.notConnected": {
    ja: "{machine} につながっていません",
    en: "Not connected to {machine}",
  },
  "err.session.badReply": {
    ja: "{machine} の kisui serve の答えが、この Window の分かる形ではありませんでした",
    en: "The kisui serve of {machine} answered in a form this window does not understand",
  },
  "err.session.tooOld": {
    ja: "{machine} の kisui serve が古く、この操作に対応していません。そのマシンの kisui-terminal を新しくしてください",
    en: "The kisui serve of {machine} is too old for this. Update kisui-terminal there.",
  },
  "notice.paneGrant.title": {
    ja: "{machine} に、手元の PC のペインの操作を {until} まで許しています",
    en: "{machine} may work on panes of this computer until {until}",
  },
  "notice.paneGrant.text": {
    ja: "手元の PC にペインを作る頼みは、そのたびに聞きます。その時刻になると自分で終わります。",
    en: "You are asked each time it asks to open a pane here. It ends by itself at that time.",
  },
  "notice.allowPaneToLocal.title": {
    ja: "allow_pane_to の local は効きません",
    en: "local in allow_pane_to has no effect",
  },
  "notice.allowPaneToLocal.text": {
    ja: "手元の PC のペインの操作は、設定ファイルでは許せません。代わりに、時間を決めて許します。マシンのダイアログ（{leader} m）でマシンを選び、p を押します。",
    en: "Working on panes of this computer cannot be allowed in the config file. Allow it for a time instead: choose the machine in the machine dialog ({leader} m) and press p.",
  },
  "err.session.noKisui": {
    ja: "kisui が {machine} にありません（入れませんでした）",
    en: "kisui is not on {machine} (it was not installed)",
  },
  "cannot.workspaceContext.add.title": {
    ja: "Workspace context に足せません",
    en: "Cannot add to the Workspace context",
  },
  "cannot.workspaceContext.add.nothing": {
    ja: "足すものがありません。ブラウザのタブ（その URL を足します）か、ターミナルのタブ（キーを向けているペインのフォルダを足します）を出してから、もう一度行ってください。",
    en: "Nothing to add. Show a browser tab (its URL is added) or a terminal tab (the folder of the focused pane is added) and try again.",
  },
  "cannot.workspaceContext.title": {
    ja: "Workspace context を開けません",
    en: "Cannot open the Workspace context",
  },
  "cannot.workspaceContext.noWorkspace": {
    ja: "ワークスペースがありません。Workspace context は、ワークスペースごとに持ちます。",
    en: "There is no workspace. A Workspace context belongs to a workspace.",
  },
  "err.pane.open": {
    ja: "フォルダをペインで開けませんでした",
    en: "Could not open the folder in a pane",
  },
  "err.memo.open": {
    ja: "メモを開けませんでした",
    en: "Could not open the memo",
  },
  "err.pane.dirMissing": {
    ja: "{dir} は、そのマシンのフォルダではないので、ペインを開きませんでした",
    en: "{dir} is not a folder on that machine, so the pane was not opened",
  },
  "err.pane.dirForm": {
    ja: "{dir} は、そのマシンで開けるパス（絶対パスか、~・~/…）ではないので、ペインを開きませんでした",
    en: "{dir} is not a path that can be opened on that machine (an absolute path, ~ or ~/…), so the pane was not opened",
  },
  "err.term.dirMissing": {
    ja: "{dir} は、そのマシンのフォルダではないので、ターミナルのタブを開きませんでした",
    en: "{dir} is not a folder on that machine, so the terminal tab was not opened",
  },
  "err.term.dirForm": {
    ja: "{dir} は、そのマシンで開けるパス（絶対パスか、~・~/…）ではないので、ターミナルのタブを開きませんでした",
    en: "{dir} is not a path that can be opened on that machine (an absolute path, ~ or ~/…), so the terminal tab was not opened",
  },
  "cannot.proxy.title": {
    ja: "ここではプロキシを使えません",
    en: "Cannot use the proxy here",
  },
  "cannot.proxy.noTab": {
    ja: "先に、ターミナルかブラウザのペインを選んでください。",
    en: "Select a terminal pane or a browser pane first.",
  },
  "cannot.proxy.disconnected": {
    ja: "プロキシは {machine} の kisui serve が動かしますが、つながっていません。",
    en: "The proxy runs in kisui serve of {machine}, and it is not connected.",
  },
  "cannot.proxy.old": {
    ja: "{machine} の kisui serve は、ペインごとにプロキシに通せない古い版です。先に更新してください。",
    en: "kisui serve of {machine} is an older version that cannot send one pane through the proxy. Update it first.",
  },
  "cannot.proxy.notOn": {
    ja: "このペインは、プロキシに通していません。",
    en: "This pane is not sent through the proxy.",
  },
  "err.proxy.start": {
    ja: "プロキシを始められませんでした",
    en: "Could not start the proxy",
  },
  "err.proxy.stop": {
    ja: "プロキシを止められませんでした",
    en: "Could not stop the proxy",
  },
  "err.proxy.layers": {
    ja: "プロキシが記録する通信を切り替えられませんでした",
    en: "Could not change what the proxy records",
  },
  "err.proxy.addPane": {
    ja: "プロキシに通すターミナルのペインを足せませんでした（分けるには小さすぎることがあります）。",
    en: "Could not add a terminal pane that goes through the proxy (the pane may be too small to split).",
  },
  "cannot.proxy.noFlow": {
    ja: "先に、通信を選んでください。",
    en: "Select an exchange first.",
  },
  "cannot.proxy.notHeld": {
    ja: "先に、止めている要求（状態が || の行）を選んでください。",
    en: "Select a held request first (a row whose status is ||).",
  },
  "err.proxy.hold": {
    ja: "要求を止めるかを切り替えられませんでした",
    en: "Could not change whether requests are held",
  },
  "err.proxy.release": {
    ja: "止めている要求を流せませんでした",
    en: "Could not release the held request",
  },
  "cannot.proxy.noDetail": {
    ja: "この通信は、プロキシがもう覚えていないので、書き換えられません。",
    en: "The proxy no longer keeps this exchange, so it cannot be edited.",
  },
} as const satisfies Entries;
