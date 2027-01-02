// Workspace switcher（リーダーの w・t）を、アプリと同じ部品・CSS で動かす。
// Window の割り付け（layout.tsx）・サイドバー（sidebar.tsx）・開け閉めとキーの行き先（create_switching.ts）は本物で、右の欄の中身・行・行への操作の結果だけが見本。
// キーボードが無くても進められるよう、下にキーのボタンを並べる（押すと、同じキーを打ったことになる）。
import {
  createSignal,
  For,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { SwitcherStart } from "../../../../features/commands/run.ts";
import type { Row } from "../../../../features/workspaces/rows.ts";
import { T } from "../../../../i18n/index.ts";
import { Sidebar } from "../sidebar.tsx";
import { MainWindowLayout } from "../../layout.tsx";
import { PaneHead } from "../../../modules/pane_head/pane_head.tsx";
import { createSwitching } from "./create_switching.ts";
import { createSample } from "./switcher-sample.ts";
import "../../../../panes/pane.css";
import "../../../../panes/pane_grid.css";
import "./switcher-story.css";

const FILES = [
  "  pane-apps/",
  "  base/",
  "  cmd/",
  "  app/core/",
  "  docs/",
  "  extension/",
  "  scripts/",
  "  ui/",
  "  AGENTS.md",
  "  go.mod",
  "  package.json",
];

/** 見本の、もう 1 台のマシンの色 */
const MACHINE = "var(--gh-purple)";

/** 右の欄の見本：2 つの Pane。左の Pane に、今出しているタブの名前を出す */
function Content(props: { row: Row | undefined }) {
  const tab = () =>
    props.row?.tabs.items.find((t) => t.key === props.row?.tabs.shown);
  return (
    <div class="main">
      <div class="pane-grid" data-split="">
        <div
          class="pane story-pane"
          data-active=""
          tabindex={0}
          style={{ inset: "0 calc(50% + 3px) 0 0" }}
        >
          <PaneHead
            machine={
              props.row && {
                label: props.row.band.title,
                color: props.row.color ?? "",
              }
            }
          />
          <b>{tab()?.title ?? T("switcher.noTabs")}</b>
          {`\n${props.row?.band.title ?? ""} main\n\n$ go test ./...\nok   kisui/core/server   1.204s\nok   kisui/core/attach   0.381s\nok   kisui/ui/cli        0.092s\n\n$ ▊`}
        </div>
        <div
          class="pane story-pane"
          tabindex={0}
          style={{ inset: "0 0 0 calc(50% + 3px)" }}
        >
          <PaneHead machine={{ label: "dev-vm", color: MACHINE }} />
          {
            "$ git log --oneline\n79d8333 新しいタブは空のタブを作る\n4209b95 今の Pane にキーを向ける\n2a4235a localhost を記録に出す\n\n$ "
          }
        </div>
      </div>
    </div>
  );
}

const KEYS: [string, string][] = [
  ["h", "← h"],
  ["l", "→ l"],
  ["j", "↓ j"],
  ["k", "↑ k"],
  ["Enter", "Enter"],
  ["Escape", "Esc"],
  ["1", "1"],
  ["2", "2"],
  ["3", "3"],
];

function Playground(props: {
  start?: SwitcherStart;
  /** 今いるワークスペース（switcher-fixtures.ts の id） */
  at?: string;
  sidebarOpen: boolean;
  fileTree: boolean;
}): JSX.Element {
  const sample = createSample(props.at ?? "g1");
  const focusPane = () =>
    app.querySelector<HTMLElement>(".pane[data-active]")?.focus();
  const switching = createSwitching({
    workspaces: sample.workspaces,
    tabs: sample.tabs,
    emptyTabs: sample.emptyTabs,
    asks: sample.asks,
    focusUi: {
      focusTerminal: focusPane,
      hasPageReturn: () => false,
      keyInPane: () => false,
      passToDetached: () => {},
    },
  });
  // 下のボタンは、外を押したことにしない（選ぶ画面が見張り始めるより先に、止める役を置く）
  const holdPress = (e: Event) => {
    if ((e.target as Element).closest(".switcher-story-keys"))
      e.stopImmediatePropagation();
  };
  window.addEventListener("pointerdown", holdPress, true);
  onCleanup(() => window.removeEventListener("pointerdown", holdPress, true));
  // アプリと同じく、サイドバーが出ていて、Pane にキーがある所から始める
  onMount(() => {
    focusPane();
    if (props.start) switching.open(props.start);
  });
  const [wide, setWide] = createSignal(window.innerWidth);
  const onResize = () => setWide(window.innerWidth);
  onMount(() => window.addEventListener("resize", onResize));
  onCleanup(() => window.removeEventListener("resize", onResize));
  let app!: HTMLElement;
  let place: HTMLElement | undefined;

  /** ボタンを押したら、選ぶ画面に同じキーを届ける（名前を打っている間は、入力欄に） */
  function press(key: string) {
    const col = app.querySelector<HTMLElement>(".sidebar-column");
    const at = document.activeElement;
    (at && col?.contains(at) ? at : col)?.dispatchEvent(
      new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }),
    );
  }
  const drawTree = (el: HTMLElement | undefined) => {
    place = el;
    if (!place) return undefined;
    const pre = document.createElement("pre");
    pre.className = "story-tree";
    pre.tabIndex = 0;
    pre.textContent = FILES.join("\n");
    place.replaceChildren(pre);
    return place;
  };

  return (
    <div class="switcher-story">
      <div class="switcher-story-window">
        <MainWindowLayout
          ref={(el) => (app = el)}
          resizing={false}
          sidebarOpen={props.sidebarOpen}
          sidebarWidth={wide() < 700 ? 200 : 300}
          termLayout={undefined}
          tabsPct={60}
          tabsFixed={false}
          litSidebar={false}
          litTabs={false}
          machineColor={sample.current()?.color}
          onSidebarResize={() => {}}
          onSidebarResizeReset={() => {}}
          sidebar={
            <Sidebar
              rows={sample.workspaces.rows()}
              switcher={switching.switcher()}
              onSwitch={() => switching.open("ws")}
              onTab={sample.tabs.selectTab}
              onTabClose={sample.tabs.closeTabRow}
              onTabRename={() => {}}
              onTabMove={sample.tabs.moveTabBefore}
              onAddTab={(gws) =>
                sample.tabs.selectTab(gws, sample.emptyTabs.add(gws))
              }
              onClose={() => {}}
              onRenameWorkspace={() => {}}
              appSide={{
                shown: () => props.fileTree,
                setPlace: drawTree,
                heading: () => undefined,
              }}
            />
          }
          content={<Content row={sample.current()} />}
        >
          <></>
        </MainWindowLayout>
      </div>
      <div
        class="switcher-story-keys"
        // 押しても、選ぶ画面からキーを奪わない
        onMouseDown={(e) => e.preventDefault()}
      >
        <button
          type="button"
          data-lead=""
          onClick={() => switching.open("tab")}
        >
          リーダー → t
        </button>
        <button type="button" data-lead="" onClick={() => switching.open("ws")}>
          リーダー → w
        </button>
        <Show when={switching.switcher()}>
          <For each={KEYS}>
            {([key, label]) => (
              <button type="button" onClick={() => press(key)}>
                {label}
              </button>
            )}
          </For>
        </Show>
      </div>
    </div>
  );
}

