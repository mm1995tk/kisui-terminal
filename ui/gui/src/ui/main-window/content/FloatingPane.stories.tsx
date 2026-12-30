// 見本（本体にはまだ入れない。#1013）：並んだ Pane の上に、Pane を 1 つ浮かせる。
// Window の割り付け・サイドバー・Pane の枠と帯は本物で、浮いた Pane の置き方と隠し方だけを、ここで作る。
import { createSignal, Show, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { PaneContent } from "../../../panes/app.ts";
import { PaneGrid } from "../../../panes/PaneGrid.tsx";
import type { PaneLayout } from "../../../panes/tree.ts";
import { Kbd } from "#ui-kit/components/key-guide/KeyHints.tsx";
import { glass } from "#ui-kit/components/glass/Glass.tsx";
import { PaneHead } from "../../modules/pane-head/PaneHead.tsx";
import { MainWindowLayout } from "../layout.tsx";
import { Sidebar } from "../sidebar/Sidebar.tsx";
import { PanesDialog } from "../../modules/panes-dialog/PanesDialog.tsx";
import { layoutRects, neighbor } from "../../../panes/tree.ts";
import type { PaneCell } from "../../../features/serve-panes/paneMap.ts";
import { createSample } from "../sidebar/switcher/switcherSample.ts";
import "../sidebar/switcher/switcher-story.css";
import "./floating-story.css";

const MACHINE = { label: "dev-vm", color: "var(--gh-purple)" };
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
const FLOAT_RECT = { x: 0.51, y: 0.44, w: 0.46, h: 0.52 };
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
      accent="var(--gh-purple)"
      onFocusPane={() => {}}
      onResize={() => {}}
      onDetach={() => {}}
      onCancel={() => {}}
    />
  );
}

type Tuck = "edge" | "tab";

function Demo(props: {
  hidden: boolean;
  tuck: Tuck;
  /** 大きさを変えるつまみを出すか */
  sizable: boolean;
  /** ペインの Dialog を出すか（浮かせる前・浮かせた後） */
  dialog?: "before" | "after";
}): JSX.Element {
  const sample = createSample("g1");
  const [hidden, setHidden] = createSignal(props.hidden);
  const [at, setAt] = createSignal({ x: 0, y: 0 });
  let from: { x: number; y: number } | undefined;
  const pane = (
    id: string,
    name: string,
    text: string,
  ): PaneContent => ({
    id,
    render: (view) => (
      <div
        class="pane story-pane"
        style={view.place()}
        data-active={view.active() ? "" : undefined}
      >
        <PaneHead machine={MACHINE} name={name} />
        <pre class="floating-text">{text}</pre>
      </div>
    ),
  });
  const before = props.dialog === "before";
  const layout = before ? WITH_CLAUDE : LAYOUT;
  const panes = [
    pane("main", "api", TEXT.main),
    pane("server", "dev server", TEXT.server),
    pane("logs", "queue", TEXT.logs),
    ...(before ? [pane("claude", "claude", TEXT.agent)] : []),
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
          <div class="main floating-main">
            <PaneGrid
              label="panes"
              tab={{
                panes,
                layout,
                active: hidden() ? "main" : undefined,
                zoomed: false,
              }}
              othersText={String}
              onActivate={() => {}}
            />
            <div
              class="floating"
              hidden={before}
              data-split=""
              data-hidden={hidden() ? props.tuck : undefined}
              style={{ translate: `${at().x}px ${at().y}px` }}
              onClick={() => hidden() && setHidden(false)}
            >
              <div class="pane" data-active={hidden() ? undefined : ""}>
                <div
                  class="floating-grab"
                  onPointerDown={(e) => {
                    if (hidden()) return;
                    from = { x: e.clientX - at().x, y: e.clientY - at().y };
                    e.currentTarget.setPointerCapture(e.pointerId);
                  }}
                  onPointerMove={(e) =>
                    from &&
                    setAt({ x: e.clientX - from.x, y: e.clientY - from.y })
                  }
                  onPointerUp={() => (from = undefined)}
                >
                  <PaneHead machine={MACHINE} name="claude">
                    <button
                      type="button"
                      class="floating-hide"
                      onPointerDown={(e) => e.stopPropagation()}
                      onClick={(e) => {
                        e.stopPropagation();
                        setAt({ x: 0, y: 0 });
                        setHidden(true);
                      }}
                    >
                      Hide <Kbd>⌘K</Kbd> <Kbd>f</Kbd>
                    </button>
                  </PaneHead>
                </div>
                <pre class="floating-text">{TEXT.agent}</pre>
              </div>
              <Show when={props.sizable && !hidden()}>
                <span class="floating-corner" />
              </Show>
            </div>
            <Show when={hidden()}>
              <button
                type="button"
                class="floating-tab"
                data-tuck={props.tuck}
                {...glass("float", "small")}
                onClick={() => setHidden(false)}
              >
                <span class="floating-chevron">‹</span>
                <span class="floating-tab-name">claude</span>
                <Kbd>⌘K</Kbd>
                <Kbd>f</Kbd>
              </button>
            </Show>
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
  title: "main-window/content/FloatingPane",
  component: Demo,
  args: { hidden: false, tuck: "edge", sizable: true },
  globals: { lang: "ja" },
} satisfies Meta<typeof Demo>;
export default meta;
type Story = StoryObj<typeof meta>;

/** 浮いている */
export const Floating: Story = {};
/** 隠した：Pane そのものを右へ寄せ、左の端だけを残す */
export const HiddenEdge: Story = { args: { hidden: true } };
/** 隠した：小さいつまみだけを残す */
export const HiddenTab: Story = { args: { hidden: true, tuck: "tab" } };
/** ペインの Dialog：claude を選んで、`f` で浮かせる前 */
export const DialogBefore: Story = { args: { dialog: "before" } };
/** ペインの Dialog：浮かせた後 */
export const DialogAfter: Story = { args: { dialog: "after" } };
