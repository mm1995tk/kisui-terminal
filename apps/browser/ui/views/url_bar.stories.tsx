// ページの上の端の URL バー（bar.tsx の UrlBar）を、アプリと同じ部品・CSS・字・翻訳で出す。開けなかった理由は、入力欄のすぐ下に出る。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, userEvent, within } from "storybook/test";

import { UrlBarPane } from "./story_frame.tsx";

const meta = {
  title: "main_window/content/browser/UrlBar",
  component: UrlBarPane,
  args: {
    height: 120,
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
} satisfies Meta<typeof UrlBarPane>;

export default meta;
type Story = StoryObj<typeof meta>;

/** ふだん。進む先が無いので「→」は薄い。 */
export const Default: Story = {};

/** ssh 先のマシンの localhost のページ。どのマシンのものかは、URL に出る（machine_host.ts）。 */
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
  args: { tooLow: true, height: 40 },
};

/** 低い Pane で、開けないものを打ったところ。理由は、下の行でなく欄の右に出る。 */
export const RejectedInLowPane: Story = {
  ...Rejected,
  args: { tooLow: true, height: 40 },
};

/** 通信を記録しているページの、読み込みの途中。 */
export const ProxiedLoading: Story = {
  args: { proxied: true, loading: 40 },
};

/** 細い Pane。戻る・進む・読み込み直すのボタンを隠して、URL を残す。 */
export const Narrow: Story = {
  decorators: [
    (Story) => (
      <div style={{ width: "280px" }}>
        <Story />
      </div>
    ),
  ],
};
