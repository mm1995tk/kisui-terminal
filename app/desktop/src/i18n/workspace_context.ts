// Workspace context（#607）の文。
import type { Entries } from "./entry.ts";

export const workspaceContext = {
  "contextCli.err.noWorkspace": {
    ja: "この Pane の Terminal tab が、Window のどの Workspace にも入っていないので、読める Workspace context がありません。",
    en: "The terminal tab of this pane is in no workspace of the window, so there is no Workspace context to read.",
  },
  "contextCli.err.noWorkspaceGlobal": {
    ja: "この Pane の Terminal tab は、Window のどのワークスペースにも入っていないので、Global context を使えません。",
    en: "The terminal tab of this pane is in no workspace of the window, so it cannot use the Global context.",
  },
  "contextCli.err.read": {
    ja: "{context} を読めませんでした：{error}",
    en: "The {context} could not be read: {error}",
  },
  "contextCli.err.noWorkspaceAdd": {
    ja: "この Pane の Terminal tab は、Window のどのワークスペースにも入っていないので、足す先の Workspace context がありません。",
    en: "The terminal tab of this pane is in no workspace of the window, so there is no Workspace context to add to.",
  },
  "contextCli.err.machine": {
    ja: "この Pane の Machine の名前を出せないので、フォルダを足しませんでした。",
    en: "The name of the machine of this pane cannot be shown, so the folder was not added.",
  },
  "contextCli.err.busy": {
    ja: "この Machine から足す頼みを、もう人に聞いているところなので、足しませんでした。聞いている分に答えが出てから、もう一度頼んでください。",
    en: "The person is already being asked about other additions from this machine, so this was not added. Ask again after those are answered.",
  },
  "contextCli.err.denied": {
    ja: "kisui-terminal で許されなかったので、{context} に何も足しませんでした",
    en: "kisui-terminal did not allow it, so nothing was added to the {context}",
  },
  "contextAsk.label": {
    ja: "Workspace context に足す",
    en: "Adding to the Workspace context",
  },
  "contextAsk.title": "Add to the Workspace context?",
  "contextAsk.lead": {
    ja: "{machine} の Terminal tab「{tab}」の Pane の中のコマンド（kisui workspace context add）が、ワークスペース「{workspace}」の Workspace context に、下のものを足そうとしています。足したものは、あとでコーディングエージェントが作業の資料として読むことがあります。頼んだ覚えがなければ許さないでください。",
    en: 'A command in a pane of the terminal tab "{tab}" on {machine} (kisui workspace context add) is trying to add the item below to the Workspace context of the workspace "{workspace}". Coding agents may read it later as material for the work. If you did not ask for it, do not allow it.',
  },
  "contextAsk.global.label": {
    ja: "Global context に足す",
    en: "Adding to the Global context",
  },
  "contextAsk.global.title": "Add to the Global context?",
  "contextAsk.global.lead": {
    ja: "{machine} の Terminal tab「{tab}」の Pane の中のコマンド（kisui global-context add）が、Global context に、下のものを足そうとしています。足したものは、すべてのワークスペースのコーディングエージェントが、作業の資料として読むことがあります。頼んだ覚えがなければ許さないでください。",
    en: 'A command in a pane of the terminal tab "{tab}" on {machine} (kisui global-context add) is trying to add the item below to the Global context. Coding agents of every workspace may read it later as material for the work. If you did not ask for it, do not allow it.',
  },
  "contextAsk.field.machine": { ja: "頼んだ Machine", en: "Machine that asks" },
  "contextAsk.field.tab": {
    ja: "頼んだ Terminal tab",
    en: "Terminal tab that asks",
  },
  "contextAsk.field.workspace": { ja: "ワークスペース", en: "Workspace" },
  "contextAsk.field.title": { ja: "題", en: "Title" },
  "contextAsk.field.url": "URL",
  "contextAsk.field.pathMachine": {
    ja: "フォルダのある Machine",
    en: "Machine of the folder",
  },
  "contextAsk.field.path": { ja: "フォルダ", en: "Folder" },
  "contextAsk.noTitle": { ja: "（無し）", en: "(none)" },
  "contextAsk.unshown": {
    ja: "（許す字でない字か、続く空白を含むので出せません）",
    en: "(cannot be shown: it has a character that is not allowed, or spaces in a row)",
  },
  "contextAsk.waiting": {
    ja: "このあとに、ほかの頼みが {count} 件待っています。",
    en: "{count} more request(s) are waiting after this one.",
  },
  "contextAsk.allow": "Add",
  "workspaceContext.title": "Workspace context",
  "workspaceContext.lead": {
    ja: "ワークスペース {name} で使う URL・フォルダ・メモです。どのマシンのエージェントも読めるので、秘密（パスワード・トークン・署名付きの URL）は書かないでください。",
    en: "URLs, folders and memos used in workspace {name}. Agents on any machine can read them, so do not write secrets (passwords, tokens, signed URLs).",
  },
  "workspaceContext.name.workspace": "Workspace context",
  "workspaceContext.name.global": "Global context",
  "workspaceContext.section.workspace": {
    ja: "このワークスペース（{name}）",
    en: "This workspace ({name})",
  },
  "workspaceContext.section.global": {
    ja: "Global context（どのワークスペースからも読める）",
    en: "Global context (every workspace can read it)",
  },
  "workspaceContext.list": {
    ja: "Workspace context の項目",
    en: "Items of the Workspace context",
  },
  "workspaceContext.kind.url": "URL",
  "workspaceContext.kind.path": { ja: "フォルダ", en: "Folder" },
  "workspaceContext.kind.memo": { ja: "メモ", en: "Memo" },
  "workspaceContext.memo.untitled": { ja: "題の無いメモ", en: "Untitled memo" },
  "workspaceContext.memo.hint": {
    ja: 'Markdown として描かずに、そのまま出しています。コマンドでプレビューするには、config.toml に書いてください。例：[gui.context] preview = "glow {file}"',
    en: 'Shown as plain text. To preview a memo with a command, write it in config.toml, for example: [gui.context] preview = "glow {file}"',
  },
  "workspaceContext.memo.truncated": {
    ja: "初めの {max} 字だけを出しています。",
    en: "Only the first {max} characters are shown.",
  },
  "workspaceContext.memo.text": { ja: "メモの中身", en: "Text of the memo" },
  "workspaceContext.memo.lead": {
    ja: "メモの題を入れてください。Enter で登録し、この PC の新しいターミナルのタブで $EDITOR が開きます。Esc でやめます。",
    en: "Type a title for the memo. Enter adds it and opens it with $EDITOR in a new terminal tab on this computer; Esc cancels.",
  },
  "workspaceContext.machineGone": {
    ja: "{machine}（マシンの一覧にありません）",
    en: "{machine} (not in the machine list)",
  },
  "workspaceContext.empty.none": {
    ja: "まだ何も登録していません",
    en: "Nothing is registered yet",
  },
  "workspaceContext.empty.loading": { ja: "読み込んでいます…", en: "Loading…" },
  "workspaceContext.empty.failed": {
    ja: "Workspace context を読めませんでした",
    en: "Could not read the Workspace context",
  },
  "workspaceContext.confirmRemoveGlobal": {
    ja: "すべてのワークスペースから消えます。",
    en: "It is deleted from every workspace.",
  },
  "workspaceContext.confirmRemoveMemo": {
    ja: "書いた中身のファイルも消えます。",
    en: "Its file, with the text you wrote, is deleted too.",
  },
  "workspaceContext.keys.open": "open",
  "workspaceContext.keys.pane": "open in pane",
  "workspaceContext.keys.external": "open in OS browser",
  "workspaceContext.keys.window": "open in Detached Window",
  "workspaceContext.keys.edit": "edit",
  "workspaceContext.keys.copy": "copy",
  "workspaceContext.keys.remove": "delete",
  "workspaceContext.keys.add": "add",
  "workspaceContext.keys.addMemo": "add memo",
  "workspaceContext.foot.selected": {
    ja: "選んでいる項目",
    en: "Selected item",
  },
  "workspaceContext.foot.workspace": {
    ja: "このワークスペース",
    en: "This workspace",
  },
  "workspaceContext.foot.global": "Global context",
  "workspaceContext.foot.addingGlobal": {
    ja: "Global context に足す項目を入力中",
    en: "Adding an item to the Global context",
  },
  "workspaceContext.foot.addingGlobalMemo": {
    ja: "Global context に足すメモを入力中",
    en: "Adding a memo to the Global context",
  },
  "workspaceContext.foot.adding": { ja: "項目を入力中", en: "Adding an item" },
  "workspaceContext.foot.addingMemo": {
    ja: "メモを入力中",
    en: "Adding a memo",
  },
  "workspaceContext.foot.editing": {
    ja: "項目を直す入力中",
    en: "Editing an item",
  },
  "workspaceContext.foot.editingMemo": {
    ja: "メモを直す入力中",
    en: "Editing a memo",
  },
  "workspaceContext.foot.viewing": { ja: "メモの中身", en: "Text of the memo" },
  "workspaceContext.add.lead": {
    ja: "URL（http:// か https://）か、フォルダのパス（絶対パスか、~/ で始まるパス）を入れてください。Enter で登録し、Esc でやめます。",
    en: "Type a URL (http:// or https://) or the path of a folder (an absolute path, or one that starts with ~/). Enter adds it, Esc cancels.",
  },
  "workspaceContext.add.entry": { ja: "URL かパス", en: "URL or path" },
  "workspaceContext.add.entryPlaceholder": {
    ja: "https://example.com/docs  または  ~/work/another-repo",
    en: "https://example.com/docs  or  ~/work/another-repo",
  },
  "workspaceContext.add.title": {
    ja: "題（省けます）",
    en: "Title (optional)",
  },
  "workspaceContext.add.titlePlaceholder": {
    ja: "一覧に出す名前",
    en: "The name shown in the list",
  },
  "workspaceContext.add.machine": {
    ja: "フォルダのあるマシン",
    en: "Machine of the folder",
  },
  "workspaceContext.edit.lead": {
    ja: "URL かパス・題・マシンを直してください。Enter で一覧の同じ場所に覚え、Esc でやめます。",
    en: "Fix the URL or path, the title, and the machine. Enter saves it in the same place in the list, Esc cancels.",
  },
  "workspaceContext.editMemo.lead": {
    ja: "要ればメモの題を直してください（空にすると題を外します）。Enter で覚えて、この PC の新しいターミナルのタブで $EDITOR でメモを開きます。Esc でやめます。",
    en: "Fix the title of the memo if you need to (empty removes it). Enter saves it and opens the memo with $EDITOR in a new terminal tab on this computer; Esc cancels.",
  },
  "workspaceContext.err.goneItem": {
    ja: "その項目は、もう一覧にありません",
    en: "That item is no longer in the list",
  },
  "workspaceContext.err.dup": {
    ja: "同じものが、もう一覧にあります",
    en: "The list already has the same item",
  },
  "workspaceContext.err.memoBusy": {
    ja: "ほかのメモを開いているところです。少し待ってから、もう一度 Enter を押してください。",
    en: "Another memo is being opened. Press Enter again in a moment.",
  },
  "workspaceContext.err.memoKind": {
    ja: "メモは、同じメモ（題を替えたもの）にだけ置き換えられます",
    en: "A memo can only be replaced with the same memo (with a new title)",
  },
  "workspaceContext.err.empty": {
    ja: "URL かパスを入れてください",
    en: "Type a URL or a path",
  },
  "workspaceContext.err.chars": {
    ja: "URL・パス・題に書けるのは、描かれる文字・数字・句読点・記号と、ふつうの空白だけです（制御文字・見えない字・文字の向きを変える字・ほかの種類の空白は書けません）",
    en: "A URL, a path and a title can only have letters, numbers, punctuation and symbols that are drawn, and ordinary spaces: no control character, invisible character, character that changes the direction of the text, or other kind of space",
  },
  "workspaceContext.err.spaces": {
    ja: "パスと題に、続く空白は書けません。パスの末尾の空白も書けません",
    en: "A path and a title cannot have two spaces in a row, and a path cannot end with a space",
  },
  "workspaceContext.err.form": {
    ja: "この項目は登録できません",
    en: "This item cannot be registered",
  },
  "workspaceContext.err.fix": {
    ja: "項目を確かめられませんでした：{error}",
    en: "Could not check the item: {error}",
  },
  "workspaceContext.err.fixAnswer": {
    ja: "項目を確かめられませんでした：Window の native 側の答えを読めませんでした",
    en: "Could not check the item: the answer from the window was not understood",
  },
  "workspaceContext.tidied.title": {
    ja: "Workspace context を片付けました",
    en: "Workspace context was tidied",
  },
  "workspaceContext.tidied.done": {
    ja: "覚えていた項目に、Workspace context の決まりに合わないものがありました。{dropped} 件を外し、{untitled} 件は題だけを外しました。元の値は {file} に残してあります",
    en: "Some saved items did not follow the rules of the Workspace context: {dropped} item(s) were removed, and {untitled} title(s) were removed from items that stay. They are kept as they were in {file}",
  },
  "workspaceContext.tidied.pending": {
    ja: "覚えている項目に、Workspace context の決まりに合わないものがあります（外すもの {dropped} 件、題を外すもの {untitled} 件）。元の値を控えのファイルに書けなかったので、覚えたファイルはそのままです。書けるようになるまで、Workspace context は変えられません",
    en: "Some saved items do not follow the rules of the Workspace context ({dropped} item(s) to remove, {untitled} title(s) to remove), but they could not be set aside in a file, so the saved file was left as it is. Until that works, the Workspace context cannot be changed",
  },
  "workspaceContext.err.long": {
    ja: "URL かパスが長すぎます",
    en: "The URL or the path is too long",
  },
  "workspaceContext.err.url": {
    ja: "http:// か https:// で始まる URL か、/ か ~/ で始まるパスを入れてください",
    en: "Type a URL that starts with http:// or https://, or a path that starts with / or ~/",
  },
  "workspaceContext.err.userinfo": {
    ja: "ユーザー名やパスワードの入った URL は登録できません",
    en: "A URL with a user name or a password cannot be registered",
  },
  "workspaceContext.err.path": {
    ja: "パスは、絶対パスか、~/ で始まるパスで書いてください（相対パスと ~user の形は登録できません）",
    en: "Type the path as an absolute path, or one that starts with ~/ (a relative path and ~user cannot be registered)",
  },
  "workspaceContext.err.titleLong": {
    ja: "題が長すぎます（{max} 字まで）",
    en: "The title is too long (at most {max} characters)",
  },
  "workspaceContext.err.noMachine": {
    ja: "フォルダのあるマシンを選んでください",
    en: "Choose the machine of the folder",
  },
  "workspaceContext.err.full": {
    ja: "1 つのワークスペースに登録できるのは {max} 個までです。先にどれかを消してください。",
    en: "A workspace can have at most {max} items. Delete one first.",
  },
  "workspaceContext.err.save": {
    ja: "{context} を保存できませんでした：{error}",
    en: "Could not save the {context}: {error}",
  },
  "workspaceContext.err.gone": {
    ja: "そのワークスペースは、もう閉じられています",
    en: "The workspace has been closed",
  },
  "workspaceContext.err.private": {
    ja: "シークレットのタブの URL は、Workspace context に足しません",
    en: "The URL of a private browser tab is not added to the Workspace context",
  },
  "workspaceContext.err.noPage": {
    ja: "このタブは、まだページを開いていません",
    en: "This tab has no page yet",
  },
  "workspaceContext.err.cwd": {
    ja: "ペインのフォルダを読めませんでした: {error}",
    en: "Could not read the folder of the pane: {error}",
  },
  "workspaceContext.err.memo": {
    ja: "メモを開けませんでした：{error}",
    en: "Could not open the memo: {error}",
  },
  "workspaceContext.err.memoAnswer": {
    ja: "メモを開けませんでした：Window の native 側の答えを読めませんでした",
    en: "Could not open the memo: the answer from the window was not understood",
  },
  "workspaceContext.cant.memo": {
    ja: "メモは、プレビュー（Enter）・書く（e）・消す（d）だけができます",
    en: "A memo can only be previewed (Enter), edited (e) or deleted (d)",
  },
  "workspaceContext.cant.paneUrl": {
    ja: "URL はペインでは開けません。Enter で、ブラウザのタブに開けます。",
    en: "A URL cannot be opened in a pane. Press Enter to open it in a browser tab.",
  },
  "workspaceContext.cant.paneNoTab": {
    ja: "フォルダをペインで開けるのは、このワークスペースのターミナルのタブを出している間だけです。Enter で、新しいターミナルのタブに開けます。",
    en: "A folder opens in a pane only while a terminal tab of this workspace is shown. Press Enter to open it in a new terminal tab.",
  },
  "workspaceContext.cant.paneOtherMachine": {
    ja: "フォルダは {machine} にありますが、今のタブは {tab} のものです。1 つのタブには 1 つのマシンのペインだけを置きます。Enter で、新しいターミナルのタブに開けます。",
    en: "The folder is on {machine}, but the current tab is on {tab}. A tab holds the panes of one machine. Press Enter to open it in a new terminal tab.",
  },
  "workspaceContext.cant.paneOldServe": {
    ja: "{machine} の kisui serve が古く、フォルダをペインで開けません。そのマシンの kisui-terminal を新しくするか、Enter で、新しいターミナルのタブに開いてください。",
    en: "The kisui serve of {machine} is too old to open a folder in a pane. Update kisui-terminal there, or press Enter to open it in a new terminal tab.",
  },
  "workspaceContext.cant.windowPath": {
    ja: "フォルダは Detached Window では開けません。Enter で、ターミナルのタブに開けます。",
    en: "A folder cannot be opened in a Detached Window. Press Enter to open it in a terminal tab.",
  },
  "workspaceContext.cant.windowNotShown": {
    ja: "ブラウザのタブは足しましたが、今見ているタブではない（別のワークスペースに移った）ので、Detached Window には移していません。そのタブを出して、リーダーの d で移してください。",
    en: "The browser tab was added to the workspace, but it is not the tab you are looking at (you moved to another workspace), so it was not moved to a Detached Window. Show it and press d after the leader to move it.",
  },
  "workspaceContext.cant.windowOff": {
    ja: "内蔵ブラウザが無効なので、URL を Detached Window では開けません。o で、OS のブラウザに開けます。",
    en: "The built-in browser is off, so a URL cannot be opened in a Detached Window. Press o to open it in the OS browser.",
  },
  "workspaceContext.cant.externalPath": {
    ja: "フォルダは OS のブラウザでは開けません。Enter で、ターミナルのタブに開けます。",
    en: "A folder cannot be opened in the OS browser. Enter opens it in a terminal tab.",
  },
  "workspaceContext.cant.noMachine": {
    ja: "{machine} がマシンの一覧に無いので、フォルダを開けません。マシンのダイアログ（リーダーの m）でマシンを足してください。",
    en: "{machine} is not in the machine list, so the folder cannot be opened. Add the machine in the machine dialog (leader m).",
  },
  "workspaceContext.cant.disconnected": {
    ja: "{machine} はつながっていないので、フォルダを開けません",
    en: "{machine} is not connected, so the folder cannot be opened",
  },
  "workspaceContext.cant.oldServe": {
    ja: "{machine} の kisui serve が古く、フォルダを開けません。そのマシンの kisui-terminal を新しくしてください",
    en: "The kisui serve of {machine} is too old to open a folder. Update kisui-terminal there.",
  },
} as const satisfies Entries;
