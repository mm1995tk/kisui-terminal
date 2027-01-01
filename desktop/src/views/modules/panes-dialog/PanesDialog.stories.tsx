// 組み合わせの例：ペインの Dialog（PanesDialog.tsx。リーダーの p。#457）を、アプリと同じ部品・CSS・字・翻訳で出す。
// ペインの並びは見本のデータ（下の panes）で、分ける・入れ替える・閉じるなどの操作は Actions に出るだけ（地図は変わらない）。
// 選ぶ（h j k l・クリック）・分ける向きを待つ（s）・`?` は、そのまま動く。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, userEvent, waitFor } from "storybook/test";

import { paneCells } from "../../../features/serve-panes/paneMap.ts";
import type { PaneSource } from "../../../features/serve-panes/paneMap.ts";
import { neighbor, layoutRects } from "../../../panes/tree.ts";
import { MACHINE_COLORS } from "../../../features/sessions/colors.ts";
import { KeyListDialog } from "../commands/KeyListDialog.tsx";
import { PanesDialog } from "./PanesDialog.tsx";

/** 左にターミナル、右の上に名前を付けたターミナル、右の下に動画のペイン。 */
const source: PaneSource = {
  list: [{ id: "t1" }, { id: "t2" }, { id: "t3" }],
  coverOf: () => undefined,
  extras: [
    {
      id: "x1",
      kind: "video",
      path: "/home/user/clips/demo.mp4",
      mime: "video/mp4",
      size: 1,
    },
  ],
  layout: {
    dir: "right",
    ratio: 0.55,
    a: { pane: "t1" },
    b: {
      dir: "down",
      ratio: 0.5,
      a: {
        dir: "right",
        ratio: 0.5,
        a: { pane: "t2" },
        b: { pane: "t3" },
      },
      b: { pane: "x1" },
    },
  },
  titles: { t2: "dev server" },
  activeId: "t2",
};

/** 左に、上下に何段も分けた低いペイン、右の上に細い 4 つ、右の下に低くて細い 4 つ。 */
const small: PaneSource = {
  list: ["a", "b", "c", "e", "f", "g", "h", "i", "j", "k"].map((id) => ({
    id,
  })),
  coverOf: () => undefined,
  extras: [
    {
      id: "d",
      kind: "video",
      path: "/home/user/clips/demo.mp4",
      mime: "video/mp4",
      size: 1,
    },
  ],
  layout: {
    dir: "right",
    ratio: 0.5,
    a: {
      dir: "down",
      ratio: 0.5,
      a: {
        dir: "down",
        ratio: 0.5,
        a: { pane: "a" },
        b: { pane: "b" },
      },
      b: {
        dir: "down",
        ratio: 0.5,
        a: { pane: "c" },
        b: {
          dir: "down",
          ratio: 0.5,
          a: { pane: "d" },
          b: { pane: "e" },
        },
      },
    },
    b: {
      dir: "down",
      ratio: 0.6,
      a: {
        dir: "right",
        ratio: 0.5,
        a: { dir: "right", ratio: 0.5, a: { pane: "f" }, b: { pane: "g" } },
        b: { pane: "h" },
      },
      b: {
        dir: "down",
        ratio: 0.5,
        a: { dir: "right", ratio: 0.5, a: { pane: "i" }, b: { pane: "j" } },
        b: { pane: "k" },
      },
    },
  },
  titles: { a: "dev server", e: "logs", f: "tests", i: "build and watch" },
  activeId: "c",
};

/** 見本のペインの並び source を返す、Tab の Pane の操作（PaneMapPort）の代わり。 */
const panes = (zoomed: boolean, canZoom = true, from = source) => ({
  panes: () => paneCells(from, zoomed),
  paneNeighbor: (id: string, dir: Parameters<typeof neighbor>[2]) =>
    neighbor(layoutRects(from.layout), id, dir),
  splitPane: fn(async () => undefined),
  swapPane: fn(() => true),
  closePane: fn(() => true),
  setZoom: fn(() => true),
  canZoom: () => canZoom,
});

const meta = {
  title: "main-window/dialogs/tab-window/PanesDialog",
  component: PanesDialog,
  args: {
    panes: panes(false),
    accent: "#58a6ff",
    onFocusPane: fn(),
    onResize: fn(),
    onDetach: fn(),
    onCancel: fn(),
  },
  // `?` の一覧は、アプリと同じく、Dialog の上に重ねて出す
  render: (args) => (
    <>
      <PanesDialog {...args} />
      <KeyListDialog />
    </>
  ),
} satisfies Meta<typeof PanesDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 4 つのペイン。開いたときは、フォーカスがあるペイン（dev server）を選んでいる。 */
export const Panes: Story = {};

/** `s` のあと。つながっているマシンが 2 台以上あれば、足すペインのマシンも選べる（Tab・Shift+Tab か、押す）。 */
export const SplitMachine: Story = {
  args: {
    panes: {
      ...panes(false),
      beside: {
        kinds: ["terminal", "browser", "incognito", "db", "tab"],
        add: fn(async () => undefined),
        machines: () => [
          { target: "@local", label: "MacBook", color: MACHINE_COLORS[0]! },
          { target: "dev", label: "devbox", color: MACHINE_COLORS[1]! },
          { target: "prod", label: "prod-web1", color: MACHINE_COLORS[4]! },
        ],
        machineOf: () => "dev",
        canLeave: () => false,
        leave: fn(() => false),
      },
    },
  },
  play: async ({ canvas }) => {
    await canvas.findByRole("dialog");
    await userEvent.keyboard("s");
  },
};

/** 何段も分けて、箱が低い・細いとき。題は、どの箱でも字の上下が切れない。 */
export const Small: Story = {
  args: { panes: panes(false, true, small) },
};

/** 同じ並びで、フォーカスしている低くて細いペインだけを出している間（ほかの全部に、隠れている印が付く）。 */
export const SmallHidden: Story = {
  args: { panes: panes(true, true, { ...small, activeId: "i" }) },
};

/** フォーカスしているペインだけを出している間。隠れているペインも地図に出し、印を付ける。 */
export const Hidden: Story = {
  args: { panes: panes(true) },
};

/** ペインが 1 つだけ（z を押すと、隠せない理由が出る）。 */
export const CannotHide: Story = {
  args: { panes: panes(false, false) },
};

/** 分ける向きを待つ間（s を押したあと）。Key footer は、向きと、やめる Esc だけになる。 */
export const Splitting: Story = {
  play: async ({ canvasElement }) => {
    const map = canvasElement.querySelector<HTMLElement>("[role=listbox]");
    await waitFor(() => {
      if (!map || document.activeElement !== map)
        throw new Error("the map has no focus yet");
    });
    await userEvent.keyboard("s");
  },
};

/** ペインを出せない（そのタブのマシンにつながっていない）。Esc で閉じるだけ。 */
export const Empty: Story = {
  args: {
    panes: { ...panes(false), panes: () => [] },
  },
};
