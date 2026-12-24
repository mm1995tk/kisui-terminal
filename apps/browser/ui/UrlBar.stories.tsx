// ページの上の端の URL バー（UrlBar.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。開けなかった理由は、入力欄のすぐ下に出る。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, userEvent, within } from "storybook/test";

import { UrlBar } from "./UrlBar.tsx";

const meta = {
  title: "main-window/content/browser/UrlBar",
  component: UrlBar,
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

/** 開けないものを打って Enter を押したところ。赤い枠と、下の行に理由。 */
export const Rejected: Story = {
  play: async ({ canvasElement }) => {
    const input = within(canvasElement).getByRole("textbox");
    await userEvent.clear(input);
    await userEvent.type(input, "ftp://example.com{Enter}");
  },
};
