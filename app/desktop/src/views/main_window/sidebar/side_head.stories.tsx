// サイドバーの下に出ているもの（ファイルツリー・DB の木）が、どの Pane のものかを示す見出し（side_head.tsx）。
// Window の割り付け・サイドバー・Pane の並び・どれを出すかの決め方は本物で、エディタの返事と DB の一覧とタブだけが見本。
// Pane を押すと、キーを向ける Pane が替わり、見出しと下のものも替わる。
import { createSignal, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { DbSide } from "#pane-apps/db-client/ui/views/tree/tree.tsx";
import { editing } from "#pane-apps/editor/gui/frontend/views/editor_scenes.ts";
import { EditorView } from "#pane-apps/editor/gui/frontend/views/editor_view.tsx";
import { fakeEditor } from "#pane-apps/editor/gui/frontend/views/fake_editor.ts";
import { NO_CONTEXT } from "../../../features/apps/context.ts";
import type { PaneMachine } from "../../../features/sessions/pane_machine.ts";
import type { DbCatalog } from "../../../infrastructure/rpc/protocol.ts";
import type { PaneContent } from "../../../panes/app.ts";
import { PaneGrid } from "../../../panes/pane_grid.tsx";
import type { PaneLayout, TreeDir } from "../../../panes/tree.ts";
import { AppPane } from "../../modules/apps/app_pane.tsx";
import { PaneHead } from "../../modules/pane_head/pane_head.tsx";
import { MainWindowLayout } from "../layout.tsx";
import { DEFAULT_SIZES, LIMITS } from "../panes.ts";
import { createAppSide } from "./app_side.ts";
import { Sidebar } from "./sidebar.tsx";
import { createSample } from "./switcher/switcher-sample.ts";
import "./switcher/switcher-story.css";

const LOCAL: PaneMachine = { label: "Local", color: "var(--gh-accent-text)" };
const DEV: PaneMachine = { label: "dev-vm", color: "var(--gh-purple)" };
const LONG: PaneMachine = {
  label: "build-server-for-nightly.example.com",
  color: "var(--gh-green)",
};

/** 見本の Pane 1 つ */
interface Sample {
  kind: "editor" | "db" | "terminal";
  /** フォルダか接続の名前 */
  name: string;
  machine?: PaneMachine;
}

const table = (name: string) => ({ name, kind: "table" as const, columns: [] });
const CATALOG: DbCatalog = {
  schemas: [
    { name: "public", tables: ["customers", "items", "orders"].map(table) },
  ],
  defaultSchema: "public",
  truncated: false,
};

function content(id: string, s: Sample): PaneContent {
  switch (s.kind) {
    case "editor": {
      const scene = editing();
      const port = fakeEditor({
        ...scene,
        // ファイルの木は、本物と同じくメニューを持つ
        side:
          scene.side?.kind === "tree"
            ? { ...scene.side, menu: true }
            : scene.side,
        folder: s.name,
      });
      return {
        id,
        render: (view) => (
          <AppPane
            pane={{
              id,
              kind: "app",
              app: "editor",
              path: `/work/${s.name}`,
              mime: "",
              size: 0,
            }}
            port={port}
            views={{ editor: EditorView }}
            view={view}
            machine={s.machine}
            context={() => NO_CONTEXT}
            outside={{
              copy: fn(),
              readClipboard: fn(() => Promise.resolve("")),
              copied: fn(),
              openUrl: fn(() => Promise.resolve()),
              terminal: fn(async () => {}),
              store: undefined,
            }}
            onClose={() => {}}
          />
        ),
      };
    }
    case "db":
    case "terminal":
      return {
        id,
        render: (view) => (
          <div
            class="pane story-pane"
            style={view.place()}
            data-active={view.active() ? "" : undefined}
            onMouseDown={() => view.onFocus()}
          >
            <PaneHead machine={s.machine} name={s.name} />
            {s.kind === "db" ? "select * from orders;" : "$ ▊"}
            {s.kind === "db" && view.sidebar && (
              <DbSide
                sidebar={view.sidebar}
                connection={s.name}
                tree={{
                  catalog: { catalog: CATALOG, kind: "postgres" },
                  expanded: new Set(["public"]),
                  onToggle: fn(),
                  onPreview: fn(),
                  chosenSchema: undefined,
                  onSchema: fn(),
                  onReload: fn(),
                }}
              />
            )}
          </div>
        ),
      };
  }
}

function Demo(props: {
  panes: Record<string, Sample>;
  layout: PaneLayout;
  /** 初めにキーを向ける Pane */
  active: string;
  sidebarWidth?: number;
}): JSX.Element {
  const sample = createSample("g1");
  const [active, setActive] = createSignal(props.active);
  const panes = Object.entries(props.panes).map(([id, s]) => content(id, s));
  const appSide = createAppSide({
    sidebarOpen: () => true,
    openSidebar: () => {},
    walking: () => false,
    focusPane: () => {},
    machineOf: (id) => props.panes[id]?.machine,
  });
  return (
    <div style={{ height: "100dvh" }}>
      <MainWindowLayout
        ref={() => {}}
        resizing={false}
        sidebarOpen
        sidebarWidth={props.sidebarWidth ?? DEFAULT_SIZES.sidebar}
        termLayout={undefined}
        tabsPct={30}
        tabsFixed={false}
        litSidebar={false}
        litTabs={false}
        machineColor={sample.current()?.color}
        onSidebarResize={() => {}}
        onSidebarResizeReset={() => {}}
        sidebar={
          <Sidebar
            rows={sample.workspaces.rows()}
            onSwitch={() => {}}
            onTab={sample.tabs.selectTab}
            onTabClose={() => {}}
            onTabRename={() => {}}
            onTabMove={() => {}}
            onAddTab={() => {}}
            onClose={() => {}}
            onRenameWorkspace={() => {}}
            appSide={appSide}
          />
        }
        content={
          <div class="main">
            <PaneGrid
              label="panes"
              tab={{
                panes,
                layout: props.layout,
                active: active(),
                zoomed: false,
              }}
              othersText={String}
              onActivate={setActive}
              sidebar={appSide.host}
            />
          </div>
        }
      >
        <></>
      </MainWindowLayout>
    </div>
  );
}

const split = (dir: TreeDir, a: PaneLayout, b: PaneLayout): PaneLayout => ({
  dir,
  ratio: 0.5,
  a,
  b,
});
const [A, B, C, D] = ["a", "b", "c", "d"].map((pane) => ({ pane })) as [
  PaneLayout,
  PaneLayout,
  PaneLayout,
  PaneLayout,
];

const meta = {
  title: "main_window/sidebar/SideHead",
  component: Demo,
} satisfies Meta<typeof Demo>;
export default meta;
type Story = StoryObj<typeof meta>;

/** 同じフォルダを、左右の 2 つのエディタで開いている。右の Pane にキーがある */
export const SameFolder: Story = {
  args: {
    panes: {
      a: { kind: "editor", name: "kisui-terminal", machine: DEV },
      b: { kind: "editor", name: "kisui-terminal", machine: DEV },
    },
    layout: split("right", A, B),
    active: "b",
  },
};

/** 上下に分けて、違うマシンのフォルダを開いている。上の Pane にキーがある */
export const Stacked: Story = {
  args: {
    panes: {
      a: { kind: "editor", name: "shijimi-editor", machine: LOCAL },
      b: { kind: "editor", name: "kisui-terminal", machine: DEV },
    },
    layout: split("down", A, B),
    active: "a",
  },
};

/** エディタ 2 つと DB とターミナル。DB の Pane にキーがある */
export const Database: Story = {
  args: {
    panes: {
      a: { kind: "editor", name: "kisui-terminal", machine: DEV },
      b: { kind: "db", name: "orders-staging", machine: DEV },
      c: { kind: "terminal", name: "", machine: DEV },
      d: { kind: "editor", name: "docs", machine: LOCAL },
    },
    layout: split("right", split("down", A, B), split("down", C, D)),
    active: "b",
  },
};

/** 右上のターミナルにキーがある。見出しは、キーのある Pane ではなく、下に出ているものの Pane を示す */
export const FromTerminal: Story = {
  args: { ...Database.args, active: "c" },
};

/** マシンが 1 台だけのとき。名前は、図とフォルダだけ */
export const OneMachine: Story = {
  args: {
    panes: {
      a: { kind: "editor", name: "kisui-terminal" },
      b: { kind: "editor", name: "shijimi-editor" },
    },
    layout: split("right", A, B),
    active: "a",
  },
};

/** いちばん狭いサイドバーと、長い名前。どちらの名前も「…」で切る */
export const LongNames: Story = {
  args: {
    panes: {
      a: {
        kind: "editor",
        name: "a-very-long-folder-name-for-the-heading",
        machine: LONG,
      },
      b: { kind: "db", name: "orders", machine: DEV },
    },
    layout: split("right", A, B),
    active: "a",
    sidebarWidth: LIMITS.sidebar[0],
  },
};

/** サイドバーに出すものを持つ Pane が 1 つだけなら、見出しは出さない */
export const Alone: Story = {
  args: {
    panes: {
      a: { kind: "editor", name: "kisui-terminal", machine: DEV },
      b: { kind: "terminal", name: "", machine: DEV },
    },
    layout: split("right", A, B),
    active: "a",
  },
};
