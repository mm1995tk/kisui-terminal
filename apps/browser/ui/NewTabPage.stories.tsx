// 新しいタブのページ（NewTabPage.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。開けなかった理由は、検索欄のすぐ下に出る。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, userEvent, within } from "storybook/test";

import { NewTabPage } from "./NewTabPage.tsx";

const meta = {
  title: "main-window/content/browser/NewTabPage",
  component: NewTabPage,
  args: {
    incognito: false,
    own: [
      { url: "https://example.com/", title: "Example" },
      { url: "https://example.com/docs", title: "Docs" },
    ],
    firefox: [
      {
        kind: "folder",
        name: "Bookmarks bar",
        children: [
          {
            kind: "bookmark",
            bookmark: {
              url: "https://example.org/",
              title: "Org",
              source: "firefox",
            },
          },
        ],
      },
    ],
    failed: false,
    onOpen: fn(),
    focusRef: fn(),
  },
} satisfies Meta<typeof NewTabPage>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 開いたところ。検索欄にキーがあり、下にブックマークのタイル。 */
export const Default: Story = {};

/** 開けないものを打って Enter を押したところ。赤い枠と、すぐ下に理由。 */
export const Rejected: Story = {
  play: async ({ canvasElement }) => {
    const input = within(canvasElement).getByRole("textbox");
    await userEvent.type(input, "ftp://example.com{Enter}");
  },
};
