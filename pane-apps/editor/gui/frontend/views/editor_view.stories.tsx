// エディタの画面（editor_view.tsx）を、shj の代わり（fake_editor.ts）につないで出す。本文は、矢印・Ctrl+D・Ctrl+U・字のキーで動く。
import { NO_CONTEXT } from "#desktop/features/apps/context.ts";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import type { JSX } from "solid-js";
import { fn } from "storybook/test";

import type { PaneView } from "#desktop/panes/app.ts";
import { AppPane } from "#desktop/views/modules/apps/app_pane.tsx";
import {
  diff,
  editing,
  findInDiff,
  long,
  longNote,
  panes,
  POPUPS,
  preview,
  start,
  withPopup,
} from "./editor_scenes.ts";
import { EditorView } from "./editor_view.tsx";
import { fakeEditor, type Scene } from "./fake_editor.ts";

/** 返事が遅れる時間（ms）。ssh の先のマシンの往復より長くして、スクロールが返事を待たないことを見る。 */
const DELAY_MS = 100;

/** 1 つだけ出している Pane */
const VIEW: PaneView = {
  active: () => true,
  hidden: () => false,
  behind: () => false,
  leaving: () => false,
  settled: () => true,
  place: () => ({ inset: "0" }),
  onFocus() {},
  focusRef() {},
  onDrawn() {},
};

const MACHINE = { label: "dev-vm", color: "#f59e0b" };

function Demo(props: {
  scene: () => Scene;
  machine?: typeof MACHINE;
}): JSX.Element {
  const port = fakeEditor(props.scene(), {
    delay: DELAY_MS,
    log: (m) =>
      window.dispatchEvent(new CustomEvent("editor-sent", { detail: m })),
  });
  return (
    <div style={{ position: "relative", height: "100vh" }}>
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
        view={VIEW}
        machine={props.machine}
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
    </div>
  );
}

const meta: Meta<{ scene: () => Scene; machine?: typeof MACHINE }> = {
  title: "pane-apps/editor/EditorView",
  render: (args) => <Demo scene={args.scene} machine={args.machine} />,
};
export default meta;

type Story = StoryObj<typeof meta>;

export const Editing: Story = { args: { scene: () => editing() } };
export const LongFile: Story = { args: { scene: () => long() } };
export const SplitPanes: Story = { args: { scene: panes } };
export const OnMachine: Story = {
  args: { scene: () => editing(), machine: MACHINE },
};
export const DiffOnMachine: Story = {
  args: { scene: () => diff(false), machine: MACHINE },
};
export const DiffSideBySide: Story = { args: { scene: () => diff(false) } };
export const DiffWithALongNote: Story = { args: { scene: longNote } };
export const FindInTheLeftOfADiff: Story = { args: { scene: findInDiff } };
export const DiffUnified: Story = { args: { scene: () => diff(true) } };
export const BeforeAnyFile: Story = { args: { scene: start } };
export const Failed: Story = {
  args: {
    scene: () => ({
      ...editing(),
      status: { msg: "保存できませんでした: permission denied", err: true },
    }),
  },
};
/** 分けたものを送らない古い shj につないだとき */
export const OlderShj: Story = {
  args: { scene: () => ({ ...editing(), status: null }) },
};
export const OlderShjCmdline: Story = {
  args: { scene: () => ({ ...withPopup("cmdline"), status: null }) },
};
export const MarkdownPreview: Story = { args: { scene: preview } };

const popup = (name: keyof typeof POPUPS): Story => ({
  args: { scene: () => withPopup(name) },
});
export const Completion = popup("completion");
export const Hover = popup("hover");
export const Signature = popup("signature");
export const Palette = popup("palette");
export const PaletteQuestion = popup("ask");
export const Find = popup("find");
export const Search = popup("search");
export const KeyList = popup("keys");
export const SpaceMenu = popup("menu");
export const Confirm = popup("confirm");
export const Cmdline = popup("cmdline");
export const Trust = popup("trust");
export const Proposal = popup("proposal");
export const Context = popup("context");
export const Composer = popup("composer");
export const Card = popup("card");
export const Point = popup("point");
export const YankHistory = popup("yanks");
export const SpaceTop = popup("space");
