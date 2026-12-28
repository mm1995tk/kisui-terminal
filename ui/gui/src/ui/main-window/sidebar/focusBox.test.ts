import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";

// DOM を立てるテストの道具は無いので、CSS と TSX の文面で、フォーカスしているワークスペースの箱（#170）の決まりを確かめる。
const css = readFileSync(new URL("./sidebar.css", import.meta.url), "utf8");
// サイドバーの部品のソース。上から、一覧 → 帯のヘッダー → App が描く場所 → 帯 → タブの行 → 小さな部品の順につなぐ
// （下のテストが、部品の並びの中の位置で確かめるため）
const tsx = [
  "./Sidebar.tsx",
  "./workspaces/BandHeader.tsx",
  "./Panes.tsx",
  "./workspaces/BandItem.tsx",
  "./workspaces/TabRow.tsx",
  "./workspaces/parts.tsx",
  "../../../../../../ui-kit/components/popup-menu/PopupMenu.tsx",
  "./handlers.ts",
]
  .map((f) => readFileSync(new URL(f, import.meta.url), "utf8"))
  .join("\n");

/** セレクタが selector の規則の中身（最初の 1 つ）を返す */
function rule(selector: string): string {
  const start = css.indexOf(`${selector} {`);
  assert.notEqual(start, -1, `${selector} の規則が無い`);
  return css.slice(css.indexOf("{", start), css.indexOf("}", start));
}

test("帯は平ら（li）で、枠・地の色・角の丸み・周りの余白が無い（#297。面はリキッドグラスの 1 枚だけ）", () => {
  assert.match(tsx, /<li\s+class="band-item"[^>]*data-focused=/);
  assert.doesNotMatch(
    rule(".band-item"),
    /^\s*(border|border-radius|background|margin|overflow)\s*:/m,
  );
  // フォーカスで、帯の位置と高さを変えない（#234）
  assert.doesNotMatch(css, /\.band-item\[data-focused\]/);
  assert.doesNotMatch(rule(".band-slot[data-sticky]"), /height|padding|margin/);
  assert.doesNotMatch(css, /\.band\[aria-current="true"\] \{/);
});

test("鉛筆・✕ は、今のタブ・選んでいる行・マウスを乗せた行だけに出す。出ていないときも場所を空ける（visibility で隠し、display で消さない）", () => {
  const hiding = [...css.matchAll(/([^{}]+)\{([^}]*)\}/g)].filter((m) =>
    /visibility: hidden/.test(m[2]!),
  );
  assert.deepEqual(
    hiding.map((m) =>
      m[1]!
        .replace(/\/\*[\s\S]*?\*\//g, "")
        .trim()
        .replace(/\s+/g, " "),
    ),
    [
      ".tab-row:not([data-current], [data-selected]) .tab-line:not(:hover, :focus-within) .tab-actions",
      ".band-btn[data-off]",
    ],
  );
  // つかむ所は、いつも場所を空ける
  assert.match(rule(".grip"), /opacity: 0;/);
  for (const sel of [".grip", ".band-btn[data-off]"])
    assert.doesNotMatch(rule(sel), /display: none/);
  // つかむ所の幅は 6px
  assert.match(rule(".grip"), /width: 6px;/);
});

test("帯は overflow の入れ物を作らない（hidden / auto は中の sticky を壊す）", () => {
  assert.doesNotMatch(rule(".band-item"), /overflow/);
});

test("切り替えのボタンは、名前から ⇄ までが 1 つで、「n / N」と ▾ は出さない（#297）", () => {
  assert.match(tsx, /<SwitchIcon \/>/);
  assert.doesNotMatch(tsx, /band-pos|ICON\.down/);
});

test("行は囲まず、空白だけで区切る。マシンの色の縦線は無い（#234）", () => {
  for (const sel of [".band-slot", ".band-item", ".tab-row"])
    assert.doesNotMatch(
      rule(sel),
      /border(-(top|right|bottom|left))?:|machine-color/,
    );
  assert.match(css, /\n\.tab-rows \{[^}]*gap: 3px;/);
});

test("App が出すものがあるときは、タブの段の下に、App が描く場所を別の段で出す（#284）", () => {
  const item = tsx.slice(
    tsx.indexOf("function BandItem"),
    tsx.indexOf("export function TabRow"),
  );
  // タブの行の中には開かない。タブの段（ul.tab-rows）の次の兄弟として出す
  assert.doesNotMatch(item, /<TabRow[\s\S]*<Panes[\s\S]*<\/TabRow>/);
  assert.match(item, /<\/ul>\s*<Show when=\{sections\(\)\}>\s*<Panes /);
  assert.match(
    rule(".band-item[data-sections] > .tab-rows"),
    /overflow-y: auto;/,
  );
  assert.match(
    rule(".band-item[data-sections] > .tab-rows"),
    /max-height: calc\(var\(--tabs-h, 40\) \* 1%\);/,
  );
  // タブの並びを畳む仕組みは無い（#283）
  assert.doesNotMatch(tsx, /folded|onTabsFold/);
});

test("断られた理由は流れの中に置き、箱の clip で切り取られない（#172）", () => {
  const err = rule(".band-rename-error");
  assert.doesNotMatch(err, /position: (absolute|fixed)/);
  assert.match(err, /white-space: normal;/);
  assert.doesNotMatch(err, /text-overflow|nowrap/);
  // 理由の要素は、帯（.band-slot）の外・箱（li.band-item）の中に置く
  const slotEnd = tsx.indexOf("<BandHeader {...props}");
  assert.notEqual(slotEnd, -1);
  assert.ok(tsx.indexOf('class="band-rename-error"') > slotEnd);
});

test("上下の面の間は、Pane どうしと同じすき間とつまみで分け、線も棒も引かない", () => {
  assert.match(rule("\n.panes"), /margin-top: var\(--pane-gap\);/);
  assert.match(tsx, /class="pane-bar tabs-resizer"\s+data-dir="down"/);
  assert.doesNotMatch(css, /\.tabs-resizer::after|border-top: 1px/);
});

test("下の面は、右の Pane と同じ角・縁・影で、見出しは Pane の上の端の帯と同じ形", () => {
  const panel = rule("\n.side-panel");
  assert.match(panel, /border-radius: var\(--sidebar-radius\);/);
  assert.match(panel, /box-shadow: var\(--shadow-pane\);/);
  const head = readFileSync(new URL("./SideHead.tsx", import.meta.url), "utf8");
  assert.match(head, /class="pane-head side-head"/);
  assert.match(head, /\{\.\.\.glass\("bar"\)\}/);
});
