// 画像・動画・PDF のペインを、アプリと同じ枠（FileAppPane.tsx）・部品・CSS で出す。中身を取るのは偽物。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { expect, fn, userEvent, waitFor, within } from "storybook/test";

import "#desktop/panes/pane.css";
import { NO_CONTEXT } from "#desktop/features/apps/context.ts";
import { MACHINE_COLORS } from "#desktop/features/sessions/colors.ts";
import type { PaneView } from "#desktop/panes/app.ts";
import { FileAppPane } from "#desktop/views/modules/apps/FileAppPane.tsx";
import type { FileAppProps } from "#desktop/views/modules/apps/fileApp.ts";
import { FileView } from "./FileView.tsx";
import { VideoView } from "./VideoView.tsx";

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

const SVG = `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360"><rect width="640" height="360" fill="#5b8db8"/><circle cx="480" cy="110" r="46" fill="#f4e3b0"/><path d="M0 300 180 150 320 280 430 200 640 330V360H0Z" fill="#1f3d55"/></svg>`;

const READ: FileAppProps["read"] = async () => ({
  data: btoa(SVG),
  mime: "image/svg+xml",
  size: SVG.length,
  eof: true,
});

const meta = {
  title: "main-window/content/FilePanes",
  component: FileAppPane,
  decorators: [
    (Story) => (
      <div style={{ position: "relative", height: "360px" }}>
        <Story />
      </div>
    ),
  ],
  args: {
    app: FileView,
    pane: {
      id: "p1",
      kind: "image",
      path: "/work/docs/screenshot.svg",
      mime: "image/svg+xml",
      size: SVG.length,
    },
    read: READ,
    view: VIEW,
    machine: { label: "devbox", color: MACHINE_COLORS[1]! },
    context: () => NO_CONTEXT,
    onClose: fn(),
    onLeave: fn(),
  },
} satisfies Meta<typeof FileAppPane>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 画像。帯にマシンの名前・ファイルの名前・×。帯の何も無い所を押すと、画像にキーが向く。 */
export const Image: Story = {
  play: async ({ canvasElement, args }) => {
    const c = within(canvasElement);
    await waitFor(() => c.getByRole("img"));
    await userEvent.click(c.getByText("screenshot.svg"));
    await userEvent.keyboard("{Escape}");
    await expect(args.onLeave).toHaveBeenCalledOnce();
    await userEvent.click(c.getByRole("button"));
    await expect(args.onClose).toHaveBeenCalledOnce();
  },
};

/** マシンがローカルだけのとき。名前は出ない。 */
export const LocalOnly: Story = { args: { machine: undefined } };

/** 中身を取っている途中の動画。Esc でターミナルへ戻る。 */
export const VideoLoading: Story = {
  args: {
    app: VideoView,
    pane: {
      id: "p2",
      kind: "video",
      path: "/work/recordings/a very long file name of a screen recording.mp4",
      mime: "video/mp4",
      size: 1024,
    },
    read: () => new Promise(() => {}),
  },
  play: async ({ canvasElement, args }) => {
    await userEvent.click(within(canvasElement).getByRole("status"));
    await userEvent.keyboard("{Escape}");
    await expect(args.onLeave).toHaveBeenCalledOnce();
  },
};

/** PDF のペイン（中身を取っている途中）。Esc でターミナルへ戻る。 */
export const PdfLoading: Story = {
  args: {
    pane: {
      id: "p3",
      kind: "pdf",
      path: "/work/docs/spec.pdf",
      mime: "application/pdf",
      size: 1024,
    },
    read: () => new Promise(() => {}),
  },
  play: VideoLoading.play!,
};
