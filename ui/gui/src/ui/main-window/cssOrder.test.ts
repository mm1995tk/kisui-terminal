// メインウィンドウの CSS の並びの見張り（#313）。
// CSS は部品ごとのファイルに分けてあり、ビルドすると、部品を import した順に 1 つのファイルへ並ぶ。
// 同じ強さの規則は後のものが勝つので、import の順を変えると見た目が変わりうる。
// 部品の import を並べ替えた・部品を足した人が、気づかずに順を変えないよう、page.tsx からたどった順を確かめる。
// 順を変えるときは、見た目を確かめたうえで、ここの並びも直す。
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import path from "node:path/posix";
import { describe, it } from "node:test";

const src = new URL("../../", import.meta.url);

/** ファイルの場所。file は ui/gui/src からの相対か、根の apps/・ui-kit/ の中（package.json の imports の #apps/…・#ui-kit/…）。 */
const urlOf = (file: string): URL =>
  /^#(apps|ui-kit)\//.test(file)
    ? new URL(`../../../${file.slice(1)}`, src)
    : new URL(file, src);

/** ソースの中の、動かすときに読む import（型だけの import は、ビルドで消えるので除く）。書いた順。 */
export function runtimeImports(text: string): string[] {
  const out: string[] = [];
  const re = /^import\s+(type\s+)?(?:[^;"]*?\sfrom\s+)?"([^"]+)";/gm;
  for (const m of text.matchAll(re)) if (!m[1]) out.push(m[2]!);
  return out;
}

/** entry（ui/gui/src からの相対か、#apps/…・#ui-kit/…）から import を書いた順にたどり、初めて出会った順に CSS を並べる（ESM が動く順と同じ、深さ優先）。 */
function cssOrder(entry: string): string[] {
  const seen = new Set<string>();
  const css: string[] = [];
  const visit = (file: string) => {
    if (seen.has(file)) return;
    seen.add(file);
    if (file.endsWith(".css")) {
      css.push(file);
      return;
    }
    const url = urlOf(file);
    if (!/\.tsx?$/.test(file) || !existsSync(url)) return;
    for (const spec of runtimeImports(readFileSync(url, "utf8")))
      if (/^#(apps|ui-kit)\//.test(spec)) visit(spec);
      else if (spec.startsWith("#gui/")) visit(spec.slice("#gui/".length));
      else if (spec.startsWith("."))
        visit(path.normalize(path.join(path.dirname(file), spec)));
  };
  visit(entry);
  return css;
}

/**
 * 「このクラスだけ」を相手にする規則（.a、.a:hover、.a[data-x]）のクラス名。
 * 親の文脈つきの規則（.x .a）は、別のファイルの部品を、この場所だけ飾り替える書き方なので、数えない。
 * コメント・@ の規則・括弧の中は見ない。
 */
export function baseClasses(css: string): string[] {
  const out: string[] = [];
  const text = css
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/:(?:has|not|is|where)\([^()]*\)/g, "&")
    .replace(/\([^()]*\)/g, "")
    .replace(/\[[^\]]*\]/g, "");
  for (const m of text.matchAll(/([^{};]+)\{/g)) {
    const prelude = m[1]!.trim();
    if (prelude.startsWith("@")) continue;
    for (const sel of prelude.split(",")) {
      const c = /^\.([A-Za-z_][\w-]*)(?::{1,2}[\w-]+)*$/.exec(sel.trim());
      if (c) out.push(c[1]!);
    }
  }
  return out;
}

/** 2 つ以上のファイルが、規則の単独の相手として書いているクラス名（クラス名 → ファイルの一覧）。 */
export function sharedClasses(
  files: Record<string, string>,
): Map<string, string[]> {
  const owners = new Map<string, Set<string>>();
  for (const [file, css] of Object.entries(files))
    for (const c of baseClasses(css)) {
      const set = owners.get(c) ?? new Set<string>();
      set.add(file);
      owners.set(c, set);
    }
  const out = new Map<string, string[]>();
  for (const [c, set] of owners) if (set.size > 1) out.set(c, [...set].sort());
  return out;
}

describe("メインウィンドウの CSS の並び", () => {
  it("動かすときに読む import を、書いた順に取り出す（型だけの import は除く）", () => {
    assert.deepEqual(
      runtimeImports(
        [
          `import { a } from "./a.ts";`,
          `import type { B } from "./b.ts";`,
          `import {\n  c,\n  type C,\n} from "./c.tsx";`,
          `import "./d.css";`,
          `import styles from "./e.module.css";`,
        ].join("\n"),
      ),
      ["./a.ts", "./c.tsx", "./d.css", "./e.module.css"],
    );
  });

  it("page.tsx からたどった CSS の順は、決めた並びのとおり", () => {
    assert.deepEqual(cssOrder("ui/main-window/page.tsx"), [
      // キー操作のヒント（.key-hint・.kbd の規則だけを持ち、置き場の Dialog の規則と重ならない）。キーの一覧の Key footer が先に読む
      "#ui-kit/components/key-guide/key-hints.css",
      // リキッドグラスの面（data-glass を付けた要素の、面・縁・影・字の色）。面を使う部品は、これらを自分では書かない
      "#ui-kit/components/glass/glass.css",
      // カードの決まり（Dialog・知らせ）。常駐ツールの画面と共に使うので、ビルドでは別のファイルになる
      "#ui-kit/components/card/card.css",
      "ui/modules/commands/KeyListDialog.module.css",
      "ui/main-window/notifications/CopiedToast.module.css",
      "ui/main-window/notifications/ScaleToast.module.css",
      // その場の入力欄（.inline-* の規則だけを持ち、置き場のサイドバー・Workspace switcher の規則と重ならない）
      // 行の中で確かめる問い（.confirm-* と、確かめている行 [data-confirming] の規則だけを持つ）。カードの行の規則より後に読む。サイドバーのタブの行から
      "#ui-kit/components/confirm/confirm.css",
      "ui/modules/pane-head/ProxyMark.module.css",
      // Pane の上の端の帯（.pane-head* の規則だけを持つ）。開けなかった理由を出す間の URL バーの帯は、browser.css が「.x > .y」の形で上書きする。
      // マシンの名前の札を、サイドバーの見出しにも出すので、サイドバーが先に読む
      "ui/modules/pane-head/pane-head.css",
      "#ui-kit/components/input/inline-input.css",
      // 右クリックのメニュー（.popup-menu* の規則だけを持つ）
      "#ui-kit/components/popup-menu/popup-menu.css",
      "ui/main-window/sidebar/sidebar.css",
      // Key footer の、今効く操作の行（.key-footer-* の規則だけを持ち、ほかの CSS と規則が重ならない）。Workspace switcher が読む KeyFooter から
      "#ui-kit/components/key-guide/key-footer.css",
      // Workspace switcher。サイドバーの中に出すので、サイドバーの規則に重ねる
      "ui/main-window/sidebar/switcher/switcher.css",
      // ボタン（.button の規則だけを持ち、ほかの CSS と規則が重ならないので、カードとの前後は見た目に関わらない）。サイドバーの次に、Dialog が読む
      "#ui-kit/components/button/button.css",
      // Window の地と、その上の 2 枚の面の場所（.window-ground* の規則だけを持つ）
      "ui/modules/window-ground/window-ground.css",
      "ui/main-window/layout.css",
      // Pane の枠（.pane の規則だけを持ち、中身の規則と重ならない）。中身の CSS より先に読む
      "panes/pane.css",
      // Pane の並びと Pane border（.pane-grid・.pane-bar・.pane-others の規則だけを持つ）
      "panes/pane-grid.css",
      // kisui serve が動かすプログラム（ターミナル）のペインの枠（CSS Modules なので、クラス名はほかと重ならない）
      "ui/modules/apps/ProgramPane.module.css",
      // App のペインの枠と、App が落ちた理由（CSS Modules なので、クラス名はほかと重ならない）
      "ui/modules/apps/AppPane.module.css",
      // Tab に置く App の Pane の枠（CSS Modules なので、クラス名はほかと重ならない）
      "ui/modules/apps/AppFrame.module.css",
      "ui/main-window/content/EmptyWorkspace.module.css",
      // 空のタブの画面（CSS Modules なので、クラス名はほかと重ならない）
      "ui/main-window/content/EmptyTab.module.css",
      // 隠した Floating Pane のつまみ（CSS Modules なので、クラス名はほかと重ならない）
      "ui/main-window/content/FloatTab.module.css",
      // プロキシのパネル（#409。CSS Modules なので、クラス名はほかと重ならない）
      "ui/main-window/content/proxy/ProxyPanel.module.css",
      "#apps/browser/ui/browser.css",
      // 通信を記録している Pane の印（CSS Modules なので、クラス名はほかと重ならない）
      "#ui-kit/components/badge/badge.css",
      // 内蔵ブラウザのページのすぐ後ろの地（.page-ground の規則だけを持つ）
      "#apps/browser/ui/page-ask.css",
      "#apps/browser/ui/page-ground.css",
      // 字の定義（@font-face だけ）。起動のときに index.tsx が先に読むので、実際にはいちばん先に並ぶ
      "#ui-kit/styles/jetbrains-mono.css",
      "#ui-kit/styles/symbols-nerd-font.css",
      // App「editor」の画面に重ねて出すもの（.ed-* の規則だけを持ち、ほかの CSS と規則が重ならない）
      "#apps/editor/ui/gui/frontend/ui/popups/popups.css",
      // App「editor」の画面（.ed-* の規則だけを持ち、ほかの CSS と規則が重ならない）
      "#apps/editor/ui/gui/frontend/ui/editor.css",
      // DB のタブの画面（#347。CSS Modules なので、クラス名はほかと重ならない）
      "#apps/db/ui/DbTabView.module.css",
      // DB のタブがサイドバーに出す木（#374。CSS Modules なので、クラス名はほかと重ならない）
      "#apps/db/ui/tree/DbTree.module.css",
      // App が Main Window に出す Dialog：エージェントの SQL で上書きしてよいか（#382）・DB（#458）・ブラウザ（#459）。CSS Modules なので、
      // クラス名はほかと重ならない
      "#apps/db/ui/DbProposeDialog.module.css",
      "#apps/db/ui/DbWindow.module.css",
      "#apps/browser/ui/BrowserWindow.module.css",
      // ターミナルのペインの中（.terminal-* の規則だけを持ち、ほかの CSS と規則が重ならない）
      "#apps/terminal/ui/terminal.css",
      // 画像・動画・PDF のペイン（CSS Modules なので、クラス名はほかと重ならない）
      "#apps/media/ui/media.module.css",
      "ui/main-window/commands/LeaderMenu.module.css",
      // 設定の Dialog。CSS Modules なので、クラス名はほかと重ならない
      "ui/main-window/settings/SettingsDialog.module.css",
      // ssh の質問の Dialog の、マシンの行と質問の文の枠。CSS Modules なので、クラス名はほかと重ならない
      "ui/main-window/sessions/AskpassDialog.module.css",
      // ペインの Dialog（#457）。CSS Modules なので、クラス名はほかと重ならない
      "ui/modules/panes-dialog/PanesDialog.module.css",
      // Workspace context の一覧の Dialog（#607）。CSS Modules なので、クラス名はほかと重ならない
      "ui/main-window/workspace-context/WorkspaceContextDialog.module.css",
    ]);
  });

  // #339: Workspace switcher の .newtab が、内蔵ブラウザの新しいタブのページの .newtab（browser.css。position: absolute）と
  // 同じ強さで重なり、あとから読む browser.css が勝って、タブを作る行がつぶれた。
  // 同じクラス名を 2 つのファイルが飾ると、読む順で見た目が変わるので、ファイルごとにクラス名を分ける。
  it("同じクラス名を、2 つ以上の CSS ファイルが規則の相手にしていない", () => {
    const files: Record<string, string> = {};
    for (const f of cssOrder("ui/main-window/page.tsx"))
      if (!f.endsWith(".module.css")) files[f] = readFileSync(urlOf(f), "utf8");
    assert.deepEqual([...sharedClasses(files)], []);
  });

  it("2 つのファイルが同じクラス名を飾っていると見つける", () => {
    assert.deepEqual(
      [
        ...sharedClasses({
          "a.css": ".newtab { position: relative; }\n.x .y { color: red; }",
          "b.css":
            "/* .y */\n.newtab,\n.z:hover { inset: 0; }\n@media (a) { .w { top: 0 } }",
        }),
      ],
      [["newtab", ["a.css", "b.css"]]],
    );
  });

  it("属性つき・:hover つきは数え、:has() の中や子孫の規則は数えない", () => {
    assert.deepEqual(
      baseClasses(
        [
          '.c[data-x="1"] { top: 0 }',
          ".h:hover { top: 0 }",
          ".d:has(.e) { top: 0 }",
          ".p .q { top: 0 }",
        ].join("\n"),
      ),
      ["c", "h"],
    );
  });
});
