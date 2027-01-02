// 設定の画面とシェルの設定の文。
import type { Entries } from "./entry.ts";

export const settings = {
  "termSettings.title": "Terminal settings",
  "termSettings.save": "Save",
  "termSettings.lead": {
    ja: "{machine} の新しいターミナルが始まるフォルダと、そのシェルです。どちらも、そのマシンでのパスを書きます（~ は、そのマシンのホーム）。空の欄は、そのマシン自身の設定のままにします。次に開くターミナルから使います。",
    en: "The folder a new terminal of {machine} starts in, and its shell. Both are paths on that machine (~ is its home folder). An empty field keeps the setting of that machine itself. It is used from the next terminal you open.",
  },
  "termSettings.startDir": { ja: "始めるフォルダ", en: "Start folder" },
  "termSettings.startDirPlaceholder": {
    ja: "~/work（空なら、そのマシンの start_dir。無ければホーム）",
    en: "~/work (if empty: start_dir of that machine, or its home folder)",
  },
  "termSettings.shell": { ja: "シェル", en: "Shell" },
  "termSettings.shellPlaceholder": {
    ja: "/usr/bin/fish（空なら、そのマシンのシェル。$SHELL）",
    en: "/usr/bin/fish (if empty: the shell of that machine, $SHELL)",
  },
  "termSettings.err.startDir": {
    ja: "始めるフォルダは、絶対パスか、~ で始まるパスで書いてください",
    en: "Write the start folder as an absolute path, or as a path that starts with ~",
  },
  "termSettings.err.shell": {
    ja: "シェルは、そのファイルの絶対パスか、~/ で始まるパスで書いてください（引数は書けません）",
    en: "Write the shell as the absolute path of its file, or as a path that starts with ~/ (arguments cannot be written)",
  },
  "termSettings.err.control": {
    ja: "パスに制御文字は書けません",
    en: "A path cannot have a control character",
  },
  "termSettings.err.notDir": {
    ja: "{path} というフォルダは、この PC にありません",
    en: "{path} is not a folder that exists on this computer",
  },
  "termSettings.err.notExec": {
    ja: "{path} は、この PC で実行できるファイルではありません",
    en: "{path} is not a file that can be run on this computer",
  },
  "settings.title": "Settings",
  "settings.lead": {
    ja: "変えたものは config.local.toml に書きます",
    en: "Changes are written to config.local.toml",
  },
  "settings.example.image": {
    ja: "例：~/Pictures/wall.jpg",
    en: "Example: ~/Pictures/wall.jpg",
  },
  "settings.example.preview": {
    ja: "例：glow {file}",
    en: "Example: glow {file}",
  },
  "settings.example.startDir": { ja: "ホームのフォルダ", en: "Home folder" },
  "settings.example.shell": { ja: "例：/bin/zsh", en: "Example: /bin/zsh" },
  "settings.example.passkey": {
    ja: "例：github.com",
    en: "Example: github.com",
  },
  "settings.changed": { ja: "変更済み", en: "Changed" },
  "settings.was": { ja: "元の値：{value}", en: "was {value}" },
  "settings.unset": { ja: "空", en: "empty" },
  "settings.restartNeeded": {
    ja: "再起動すると効きます",
    en: "after a restart",
  },
  "settings.pendingAll": {
    ja: "{names}は、再起動すると新しい値になります。",
    en: "Restart to use the new {names}.",
  },
  "settings.nameSep": { ja: "・", en: ", " },
  "settings.keys.edit": "edit",
  "settings.keys.type": "type a number",
  "settings.list": { ja: "設定の一覧", en: "Settings" },
  "settings.section.screen": { ja: "画面", en: "Window" },
  "settings.section.terminal": { ja: "ターミナル", en: "Terminal" },
  "settings.section.browser": { ja: "ブラウザ", en: "Browser" },
  "settings.section.others": { ja: "ほか", en: "More" },
  "settings.name.uiLanguage": { ja: "表示の言語", en: "Language" },
  "settings.name.gap": { ja: "ペインの間のすき間", en: "Gap between Panes" },
  "settings.name.tabsHeight": {
    ja: "タブの一覧の高さ",
    en: "Height of the tab list",
  },
  "settings.name.image": { ja: "背景の画像", en: "Background image" },
  "settings.name.sound": { ja: "通知の音", en: "Notification sound" },
  "settings.name.preview": { ja: "メモのプレビュー", en: "Memo preview" },
  "settings.name.startDir": { ja: "始めるフォルダ", en: "Starting folder" },
  "settings.name.shell": { ja: "シェル", en: "Shell" },
  "settings.name.paneReach": {
    ja: "kisui pane で操作できるペイン",
    en: "Reach of kisui pane",
  },
  "settings.name.idleStop": {
    ja: "ターミナルを残す日数",
    en: "Days to keep terminals",
  },
  "settings.name.browser": { ja: "内蔵ブラウザ", en: "Built-in browser" },
  "settings.name.passkey": {
    ja: "パスキーでログインするサイト",
    en: "Sites that log in with a passkey",
  },
  "settings.name.shortcuts": { ja: "Shortcut", en: "Shortcuts" },
  "settings.name.machines": { ja: "マシン", en: "Machines" },
  "settings.name.mascot": { ja: "キャラクター", en: "Character" },
  "settings.name.db": { ja: "DB の接続", en: "Database connections" },
  "settings.about.uiLanguage": {
    ja: "画面と kisui コマンドの文",
    en: "Text of the Window and the kisui command",
  },
  "settings.about.gap": {
    ja: "0 にすると、すき間なしで並びます",
    en: "0 leaves no gap",
  },
  "settings.about.tabsHeight": {
    ja: "ファイルツリーが出ているときに、サイドバーの何 % まで使うか",
    en: "The most it takes of the Sidebar while the File tree shows",
  },
  "settings.about.image": {
    ja: "後ろに敷く画像のパス（Mac ではフルスクリーンのとき）",
    en: "Path of the image behind the Panes (in full screen on a Mac)",
  },
  "settings.about.sound": {
    ja: "ターミナルの中のプログラムが通知を出したときの音",
    en: "When a program in a terminal sends a notification",
  },
  "settings.about.preview": {
    ja: "メモを表示するコマンド。{file} がメモのパスになります",
    en: "The command to show a memo. {file} becomes its path",
  },
  "settings.about.startDir": {
    ja: "新しいワークスペースが始まる場所",
    en: "Where a new workspace starts",
  },
  "settings.about.shell": {
    ja: "シェルのパス。次に作るターミナルから使います",
    en: "Path of the shell. From the next terminal",
  },
  "settings.about.paneReach": {
    ja: "コーディングエージェントが、どのペインに打てるか",
    en: "Which Panes a coding agent can type into",
  },
  "settings.about.idleStop": {
    ja: "Window を開かない日がこれだけ続くと止めます。0 なら止めません",
    en: "Days without a Window until they stop. 0 keeps them",
  },
  "settings.about.browser": {
    ja: "Web のページを kisui-terminal のタブで開きます",
    en: "Open web pages in tabs of kisui-terminal",
  },
  "settings.about.passkey": {
    ja: "サイトの名前を、空白で区切って書きます",
    en: "Separate with spaces",
  },
  "settings.about.shortcuts": {
    ja: "リーダーを通さずに、1 回で押せるキー",
    en: "Keys that run an operation at once",
  },
  "settings.about.machines": {
    ja: "足す・名前を変える・外す",
    en: "Add, rename, remove",
  },
  "settings.about.mascot": {
    ja: "リーダーの案内を運ぶキャラクターを選ぶ",
    en: "The one that carries the Leader guide",
  },
  "settings.about.db": { ja: "足す・直す・消す", en: "Add, edit, remove" },
  "settings.value.on": { ja: "使う", en: "On" },
  "settings.value.off": { ja: "使わない", en: "Off" },
  "settings.value.ownPane": { ja: "自分が開いたもの", en: "Its own" },
  "settings.value.allPanes": { ja: "全部", en: "All" },
  "settings.value.osSound": { ja: "OS の音", en: "Sound of the OS" },
  "settings.value.silent": { ja: "鳴らさない", en: "No sound" },
  "settings.value.days": { ja: "{n} 日", en: "{n} days" },
  "settings.value.never": { ja: "止めない", en: "Never stop" },
  "settings.restartAsk": {
    ja: "kisui-terminal を再起動しますか？ ターミナルは動いたまま残ります。",
    en: "Restart kisui-terminal? The terminals keep running.",
  },
  "settings.err.image": {
    ja: "/ か ~/ で始まるパスを書いてください。",
    en: "Write a path that starts with / or ~/.",
  },
  "settings.err.notFile": {
    ja: "{path} というファイルはありません。",
    en: "There is no file {path}.",
  },
  "settings.err.preview": {
    ja: "コマンドとして読めません。glow {file} のように書いてください。",
    en: "This does not read as a command. Write one such as glow {file}.",
  },
  "settings.err.passkey": {
    ja: "github.com のような名前を書いてください。https:// やパスは書きません。",
    en: "Write names such as github.com, without https:// or a path.",
  },
  "settings.err.suffix": {
    ja: "{site} は使えません。その下には、だれでもサイトを持てるためです。サイトの名前そのものを書いてください。",
    en: "{site} cannot be used: anyone can have a site under it. Write the name of the site itself.",
  },
  "settings.err.write": {
    ja: "変えられませんでした：{error}",
    en: "Not changed: {error}",
  },
  "settings.err.read": {
    ja: "設定を読めませんでした",
    en: "The settings could not be read",
  },
  "settings.err.restart": {
    ja: "再起動できませんでした",
    en: "Could not restart",
  },
  "settings.now.shortcuts": { ja: "足したもの {n}", en: "{n} added" },
  "settings.now.machines": { ja: "{n} 台", en: "{n}" },
  "settings.now.db": { ja: "{n} 個", en: "{n}" },
  "settings.now.none": { ja: "なし", en: "none" },
  "settings.err.number": {
    ja: "{min}〜{max} の整数を書いてください。",
    en: "Write a whole number from {min} to {max}.",
  },
  "settings.foot.selected": { ja: "選んでいる設定", en: "Selected setting" },
  "settings.foot.typing": { ja: "入力中", en: "Typing" },
  "settings.keys.change": "change",
  "settings.keys.open": "open",
  "settings.keys.reset": "reset",
  "settings.keys.restart": "restart",
  "settings.keys.save": "save",
  "settings.keys.cancel": "cancel",
  "settings.shortcuts.title": "Shortcuts",
  "settings.shortcuts.list": { ja: "Shortcut の一覧", en: "Shortcuts" },
  "settings.shortcuts.off": { ja: "消しています", en: "off" },
  "settings.shortcuts.press": {
    ja: "使うキーを押してください（Esc でやめる）",
    en: "Press the keys to use (Esc to stop)",
  },
  "settings.shortcuts.choose": {
    ja: "{key} で行う操作",
    en: "Operation for {key}",
  },
  "settings.shortcuts.filter": { ja: "絞り込む", en: "Filter" },
  "settings.shortcuts.noMatch": {
    ja: "当てはまる操作がありません",
    en: "No operation matches",
  },
  "settings.shortcuts.replaces": {
    ja: "{key} は今「{label}」です。選ぶと入れ替わります。",
    en: '{key} runs "{label}" now. It is replaced.',
  },
  "settings.shortcuts.fixed": {
    ja: "これは config.toml に書いてあります。操作はここで変えられます。消すのは config.toml でします。",
    en: "This one is written in config.toml. Change its operation here, or remove it in config.toml.",
  },
  "settings.shortcuts.foot.selected": {
    ja: "選んでいる Shortcut",
    en: "Selected Shortcut",
  },
  "settings.shortcuts.foot.list": { ja: "Shortcut の一覧", en: "Shortcuts" },
  "settings.shortcuts.keys.add": "add",
  "settings.shortcuts.keys.remove": "remove",
  "settings.shortcuts.keys.off": "turn off",
} as const satisfies Entries;
