// ページの上の端の URL バー（UrlBar.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。開けなかった理由は、入力欄のすぐ下に出る。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, userEvent, within } from "storybook/test";

import "#gui/panes/pane.css";
import { UrlBar } from "./UrlBar.tsx";

const meta = {
  title: "main-window/content/browser/UrlBar",
  component: UrlBar,
  // バーは、Pane（位置の決まった枠）の上の端に付く
  decorators: [
    (Story, ctx) => (
      <div
        class="pane"
        style={{
          position: "relative",
          height: `${ctx.parameters.paneHeight ?? 120}px`,
        }}
      >
        <Story />
      </div>
    ),
  ],
  args: {
    url: "https://example.com/docs",
    onSubmit: fn(),
    onCancel: fn(),
    onNav: fn(),
    canGoBack: true,
    canGoForward: false,
    loading: undefined,
    onStop: fn(),
    focusRef: fn(),
  },
} satisfies Meta<typeof UrlBar>;

export default meta;
type Story = StoryObj<typeof meta>;

/** ふだん。進む先が無いので「→」は薄い。 */
export const Default: Story = {};

/** ssh 先のマシンの localhost のページ。どのマシンのものかは、URL に出る（machineHost.ts）。 */
export const RemoteLocalhost: Story = {
  args: { url: "http://dev-vm.localhost:3000/" },
};

/** 開けないものを打って Enter を押したところ。赤い枠と、下の行に理由。 */
export const Rejected: Story = {
  play: async ({ canvasElement }) => {
    const input = within(canvasElement).getByRole("textbox");
    await userEvent.clear(input);
    await userEvent.type(input, "ftp://example.com{Enter}");
  },
};

/** Pane が低くて、ページを出せないところ。理由をバーの中に出す。 */
export const TooLow: Story = {
  args: { tooLow: true },
  parameters: { paneHeight: 40 },
};

/** 低い Pane で、開けないものを打ったところ。理由は、下の行でなく欄の右に出る。 */
export const RejectedInLowPane: Story = {
  ...Rejected,
  args: { tooLow: true },
  parameters: { paneHeight: 40 },
};