const meta = {
  title: "main_window/sidebar/WorkspaceSwitcher",
  component: Playground,
  args: { sidebarOpen: true, fileTree: true },
  globals: { lang: "ja" },
} satisfies Meta<typeof Playground>;
export default meta;
type Story = StoryObj<typeof meta>;

/** ふだん。サイドバーにはタブだけが出ている。下のボタンか、サイドバーの名前（⇄）から始める */
export const Normal: Story = {};

/** リーダーの t。w と同じ形で、タブの列にキーを置いて始まる。j k で選んで Enter、または番号で切り替える。h でワークスペースの列へ。Esc で戻る */
export const LeaderT: Story = { args: { start: "tab" } };

/** リーダーの w。ワークスペースの列にキーを置いて始まる。サイドバーの中身が右へずれてグリッドの上に重なり（ファイルの木などは隠す）、空いた所にワークスペースの一覧が出る。j k で選ぶと、右のタブが替わる */
export const LeaderW: Story = { args: { start: "ws" } };

/** タブが多くて段に収まらないワークスペースで w。ずれている間は、空いた分もタブが使う */
export const ManyTabs: Story = { args: { start: "ws", at: "g3" } };

/** サイドバーを閉じているとき（リーダーの b）。選ぶ間だけ、グリッドの上に重ねて出す */
export const SidebarClosed: Story = {
  args: { start: "tab", sidebarOpen: false },
};

/** サイドバーの下に、ファイルの木などが無いとき */
export const NoFileTree: Story = { args: { start: "tab", fileTree: false } };
