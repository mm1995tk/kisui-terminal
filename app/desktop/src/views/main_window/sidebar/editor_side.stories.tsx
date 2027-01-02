// エディタ（shj）が、サイドバーに出すファイルツリーと変更の一覧。色は、エディタの Pane と同じ、shj のテーマのもの。
// Window の割り付け・サイドバー・エディタの画面は本物で、shj の返事（fake_editor.ts）とタブだけが見本。
// 項目を押すと、選んで、フォルダなら開け閉めする。
import { NO_CONTEXT } from "../../../features/apps/context.ts";
import { createSignal, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { PaneGrid } from "../../../panes/pane_grid.tsx";
import type { PaneContent } from "../../../panes/app.ts";
import { editing } from "#pane-apps/editor/gui/frontend/views/editor_scenes.ts";
import { EditorView } from "#pane-apps/editor/gui/frontend/views/editor_view.tsx";
import { fakeEditor } from "#pane-apps/editor/gui/frontend/views/fake_editor.ts";
import type { TreeNode, View } from "#pane-apps/editor/gui/schema/wire.ts";
import { AppPane } from "../../modules/apps/app_pane.tsx";
import { PaneHead } from "../../modules/pane_head/pane_head.tsx";
import { MainWindowLayout } from "../layout.tsx";
import { Sidebar } from "./sidebar.tsx";
import { createSample } from "./switcher/switcher-sample.ts";
import "./switcher/switcher-story.css";

/** 字下げの深さが、フォルダの深さ。終わりが / ならフォルダ、* なら変えてある */
const FILES = `crates/ *
  coneko-term/ *
    examples/
      demo.rs
    src/ *
      driver/
        input.rs
        mod.rs
      protocols/ *
        display/ *
          editing/
            erase.rs
            insert.rs
          graphics/ *
            animation.rs
            keys.rs
            place.rs
            placeholder.rs *
            protocol.rs
            restore.rs
          text/
            charsets.rs
            print.rs
            rect.rs
            sgr.rs
            text_sizing.rs
          editing.rs
          graphics.rs
          prompt.rs
        external/
          clipboard/
            osc52.rs
            osc5522.rs
          color/
            reply.rs
            request.rs
          dnd/
            packet.rs
            source.rs
        input/
          keyboard.rs
          mouse.rs
      vt/
        osc.rs
        parser.rs
        sequence.rs
      driver.rs
      lib.rs
      vt.rs
    tests/
      resize.rs
    Cargo.toml
  terminal-specs/ *
    src/ *
      spec/ *
        kitty/ *
          clipboard.rs
          graphics.rs *
        xterm.rs
      lib.rs
    Cargo.toml
docs/
  design.md
  protocols.md
scripts/
  check.sh
  release.sh
.gitignore
Cargo.lock
Cargo.toml
README.md`;

const files = (): TreeNode[] =>
  FILES.split("\n").map((line) => {
    const changed = line.endsWith(" *");
    const name = line.trim().replace(/ \*$/, "");
    const folder = name.endsWith("/");
    const fg = changed ? "dirty" : undefined;
    return {
      depth: line.search(/\S/) / 2,
      fold: folder ? "open" : "",
      label: { s: name.replace(/\/$/, ""), fg },
      right: changed ? [{ s: folder ? "•" : "M", fg }] : undefined,
    };
  });

const changes = (): TreeNode[] => [
  { depth: 0, fold: "open", label: { s: "crates" } },
  ...(
    [
      ["placeholder.rs", 18, 54],
      ["graphics.rs", 126, 0],
    ] as const
  ).map(([s, added, deleted], i): TreeNode => ({
    depth: 1,
    icon: { s: "M", fg: "dirty" },
    label: { s },
    right: [
      { s: `+${added}`, fg: "diff.add.sign" },
      { s: `-${deleted}`, fg: "diff.del.sign" },
    ],
    selected: i === 0,
  })),
];

const side = (focused: boolean): View => ({
  kind: "split",
  border: "tree",
  active: 0,
  down: true,
  first: {
    kind: "tree",
    key: "files",
    head: { left: [], bg: "side.bg", shrink: 0 },
    focused,
    guides: true,
    glyphs: true,
    menu: true,
  },
  second: {
    kind: "tree",
    key: "changes",
    head: {
      left: [{ s: "CHANGES (2)", fg: "side.title", b: true }],
      right: [{ s: "DIFF", fg: "accent", b: true }],
      bg: "side.bg",
      shrink: 0,
    },
    focused: false,
    give: "cut",
  },
});

function Demo(props: {
  /** ファイルツリーにキーがあるか */
  focused: boolean;
}): JSX.Element {
  const sample = createSample("g1");
  const [place, setPlace] = createSignal<HTMLElement>();
  const port = fakeEditor({
    ...editing(),
    side: side(props.focused),
    nodes: { files: files(), changes: changes() },
  });
  const editor: PaneContent = {
    id: "editor",
    render: (view) => (
      <AppPane
        pane={{
          id: "x1",
          kind: "app",
          app: "editor",
          path: "/work/main.go",
          mime: "",
          size: 0,
        }}
        port={port}
        views={{ editor: EditorView }}
        view={{
          ...view,
          active: () => true,
          sidebar: {
            offer: () => {},
            place,
            closed: () => false,
            open: fn(),
            leave: fn(),
          },
        }}
        machine={undefined}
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
  const shell = (id: string): PaneContent => ({
    id,
    render: (view) => (
      <div class="pane story-pane" style={view.place()}>
        <PaneHead machine={{ label: "dev-vm", color: "var(--gh-purple)" }} />
        {"$ cargo test\n   Compiling coneko-term v0.7.1\n\n$ ▊"}
      </div>
    ),
  });
  return (
    <div style={{ height: "100dvh" }}>
      <MainWindowLayout
        ref={() => {}}
        resizing={false}
        sidebarOpen
        sidebarWidth={300}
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
            appSide={{
              shown: () => true,
              setPlace,
              heading: () => undefined,
            }}
          />
        }
        content={
          <div class="main">
            <PaneGrid
              label="panes"
              tab={{
                panes: [editor, shell("a"), shell("b")],
                layout: {
                  dir: "right",
                  ratio: 0.55,
                  a: { pane: "editor" },
                  b: {
                    dir: "down",
                    ratio: 0.5,
                    a: { pane: "a" },
                    b: { pane: "b" },
                  },
                },
                active: "editor",
                zoomed: false,
              }}
              othersText={String}
              onActivate={() => {}}
            />
          </div>
        }
      >
        <></>
      </MainWindowLayout>
    </div>
  );
}

const meta = {
  title: "main_window/sidebar/EditorSide",
  component: Demo,
  args: { focused: false },
} satisfies Meta<typeof Demo>;
export default meta;
type Story = StoryObj<typeof meta>;

/** キーがエディタの本文にあるとき */
export const Default: Story = {};

/** キーがファイルツリーにあるとき */
export const Focused: Story = { args: { focused: true } };
