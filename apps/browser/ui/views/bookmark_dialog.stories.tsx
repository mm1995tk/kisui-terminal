// ブックマークの一覧（bookmark_dialog.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。
// Key footer は「選んでいるブックマーク」の行に、消す（Ctrl+D）だけ。フォルダを選んでいる間は見出しだけ（#489）。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { BookmarkDialog } from "./bookmark_dialog.tsx";

const meta = {
  title: "main_window/content/browser/BookmarkDialog",
  component: BookmarkDialog,
  args: {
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
    onDelete: fn(),
    onCancel: fn(),
  },
} satisfies Meta<typeof BookmarkDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 開いたところ（最初の行は自分のブックマークなので、Key footer に delete を出す）。Firefox のブックマークやフォルダへ移すと、見出しだけになる。 */
export const Default: Story = {};
