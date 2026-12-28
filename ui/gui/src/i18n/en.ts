// 画面のアプリの文（English）。キーは en.ts と ja.ts で同じでなければならない（i18n.test.ts）。
// {名前} の形の穴は、T(key, { 名前: 値 }) で埋める。
/** 画面のアプリの文の表（英語）。キーの集まり `Key` の元。 */
export const en = {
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
  "cannot.beside.title": "Cannot place it side by side",
  "cannot.beside.detached":
    "This tab is in its own window, so no other pane can be added to it. Move it back to the Main Window first (leader, d).",
  "cannot.leave.title": "Cannot move the pane to its own tab",
  "cannot.leave.detached":
    "The panes of a tab that is in its own window cannot be split off. Bring it back to the main window first (leader, d).",
  "cannot.beside.noTab":
    "This workspace has no other tab that can be placed side by side.",
  "cannot.detach.title": "Cannot move this tab",
  "cannot.detach.noTab":
    "No tab is shown. Press n after the leader to create one.",
  "cannot.detach.offline":
    "The machine of this tab is not connected, so the tab cannot be shown in another window. Connect it first.",
  "err.detach": "Could not move the tab to a Detached Window",
  "err.attach": "Could not move the tab back to the Main Window",
  "leader.direct.group": "Shortcuts only",
  "cannot.appWindow.title": "This app has no dialog",
  "cannot.appWindow.text": "Press p after the leader for the panes.",
  "cannot.tabPanes.title": "No panes here",
  "cannot.tabPanes.noTab":
    "No tab is shown. Press n after the leader to create one.",
  "cannot.pane.none.title": "No panes here",
  "cannot.pane.none.text":
    "This workspace has no terminal tabs, so it has no panes. Open a terminal tab with n in the leader.",
  "cannot.pane.emptyTab":
    "This tab has no pane yet. Choose what to open in it first.",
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
  "shortcut.err.noKey": "No key is given",
  "shortcut.err.modifier":
    "The modifier {m} cannot be used (Cmd, Ctrl, Shift, Alt)",
  "shortcut.err.key":
    "The key {key} cannot be used (one character, Enter, Tab, Escape, Backspace, Space, the arrows (Left etc.), F1 to F12)",
  "shortcut.err.needModifier":
    "One of Cmd, Ctrl or Alt is required (a bare character would no longer reach the terminal)",
  "shortcut.err.leader": "Same as the leader key",
  "shortcut.err.noCommand": "There is no command {command}",
  "shortcut.err.twice": "The same key is written twice",
  "place.row.nextPrev": "Next / previous row",
  "place.row.firstLast": "First / last row",
  "place.row.rename": "Rename",
  "place.row.keyList": "Key list",
  "place.video.title": "Video",
  "place.video.lead": "Keys that work only inside a video.",
  "place.video.play": "Play / pause",
  "place.video.seek5": "Back / forward 5 seconds",
  "place.video.seek10": "Back / forward 10 seconds",
  "place.video.mute": "Mute / unmute",
  "place.video.backTerminal": "Back to the terminal",
  "place.image.title": "Image",
  "place.image.lead": "Keys that work only inside an image.",
  "place.image.zoomIn": "Zoom in",
  "place.image.zoomOut": "Zoom out",
  "place.image.reset": "Back to the original size",
  "place.image.pan": "Move the visible area",
  "place.image.backTerminal": "Back to the terminal",
  "place.machines.title": "Machine dialog",
  "place.machines.lead":
    "Keys that work only inside the machine dialog opened by m in the leader.",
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
  "place.list.lead": "Keys that work only inside a candidate or history list.",
  "place.list.step": "Select the next / previous row",
  "place.bookmarks.title": "Bookmarks",
  "place.bookmarks.lead":
    "Keys in the bookmark list (B in the dialog of a in the leader, on a browser tab). Type to filter by title or URL.",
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
  "bookmarks.foot.selected": "Selected bookmark",
  "history.keys.paste": "paste",
  "history.keys.copy": "copy",
  "place.settings.title": "Settings",
  "place.settings.lead":
    "Keys that work only inside the settings dialog (, in the leader).",
  "place.settings.section": "Go to the 1st–4th section",
  "place.settings.step": "Previous / next value",
  "place.settings.choose": "Next value, edit, or open",
  "place.settings.reset": "Back to the value before the change",
  "place.settings.restart": "Restart kisui-terminal (when a change needs it)",
  "place.shortcuts.title": "Shortcuts",
  "place.shortcuts.lead":
    "Keys that work only inside the Shortcuts dialog, opened from the settings.",
  "place.shortcuts.add": "Add a Shortcut",
  "place.shortcuts.choose": "Change its operation",
  "place.shortcuts.remove": "Remove / turn off / back to the default",
  "place.picker.title": "Selection dialog",
  "place.picker.lead":
    "Keys in a dialog that asks you to choose one row (a machine, a workspace, a kind, a character).",
  "place.picker.choose": "Choose the selected row",
  "place.picker.cancel": "Cancel without choosing",
  "place.dbPicker.title": "DB connection dialog",
  "place.dbPicker.lead":
    "Keys in the dialog that lists the DB connections of every connected machine. Adding, editing and removing write config.local.toml of this PC.",
  "place.dbPicker.open": "Open a DB tab on the selected connection",
  "place.dbPicker.add": "Add a connection to this PC",
  "place.dbPicker.edit": "Edit the selected connection",
  "place.dbPicker.remove": "Delete the selected connection",
  "place.switcher.title": "Workspace switcher: workspace column",
  "place.switcher.lead":
    "Keys that work while the left (workspace) column has the keys. You can also reorder by dragging the grip at the left of a row.",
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
    "Keys that work while the right (tab) column has the keys. You can also drag a tab row by its grip over a workspace on the left to move it there.",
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
  "place.history.lead": "Keys in the clipboard history dialog. Type to filter.",
  "place.history.paste":
    "Paste the selected entry (or put it back on the clipboard when there is nowhere to paste)",
  "place.history.putBack": "Put the selected entry back on the clipboard",
  "status.disconnected": "Not connected",
  "err.workspace.focus": "Could not switch to a workspace on {machine}",
  "err.workspace.create": "Could not create a workspace on {machine}",
  "err.workspace.close": "Could not close {name}",
  "err.workspace.rename": "Could not rename the tab on {machine}",
  "err.cd.send": "Could not send cd to the terminal: {error}",
  "err.cd.running": "No cd: a program is running",
  "err.url.open": "Could not open the URL",
  "err.url.scheme": "Only http and https URLs can be opened: {url}",
  "err.url.otherMachine":
    "A program on a remote machine can open only the localhost of its own machine: {url}",
  "err.url.fromPage":
    "A page cannot open the localhost of a remote machine by itself: {url} (to open it, enter it in the URL bar)",
  "err.url.proxyMachine":
    "This tab is recording the traffic of its own machine, so it cannot open the localhost of another machine: {url} (open it in a new tab)",
  "err.url.openWindow": "Could not open the URL in a Detached Window",
  "err.download.open": "Could not open {name}",
  "err.download.reveal": "Could not show the folder of {name}",
  "err.browser.cookieMismatch":
    "Some cookies copied from the external browser were not stored in the built-in browser as sent",
  "button.close": "Close",
  "download.done.title": "Downloaded",
  "download.done.text":
    "{name} ({dir}). {leader} i o to open it, i f to show the folder",
  "download.reveal": "Show the folder",
  "download.open": "Open",
  "download.failed.title": "Could not download",
  "cannot.browser.noTab.title": "No browser tab is shown",
  "cannot.browser.noTab.text":
    "Show a tab with t in the leader, or open a new one with n.",
  "cannot.browser.newTab.title": "No page is open in this tab",
  "cannot.browser.newTab.text":
    "This tab is still the new tab page. Open a page first.",
  "cannot.browser.login.title": "Cannot log in from the external browser",
  "cannot.browser.login.notAllowed":
    "{host} is not in [gui.browser] passkey_sites. Add the site there and restart kisui-terminal to log in to it from the external browser.",
  "cannot.browser.login.noSites":
    "No site is in [gui.browser] passkey_sites. Add the site there and restart kisui-terminal to log in to it from the external browser.",
  "cannot.browser.login.incognito":
    "A private tab cannot log in from the external browser (the copied cookies would stay in the external browser).",
  "cannot.browser.open.title": "Cannot open a tab",
  "cannot.browser.open.text":
    "There is no workspace. A tab opens under a workspace.",
  "err.page.open": "Could not open the page",
  "cannot.workspace.title": "Cannot create a workspace",
  "cannot.tabMove.title": "Cannot move the tab",
  "cannot.tabMove.noTab": "This workspace has no tab to move.",
  "cannot.tabMove.noWorkspace":
    "There is no other workspace to move it to. Create one with n in the Workspace switcher (leader w).",
  "cannot.tab.disconnected":
    "Not connected to {machine}. Reconnect it in the machine dialog (m in the leader).",
  "cannot.workspace.text":
    "No machine is connected. Reconnect one in the machine dialog (m in the leader).",
  "cannot.update.title": "No new version",
  "cannot.update.text": "There is no new version to update to right now.",
  "cannot.update.checkFailed": "Could not look for a new version: {error}",
  "cannot.download.title": "No downloaded file",
  "cannot.download.text":
    "Files downloaded in the built-in browser appear in the notice at the bottom right.",
  "err.machine.connect": "Could not connect to {machine}\n{message}",
  "err.machine.usedByOther": "{machine} is used by another kisui-terminal",
  "notice.shortcuts.title": "The shortcut settings have mistakes",
  "notice.shortcuts.text":
    "Only the shortcuts with mistakes are ignored. The others work.",
  "notice.localMachine.title": "The machine name local is reserved",
  "notice.localMachine.text":
    "In kisui pane --machine, local always means this computer, so --machine cannot choose {machines}. Give it another name: in [[gui.machines]] of config.toml for a machine set there, or with r in the machine dialog ({leader} m) for the others.",
  "notice.allowPaneTo.title": "Some allow_pane_to entries name no machine",
  "notice.allowPaneTo.text":
    "No machine has these names, so they allow nothing. Write the name of a machine ([[gui.machines]] name, or the ssh destination when it has no name), or local for this computer.",
  "notice.windowImage.title": "Could not use the [gui.window] image",
  "notice.passkeySites.title": "Some passkey_sites entries are not used",
  "notice.passkeySites.text":
    "These entries are public suffixes (names under which anyone can have a subdomain, such as .com or .github.io), so they would copy the cookies of other people's sites too. kisui-terminal does not use them; the other entries work.",
  "button.disconnect": "Disconnect",
  "notice.machine.keys":
    "{leader} m opens the machine dialog; select this machine with j / k, then c to reconnect or x to disconnect",
  "notice.machine.failed": "Cannot connect to {machine}",
  "button.reconnect": "Reconnect",
  "notice.superseded.titleBy":
    "{machine} moved to another kisui-terminal ({who})",
  "notice.superseded.title": "{machine} moved to another kisui-terminal",
  "notice.superseded.text":
    'The work on {machine} moved to another kisui-terminal that connected later. It is not reconnected automatically, so that the two do not fight over it. "Reconnect" brings it back here and disconnects the other kisui-terminal. ({keys})',
  "status.attempt": " (attempt {n})",
  "status.connectFailed": "Could not connect{attempt}",
  "status.retryNow": "Retrying in {n}s",
  "status.connecting": "Connecting…{attempt}",
  "status.connected.old": "Connected (still on the old kisui {version})",
  "status.connected": "Connected (kisui {version})",
  "status.reconnecting": "Reconnecting{attempt}",
  "status.in": "in {n}s",
  "status.noKisui": "kisui is missing",
  "status.installing": "Installing kisui…",
  "status.cannotConnect": "Cannot connect",
  "status.superseded": "Moved to another kisui-terminal",
  "status.superseded.by": "Moved to another kisui-terminal ({who})",
  "status.switching": "Switching to the new version",
  "status.label.connected": "Connected",
  "status.label.connecting": "Connecting",
  "status.label.reconnecting": "Reconnecting",
  "status.label.installing": "Installing kisui",
  "client.since": "since {time}",
  "client.join": ", ",
  "status.handover.title":
    "Could not switch kisui on {machine} to the new version",
  "status.handover.text":
    "Keeping the old kisui ({version}). The shells and screens of the panes are unchanged.",
  "health.up": "Connected",
  "health.pending": "Connecting",
  "health.down": "Not connected",
  "sidebar.workspaces": "Workspaces",
  "sidebar.rename": "Rename",
  "sidebar.newWorkspace": "New workspace",
  "sidebar.machineHealth": "{machine}: {health}",
  "sidebar.nameLabel": "Workspace name",
  "sidebar.tabNameLabel": "Tab name",
  "sidebar.namePlaceholder": "If empty: {auto}",
  "sidebar.renameBand": "Rename {title}",
  "sidebar.closeBand": "Close {title}",
  "sidebar.closeWorkspace": "Close workspace",
  "sidebar.switchWorkspace": "Switch workspace ({leader}, then w)",
  "sidebar.switchWorkspaceFrom": "{title}: switch workspace",
  "sidebar.noFocus": "No workspace selected",
  "sidebar.tabsOf": "Tabs of {title}",
  "sidebar.incognito": "Private",
  "sidebar.detached": "Detached",
  "sidebar.detached.tip":
    "This tab is shown in a Detached Window. Selecting it brings that window to the front (leader d moves it back)",
  "sidebar.pageAsk": "Question",
  "sidebar.pageAsk.tip":
    "The page is waiting for your answer (alert, confirm or prompt). It does not go on until you answer",
  "sidebar.proxied": "Proxy",
  "sidebar.proxied.tip":
    "A pane of this tab goes through the recording proxy (leader x s stops it)",
  "sidebar.closeTabLabel": "Close the tab {title}",
  "sidebar.closeTabLabelIncognito": "Close the private tab {title}",
  "sidebar.closeTab": "Close tab",
  "sidebar.addTab": "Add a tab",
  "sidebar.addTabTo": "Add a tab to {title}",
  "sidebar.renameTab": "Rename tab",
  "sidebar.renameTabLabel": "Rename the tab {title}",
  "err.tab.add": "Could not add a terminal tab on {machine}",
  "app.detachedUrl":
    "This window cannot open it in a browser. Move the tab back to the main window to open it.",
  "pane.kept.title": "The pane was not closed",
  "pane.kept.unsaved":
    "It has unsaved changes. Close it once more, and the pane asks what to do with them.",
  "pane.kept.failed":
    "The machine did not answer. Try again once the window is connected.",
  // ---- 確かめる問い（ConfirmInline・ConfirmCard。ui-kit/components/confirmKey.ts）----
  "confirm.no": "Cancel",
  "confirm.deny": "Do not allow",
  "confirm.close": "Close?",
  "confirm.closeLabel": "Close {name}? y: close, n: keep",
  "confirm.delete": "Delete?",
  "confirm.deleteLabel": "Delete {name}? y: delete, n: keep",
  "confirm.remove": "Remove?",
  "confirm.removeLabel": "Remove {name} from the list? y: remove, n: keep",
  "confirm.keys.close": "close",
  "confirm.keys.delete": "delete",
  "confirm.keys.remove": "remove",
  "confirm.keys.no": "keep",
  "confirm.foot.asking": "Asking",
  "closeCard.workspace": "Close the workspace?",
  "closeCard.tab": "Close the tab?",
  "closeCard.pane": "Close the pane?",
  "closeCard.running": "End the running programs?",
  "closeCard.unsaved": "Discard unsaved changes?",
  "closeCard.held": "Discard the {what}?",
  "closeCard.yes": "Close",
  "closeCard.yes.end": "End them and close",
  "closeCard.yes.discard": "Discard and close",
  "closeCard.text":
    "Closing {name} closes all its tabs and ends their terminals.",
  "closeCard.running.unnamed":
    "A program is running in this pane. Closing it ends the program.",
  "closeCard.running.text":
    "A program is running in {name}. Closing it ends the program.",
  "closeCard.unsaved.text":
    "An app in {name} has unsaved changes. Closing it loses them, and ends any running programs.",
  "closeCard.held.text": "{name} has {what}. It is lost when you close.",
  "closeLoss.running": "This also ends the running programs",
  "closeLoss.unsaved": "Unsaved changes will be lost",
  "closeLoss.held": "{what} will be lost",
  "transfer.kind.regular": "file",
  "transfer.kind.directory": "directory",
  "transfer.kind.symlink": "link",
  "transfer.label": "File transfer",
  "transfer.write.title": "Receive files?",
  "transfer.write.direction":
    "Direction: a program in the terminal → this machine (written here)",
  "transfer.write.ask":
    "A program in the terminal is trying to write files to the following directory on this machine. A program on an ssh host can make the same request. If you do not recognize it, do not allow it.",
  "transfer.write.destination": "Destination: {path}",
  "transfer.write.note":
    "Which files arrive is known only after you allow it. Nothing is written outside this directory. A file with the same name is not overwritten, and no links are created.",
  "transfer.read.title": "Send files from this machine?",
  "transfer.read.direction":
    "Direction: this machine → a program in the terminal (read from here)",
  "transfer.read.ask":
    "A program in the terminal is trying to read the following files on this machine. A program on an ssh host can make the same request. If you do not recognize it, do not allow it.",
  "transfer.read.item": "{path} ({kind})",
  "transfer.read.itemSize": "{path} ({kind}, {size})",
  "transfer.read.list": "Files to send",
  "transfer.read.total": "{files} files, {size} in total",
  "mic.label": "Microphone",
  "mic.title": "Use the microphone?",
  "mic.ask":
    'A program{program} in the tab "{tab}" of the machine {machine} wants to record with the microphone of this computer.',
  "mic.program": " ({name})",
  "mic.send":
    "If you allow it, the sound of the microphone goes to {machine} only while it records. While it records, the tab shows MIC.",
  "mic.alwaysNote":
    'With "Always allow on {machine}", you are not asked again on {machine}. Undo it in the Machine Dialog.',
  "mic.once": "Allow once",
  "mic.always": "Always allow on {machine}",
  "mic.err.unavailable": "this window cannot record from a microphone",
  "mic.err.declined": "the user did not allow the microphone",
  "mic.err.open": "the microphone could not be opened: {reason}",
  "sidebar.mic": "MIC",
  "sidebar.mic.tip":
    "A program in this tab is recording from this computer's microphone",
  "machineDialog.keys.micForget": "forget mic",
  "machineDialog.micAlways": "Microphone: always allowed",
  "place.machines.micForget":
    "Ask again before the machine uses the microphone of this computer",
  "machine.cant.micForget.none":
    "There is no microphone allowed always for {label}.",
  "transfer.allow": "Allow",
  "keys.label": "Key list",
  "keys.lead":
    "Press {leader}, then the keys on the left in order (Esc leaves, Backspace goes up one level). The shortcuts on the right work in one press, without {leader}.",
  "keys.col.after": "After {leader}",
  "keys.col.action": "Action",
  "keys.col.shortcut": "Shortcut",
  "keys.outside":
    "{key} opens a small clipboard history window from outside kisui-terminal.",
  "mascot.unusable": "{name} cannot be used. {error}",
  "mascot.label": "Character",
  "mascot.title": "Choose a character",
  "mascot.loading": "Loading",
  "mascot.none":
    "There are no characters. Put a folder for each character (mascot.toml and images) in {root}.",
  "mascot.listLabel": "Characters",
  "mascot.current": "(in use)",
  "mascot.rowUnusable": "Cannot be used",
  "button.cancel": "Cancel",
  "button.cancelAlt": "Cancel",
  "addMachine.title": "Add a remote",
  "addMachine.target": "ssh destination",
  "addMachine.targetPlaceholder": "A host from ~/.ssh/config, or user@host",
  "addMachine.candidates": "Candidates from ~/.ssh/config",
  "addMachine.name": "Name",
  "addMachine.namePlaceholder": "If empty: the ssh destination",
  "addMachine.connecting": "Connecting",
  "addMachine.busy": "{state}... It is added once connected.",
  "addMachine.add": "Add",
  "installCard.label": "Install kisui?",
  "installCard.title": "Install kisui on {target}?",
  "installCard.text":
    "kisui is not on {target}. It will fetch the same version as this kisui-terminal ({version}) from GitHub Releases ({url}) and install it at {path} on {target}.",
  "installCard.verify":
    "The downloaded executable is used only after its SHA-256 is checked; if it does not match, it is not installed. The kisui on PATH is left alone.",
  "installCard.no": "Do not install",
  "installCard.yes": "Install",
  "history.label": "Clipboard history",
  "history.filterPlaceholder": "Type to filter",
  "history.filter": "Filter",
  "history.copied": "Copied",
  "history.list": "History",
  "machineDialog.fixed": "(config.toml)",
  "machineDialog.terminalTabs": "Terminal tabs {n}",
  "machineDialog.label": "Machines",
  "machineDialog.list": "Machine list",
  "machine.cant.rename.local": "{label} cannot be renamed (it is Local)",
  "machine.cant.rename.fixed":
    "{label} cannot be renamed (it is set in [[gui.machines]] of config.toml)",
  "machine.cant.remove.local": "{label} cannot be removed (it is Local)",
  "machine.cant.remove.fixed":
    "{label} cannot be removed (it is set in [[gui.machines]] of config.toml)",
  "machine.cant.disconnect.local":
    "{label} cannot be disconnected (it is Local)",
  "machine.cant.disconnect.none": "{label} is not connected",
  "machine.cant.reconnect.up": "{label} is connected",
  "machine.cant.reconnect.pending": "{label} is connecting right now",
  "machine.cant.terminal.fixed":
    "The start folder and the shell of {label} cannot be changed here (it is a machine set in [[gui.machines]] of config.toml; write start_dir and shell there)",
  "termSettings.title": "Terminal settings",
  "termSettings.save": "Save",
  "termSettings.lead":
    "The folder a new terminal of {machine} starts in, and its shell. Both are paths on that machine (~ is its home folder). An empty field keeps the setting of that machine itself. It is used from the next terminal you open.",
  "termSettings.startDir": "Start folder",
  "termSettings.startDirPlaceholder":
    "~/work (if empty: start_dir of that machine, or its home folder)",
  "termSettings.shell": "Shell",
  "termSettings.shellPlaceholder":
    "/usr/bin/fish (if empty: the shell of that machine, $SHELL)",
  "termSettings.err.startDir":
    "Write the start folder as an absolute path, or as a path that starts with ~",
  "termSettings.err.shell":
    "Write the shell as the absolute path of its file, or as a path that starts with ~/ (arguments cannot be written)",
  "termSettings.err.control": "A path cannot have a control character",
  "termSettings.err.notDir":
    "{path} is not a folder that exists on this computer",
  "termSettings.err.notExec":
    "{path} is not a file that can be run on this computer",
  "err.term.shell":
    "The shell {shell} is not a file that can be run on that machine. Fix the shell of that machine in the machine dialog (t), or in the config file (shell).",
  "machine.cant.newTab.down":
    "{label} is not connected, so a tab cannot be created on it. Reconnect it with c",
  "machine.cant.newTab.pending":
    "{label} is connecting right now, so a tab cannot be created on it yet. Press Enter once it is connected",
  "machine.cant.newTab.noWorkspace":
    "There is no workspace to create the tab in. Create one with n in the Workspace switcher (leader w).",
  "machineDialog.keys.newTab": "new tab",
  "machineDialog.keys.rename": "rename",
  "machineDialog.keys.remove": "remove",
  "machineDialog.keys.disconnect": "disconnect",
  "machineDialog.keys.reconnect": "reconnect",
  "machineDialog.keys.terminal": "terminal",
  "machineDialog.keys.add": "add",
  "machineDialog.foot.selected": "Selected machine",
  "machineDialog.foot.list": "Machine list",
  "machineDialog.foot.typing": "Typing a name",
  "machine.local": "Local",
  "machine.fixedReason":
    "This machine is set in [[gui.machines]] of config.toml, which the window does not write. To change it, edit config.toml.",
  "machine.err.empty": "Enter an ssh destination",
  "machine.err.reserved": "That destination cannot be used",
  "machine.err.long": "The ssh destination is too long",
  "machine.err.start": "An ssh destination cannot start with - or @",
  "machine.err.space":
    "An ssh destination cannot contain whitespace or control characters",
  "machine.err.added": "{label} is already added",
  "machine.err.nameTaken": "The name {name} is used by another machine",
  "machine.err.localName":
    "The name local is reserved for this computer (kisui pane --machine local). Give the machine another name",
  "machine.err.connecting":
    "{label} is being connected right now (by the add dialog or by kisui machine add), so it was not added again",
  "machine.err.addCancelled":
    "Adding the machine was stopped before it connected, so it was not added",
  "machineCli.err.noMachine":
    'No machine has the name or the ssh destination "{machine}" (the machines: {names}; kisui machine list prints them)',
  "machineCli.err.setAndUnset":
    "Give a value or its --unset flag, not both, for the start folder and for the shell",
  "machine.edit.exists": "{ssh} is already in config.local.toml",
  "machine.edit.missing":
    "{ssh} is not in config.local.toml (a machine only in config.toml cannot be changed from the window)",
  "machine.edit.failed": "Could not write config.local.toml: {error}",
  "machine.remove.failed": "Could not remove {label}",
  "machine.move.failed.title":
    "Could not move the machines added in the window to config.local.toml",
  "machine.move.failed.left":
    "Not shown this time: {machines}. kisui-terminal tries again at the next start. You can also write them in [[gui.machines]] of config.local.toml yourself.",
  "machine.move.skipped.title":
    "Some machines added in the window were not moved to config.local.toml",
  "treeMenu.copyName": "Copy the name",
  "treeMenu.copyRel": "Copy the relative path",
  "treeMenu.copyAbs": "Copy the absolute path",
  "treeMenu.newFile": "New file",
  "treeMenu.newDir": "New folder",
  "treeMenu.rename": "Rename",
  "treeMenu.delete": "Delete",
  "treeMenu.cd": "cd here in the terminal",
  "clipboardAsk.label": "Clipboard read",
  "clipboardAsk.title": "Allow reading the clipboard?",
  "clipboardAsk.text":
    "A program in the terminal is trying to read what is on the clipboard of this machine. A program on an ssh host can make the same request. If you do not recognize it, do not allow it.",
  "clipboardAsk.kinds": "Requested types: {kinds}",
  "clipboardAsk.allow": "Allow reading",
  "clipboardAsk.history.title": "Allow reading the clipboard history?",
  "clipboardAsk.history.text":
    'A command in a pane of the tab "{tab}" on this machine (kisui clipboard history) is trying to read the clipboard history: the text copied before, which can include passwords. If you did not ask for it, do not allow it.',
  "clipboardAsk.history.range":
    "It gets every text kept in the history (up to the last 20), each in full.",
  "history.ago.now": "just now",
  "history.ago.minutes": "{n} min ago",
  "history.ago.hours": "{n} h ago",
  "history.empty.failed": "Could not read the history",
  "history.empty.loading": "Loading",
  "history.empty.none": "There is no history yet",
  "history.empty.noMatch": "Nothing matches",
  "picker.label": "Machine for the new workspace",
  "picker.title": "On which machine do you want to create the workspace?",
  "picker.foot.machine": "Machine for the workspace",
  "kindPicker.foot.kind": "Kind of workspace",
  "tabMove.foot.to": "Workspace to move the tab to",
  "mascot.foot.mascot": "Mascot",
  "db.export.foot.format": "Format and destination",
  "switcher.label": "Switch workspace",
  "switcher.title": "Workspaces",
  "switcher.tabCount": "Tabs: {n}",
  "switcher.noTabs": "No tabs",
  "switcher.empty": "No workspaces",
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
  "switcher.foot.ws": "Workspace",
  "switcher.foot.tab": "Tab",
  "switcher.foot.hold": "Moving a tab",
  "switcher.foot.typing": "Typing a name",
  "switcher.dropHere": "goes to the end →",
  "termWindow.label": "Panes of this tab",
  "termWindow.title": "Panes",
  "termWindow.empty":
    "The panes of this tab cannot be shown because its machine is not connected.",
  "termWindow.kind.terminal": "Terminal",
  "termWindow.kind.video": "Video",
  "termWindow.kind.app": "App ({app})",
  "termWindow.kind.image": "Image",
  "termWindow.kind.pdf": "PDF",
  "termWindow.kind.browser": "Browser",
  "termWindow.kind.db": "DB",
  "termWindow.focused": "focused",
  "termWindow.hidden": "hidden",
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
  "termWindow.foot.pane": "Selected pane",
  "termWindow.foot.tab": "This tab",
  "termWindow.foot.split": "Split direction",
  "termWindow.foot.what": "What to open",
  "termWindow.note.split": "Choose the direction to split with h j k l.",
  "termWindow.note.split.what":
    "Opens {what} next to the pane. Choose the direction with h j k l.",
  "termWindow.what.terminal": "a terminal",
  "termWindow.what.browser": "a browser page",
  "termWindow.what.incognito": "an incognito browser page",
  "termWindow.what.db": "a database",
  "termWindow.what.tab": "another tab",
  "besidePick.label": "Tab to show here",
  "besidePick.title": "Show which tab here?",
  "besidePick.foot": "Tab to show here",
  "resizeBar.title.panes": "Resize mode",
  "resizeBar.title.sidebar": "Sidebar resize",
  "resizeBar.keys.move": "move",
  "resizeBar.keys.width": "width",
  "resizeBar.keys.tabsHeight": "tabs height",
  "resizeBar.keys.next": "next border",
  "resizeBar.keys.reset": "reset",
  "resizeBar.keys.exit": "exit",
  "resizeBar.what.panes": "the borders between the panes of this tab",
  "resizeBar.what.sidebar": "the sidebar width and the border below the tabs",
  "termWindow.note.leave":
    "This pane is not next to a different kind of pane, so it cannot be moved out.",
  "termWindow.note.resize":
    "This tab has only one pane, so there is no border to move.",
  "termWindow.note.zoom":
    "This tab has only one pane, so there is no pane to hide.",
  "place.termWindow.title": "Panes dialog",
  "place.termWindow.lead":
    "Opened with p in the leader, whichever app has the keys. Select a pane on the map, then act on it.",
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
  "dbWindow.label": "Result tabs of this database tab",
  "dbWindow.list": "Result tabs",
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
  "dbWindow.foot.selected": "Selected",
  "dbWindow.foot.tab": "This DB tab",
  "dbPicker.keys.add": "add",
  "dbPicker.keys.edit": "edit",
  "dbPicker.keys.remove": "delete",
  "dbPicker.foot.selected": "Selected connection",
  "dbPicker.foot.list": "Connections of this PC",
  "dbWindow.offline": "Not connected",
  "dbWindow.running": "Running a SQL",
  "dbWindow.treeLoading": "Loading the schema tree…",
  "dbWindow.treeError": "Could not read the schema tree: {error}",
  "dbWindow.empty":
    "There are no result tabs yet. Press {key} in the SQL input to run a SQL; its result goes to a result tab.",
  "dbWindow.shown": "shown",
  "dbWindow.preview": "preview",
  "dbWindow.state.running": "Running",
  "dbWindow.state.cancelled": "Cancelled",
  "dbWindow.state.error": "Failed",
  "dbWindow.state.errorCode": "Failed ({code})",
  "dbWindow.state.none": "No result yet",
  "dbWindow.note.noResult": "There is no result tab.",
  "dbWindow.note.notRunning": "No SQL is running.",
  "place.dbWindow.title": "Database tab dialog",
  "place.dbWindow.lead":
    "Opened with a in the leader while a database pane has the keys. Select a result tab, then act on it, or act on the whole tab.",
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
  "browserWindow.label": "This browser tab",
  "browserWindow.list": "Actions on this page",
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
  "browserWindow.foot.nav": "Navigate",
  "browserWindow.foot.page": "This page",
  "browserWindow.newTabTitle": "New tab",
  "browserWindow.incognito": "Private",
  "browserWindow.loading": "Loading {percent}%",
  "browserWindow.loadFailed": "Could not load",
  "browserWindow.proxy": "Recording traffic",
  "browserWindow.zoom": "Zoom {percent}%",
  "browserWindow.why.noPage": "No page is open in this tab yet",
  "browserWindow.why.noBack": "Nothing to go back to",
  "browserWindow.why.noForward": "Nothing to go forward to",
  "browserWindow.why.notZoomed": "Already at the original size",
  "browserWindow.why.notLoading": "The page is not loading",
  "place.browserWindow.title": "Browser tab dialog",
  "place.browserWindow.lead":
    "Opened with a in the leader while a browser pane has the keys. Shows the state of the page; select an action and press Enter, or press its key.",
  "place.browserWindow.select":
    "Select the next or previous action (skips the ones that cannot be done now)",
  "place.browserWindow.run": "Do the selected action",
  "tabMove.label": "Workspace to move the tab to",
  "tabMove.title": "Move “{title}” to which workspace?",
  "kindPicker.label": "Kind of the new workspace",
  "kindPicker.title": "What do you want to create the workspace with?",
  "kindPicker.terminal": "Terminal",
  "kindPicker.browser": "Browser",
  "deleteDialog.title": "Delete {path}?",
  "deleteDialog.yes": "Delete",
  "newTab.name": "New tab",
  "newTab.title": "New tab",
  "newTab.incognito": "New private tab",
  "newTab.incognito.note":
    "Pages opened in this tab leave no login or data on disk.",
  "newTab.search": "Search or enter a URL",
  "newTab.hint":
    "Enter opens (a URL, or a Google search), or opens / closes a folder · ↓ ↑ (Ctrl+J/K) pick a bookmark · typing filters bookmarks",
  "newTab.bookmarks": "Bookmarks",
  "newTab.empty.none":
    "No bookmarks yet. Add a page you are viewing with {leader} a b.",
  "urlBar.label": "Address bar",
  "urlBar.loading": "Loading",
  "urlBar.placeholder": "Search or type a URL",
  "urlBar.invalid":
    "Only http and https URLs can be opened (not ones with a user name or password)",
  "rename.name": "Name",
  "rename.placeholder": "If empty: {fallback}",
  "err.session.notConnected": "Not connected to {machine}",
  "err.session.badReply":
    "The kisui serve of {machine} answered in a form this window does not understand",
  "err.session.tooOld":
    "The kisui serve of {machine} is too old for this. Update kisui-terminal there.",
  "paneRelay.err.noMachine":
    'No machine is named "{machine}" (machines: {machines})',
  "paneRelay.err.timeout":
    "{machine} did not answer in time (the request may still be done there)",
  "paneRelay.err.localNotGranted":
    "The panes of {from} may not reach this computer (local) now. Only the person at the window can allow it, and only for a time: in the machine dialog, choose {from} and press p. Ask the user to do that.",
  "paneRelay.err.refused": "The person at the window did not allow it.",
  "paneGrant.err.format": "Write a time such as 30m, 1h or 1h30m.",
  "paneGrant.err.max": "At most 8h.",
  "paneGrant.title": "Allow panes on this computer",
  "paneGrant.lead":
    "For the time below, the commands in the panes of {machine} (kisui pane … --machine local) may work on panes of this computer. Each time they ask to open a pane here, you are asked. When the time is over, this ends by itself; P in the machine dialog ends it earlier. It is kept only while this window is open.",
  "paneGrant.time": "Time (30m, 1h, 1h30m; at most 8h)",
  "paneGrant.allow": "Allow",
  "paneGrant.end": "End now",
  "machineDialog.granted": "may work on panes of this computer: {time} left",
  "machineDialog.keys.grant": "allow panes here",
  "machineDialog.keys.grantEnd": "end allowing",
  "place.machines.grant":
    "Allow the panes of the machine to work on panes of this computer, for a time",
  "place.machines.grantEnd": "End that before the time",
  "machine.cant.grant.local":
    "{label} is this computer. Choose a remote machine to allow.",
  "machine.cant.grantEnd.none":
    "{label} is not allowed to work on panes of this computer now.",
  "paneApproval.label": "A request from another machine",
  "paneApproval.title.open": "Open a pane on this computer?",
  "paneApproval.title.op": "Let this through to a pane of this computer?",
  "paneApproval.lead.open":
    "A command in a pane of {machine} asks to open a terminal tab on this computer. What it runs, and what is sent to it later, runs on this computer as you.",
  "paneApproval.lead.op":
    "A command in a pane of {machine} asks this for the pane {pane} of this computer.",
  "paneApproval.field.workspace": "Workspace",
  "paneApproval.field.workspaceNew": "Workspace (new)",
  "paneApproval.field.name": "Name of the pane",
  "paneApproval.field.cwd": "Folder",
  "paneApproval.field.command": "Command",
  "paneApproval.shell": "(a shell)",
  "paneApproval.startDir": "(the start folder of this computer)",
  "paneApproval.op.send": "Type this text and press Enter",
  "paneApproval.op.keys": "Press these keys",
  "paneApproval.op.read": "Read what its screen shows",
  "paneApproval.op.close": "Close it (what runs in it ends)",
  "paneApproval.note":
    "The command, the names and the text were chosen on that machine. The name of the machine above is the one this window knows.",
  "paneApproval.allow": "Allow",
  "paneApproval.allowQuiet": "Allow, do not ask for this pane",
  "paneApproval.allowAsk": "Allow, ask each time",
  "notice.paneGrant.title":
    "{machine} may work on panes of this computer until {until}",
  "notice.paneGrant.text":
    "You are asked each time it asks to open a pane here. It ends by itself at that time.",
  "notice.allowPaneToLocal.title": "local in allow_pane_to has no effect",
  "notice.allowPaneToLocal.text":
    "Working on panes of this computer cannot be allowed in the config file. Allow it for a time instead: choose the machine in the machine dialog ({leader} m) and press p.",
  "paneRelay.err.notAllowed":
    'The panes of {from} may not reach the machine "{machine}" with --machine. To allow it, write allow_pane_to = ["{machine}"] in the [[gui.machines]] entry of {from}, in the config file of the computer the window runs on, and start kisui-terminal again.',
  "windowRun.err.unknown":
    "This version of the window cannot do {command}. Update kisui-terminal.",
  "windowRun.err.arg": "The request has no usable argument {name}.",
  "windowRun.err.localOnly":
    "{command} can be asked only from a pane of the computer the window runs on, not from a pane of a remote machine.",
  "globalCli.err.noNotified":
    "No pane has shown a notification yet (or that pane is gone)",
  "globalCli.err.otherDownload":
    'The last downloaded file is "{last}", not "{name}", so nothing was opened. Check the name and give it again.',
  "clipboardCli.err.denied":
    "The clipboard history was not read, because it was not allowed in kisui-terminal",
  "proxyCli.err.kind":
    'Tab "{tab}" is a database tab. Only terminal tabs and browser tabs go through the proxy.',
  "proxyCli.err.held":
    'Tab "{tab}" has {count} held requests. Closing the panel or turning holding off would send them on as they are, so it was refused: ask the user to forward or drop them in the proxy panel.',
  "proxyCli.err.busy":
    "The proxy is starting for that tab now. Try again in a moment.",
  "tabCli.err.noTab":
    'No tab has the id or the name "{tab}" (kisui tab list prints the tabs)',
  "tabCli.err.noTabReach":
    'No tab has the id or the name "{tab}" among the tabs the panes of {from} may reach (kisui tab list prints them). They reach the tabs of {from}, and the tabs of the machines in allow_pane_to of the [[gui.machines]] entry of {from}. The tabs of the computer the window runs on (its terminal tabs, and every browser and database tab) are reached only while the person at the window allows it: in the machine dialog, choose {from} and press p.',
  "tabCli.err.ambiguous":
    '{count} tabs have the name or id "{tab}"; point at one of them by its id ({ids}; kisui tab list prints them)',
  "tabCli.err.noWorkspace": 'No workspace has the name or id "{name}"',
  "tabCli.err.unsaved":
    'An app in the tab "{tab}" has unsaved changes, so it was not closed. kisui tab close --force discards them and closes the tab.',
  "tabCli.err.held":
    'The tab "{tab}" has {what}, so it was not closed. kisui tab close --force discards it and closes the tab.',
  "tabCli.err.running":
    'A program is running in the tab "{tab}", so it was not closed. kisui tab close --force ends the program and closes the tab.',
  "tabCli.err.askEach":
    "A pane of this computer is set to ask the person every time, so a remote machine may not close terminal tabs of this computer. Ask the user to close the tab in the window.",
  "tabCli.err.focus":
    "A pane of {from} may show a tab, or move one to another workspace, only while the keys of the window are on a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would go to another place. Ask the user to show the tab.",
  "tabCli.err.sameWorkspace":
    'The tab "{tab}" is already in the workspace "{workspace}"',
  "dbCli.err.notDb":
    'The tab "{tab}" is not a database tab (kisui tab list prints the kind of each tab)',
  "dbCli.err.reach":
    "A pane of {from} may open a database tab only while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Ask the user to open it.",
  "dbCli.err.askEach":
    "A pane of this computer is set to ask the person every time, so a remote machine may not read the result or the history of a database tab of this computer. Ask the user to do it in the window.",
  "dbCli.err.agentNone":
    "The permission of a coding agent on this connection does not allow running SQL (RUN is none in kisui db connections), so the result and the history of this tab are not given. The result and the history are what the person ran with the permission of the person.",
  "dbCli.err.agentUser":
    "The coding agent logs in to this connection as another database user (agent-user), so the result and the history of this tab are not given: the person ran them as the user of the connection, and may have read rows that the agent's user may not.",
  "dbCli.err.noOwnWorkspace":
    "The workspace of this pane was not found. Point at a workspace with --workspace.",
  "dbCli.err.running":
    "A statement is running in this database tab. Run the command again when it ends.",
  "dbCli.err.noResult": "This database tab has no result tab to close.",
  "browserCli.err.disabled":
    "The built-in browser is off, so there are no browser tabs. The user turns it on with enabled = true under [gui.browser] in the config file of the computer the window runs on, and starts kisui-terminal again.",
  "browserCli.err.reach":
    "A pane of {from} may use the browser tabs of the computer the window runs on only while the person at the window allows {from}: in the machine dialog, choose {from} and press p. Ask the user.",
  "browserCli.err.askEach":
    "A pane of this computer is set to ask the person every time, so a remote machine may not open a URL, the external browser, DevTools or a login in the browser of this computer, or read from it (the URL of a page, a find, the bookmarks). Ask the user to do it in the window.",
  "browserCli.err.notBrowser":
    'The tab "{tab}" is not a browser tab (kisui tab list prints the kind of each tab)',
  "browserCli.err.noView":
    'The tab "{tab}" has no page yet: the window has not shown it since it started (a page is made when the tab is first shown), or it is still opening. Ask the user to show the tab (kisui tab show), then try again.',
  "browserCli.err.noWorkspace":
    "The workspace of this pane is not in the window, so a browser tab cannot be added to it.",
  "browserCli.err.url":
    'Only an http or https URL with a host (no user name or password, at most 4096 bytes) can be opened: "{url}"',
  "wsCli.err.noWorkspace":
    'No workspace has the id or the name "{name}" (kisui workspace list prints the workspaces)',
  "wsCli.err.noWorkspaceReach":
    'No workspace has the id or the name "{name}" among the workspaces the panes of {from} may reach (kisui workspace list prints them). A workspace is reached when it has a tab the panes of {from} may reach, or no tab. They reach the tabs of {from}, and the tabs of the machines in allow_pane_to of the [[gui.machines]] entry of {from}. The tabs of the computer the window runs on (its terminal tabs, and every browser and database tab) are reached only while the person at the window allows it: in the machine dialog, choose {from} and press p.',
  "wsCli.err.ambiguous":
    '{count} workspaces have the name or id "{name}"; point at one of them by its id ({ids}; kisui workspace list prints them)',
  "wsCli.err.closeReach":
    'The workspace "{name}" has tabs that the panes of {from} may not reach, so it was not closed. Closing a workspace closes all its tabs. Ask the user to close it in the window.',
  "wsCli.err.unsaved":
    'An app in the workspace "{name}" has unsaved changes, so it was not closed. kisui workspace close --force discards them and closes the workspace and its tabs.',
  "wsCli.err.held":
    'A tab of the workspace "{name}" has {what}, so it was not closed. kisui workspace close --force discards it and closes the workspace and its tabs.',
  "wsCli.err.running":
    'A program is running in a terminal tab of the workspace "{name}", so it was not closed. kisui workspace close --force ends the programs and closes the workspace and its tabs.',
  "wsCli.err.closeFocus":
    "A pane of {from} may close the workspace the window is in only while the keys of the window are on a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would move to another workspace, and could end up on a tab of {from}. Ask the user to close the workspace.",
  "wsCli.err.focus":
    "A pane of {from} may show a workspace only while the keys of the window are on a terminal tab of {from} and the workspace shows a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would go to another place. Ask the user to show the workspace.",
  "contextCli.err.noWorkspace":
    "The terminal tab of this pane is in no workspace of the window, so there is no Workspace context to read.",
  "contextCli.err.noWorkspaceGlobal":
    "The terminal tab of this pane is in no workspace of the window, so it cannot use the Global context.",
  "contextCli.err.read": "The {context} could not be read: {error}",
  "contextCli.err.noWorkspaceAdd":
    "The terminal tab of this pane is in no workspace of the window, so there is no Workspace context to add to.",
  "contextCli.err.machine":
    "The name of the machine of this pane cannot be shown, so the folder was not added.",
  "contextCli.err.busy":
    "The person is already being asked about other additions from this machine, so this was not added. Ask again after those are answered.",
  "contextCli.err.denied":
    "kisui-terminal did not allow it, so nothing was added to the {context}",
  "contextAsk.label": "Adding to the Workspace context",
  "contextAsk.title": "Add to the Workspace context?",
  "contextAsk.lead":
    'A command in a pane of the terminal tab "{tab}" on {machine} (kisui workspace context add) is trying to add the item below to the Workspace context of the workspace "{workspace}". Coding agents may read it later as material for the work. If you did not ask for it, do not allow it.',
  "contextAsk.global.label": "Adding to the Global context",
  "contextAsk.global.title": "Add to the Global context?",
  "contextAsk.global.lead":
    'A command in a pane of the terminal tab "{tab}" on {machine} (kisui global-context add) is trying to add the item below to the Global context. Coding agents of every workspace may read it later as material for the work. If you did not ask for it, do not allow it.',
  "contextAsk.field.machine": "Machine that asks",
  "contextAsk.field.tab": "Terminal tab that asks",
  "contextAsk.field.workspace": "Workspace",
  "contextAsk.field.title": "Title",
  "contextAsk.field.url": "URL",
  "contextAsk.field.pathMachine": "Machine of the folder",
  "contextAsk.field.path": "Folder",
  "contextAsk.noTitle": "(none)",
  "contextAsk.unshown":
    "(cannot be shown: it has a character that is not allowed, or spaces in a row)",
  "contextAsk.waiting": "{count} more request(s) are waiting after this one.",
  "contextAsk.allow": "Add",
  "paneCli.err.noPane":
    'No pane has the id or the name "{pane}" among the panes this pane may reach (kisui pane list prints them)',
  "paneCli.err.ambiguous":
    '{count} panes have the name or id "{pane}"; point at one of them by its id ({ids}; kisui pane list prints them)',
  "paneCli.err.focus":
    "A pane of {from} may move the keys to a pane only while the keys of the window are on a terminal tab of {from} and the pane is in a terminal tab of {from}, or while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Otherwise the keys the person is typing would go to another place. Ask the user to go to the pane.",
  "paneCli.err.zoomed":
    'The tab of the pane "{pane}" shows only its focused pane, so nothing was done. kisui pane zoom shows all its panes again.',
  "paneCli.err.noZoom":
    'The tab of the pane "{pane}" has only one pane, so there is no pane to hide',
  "paneOpen.err.noWorkspace":
    'No workspace has the name or id "{name}" (add --new to make one of that name)',
  "paneOpen.err.ambiguous":
    '{count} workspaces are named "{name}"; point at one of them by its id (kisui pane list prints it), or give one of them another name',
  "paneOpen.err.hidden":
    'A workspace hidden from the sidebar (it has only browser tabs, and the built-in browser is off) is named "{name}"; use another name',
  "paneOpen.err.exists":
    'A workspace named "{name}" already exists (drop --new to add the tab to it)',
  "err.session.noKisui": "kisui is not on {machine} (it was not installed)",
  "file.pdfUnsupported": "This environment's WebView cannot show PDFs ({path})",
  "file.imageUnsupported":
    "This image cannot be shown (the format is not supported)",
  "file.kind.video": "video",
  "file.kind.image": "image",
  "file.kind.pdf": "PDF",
  "file.kind.text": "text",
  "file.kind.other": "file",
  "file.closePane": "Close the {what} pane",
  "file.loading": "Fetching the {what}… {percent}%",
  "file.tooLarge":
    "The {what} is too large to open ({size}; the limit is {max})",
  "file.fetchFailed": "Could not fetch the {what}: {reason}",
  "file.wrongType":
    "Cannot open the {what}: the file is not of a type this pane shows ({path})",
  "app.failed": "{app} stopped unexpectedly.",
  "editor.label": "Editor",
  "editor.popup": "Editor popup",
  "editor.version":
    "The editor on this machine is a different version from this app. Update kisui on the machine, then close this pane and open the file again.",
  "editor.reconnecting": "Reconnecting…",
  "button.restartApp": "Restart",
  "video.closePane": "Close the video pane",
  "video.unsupported":
    "This video cannot be played (the format is not supported)",
  "video.loading": "Fetching the video… {percent}%",
  "update.label": "New version",
  "update.title": "Version {version} is available",
  "update.text":
    "You are on {current}. Updating replaces the app and restarts it ({leader} i u also updates).",
  "update.later": "Later",
  "update.busy": "Updating…",
  "update.install": "Update and restart",
  "askpass.label": "ssh question",
  "askpass.machine": "Connecting to",
  "askpass.prompt": "Text from ssh (the server you connect to can choose it)",
  "askpass.reveal": "Show what you type (type yes / no for the host key check)",
  "askpass.cancel": "Cancel",
  "browser.opening": "Opening {url}…",
  "browser.failed":
    "Could not open {url}. You can edit the URL with a u in the leader.",
  "browser.hidden":
    "The page is hidden while a dialog, notice or guide is shown",
  "browser.tooLow":
    "The pane is too low to show the page. Make the pane taller to see it",
  "browser.detached": "This page is shown in a Detached Window",
  "pageAsk.asks": "{from} asks:",
  "pageAsk.says": "{from} says:",
  "pageAsk.unknown": "This page",
  "pageAsk.input": "Answer to the page",
  "pageAsk.ok": "OK",
  "pageAsk.block": "Stop questions",
  "browser.loadFailed.title": "Could not open this page",
  "browser.loadFailed.retry": "Try again",
  "browser.loadFailed.certNote":
    "kisui-terminal does not open a page whose certificate it cannot trust, and there is no way to open it anyway.",
  "browser.loadFailed.cert-untrusted":
    "The certificate of the site is not trusted (self-signed, issued by an unknown authority, or issued for another name).",
  "browser.loadFailed.cert-expired": "The certificate of the site has expired.",
  "browser.loadFailed.cert-not-yet-valid":
    "The certificate of the site is not valid yet. Check the clock of this computer.",
  "browser.loadFailed.cert-name":
    "The certificate of the site was issued for a different name than the one you opened.",
  "browser.loadFailed.cert-other":
    "A secure connection to the site could not be made (a problem with its certificate).",
  "browser.loadFailed.host-not-found": "The name of the server was not found.",
  "browser.loadFailed.refused": "The server refused the connection.",
  "browser.loadFailed.timed-out": "The server did not answer in time.",
  "browser.loadFailed.offline":
    "This computer is not connected to the network.",
  "browser.loadFailed.lost": "The connection was cut while loading.",
  "browser.loadFailed.other": "The page could not be loaded.",
  "mascot.err.noneTitle": "No character is chosen",
  "mascot.err.noneText":
    "Choose the character to use with c → s in the leader.",
  "mascot.err.reload": "Could not reload the character",
  "mascot.err.choose": "Could not choose the character",
  "mascot.err.image": "Could not load the image",
  "clipboardAsk.text.kind": "text",
  "clipboardAsk.image.kind": "image",
  "clipboardAsk.other.kind": "other types",
  "clipboardAsk.join": ", ",
  "clipboardAsk.none": "(none given)",
  "rename.err.tooLongMax": "The name is too long (at most {max} characters)",
  "rename.err.tooLong": "The name is too long",
  "rename.err.control":
    "A name cannot contain control characters such as a line break",
  "rename.err.likeWorkspaceId":
    'A workspace cannot be named "{name}": it looks like the id of a workspace (g and 10 letters or digits)',
  "terminal.label": "Terminal",
  "terminal.others": "{n} more hidden ({key} to restore)",
  "terminal.offline": "Not connected to {machine}",
  "terminal.detached": "This tab is shown in a Detached Window",
  "terminal.detachedResize":
    "Resize mode: h j k l move the border, Tab picks a border, = resets it, Esc leaves",
  "terminal.detachedPane":
    "This pane cannot be shown in a Detached Window. Move the tab back to the Main Window to see it.",
  "leader.label": "Leader",
  "leader.foot.esc": "Esc leaves",
  "leader.foot.escBack": "Esc leaves · Backspace goes up one level",
  "configError.title": "The config file has a mistake",
  "configError.hint": "Fix it, then start kisui-terminal again.",
  "sidebar.noFolder": "(no folder yet)",
  "sidebar.noGit": "no git",
  "terminal.commandExited":
    "[The command or shell has exited. Press Enter to open a shell]",
  "terminal.drop.failed": "Could not hand the file to the terminal",
  "terminal.drop.folder": "A folder cannot be handed over. Drop files.",
  "terminal.drop.tooLarge": "{name} is too large (at most {max} MB each)",
  "terminal.drop.oldServe":
    "The kisui serve on this machine is an older version that cannot take files. It can once it is replaced with the version of kisui-terminal.",
  "toast.copied": "Copied",
  "toast.workspaceContext.added": "Added to the Workspace context: {what}",
  "toast.workspaceContext.had": "Already in the Workspace context: {what}",
  "toast.bookmarked": "Bookmarked",
  "toast.browser.login":
    "Opened in the external browser. After you log in, press the button of the kisui-terminal extension",
  "toast.bookmarks.firefoxKept":
    "Bookmarks from Firefox cannot be deleted here (delete them in Firefox)",
  "bookmarks.title": "Bookmarks",
  "bookmarks.filter": "Filter bookmarks",
  "bookmarks.filterPlaceholder": "Type to filter by title or URL",
  "bookmarks.list": "Bookmarks",
  "bookmarks.firefox": "Firefox",
  "bookmarks.root.toolbar": "Bookmarks Toolbar",
  "bookmarks.root.menu": "Bookmarks Menu",
  "bookmarks.root.unfiled": "Other Bookmarks",
  "bookmarks.root.mobile": "Mobile Bookmarks",
  "bookmarks.empty.loading": "Loading…",
  "bookmarks.empty.failed": "Could not read the bookmarks",
  "bookmarks.empty.none":
    "No bookmarks yet. Add the page you are viewing with {leader} a b.",
  "bookmarks.empty.noMatch": "Nothing matches",
  "err.bookmarks.read": "Could not read your own bookmarks",
  "err.bookmarks.firefox":
    "Could not read the Firefox bookmarks: {reason} ({path})",
  "err.bookmarks.firefoxPermission":
    "Could not read the Firefox bookmarks: {reason} ({path}). Add kisui-terminal in System Settings > Privacy & Security > Full Disk Access.",
  "err.bookmarks.save": "Could not save the bookmarks",
  // Workspace context（#607）
  "leader.workspaceContext": "Workspace context",
  "leader.workspaceContext.addCurrent":
    "Add this page or pane folder to Workspace context",
  "cannot.workspaceContext.add.title": "Cannot add to the Workspace context",
  "cannot.workspaceContext.add.nothing":
    "Nothing to add. Show a browser tab (its URL is added) or a terminal tab (the folder of the focused pane is added) and try again.",
  "cannot.workspaceContext.title": "Cannot open the Workspace context",
  "cannot.workspaceContext.noWorkspace":
    "There is no workspace. A Workspace context belongs to a workspace.",
  "place.workspaceContext.title": "Workspace context",
  "place.workspaceContext.lead":
    "Keys in the list opened with r and g in the leader: the URLs, folders and memos registered to this workspace and to the Global context. r starts on the rows of the workspace, g on those of the Global context, and adding goes to the side of the selected row.",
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
    "URLs, folders and memos used in workspace {name}. Agents on any machine can read them, so do not write secrets (passwords, tokens, signed URLs).",
  "workspaceContext.name.workspace": "Workspace context",
  "workspaceContext.name.global": "Global context",
  "workspaceContext.section.workspace": "This workspace ({name})",
  "workspaceContext.section.global":
    "Global context (every workspace can read it)",
  "workspaceContext.list": "Items of the Workspace context",
  "workspaceContext.kind.url": "URL",
  "workspaceContext.kind.path": "Folder",
  "workspaceContext.kind.memo": "Memo",
  "workspaceContext.memo.untitled": "Untitled memo",
  "workspaceContext.memo.hint":
    'Shown as plain text. To preview a memo with a command, write it in config.toml, for example: [gui.context] preview = "glow {file}"',
  "workspaceContext.memo.truncated":
    "Only the first {max} characters are shown.",
  "workspaceContext.memo.text": "Text of the memo",
  "workspaceContext.memo.lead":
    "Type a title for the memo. Enter adds it and opens it with $EDITOR in a new terminal tab on this computer; Esc cancels.",
  "workspaceContext.machineGone": "{machine} (not in the machine list)",
  "workspaceContext.empty.none": "Nothing is registered yet",
  "workspaceContext.empty.loading": "Loading…",
  "workspaceContext.empty.failed": "Could not read the Workspace context",
  "workspaceContext.confirmRemoveGlobal": "It is deleted from every workspace.",
  "workspaceContext.confirmRemoveMemo":
    "Its file, with the text you wrote, is deleted too.",
  "workspaceContext.keys.open": "open",
  "workspaceContext.keys.pane": "open in pane",
  "workspaceContext.keys.external": "open in OS browser",
  "workspaceContext.keys.window": "open in Detached Window",
  "workspaceContext.keys.edit": "edit",
  "workspaceContext.keys.copy": "copy",
  "workspaceContext.keys.remove": "delete",
  "workspaceContext.keys.add": "add",
  "workspaceContext.keys.addMemo": "add memo",
  "workspaceContext.foot.selected": "Selected item",
  "workspaceContext.foot.workspace": "This workspace",
  "workspaceContext.foot.global": "Global context",
  "workspaceContext.foot.addingGlobal": "Adding an item to the Global context",
  "workspaceContext.foot.addingGlobalMemo":
    "Adding a memo to the Global context",
  "workspaceContext.foot.adding": "Adding an item",
  "workspaceContext.foot.addingMemo": "Adding a memo",
  "workspaceContext.foot.editing": "Editing an item",
  "workspaceContext.foot.editingMemo": "Editing a memo",
  "workspaceContext.foot.viewing": "Text of the memo",
  "workspaceContext.add.lead":
    "Type a URL (http:// or https://) or the path of a folder (an absolute path, or one that starts with ~/). Enter adds it, Esc cancels.",
  "workspaceContext.add.entry": "URL or path",
  "workspaceContext.add.entryPlaceholder":
    "https://example.com/docs  or  ~/work/another-repo",
  "workspaceContext.add.title": "Title (optional)",
  "workspaceContext.add.titlePlaceholder": "The name shown in the list",
  "workspaceContext.add.machine": "Machine of the folder",
  "workspaceContext.edit.lead":
    "Fix the URL or path, the title, and the machine. Enter saves it in the same place in the list, Esc cancels.",
  "workspaceContext.editMemo.lead":
    "Fix the title of the memo if you need to (empty removes it). Enter saves it and opens the memo with $EDITOR in a new terminal tab on this computer; Esc cancels.",
  "workspaceContext.err.goneItem": "That item is no longer in the list",
  "workspaceContext.err.dup": "The list already has the same item",
  "workspaceContext.err.memoBusy":
    "Another memo is being opened. Press Enter again in a moment.",
  "workspaceContext.err.memoKind":
    "A memo can only be replaced with the same memo (with a new title)",
  "workspaceContext.err.empty": "Type a URL or a path",
  "workspaceContext.err.chars":
    "A URL, a path and a title can only have letters, numbers, punctuation and symbols that are drawn, and ordinary spaces: no control character, invisible character, character that changes the direction of the text, or other kind of space",
  "workspaceContext.err.spaces":
    "A path and a title cannot have two spaces in a row, and a path cannot end with a space",
  "workspaceContext.err.form": "This item cannot be registered",
  "workspaceContext.err.fix": "Could not check the item: {error}",
  "workspaceContext.err.fixAnswer":
    "Could not check the item: the answer from the window was not understood",
  "workspaceContext.tidied.title": "Workspace context was tidied",
  "workspaceContext.tidied.done":
    "Some saved items did not follow the rules of the Workspace context: {dropped} item(s) were removed, and {untitled} title(s) were removed from items that stay. They are kept as they were in {file}",
  "workspaceContext.tidied.pending":
    "Some saved items do not follow the rules of the Workspace context ({dropped} item(s) to remove, {untitled} title(s) to remove), but they could not be set aside in a file, so the saved file was left as it is. Until that works, the Workspace context cannot be changed",
  "workspaceContext.err.long": "The URL or the path is too long",
  "workspaceContext.err.url":
    "Type a URL that starts with http:// or https://, or a path that starts with / or ~/",
  "workspaceContext.err.userinfo":
    "A URL with a user name or a password cannot be registered",
  "workspaceContext.err.path":
    "Type the path as an absolute path, or one that starts with ~/ (a relative path and ~user cannot be registered)",
  "workspaceContext.err.titleLong":
    "The title is too long (at most {max} characters)",
  "workspaceContext.err.noMachine": "Choose the machine of the folder",
  "workspaceContext.err.full":
    "A workspace can have at most {max} items. Delete one first.",
  "workspaceContext.err.save": "Could not save the {context}: {error}",
  "workspaceContext.err.gone": "The workspace has been closed",
  "workspaceContext.err.private":
    "The URL of a private browser tab is not added to the Workspace context",
  "workspaceContext.err.noPage": "This tab has no page yet",
  "workspaceContext.err.cwd": "Could not read the folder of the pane: {error}",
  "workspaceContext.err.memo": "Could not open the memo: {error}",
  "workspaceContext.err.memoAnswer":
    "Could not open the memo: the answer from the window was not understood",
  "workspaceContext.cant.memo":
    "A memo can only be previewed (Enter), edited (e) or deleted (d)",
  "workspaceContext.cant.paneUrl":
    "A URL cannot be opened in a pane. Press Enter to open it in a browser tab.",
  "workspaceContext.cant.paneNoTab":
    "A folder opens in a pane only while a terminal tab of this workspace is shown. Press Enter to open it in a new terminal tab.",
  "workspaceContext.cant.paneOtherMachine":
    "The folder is on {machine}, but the current tab is on {tab}. A tab holds the panes of one machine. Press Enter to open it in a new terminal tab.",
  "workspaceContext.cant.paneOldServe":
    "The kisui serve of {machine} is too old to open a folder in a pane. Update kisui-terminal there, or press Enter to open it in a new terminal tab.",
  "workspaceContext.cant.windowPath":
    "A folder cannot be opened in a Detached Window. Press Enter to open it in a terminal tab.",
  "workspaceContext.cant.windowNotShown":
    "The browser tab was added to the workspace, but it is not the tab you are looking at (you moved to another workspace), so it was not moved to a Detached Window. Show it and press d after the leader to move it.",
  "workspaceContext.cant.windowOff":
    "The built-in browser is off, so a URL cannot be opened in a Detached Window. Press o to open it in the OS browser.",
  "workspaceContext.cant.externalPath":
    "A folder cannot be opened in the OS browser. Enter opens it in a terminal tab.",
  "workspaceContext.cant.noMachine":
    "{machine} is not in the machine list, so the folder cannot be opened. Add the machine in the machine dialog (leader m).",
  "workspaceContext.cant.disconnected":
    "{machine} is not connected, so the folder cannot be opened",
  "workspaceContext.cant.oldServe":
    "The kisui serve of {machine} is too old to open a folder. Update kisui-terminal there.",
  "err.pane.open": "Could not open the folder in a pane",
  "err.memo.open": "Could not open the memo",
  "err.pane.dirMissing":
    "{dir} is not a folder on that machine, so the pane was not opened",
  "err.pane.dirForm":
    "{dir} is not a path that can be opened on that machine (an absolute path, ~ or ~/…), so the pane was not opened",
  "err.term.dirMissing":
    "{dir} is not a folder on that machine, so the terminal tab was not opened",
  "err.term.dirForm":
    "{dir} is not a path that can be opened on that machine (an absolute path, ~ or ~/…), so the terminal tab was not opened",
  "err.devtools": "Could not open DevTools",
  "find.label": "Find in page",
  "find.placeholder": "Find in page",
  "find.notFound": "Not found",
  "find.hint": "Enter next · Shift+Enter previous · Esc close",
  "keyspec.err": "Cannot read the key: {key}",
  "machineDialog.countdownSep": " · ",
  "boot.error": "Could not load the terminal component (coneko-term): {error}",
  "emptyWorkspace.title": "This workspace has no tabs",
  "emptyWorkspace.text":
    "Its name and place in the list stay until you close the workspace. Add a tab to start working here.",
  "emptyWorkspace.closeWorkspace":
    "Close this workspace (from the workspace switcher; confirm with y)",
  "emptyWorkspace.plus": "You can also add a tab with the + in the sidebar.",
  // ---- 空のタブ ----
  "emptyTab.name": "Empty tab",
  "emptyTab.title": "Choose what to open in this tab",
  "emptyTab.kind.terminal": "Terminal",
  "emptyTab.kind.browser": "Browser",
  "emptyTab.kind.incognito": "Private browser",
  "emptyTab.kind.db": "Database",
  "emptyTab.machine": "Machine",
  "emptyTab.machineGone":
    "{machine} is no longer connected. Choose another machine, or reconnect it.",
  "emptyTab.keys.close": "close tab",
  "emptyTab.keys.help": "key list",
  "place.emptyTab.title": "Empty tab",
  "place.emptyTab.lead":
    "Keys that work while an empty tab is shown. The kind you choose opens as a pane in this tab.",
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
  "termTab.tip": "{machine}: {folder}",
  "dbTab.tip": "{connection} on {machine}",
  "place.db.title": "Database tab",
  "place.db.lead":
    "Keys in the SQL input of a database tab. The result shows below it.",
  "place.db.run":
    "Run the SQL (the result replaces the result tab that is shown; a tab is added when there is none)",
  "place.db.runNew": "Run the SQL and show the result in a new result tab",
  "place.db.cancel": "Cancel the SQL that is running",
  "place.dbResult.title": "Result table of a database tab",
  "place.dbResult.lead":
    "Keys while the result table has focus. Click a cell to select it, and extend the selection with Shift+click or by dragging.",
  "place.dbResult.copy":
    "Copy the selected cells (one cell as it is, more as TSV)",
  "place.dbResult.sort":
    "Sort by the column of the selected cell (each press: ascending, descending, none)",
  "place.dbResult.step":
    "Show the next or previous result tab (also on the row of result tabs above the result, where ← → work too)",
  "cannot.db.title": "Cannot open a database tab",
  "cannot.dbSchema.title": "Cannot choose a default schema",
  "cannot.dbSchema.oldServe":
    "The kisui serve of this machine is an older version that does not know default schemas (it would ignore the choice and run in the default schema of the database). Choose it after it is replaced by the version of kisui-terminal.",
  "cannot.dbSchema.dropped":
    "The default schema chosen for this connection ({schema}) was dropped, because the kisui serve of this machine is now an older version that does not know default schemas (it would ignore the choice and run in the default schema of the database).",
  "cannot.dbSchema.droppedNotRun":
    "The default schema chosen for this connection ({schema}) was dropped and the SQL was not run, because the kisui serve of this machine is now an older version that does not know default schemas (it would ignore the choice and run in the default schema of the database). Run again to run in the default schema of the database.",
  "leader.db.tree": "Move the keys to the schema tree in the sidebar",
  "leader.db.refresh": "Reload the schema tree",
  "cannot.dbTree.title": "No database tab is shown",
  "cannot.dbTree.text": "Show a database tab first.",
  "place.dbTree.title": "Schema tree of a database tab",
  "place.dbTree.lead":
    "Keys in the schema tree in the sidebar, which is there while a database tab is shown. Choosing a table runs SELECT * on it (first 100 rows).",
  "place.dbTree.expand": "Open the branch (or go into it)",
  "place.dbTree.collapse": "Close the branch (or go up)",
  "place.dbTree.enter": "Open or close a schema, show the rows of a table",
  "place.dbTree.filter":
    "Filter the tables by name (Enter, Esc or ↓ in the box goes back to the tree)",
  "place.dbTree.schema":
    "Choose the default schema of the connection (the list opens in place: type to filter, ↓ ↑ choose, Enter makes it the default, Esc closes)",
  "place.dbTree.back": "Back to the SQL input",
  "db.tree.label": "Schemas and tables",
  "db.tree.keys.enter": "open",
  "db.tree.keys.filter": "filter",
  "db.tree.keys.schema": "schema",
  "db.tree.keys.back": "back to SQL",
  "db.tree.filter.placeholder": "Filter tables",
  "db.tree.filter.label": "Filter the tables by name",
  "db.tree.noMatch": "No tables match",
  "db.tree.reload": "Reload",
  "db.tree.loading": "Loading the schemas…",
  "db.tree.empty": "No schemas",
  "db.tree.view": "view",
  "db.tree.defaultBadge": "default",
  "db.tree.schema.label": "Default schema",
  "db.tree.schema.hint":
    "Default schema ( s ): tables named without a schema are looked for in this schema. Kept for this connection.",
  "db.tree.schema.dbDefault": "(default of the database)",
  "db.schemaPicker.filter": "Filter the schemas",
  "db.schemaPicker.list": "Schemas",
  "db.schemaPicker.current": "current",
  "db.schemaPicker.noMatch": "No schemas match",
  "db.tree.noTables": "No tables in this schema",
  "db.tree.otherSchemas": "Other schemas",
  "db.tree.truncated": "The list is cut because there are too many columns.",
  "db.tree.passwordCancelled":
    "The list was not loaded because the password was not given. Press Reload to try again.",
  "db.tree.passwordNeeded":
    "The list is not loaded yet because it needs a password. Go to this database pane or press Reload to be asked for it.",
  "cannot.db.noWorkspace": "There is no workspace to open it in.",
  "db.picker.label": "Database connections",
  "db.picker.title": "Choose a connection",
  "db.picker.loading": "Asking the machines…",
  "db.picker.empty": "No connections",
  "db.picker.emptyHint":
    "Write them under [[db.connections]] in config.toml on the machine that should connect.",
  "db.picker.readOnly": "read-only",
  "db.picker.problem": "{machine}: {problem}",
  "db.picker.failed": "{machine}: could not get the connections ({error})",
  "dbConn.title.add": "Add a connection",
  "dbConn.title.edit": "Edit connection",
  "dbConn.save": "Save",
  "dbConn.lead":
    "This is written to config.local.toml of this PC (not to config.toml). The password is not written: it is asked when you connect. Write variants and permissions in the settings file.",
  "dbConn.removeVariants": "All the variants of {name} are deleted together. ",
  "dbConn.removeLead":
    "It is deleted from config.local.toml of this PC. DB tabs open on it can no longer run SQL.",
  "dbConn.removeLeadOverride":
    "It is deleted from config.local.toml of this PC. It goes back to the connection of the same name in config.toml.",
  "dbConn.mark.local": "in config.local.toml",
  "dbConn.field.name": "Name",
  "dbConn.field.kind": "Kind",
  "dbConn.field.host": "Host",
  "dbConn.field.port": "Port",
  "dbConn.field.user": "User",
  "dbConn.field.database": "Database",
  "dbConn.field.tls": "TLS",
  "dbConn.field.tlsCa": "Certificate authority (PEM file)",
  "dbConn.field.readOnly":
    "Read only: run every statement in a read-only transaction",
  "dbConn.placeholder.host": "localhost, or a socket such as /run/postgresql",
  "dbConn.placeholder.port": "the default of the kind (5432 / 3306)",
  "dbConn.placeholder.database":
    "empty: PostgreSQL opens the one named like the user, MySQL selects none",
  "dbConn.placeholder.tlsCa":
    "an absolute path or ~/…; empty: the authorities of the OS",
  "dbConn.tls.prefer":
    "prefer: TLS when offered, without checking the certificate",
  "dbConn.tls.disable": "disable: never TLS",
  "dbConn.tls.require": "require: always TLS, without checking the certificate",
  "dbConn.tls.verify": "verify: always TLS, and check the certificate",
  "dbConn.note.fileOnly":
    "This connection has keys or values the window does not edit (variants, permissions, a password, a key the window does not know, or a value of another type). Edit it in config.local.toml; you can remove it here.",
  "dbConn.note.fixed":
    "This connection is written in config.toml, which the window does not change. Edit config.toml.",
  "dbConn.note.remote":
    "This connection is in the settings of that machine. The window only writes the settings of this PC: edit config.local.toml on that machine.",
  "dbConn.note.unknown":
    "The settings of this PC could not be read, so this connection cannot be changed here.",
  "dbConn.note.listFailed": "Could not read the settings of this PC: {error}",
  "dbConn.err.problem": "{key}: {why}",
  "dbConn.err.required": "is required",
  "dbConn.err.string": "must be a string",
  "dbConn.err.int": "must be an integer",
  "dbConn.err.bool": "must be true or false",
  "dbConn.err.control": "must not have a control character",
  "dbConn.err.toolong": "must be {arg} characters or fewer",
  "dbConn.err.port": "must be from 1 to 65535",
  "dbConn.err.oneof":
    "is not valid, or this version of kisui cannot use it. It must be one of: {arg}",
  "dbConn.err.abspath": "must be an absolute path, or start with ~",
  "dbConn.err.tlssocket":
    "a Unix socket (a host that starts with /) carries no TLS, so this must be one of: {arg}",
  "dbConn.err.tlsca":
    'is only used to check the certificate: choose the TLS "{arg}"',
  "dbConn.err.password":
    "a password is not written in the settings. Remove this key in config.local.toml, and type the password when asked",
  "dbConn.err.unknown": "is not a key of a connection. The keys are: {arg}",
  "dbConn.err.fileonly":
    "the window does not edit this key. Edit this connection in config.local.toml",
  "dbConn.err.hosturl":
    "write only a host name, an address or a socket here, not a URL, user@host or a connection string (a password in it would be written to the file)",
  "dbConn.err.url":
    "write the value itself here, not a URL (a password in it would be written to the file)",
  "dbConn.err.exists": "{name} is already in config.local.toml",
  "dbConn.err.missing": "{name} is not in config.local.toml",
  "dbConn.err.fixed":
    "{name} is a connection of config.toml, which the window does not change. Choose another name, or edit config.toml",
  "dbConn.err.failed": "Could not write config.local.toml: {error}",
  "db.err.noConnection":
    "This connection is no longer in the settings of its machine.",
  "db.err.busy":
    "Too many statements are running on this machine. Run it again when one ends.",
  "db.err.disconnected": "Not connected to {machine}.",
  "db.err.noDb":
    "kisui serve on {machine} is too old to use databases. Reconnect to update it.",
  "db.err.noDbShort": "this kisui serve is too old to use databases",
  "db.err.password": "The password was not accepted.",
  "db.err.denied":
    "The permission of this connection does not allow running SQL here. It is set in the settings of its machine (human-permission).",
  "db.err.loginClosed":
    "This statement was not run: the login that held the values of your SET was closed. Run the SET again first.",
  "db.elapsed.ms": "{n} ms",
  "db.elapsed.s": "{n} s",
  "db.summary.rows": "{n} rows",
  "db.summary.truncated": "the rows after these were not read",
  "db.summary.affected": "{n} rows changed",
  "db.summary.done": "done",
  "db.summary.truncatedCells": "some long values are cut",
  "db.summary.range": "rows {from}–{to}",
  "db.summary.more": "more rows on the next page",
  "db.unrun.name": "unexecuted SQL",
  "db.unrun": "SQL that has not been run",
  "db.detachedCopyFailed":
    "Could not copy. Move the tab back to the Main Window to copy.",
  "db.view.label": "Database tab: {connection}",
  "db.view.sql": "SQL",
  "db.view.sqlResize": "Drag to change the height of the SQL input",
  "db.view.placeholder":
    "Type SQL and press {key} to run the selection, or the statement at the cursor",
  "db.view.run": "Run",
  "db.view.cancel": "Cancel",
  "db.view.running": "Running…",
  "db.view.cancelled": "Cancelled.",
  "db.view.empty": "Run SQL to see the result here.",
  "db.view.noRows": "No rows.",
  "db.view.sqlState": "SQLSTATE {code}",
  "db.view.result": "Result",
  "db.view.results": "Result tabs",
  "db.view.closeResult": "Close the result tab: {sql}",
  "db.view.noTable": "This statement returns no rows.",
  "db.view.pages": "Pages of the result",
  "db.view.prevPage": "Previous",
  "db.view.nextPage": "Next",
  "db.view.switch": "What the result area shows",
  "db.view.data": "Data",
  "db.view.structure": "Structure",
  "db.complete.keys.select": "select",
  "db.complete.keys.close": "close",
  "db.complete.kind.table": "table",
  "db.complete.kind.column": "column",
  "db.complete.kind.keyword": "keyword",
  "db.structure.label": "Structure of {table}",
  "db.structure.loading": "Loading the structure…",
  "db.structure.oldServe":
    "The kisui serve of this machine is an older version that cannot show the structure of a table. It can after it is replaced by the version of kisui-terminal.",
  "db.structure.truncated": "Some lists are cut because they are too long.",
  "db.structure.columns": "Columns",
  "db.structure.indexes": "Indexes",
  "db.structure.foreignKeys": "Foreign keys",
  "db.structure.none": "None.",
  "db.structure.name": "Name",
  "db.structure.type": "Type",
  "db.structure.nullable": "Nullable",
  "db.structure.default": "Default",
  "db.structure.keys": "Columns",
  "db.structure.kind": "Kind",
  "db.structure.method": "Method",
  "db.structure.references": "References",
  "db.structure.onUpdate": "On update",
  "db.structure.onDelete": "On delete",
  "db.structure.yes": "YES",
  "db.structure.no": "NO",
  "db.structure.primary": "PRIMARY KEY",
  "db.structure.unique": "UNIQUE",
  "leader.db.view": "Switch the result area between Data and Structure",
  "cannot.dbView.title": "No table is chosen",
  "cannot.dbView.text":
    "The result tab that is shown was not opened by choosing a table. Choose a table in the schema tree in the sidebar first. Data and Structure are for that table.",
  "db.password.label": "Database password",
  "db.password.missing": "Password for {connection} on {machine}",
  "db.password.rejected":
    "The database refused the password for {connection} on {machine}. Type it again.",
  "db.password.rejectedKeychain":
    "The database refused the password found in the keychain for {connection} on {machine}. Type the password to use instead.",
  "db.password.rejectedFile":
    "The database refused the password found in ~/.pgpass or ~/.my.cnf for {connection} on {machine}. Type the password to use instead.",
  "db.password.note":
    "It is not written to any file. After the login works, this window and kisui serve on that machine keep it in memory until you close the window.",
  "db.password.reveal": "Show the password",
  "db.password.ok": "Run",
  // ---- コーディングエージェントが入力欄に SQL を書く頼み（kisui db propose。#382）----
  "db.propose.label": "SQL from a coding agent",
  "db.propose.title": "Replace the SQL in the input of {connection}?",
  "db.propose.text":
    "A coding agent wants to write SQL into the input of the database tab of {connection} on {machine}. The SQL in the input now would be lost. Nothing is run either way.",
  "db.propose.new": "From the agent",
  "db.propose.current": "In the input now",
  "db.propose.yes": "Replace",
  "db.propose.written":
    "A coding agent wrote SQL into the input of {connection} ({machine})",
  "db.propose.err.noWorkspace":
    "the window has no workspace to open a database tab in",
  "db.propose.err.closed":
    "the database tab was closed before the SQL was written",
  "db.propose.err.withdrawn": "the request was withdrawn",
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
  "cannot.dbElevate.title": "Cannot elevate the permission",
  "cannot.dbElevate.old":
    "The kisui serve of this machine is older and cannot elevate a permission. Reconnecting brings the new version.",
  "cannot.dbElevate.none":
    "No permission of this connection can be elevated. To allow it, write elevate-to and elevate-max in the permission ([db.permissions]) in the settings of its machine.",
  "cannot.dbElevateEnd.title": "Nothing to end",
  "cannot.dbElevateEnd.none":
    "No permission of this connection is elevated now.",
  "db.elevate.label": "Elevate a permission",
  "db.elevate.title": "Elevate a permission of {connection} for a time",
  "db.elevate.text":
    "After the time, the permission goes back to what the settings say. It also goes back when kisui serve stops or is replaced by a new version.",
  "db.elevate.loading": "Loading",
  "db.elevate.list": "The permission to elevate",
  "db.elevate.row.human": "Your permission",
  "db.elevate.row.agent": "The coding agent's permission",
  "db.elevate.row.detail": "{from} → {to} (runs: {run})",
  "db.elevate.row.on": "elevated ({time} left)",
  "db.elevate.row.max": "at most {max}",
  "db.elevate.time": "For how long (written like 30m, 1h or 1h30m)",
  "db.elevate.timePlaceholder": "30m",
  "db.elevate.do": "Elevate",
  "db.elevate.human": "your permission",
  "db.elevate.agent": "the agent's permission",
  "db.elevate.and": " and ",
  "db.elevate.badge": "Elevated: {who} → {permission} ({time} left)",
  "db.elevate.done": "Elevated {who} to {permission} for {time}",
  "db.elevate.ended": "Ended the elevation of {who}",
  "db.elevate.err.overMax": "At most {max} at a time.",
  "db.elevate.err.notElevatable":
    "The settings do not allow elevating this permission.",
  "db.elevate.err.time":
    "Write the time with numbers and h, m, s: 30m, 1h or 1h30m.",
  "cannot.dbPage.title": "Cannot change the page",
  "cannot.dbPage.none":
    "This result has no other pages. Only a SELECT that gives more rows than one page (1000) is paged.",
  "cannot.dbPage.noNext": "This is the last page of the result.",
  "cannot.dbPage.noPrev": "This is the first page of the result.",
  "cannot.dbExport.title": "Nothing to export",
  "cannot.dbExport.text":
    "Run SQL that returns rows in this database tab first.",
  "db.export.label": "Export the result",
  "db.export.title": "Export the result ({n} rows)",
  "db.export.clipboard": "Copy to the clipboard",
  "db.export.file": "Save to a file…",
  "db.export.saved": "Saved to {path}",
  "db.export.failed": "Could not save the file",
  "db.export.truncated":
    "The rows after these were not read, so they are not in the export.",
  "db.export.truncatedCells": "Some long values are cut in the export.",
  "place.dbHistory.title": "SQL history of a database tab",
  "place.dbHistory.lead":
    "Keys in the history dialog. Type to filter. Only this connection's history is shown.",
  "place.dbHistory.choose": "Put the selected SQL in the input (it is not run)",
  "db.history.label": "SQL history",
  "db.history.title": "SQL history of {connection}",
  "db.history.filter": "Filter the history",
  "db.history.filterPlaceholder": "Type to filter",
  "db.history.list": "History",
  "db.history.use": "put in the input",
  "db.history.failedMark": "failed",
  "db.history.agentMark": "agent",
  "db.history.empty.loading": "Loading",
  "db.history.empty.none": "There is no history for this connection yet",
  "db.history.empty.noMatch": "Nothing matches",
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
    "The HTTP and HTTPS exchanges of this pane, and the request and the response of the selected one.",
  "place.proxy.side": "Switch between the request and the response",
  "place.proxy.back": "Back to the pane (the panel stays open)",
  "place.proxy.close": "Close the panel (the pane stays on the proxy)",
  "cannot.proxy.title": "Cannot use the proxy here",
  "cannot.proxy.noTab": "Select a terminal pane or a browser pane first.",
  "cannot.proxy.disconnected":
    "The proxy runs in kisui serve of {machine}, and it is not connected.",
  "cannot.proxy.old":
    "kisui serve of {machine} is an older version that cannot send one pane through the proxy. Update it first.",
  "cannot.proxy.notOn": "This pane is not sent through the proxy.",
  "err.proxy.start": "Could not start the proxy",
  "err.proxy.stop": "Could not stop the proxy",
  "err.proxy.layers": "Could not change what the proxy records",
  "err.proxy.addPane":
    "Could not add a terminal pane that goes through the proxy (the pane may be too small to split).",
  "proxy.title": "Proxy",
  "proxy.mark.hint":
    "The HTTP and HTTPS of this pane go through the recording proxy (leader x s stops it)",
  "proxy.layer.http": "HTTP",
  "proxy.layer.http.hint":
    "Record the HTTP and HTTPS of this pane. When off, they only pass through the proxy and nothing is recorded (t)",
  "proxy.layer.sql": "SQL",
  "proxy.layer.tcp": "TCP",
  "proxy.layer.later": "Not available yet",
  "proxy.where.term": "{machine} · 127.0.0.1:{port} · this pane",
  "proxy.where.browser": "127.0.0.1:{port} · this pane, with its own logins",
  "proxy.empty.term":
    "Nothing has passed yet. Run a command such as curl in this pane. Programs that do not read HTTPS_PROXY do not pass.",
  "proxy.empty.browser":
    "Nothing has passed yet. The page was reloaded through the proxy with data of its own, so the logins of the other tabs are not visible here. Open a page or reload it.",
  "proxy.empty.off":
    "HTTP is off, so nothing is recorded. The traffic of this pane still goes through the proxy. Turn HTTP on to record it.",
  "proxy.col.method": "Method",
  "proxy.col.status": "Status",
  "proxy.col.url": "Host and path",
  "proxy.col.size": "Size",
  "proxy.col.time": "Time",
  "proxy.detail.none": "Select an exchange to see its request and response.",
  "proxy.detail.loading": "Reading…",
  "proxy.side.request": "Request",
  "proxy.side.response": "Response",
  "proxy.headers": "Headers",
  "proxy.body": "Body",
  "proxy.body.empty": "No body.",
  "proxy.body.binary": "The body is not text ({size}).",
  "proxy.body.encoded":
    "The body is compressed with {encoding}, which cannot be shown ({size}).",
  "proxy.body.truncated": "The body is {size}; only its beginning is kept.",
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
    "Change the method, the URL, the headers and the body, and send it again through the proxy. The response shows up in the list of the panel; the page and the shell do not get it. For a held request, what you send here goes on in its place, and the page or the shell gets the response.",
  "place.proxyEdit.send":
    "Send the request (a held request goes on with your changes)",
  "place.proxyEdit.cancel": "Stop editing (nothing is sent)",
  "cannot.proxy.noFlow": "Select an exchange first.",
  "cannot.proxy.notHeld":
    "Select a held request first (a row whose status is ||).",
  "err.proxy.hold": "Could not change whether requests are held",
  "err.proxy.release": "Could not release the held request",
  "proxy.hold.start": "Hold requests",
  "proxy.hold.stop": "Stop holding",
  "proxy.hold.hint":
    "Hold the requests of this tab before they are sent, to forward, edit or drop each one (i)",
  "proxy.hold.count": "Holding requests · {count} held",
  "proxy.held.note": "Held: this request has not been sent yet.",
  "proxy.held.forward": "Forward",
  "proxy.held.edit": "Edit",
  "proxy.held.drop": "Drop",
  "proxy.edited": "Edited in the panel before it was sent",
  "proxy.body.unread":
    "The body has not been read while the request is held (its size is unknown, or it is larger than the record keeps). It is sent as it is.",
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
    "The body of the held request has not been read (its size is unknown, or it is larger than the record keeps), so it cannot be edited here. It is sent as it is.",
  "cannot.proxy.noDetail":
    "The proxy no longer keeps this exchange, so it cannot be edited.",
  "proxy.resentFrom": "Resent from #{id}",
  "proxy.edit.title": "Edit and resend #{id}",
  "proxy.edit.method": "Method",
  "proxy.edit.url": "URL",
  "proxy.edit.connectTo": "Connect to",
  "proxy.edit.connectToHint":
    "The original exchange connected here (host:port) instead of the host of the URL, as curl --connect-to does. The request is sent here, with the name in the URL as Host. Clear it to send to the host of the URL.",
  "proxy.edit.headersHint":
    "One header on each line, as Name: value. Host comes from the URL, and Content-Length from the body.",
  "proxy.edit.body.binary":
    "The body is not text ({size}); it is sent as it was.",
  "proxy.edit.body.encoded":
    "The body is compressed ({size}); it is sent as it was.",
  "proxy.edit.body.cut":
    "Only the beginning of the body ({size}) was kept, so it cannot be sent as it was. The body you write here is sent.",
  "proxy.edit.send": "Send",
  "proxy.edit.sending": "Sending…",
  "proxy.edit.cancel": "Cancel",
  "proxy.edit.badHeader":
    "Line {line} of the headers is not in the form Name: value.",
  "settings.title": "Settings",
  "settings.lead": "Changes are written to config.local.toml",
  "settings.example.image": "Example: ~/Pictures/wall.jpg",
  "settings.example.preview": "Example: glow {file}",
  "settings.example.startDir": "Home folder",
  "settings.example.shell": "Example: /bin/zsh",
  "settings.example.passkey": "Example: github.com",
  "settings.changed": "Changed",
  "settings.was": "was {value}",
  "settings.unset": "empty",
  "settings.restartNeeded": "after a restart",
  "settings.pendingAll": "Restart to use the new {names}.",
  "settings.nameSep": ", ",
  "settings.keys.edit": "edit",
  "settings.keys.type": "type a number",
  "settings.list": "Settings",
  "settings.section.screen": "Window",
  "settings.section.terminal": "Terminal",
  "settings.section.browser": "Browser",
  "settings.section.others": "More",
  "settings.name.uiLanguage": "Language",
  "settings.name.gap": "Gap between Panes",
  "settings.name.tabsHeight": "Height of the tab list",
  "settings.name.image": "Background image",
  "settings.name.sound": "Notification sound",
  "settings.name.preview": "Memo preview",
  "settings.name.startDir": "Starting folder",
  "settings.name.shell": "Shell",
  "settings.name.paneReach": "Reach of kisui pane",
  "settings.name.idleStop": "Days to keep terminals",
  "settings.name.browser": "Built-in browser",
  "settings.name.passkey": "Sites that log in with a passkey",
  "settings.name.shortcuts": "Shortcuts",
  "settings.name.machines": "Machines",
  "settings.name.mascot": "Character",
  "settings.name.db": "Database connections",
  "settings.about.uiLanguage": "Text of the Window and the kisui command",
  "settings.about.gap": "0 leaves no gap",
  "settings.about.tabsHeight":
    "The most it takes of the Sidebar while the File tree shows",
  "settings.about.image":
    "Path of the image behind the Panes (in full screen on a Mac)",
  "settings.about.sound": "When a program in a terminal sends a notification",
  "settings.about.preview":
    "The command to show a memo. {file} becomes its path",
  "settings.about.startDir": "Where a new workspace starts",
  "settings.about.shell": "Path of the shell. From the next terminal",
  "settings.about.paneReach": "Which Panes a coding agent can type into",
  "settings.about.idleStop":
    "Days without a Window until they stop. 0 keeps them",
  "settings.about.browser": "Open web pages in tabs of kisui-terminal",
  "settings.about.passkey": "Separate with spaces",
  "settings.about.shortcuts": "Keys that run an operation at once",
  "settings.about.machines": "Add, rename, remove",
  "settings.about.mascot": "The one that carries the Leader guide",
  "settings.about.db": "Add, edit, remove",
  "settings.value.on": "On",
  "settings.value.off": "Off",
  "settings.value.ownPane": "Its own",
  "settings.value.allPanes": "All",
  "settings.value.osSound": "Sound of the OS",
  "settings.value.silent": "No sound",
  "settings.value.days": "{n} days",
  "settings.value.never": "Never stop",
  "settings.restartAsk": "Restart kisui-terminal? The terminals keep running.",
  "settings.err.image": "Write a path that starts with / or ~/.",
  "settings.err.notFile": "There is no file {path}.",
  "settings.err.preview":
    "This does not read as a command. Write one such as glow {file}.",
  "settings.err.passkey":
    "Write names such as github.com, without https:// or a path.",
  "settings.err.suffix":
    "{site} cannot be used: anyone can have a site under it. Write the name of the site itself.",
  "settings.err.write": "Not changed: {error}",
  "settings.err.read": "The settings could not be read",
  "settings.err.restart": "Could not restart",
  "settings.now.shortcuts": "{n} added",
  "settings.now.machines": "{n}",
  "settings.now.db": "{n}",
  "settings.now.none": "none",
  "settings.err.number": "Write a whole number from {min} to {max}.",
  "settings.foot.selected": "Selected setting",
  "settings.foot.typing": "Typing",
  "settings.keys.change": "change",
  "settings.keys.open": "open",
  "settings.keys.reset": "reset",
  "settings.keys.restart": "restart",
  "settings.keys.save": "save",
  "settings.keys.cancel": "cancel",
  "settings.shortcuts.title": "Shortcuts",
  "settings.shortcuts.list": "Shortcuts",
  "settings.shortcuts.off": "off",
  "settings.shortcuts.press": "Press the keys to use (Esc to stop)",
  "settings.shortcuts.choose": "Operation for {key}",
  "settings.shortcuts.filter": "Filter",
  "settings.shortcuts.noMatch": "No operation matches",
  "settings.shortcuts.replaces": '{key} runs "{label}" now. It is replaced.',
  "settings.shortcuts.fixed":
    "This one is written in config.toml. Change its operation here, or remove it in config.toml.",
  "settings.shortcuts.foot.selected": "Selected Shortcut",
  "settings.shortcuts.foot.list": "Shortcuts",
  "settings.shortcuts.keys.add": "add",
  "settings.shortcuts.keys.remove": "remove",
  "settings.shortcuts.keys.off": "turn off",
} as const satisfies Record<string, string>;

/** 表のキー。`T` に渡す。 */
export type Key = keyof typeof en;
