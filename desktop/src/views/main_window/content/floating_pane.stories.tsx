// Floating Pane：並んだ Pane の上に、Pane を 1 つ浮かせる。動かす・大きさを変える・隠すのは本物の部品で、Pane の中身だけが作り物。
import { createSignal, Show, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { PaneContent } from "../../../panes/app.ts";
import { PaneGrid } from "../../../panes/pane_grid.tsx";
import { FLOAT_RECT } from "../../../panes/float.ts";
import type { PaneLayout } from "../../../panes/tree.ts";
import { PaneHead } from "../../modules/pane_head/pane_head.tsx";
import { MainWindowLayout } from "../layout.tsx";
import { Sidebar } from "../sidebar/sidebar.tsx";
import { FloatTab } from "./float_tab.tsx";
import { PanesDialog } from "../../modules/panes_dialog/panes_dialog.tsx";
import { layoutRects, neighbor } from "../../../panes/tree.ts";
import type { PaneCell } from "../../../features/serve_panes/pane_map.ts";
import { createSample } from "../sidebar/switcher/switcher-sample.ts";
import "../sidebar/switcher/switcher-story.css";
import "./floating-story.css";

const MACHINE = { label: "dev-vm", color: "var(--color-accent)" };
const TEXT = {
  main: `~/work/api ❯ go test ./...
ok  \tapi/internal/auth\t0.412s
ok  \tapi/internal/store\t1.038s
ok  \tapi/internal/http\t0.877s
ok  \tapi/internal/queue\t0.265s

~/work/api ❯ git status -s
 M internal/http/router.go
 M internal/http/router_test.go
?? docs/routes.md

~/work/api ❯ git diff --stat
 internal/http/router.go      | 24 +++++++++++++++------
 internal/http/router_test.go | 41 ++++++++++++++++++++++++++++++++++++
 2 files changed, 58 insertions(+), 7 deletions(-)

~/work/api ❯ ▊`,
  server: `~/work/api ❯ air
watching .
building...
running...
12:04:11 listening on :8080
12:04:18 GET /healthz 200 1.2ms
12:04:23 GET /v1/users 200 8.4ms
12:04:23 GET /v1/teams 200 5.1ms
12:04:31 POST /v1/teams 201 12.9ms`,
  logs: `~/work/api ❯ tail -f queue.log
12:04:12 worker 1 ready
12:04:12 worker 2 ready
12:04:31 job 8841 started
12:04:32 job 8841 done 1.1s`,
  agent: `> router のテストを足して

● internal/http/router_test.go を書きました。
  - 404 のとき
  - メソッドが違うとき
  - 認証が無いとき

● go test ./internal/http
  ⎿ ok  api/internal/http  0.877s

> ▊`,
};

/** 浮かせる前の並び（右の段の下に claude） */
const WITH_CLAUDE: PaneLayout = {
  dir: "right",
  ratio: 0.56,
  a: { pane: "main" },
  b: {
    dir: "down",
    ratio: 0.34,
    a: { pane: "server" },
    b: {
      dir: "down",
      ratio: 0.5,
      a: { pane: "logs" },
      b: { pane: "claude" },
    },
  },
};
const LAYOUT: PaneLayout = {
  dir: "right",
  ratio: 0.56,
  a: { pane: "main" },
  b: { dir: "down", ratio: 0.5, a: { pane: "server" }, b: { pane: "logs" } },
};
const TITLES = [
  ["main", "api"],
  ["server", "dev server"],
  ["logs", "queue"],
  ["claude", "claude"],
] as const;

/** ペインの Dialog。`f` で浮かせる・戻す */
function Dialog(props: { floated: boolean }): JSX.Element {
  const [floated, setFloated] = createSignal(props.floated);
  const rects = () => {
    const r = layoutRects(floated() ? LAYOUT : WITH_CLAUDE);
    if (floated()) r.set("claude", FLOAT_RECT);
    return r;
  };
  const cells = (): PaneCell[] =>
    TITLES.map(([id, title]) => ({
      id,
      kind: "terminal",
      title,
      machine: "dev-vm",
      rect: rects().get(id)!,
      active: id === "claude",
      hidden: false,
      floating: floated() && id === "claude",
    }));
  return (
    <PanesDialog
      panes={{
        panes: cells,
        paneNeighbor: (id, dir) => neighbor(rects(), id, dir),
        splitPane: async () => undefined,
        swapPane: () => false,
        closePane: () => false,
        setZoom: () => true,
        canZoom: () => true,
        floatPane: () => (setFloated((v) => !v), true),
      }}
      accent="var(--color-accent)"
      onFocusPane={() => {}}
      onResize={() => {}}
      onDetach={() => {}}
      onCancel={() => {}}
    />
  );
}

function Demo(props: {
  hidden: boolean;
  /** ペインの Dialog を出すか（浮かせる前・浮かせた後） */
  dialog?: "before" | "after";
}): JSX.Element {
  const sample = createSample("g1");
  const before = props.dialog === "before";
  const [hidden, setHidden] = createSignal(props.hidden);
  const [rect, setRect] = createSignal(FLOAT_RECT);
  const pane = (id: string, name: string, text: string): PaneContent => ({
    id,
    render: (view) => (
      <div
        class="pane story-pane"
        style={view.place()}
        hidden={view.hidden()}
        data-active={view.active() ? "" : undefined}
      >
        <PaneHead machine={MACHINE} name={name} float={view.float?.()} />
        <pre class="floating-text">{text}</pre>
      </div>
    ),
  });
  const panes = [
    pane("main", "api", TEXT.main),
    pane("server", "dev server", TEXT.server),
    pane("logs", "queue", TEXT.logs),
    pane("claude", "claude", TEXT.agent),
  ];
  return (
    <div style={{ height: "100dvh" }}>
      <MainWindowLayout
        ref={() => {}}
        resizing={false}
        sidebarOpen
        sidebarWidth={250}
        termLayout={undefined}
        tabsPct={100}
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
            appSide={{
              shown: () => false,
              setPlace: () => {},
              heading: () => undefined,
            }}
          />
        }
        content={
          <div class="main">
            <PaneGrid
              label="panes"
              tab={{
                panes,
                layout: before ? WITH_CLAUDE : LAYOUT,
                active: hidden() ? "main" : "claude",
                zoomed: false,
                float: before
                  ? undefined
                  : { id: "claude", rect: rect(), hidden: hidden() },
              }}
              othersText={String}
              onActivate={() => {}}
              onFloat={setRect}
              onFloatHide={() => setHidden(true)}
              tuck={
                <FloatTab
                  name="claude"
                  rect={rect()}
                  onShow={() => setHidden(false)}
                />
              }
            />
          </div>
        }
      >
        <Show when={props.dialog}>
          {(d) => <Dialog floated={d() === "after"} />}
        </Show>
      </MainWindowLayout>
    </div>
  );
}

const meta = {
  title: "main_window/content/FloatingPane",
  component: Demo,
  args: { hidden: false },
  globals: { lang: "ja" },
} satisfies Meta<typeof Demo>;
export default meta;
type Story = StoryObj<typeof meta>;

/** 浮いている */
export const Floating: Story = {};
/** 右端に隠した */
export const Hidden: Story = { args: { hidden: true } };
/** ペインの Dialog：claude を選んで、`f` で浮かせる前 */
export const DialogBefore: Story = { args: { dialog: "before" } };
/** ペインの Dialog：浮かせた後 */
export const DialogAfter: Story = { args: { dialog: "after" } };
