// Workspace switcher（リーダーの w・t）を、アプリと同じ部品・CSS で動かす。
// Window の割り付け（layout.tsx）・サイドバー（Sidebar.tsx）・開け閉めとキーの行き先（createSwitching.ts）は本物で、右の欄の中身・行・行への操作の結果だけが見本。
// キーボードが無くても進められるよう、下にキーのボタンを並べる（押すと、同じキーを打ったことになる）。
import {
  createMemo,
  createSignal,
  For,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { SwitcherStart } from "../../../../features/commands/run.ts";
import type { CloseAsk } from "../../../../features/workspaces/closeAsk.ts";
import { nameErrorText } from "../../../../features/workspaces/model.ts";
import type { Row, TabItem } from "../../../../features/workspaces/rows.ts";
import { T } from "../../../../i18n/index.ts";
import { Sidebar } from "../Sidebar.tsx";
import { MainWindowLayout } from "../../layout.tsx";
import { createSwitching } from "./createSwitching.ts";
import { emptyTab, row, sampleRows } from "./switcherFixtures.ts";
import "#base/panes/pane.css";
import "#base/panes/pane-grid.css";
import "./switcher-story.css";

const FILES = [
  "  apps/",
  "  base/",
  "  cmd/",
  "  core/",
  "  docs/",
  "  extension/",
  "  scripts/",
  "  ui/",
  "  AGENTS.md",
  "  go.mod",
  "  package.json",
];

/** 並び items の中で、key のものを before の前（null なら一番後ろ）へ動かす */
function moveBefore<X>(
  items: readonly X[],
  id: (x: X) => string,
  key: string,
  before: string | null,
): X[] {
  const it = items.find((x) => id(x) === key);
  const rest = items.filter((x) => id(x) !== key);
  if (!it) return rest;
  const at = before === null ? -1 : rest.findIndex((x) => id(x) === before);
  return at < 0 ? [...rest, it] : [...rest.slice(0, at), it, ...rest.slice(at)];
}
/** 1 つ上・下へ動かす（端では動かない） */
function step<X>(
  items: readonly X[],
  id: (x: X) => string,
  key: string,
  dir: "up" | "down",
): X[] {
  const i = items.findIndex((x) => id(x) === key);
  const to = i + (dir === "up" ? -1 : 1);
  const it = items[i];
  if (!it || to < 0 || to >= items.length) return [...items];
  const rest = [...items.slice(0, i), ...items.slice(i + 1)];
  return [...rest.slice(0, to), it, ...rest.slice(to)];
}

/** 見本の持ち物：行と、今いるワークスペース。操作の結果は、ここだけで起きる */
function createSample(at: string) {
  const [raw, setRaw] = createSignal<Row[]>(sampleRows());
  const [now, setNow] = createSignal(at);
  const [ask, setAsk] = createSignal<CloseAsk | null>(null);
  let made = 0;
  const rows = createMemo(() =>
    raw().map((r) => {
      const focused = r.gws === now();
      return {
        ...r,
        band: { ...r.band, focused },
        tabs: { ...r.tabs, focused },
      };
    }),
  );
  const editTabs = (
    gws: string,
    f: (items: readonly TabItem[]) => TabItem[],
    show?: string,
  ) =>
    void setRaw((rs) =>
      rs.map((r) => {
        if (r.gws !== gws) return r;
        const items = f(r.tabs.items);
        const want = show ?? r.tabs.shown;
        const shown =
          items.find((t) => t.key === want)?.key ?? items[0]?.key ?? "";
        return { ...r, tabs: { ...r.tabs, items, shown, active: shown } };
      }),
    );
  const show = (gws: string, key: string) => {
    editTabs(gws, (x) => [...x], key);
    setNow(gws);
  };
  return {
    current: () => rows().find((r) => r.gws === now()),
    /** ワークスペースの操作（features/workspaces/controller.ts と同じ形） */
    workspaces: {
      rows,
      goRow: (r: Row) => void setNow(r.gws),
      reorder: (gws: string, dir: "up" | "down") =>
        void setRaw((rs) => step(rs, (r) => r.gws, gws, dir)),
      dropBefore: (gws: string, before: string | null) =>
        void setRaw((rs) => moveBefore(rs, (r) => r.gws, gws, before)),
      createEmptyWorkspace(name: string) {
        const error = nameErrorText(name);
        if (error) return { error };
        const id = `new${++made}`;
        setRaw((rs) => [...rs, row(id, name || `ws${rs.length + 1}`, [])]);
        return { id };
      },
      newWorkspaceAuto: () => `ws${raw().length + 1}`,
      renameInit(gws: string) {
        const r = raw().find((x) => x.gws === gws);
        return r && { current: r.band.title, auto: r.band.autoTitle };
      },
      renameWorkspace(gws: string, name: string) {
        const bad = nameErrorText(name);
        if (bad) return bad;
        setRaw((rs) =>
          rs.map((r) =>
            r.gws === gws
              ? { ...r, band: { ...r.band, title: name || r.band.autoTitle } }
              : r,
          ),
        );
        return undefined;
      },
      async askCloseWorkspace(gws: string) {
        const r = raw().find((x) => x.gws === gws);
        if (!r || gws === now()) return;
        if (r.tabs.items.length > 0)
          setAsk({ place: "switcher", gws, name: r.band.title });
        else setRaw((rs) => rs.filter((x) => x.gws !== gws));
      },
    },
    /** タブの操作（features/workspaces/tabs/controller.ts と同じ形） */
    tabs: {
      selectTab: show,
      moveTabBefore(gws: string, key: string, before: string | null) {
        const from = raw().find((r) => r.tabs.items.some((t) => t.key === key));
        const t = from?.tabs.items.find((x) => x.key === key);
        if (!from || !t) return;
        if (from.gws !== gws) {
          editTabs(from.gws, (x) => x.filter((y) => y.key !== key));
          editTabs(gws, (x) => [...x, t]);
        }
        editTabs(gws, (x) => moveBefore(x, (y) => y.key, key, before));
      },
      moveTabByStep(gws: string, key: string, dir: "up" | "down") {
        editTabs(gws, (x) => step(x, (t) => t.key, key, dir));
        return true;
      },
      tabRenameInit(gws: string, key: string) {
        const t = raw()
          .find((r) => r.gws === gws)
          ?.tabs.items.find((x) => x.key === key);
        return t && { current: t.title, auto: t.title };
      },
      renameTab(gws: string, key: string, name: string) {
        const bad = nameErrorText(name);
        if (!bad)
          editTabs(gws, (x) =>
            x.map((t) =>
              t.key === key ? { ...t, title: name || t.title } : t,
            ),
          );
        return bad;
      },
      closeTabRow: (gws: string, key: string) =>
        editTabs(gws, (x) => x.filter((t) => t.key !== key)),
    },
    emptyTabs: {
      add(gws: string) {
        const key = `empty${++made}`;
        editTabs(gws, (x) => [...x, emptyTab(key, T("emptyTab.name"))]);
        return key;
      },
    },
    asks: {
      at: () => ask() ?? undefined,
      answer(_place: string, yes: boolean) {
        const a = ask();
        setAsk(null);
        if (a && yes) setRaw((rs) => rs.filter((x) => x.gws !== a.gws));
      },
      cancel: () => void setAsk(null),
    },
  };
}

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
          style={{ inset: "0 calc(50% + 4px) 0 0" }}
        >
          <b>{tab()?.title ?? T("switcher.noTabs")}</b>
          {`\n${props.row?.band.title ?? ""} main\n\n$ go test ./...\nok   kisui/core/server   1.204s\nok   kisui/core/attach   0.381s\nok   kisui/ui/cli        0.092s\n\n$ ▊`}
        </div>
        <div
          class="pane story-pane"
          tabindex={0}
          style={{ inset: "0 0 0 calc(50% + 4px)" }}
        >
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
  /** 今いるワークスペース（switcherFixtures.ts の id） */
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
    focusUi: { focusTerminal: focusPane, hasPageReturn: () => false },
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
              appSide={{ shown: () => props.fileTree, setPlace: drawTree }}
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
  title: "main-window/sidebar/WorkspaceSwitcher",
  component: Playground,
  args: { sidebarOpen: true, fileTree: true },
  globals: { lang: "ja" },
} satisfies Meta<typeof Playground>;
export default meta;
type Story = StoryObj<typeof meta>;

/** ふだん。サイドバーにはタブだけが出ている。下のボタンか、サイドバーの名前（⇄）から始める */
export const Normal: Story = {};

/** リーダーの t。タブの一覧は動かず、キーだけがサイドバーに移る。j k で選んで Enter、または番号で切り替える。Esc で戻る */
export const LeaderT: Story = { args: { start: "tab" } };

/** リーダーの w。サイドバーの中身が右へずれてグリッドの上に重なり（ファイルの木などは隠す）、空いた所にワークスペースの一覧が出る。j k で選ぶと、右のタブが替わる */
export const LeaderW: Story = { args: { start: "ws" } };

/** タブが多くて段に収まらないワークスペースで w。ずれている間は、空いた分もタブが使う */
export const ManyTabs: Story = { args: { start: "ws", at: "g3" } };

/** サイドバーを閉じているとき（リーダーの b）。選ぶ間だけ、グリッドの上に重ねて出す */
export const SidebarClosed: Story = {
  args: { start: "tab", sidebarOpen: false },
};

/** サイドバーの下に、ファイルの木などが無いとき */
export const NoFileTree: Story = { args: { start: "tab", fileTree: false } };
