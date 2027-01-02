// マシン：接続の状態、マシンの Dialog、足す・外す、kisui を入れる、ssh の質問の文。
import type { Entries } from "./entry.ts";

export const machine = {
  "status.disconnected": { ja: "つながっていません", en: "Not connected" },
  "status.attempt": { ja: "（{n} 回目）", en: " (attempt {n})" },
  "status.connectFailed": {
    ja: "つなげませんでした{attempt}",
    en: "Could not connect{attempt}",
  },
  "status.retryNow": { ja: "{n} 秒後にもう一度", en: "Retrying in {n}s" },
  "status.connecting": {
    ja: "つないでいます…{attempt}",
    en: "Connecting…{attempt}",
  },
  "status.connected.old": {
    ja: "つながっています（古い版の kisui {version} のまま）",
    en: "Connected (still on the old kisui {version})",
  },
  "status.connected": {
    ja: "つながっています（kisui {version}）",
    en: "Connected (kisui {version})",
  },
  "status.reconnecting": {
    ja: "再接続中{attempt}",
    en: "Reconnecting{attempt}",
  },
  "status.in": { ja: "{n} 秒後", en: "in {n}s" },
  "status.noKisui": { ja: "kisui がありません", en: "kisui is missing" },
  "status.installing": { ja: "kisui を入れています…", en: "Installing kisui…" },
  "status.cannotConnect": { ja: "つながりません", en: "Cannot connect" },
  "status.superseded": {
    ja: "別の kisui-terminal に移りました",
    en: "Moved to another kisui-terminal",
  },
  "status.superseded.by": {
    ja: "別の kisui-terminal に移りました（{who}）",
    en: "Moved to another kisui-terminal ({who})",
  },
  "status.switching": {
    ja: "新しい版に切り替えています",
    en: "Switching to the new version",
  },
  "status.label.connected": { ja: "接続中", en: "Connected" },
  "status.label.connecting": { ja: "つないでいます", en: "Connecting" },
  "status.label.reconnecting": { ja: "再接続中", en: "Reconnecting" },
  "status.label.installing": {
    ja: "kisui を入れています",
    en: "Installing kisui",
  },
  "client.since": { ja: "{time} から", en: "since {time}" },
  "client.join": { ja: "、", en: ", " },
  "status.handover.title": {
    ja: "{machine} の kisui を新しい版に切り替えられませんでした",
    en: "Could not switch kisui on {machine} to the new version",
  },
  "status.handover.text": {
    ja: "古い版の kisui（{version}）のまま使い続けます。ペインのシェルと画面はそのままです。",
    en: "Keeping the old kisui ({version}). The shells and screens of the panes are unchanged.",
  },
  "health.up": { ja: "つながっています", en: "Connected" },
  "health.pending": { ja: "つないでいます", en: "Connecting" },
  "health.down": { ja: "つながっていません", en: "Not connected" },
  "machineDialog.keys.micForget": "forget mic",
  "machineDialog.micAlways": {
    ja: "マイク：いつも許可",
    en: "Microphone: always allowed",
  },
  "machine.cant.micForget.none": {
    ja: "{label} には、マイクをいつも許していません。",
    en: "There is no microphone allowed always for {label}.",
  },
  "addMachine.title": "Add a remote",
  "addMachine.target": { ja: "ssh の行き先", en: "ssh destination" },
  "addMachine.targetPlaceholder": {
    ja: "~/.ssh/config のホスト、または user@host",
    en: "A host from ~/.ssh/config, or user@host",
  },
  "addMachine.candidates": {
    ja: "~/.ssh/config の候補",
    en: "Candidates from ~/.ssh/config",
  },
  "addMachine.name": { ja: "名前", en: "Name" },
  "addMachine.namePlaceholder": {
    ja: "空なら ssh の行き先",
    en: "If empty: the ssh destination",
  },
  "addMachine.connecting": { ja: "つないでいます", en: "Connecting" },
  "addMachine.busy": {
    ja: "{state}……つながったら足します。",
    en: "{state}... It is added once connected.",
  },
  "addMachine.add": "Add",
  "installCard.label": { ja: "kisui を入れるか", en: "Install kisui?" },
  "installCard.title": "Install kisui on {target}?",
  "installCard.text": {
    ja: "{target} に kisui がありません。kisui-terminal と同じ版（{version}）の kisui を GitHub Releases（{url}）から取り、{target} の {path} に入れます。",
    en: "kisui is not on {target}. It will fetch the same version as this kisui-terminal ({version}) from GitHub Releases ({url}) and install it at {path} on {target}.",
  },
  "installCard.verify": {
    ja: "取った実行ファイルは SHA-256 を確かめてから使い、合わなければ入れません。PATH の kisui には触りません。",
    en: "The downloaded executable is used only after its SHA-256 is checked; if it does not match, it is not installed. The kisui on PATH is left alone.",
  },
  "installCard.no": "Do not install",
  "installCard.yes": "Install",
  "machineDialog.fixed": { ja: "（config.toml）", en: "(config.toml)" },
  "machineDialog.terminalTabs": {
    ja: "ターミナルのタブ {n}",
    en: "Terminal tabs {n}",
  },
  "machineDialog.label": "Machines",
  "machineDialog.list": { ja: "マシンの一覧", en: "Machine list" },
  "machine.cant.rename.local": {
    ja: "{label} は名前を変えられません（「ローカル」です）",
    en: "{label} cannot be renamed (it is Local)",
  },
  "machine.cant.rename.fixed": {
    ja: "{label} は名前を変えられません（config.toml の [[gui.machines]] で決めたマシンです）",
    en: "{label} cannot be renamed (it is set in [[gui.machines]] of config.toml)",
  },
  "machine.cant.remove.local": {
    ja: "{label} は外せません（「ローカル」です）",
    en: "{label} cannot be removed (it is Local)",
  },
  "machine.cant.remove.fixed": {
    ja: "{label} は外せません（config.toml の [[gui.machines]] で決めたマシンです）",
    en: "{label} cannot be removed (it is set in [[gui.machines]] of config.toml)",
  },
  "machine.cant.disconnect.local": {
    ja: "{label} は切れません（「ローカル」です）",
    en: "{label} cannot be disconnected (it is Local)",
  },
  "machine.cant.disconnect.none": {
    ja: "{label} はつながっていません",
    en: "{label} is not connected",
  },
  "machine.cant.reconnect.up": {
    ja: "{label} はつながっています",
    en: "{label} is connected",
  },
  "machine.cant.reconnect.pending": {
    ja: "{label} は今つないでいる最中です",
    en: "{label} is connecting right now",
  },
  "machine.cant.terminal.fixed": {
    ja: "{label} の始めるフォルダとシェルは、ここでは変えられません（config.toml の [[gui.machines]] で決めたマシンです。そこに start_dir と shell を書いてください）",
    en: "The start folder and the shell of {label} cannot be changed here (it is a machine set in [[gui.machines]] of config.toml; write start_dir and shell there)",
  },
  "machine.cant.newTab.down": {
    ja: "{label} はつながっていないので、タブを作れません（c でつなぎ直せます）",
    en: "{label} is not connected, so a tab cannot be created on it. Reconnect it with c",
  },
  "machine.cant.newTab.pending": {
    ja: "{label} は今つないでいる最中なので、まだタブを作れません。つながってから Enter を押してください",
    en: "{label} is connecting right now, so a tab cannot be created on it yet. Press Enter once it is connected",
  },
  "machine.cant.newTab.noWorkspace": {
    ja: "タブを作るワークスペースがありません。Workspace switcher（リーダーの w）の n で作れます。",
    en: "There is no workspace to create the tab in. Create one with n in the Workspace switcher (leader w).",
  },
  "machineDialog.keys.newTab": "new tab",
  "machineDialog.keys.rename": "rename",
  "machineDialog.keys.remove": "remove",
  "machineDialog.keys.disconnect": "disconnect",
  "machineDialog.keys.reconnect": "reconnect",
  "machineDialog.keys.terminal": "terminal",
  "machineDialog.keys.add": "add",
  "machineDialog.foot.selected": {
    ja: "選んでいるマシン",
    en: "Selected machine",
  },
  "machineDialog.foot.list": { ja: "マシンの一覧", en: "Machine list" },
  "machineDialog.foot.typing": { ja: "名前を入力中", en: "Typing a name" },
  "machine.local": { ja: "ローカル", en: "Local" },
  "machine.fixedReason": {
    ja: "config.toml の [[gui.machines]] で決めたマシンです。ウィンドウは config.toml に書かないので、変えるには config.toml を直してください",
    en: "This machine is set in [[gui.machines]] of config.toml, which the window does not write. To change it, edit config.toml.",
  },
  "machine.err.empty": {
    ja: "ssh の行き先を入れてください",
    en: "Enter an ssh destination",
  },
  "machine.err.reserved": {
    ja: "その行き先は使えません",
    en: "That destination cannot be used",
  },
  "machine.err.long": {
    ja: "ssh の行き先が長すぎます",
    en: "The ssh destination is too long",
  },
  "machine.err.start": {
    ja: "ssh の行き先は - や @ で始められません",
    en: "An ssh destination cannot start with - or @",
  },
  "machine.err.space": {
    ja: "ssh の行き先に空白や制御文字は使えません",
    en: "An ssh destination cannot contain whitespace or control characters",
  },
  "machine.err.added": {
    ja: "{label} はもう足してあります",
    en: "{label} is already added",
  },
  "machine.err.nameTaken": {
    ja: "名前 {name} はほかのマシンで使っています",
    en: "The name {name} is used by another machine",
  },
  "machine.err.localName": {
    ja: "名前 local は手元の PC を指す予約語です（kisui pane --machine local）。別の名前を付けてください",
    en: "The name local is reserved for this computer (kisui pane --machine local). Give the machine another name",
  },
  "machine.err.connecting": {
    ja: "{label} には、今つないでいる最中です（足す Dialog か kisui machine add から）。もう一度は足しませんでした",
    en: "{label} is being connected right now (by the add dialog or by kisui machine add), so it was not added again",
  },
  "machine.err.addCancelled": {
    ja: "つながる前に足すのをやめたので、足しませんでした",
    en: "Adding the machine was stopped before it connected, so it was not added",
  },
  "machineCli.err.noMachine": {
    ja: "「{machine}」という名前か ssh の行き先の Machine がありません（Machine は {names}。kisui machine list に出ます）",
    en: 'No machine has the name or the ssh destination "{machine}" (the machines: {names}; kisui machine list prints them)',
  },
  "machineCli.err.setAndUnset": {
    ja: "始めるフォルダとシェルは、それぞれ、値か --unset のどちらか 1 つだけを付けてください",
    en: "Give a value or its --unset flag, not both, for the start folder and for the shell",
  },
  "machine.edit.exists": {
    ja: "{ssh} は config.local.toml にもうあります",
    en: "{ssh} is already in config.local.toml",
  },
  "machine.edit.missing": {
    ja: "{ssh} は config.local.toml にありません（config.toml にだけあるマシンは、ウィンドウからは変えられません）",
    en: "{ssh} is not in config.local.toml (a machine only in config.toml cannot be changed from the window)",
  },
  "machine.edit.failed": {
    ja: "config.local.toml に書けませんでした：{error}",
    en: "Could not write config.local.toml: {error}",
  },
  "machine.remove.failed": {
    ja: "{label} を外せませんでした",
    en: "Could not remove {label}",
  },
  "machine.move.failed.title": {
    ja: "ウィンドウで足したマシンを config.local.toml に移せませんでした",
    en: "Could not move the machines added in the window to config.local.toml",
  },
  "machine.move.failed.left": {
    ja: "今回は出していません：{machines}。次に起動したときに、また移します。config.local.toml の [[gui.machines]] に自分で書いてもかまいません。",
    en: "Not shown this time: {machines}. kisui-terminal tries again at the next start. You can also write them in [[gui.machines]] of config.local.toml yourself.",
  },
  "machine.move.skipped.title": {
    ja: "ウィンドウで足したマシンのうち、config.local.toml に移さなかったものがあります",
    en: "Some machines added in the window were not moved to config.local.toml",
  },
  "deleteDialog.title": "Delete {path}?",
  "deleteDialog.yes": "Delete",
  "machineDialog.granted": {
    ja: "手元の PC のペインの操作を許可中：残り {time}",
    en: "may work on panes of this computer: {time} left",
  },
  "machineDialog.keys.grant": "allow panes here",
  "machineDialog.keys.grantEnd": "end allowing",
  "machine.cant.grant.local": {
    ja: "{label} は手元の PC です。許す相手には、リモートのマシンを選んでください。",
    en: "{label} is this computer. Choose a remote machine to allow.",
  },
  "machine.cant.grantEnd.none": {
    ja: "{label} には、今は手元の PC のペインの操作を許していません。",
    en: "{label} is not allowed to work on panes of this computer now.",
  },
  "askpass.label": "ssh question",
  "askpass.machine": { ja: "接続の行き先", en: "Connecting to" },
  "askpass.prompt": {
    ja: "ssh が出した文（つなぎ先のサーバーが決められます）",
    en: "Text from ssh (the server you connect to can choose it)",
  },
  "askpass.reveal": {
    ja: "表示する（host key の確認は yes / no と打つ）",
    en: "Show what you type (type yes / no for the host key check)",
  },
  "askpass.cancel": "Cancel",
  "machineDialog.countdownSep": { ja: "・", en: " · " },
} as const satisfies Entries;
