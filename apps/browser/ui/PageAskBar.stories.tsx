// 内蔵ブラウザのページの問いの帯（PageAskBar.tsx）を、アプリと同じ部品・CSS・翻訳で、URL バーの下に出す。
// 下の灰色の所は、ページのある所（アプリでは、OS の WebView が帯の下まで下がる）。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, within } from "storybook/test";

import "#base/panes/pane.css";
import { PageAskBar } from "./PageAskBar.tsx";
import { UrlBar } from "./UrlBar.tsx";

const meta = {
  title: "main-window/content/browser/PageAskBar",
  component: PageAskBar,
  decorators: [
    (Story) => (
      <div class="pane" style={{ position: "relative", height: "320px" }}>
        <UrlBar
          url="https://example.com/todos"
          onSubmit={() => {}}
          onCancel={() => {}}
          onNav={() => {}}
          canGoBack
          canGoForward={false}
          loading={undefined}
          onStop={() => {}}
          focusRef={() => {}}
        />
        <Story />
      </div>
    ),
  ],
  args: {
    ask: {
      id: 1,
      kind: "confirm",
      origin: "https://example.com",
      message: "「買い物」を消しますか？",
      text: "",
      again: false,
    },
    bar: true,
    onAnswer: fn(),
    onGone: fn(),
    focusRef: fn(),
  },
} satisfies Meta<typeof PageAskBar>;

export default meta;
type Story = StoryObj<typeof meta>;

/** `confirm()`。キーが向いている。 */
export const Confirm: Story = {
  play: ({ canvasElement }) => {
    within(canvasElement).getByRole("alertdialog").focus();
  },
};

/** `alert()`。答えは OK だけ。 */
export const Alert: Story = {
  args: { ask: { ...meta.args.ask, kind: "alert", message: "保存しました" } },
};

/** `prompt()`。初めの値が入っている。 */
export const Prompt: Story = {
  args: {
    ask: {
      ...meta.args.ask,
      kind: "prompt",
      message: "新しい名前",
      text: "買い物",
    },
  },
};

/** 同じページの 2 つ目からの問い。問いを止めるボタンが付く。 */
export const Again: Story = {
  args: { ask: { ...meta.args.ask, again: true } },
};

/** ページの長い文。帯の中でスクロールする。オリジンが分からない（`about:blank` のフレームなど）。 */
export const LongMessage: Story = {
  args: {
    ask: {
      ...meta.args.ask,
      origin: "",
      message: Array.from({ length: 30 }, (_, i) => `${i + 1} 行目`).join("\n"),
      again: true,
    },
  },
};
