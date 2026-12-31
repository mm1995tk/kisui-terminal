// DB の権限を一時的に強める Dialog（DbElevateDialog.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。
// 行は、1 回押すと選び、ダブルクリックで強める（onSubmit が、選んだ行の権限で 1 回だけ呼ばれる）。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { DbElevateDialog } from "./DbElevateDialog.tsx";

const human = {
  actor: "human",
  from: "reader",
  to: "writer",
  run: "free",
  maxSeconds: 1800,
} as const;
const agent = {
  actor: "agent",
  from: "agent-reader",
  to: "agent-writer",
  run: "free",
  maxSeconds: 600,
} as const;
const ask = { tab: "d1", connection: "orders (stg)" };

const meta = {
  title: "main-window/db/DbElevateDialog",
  component: DbElevateDialog,
  args: {
    ask: { ...ask, rows: [human, agent] },
    onSubmit: fn(),
    onCancel: fn(),
  },
} satisfies Meta<typeof DbElevateDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 人とコーディングエージェントの権限を、どちらも強められるとき。 */
export const Default: Story = {};

/** 強められる権限を読み込んでいる間。Elevate は押せない。 */
export const Loading: Story = { args: { ask } };

/** もう強めている行（残りの時間が出る）。 */
export const Elevated: Story = {
  args: { ask: { ...ask, rows: [{ ...human, remainingSeconds: 540 }, agent] } },
};

/** 断られたとき。Dialog は開いたまま、時間を直せる。 */
export const Refused: Story = {
  args: {
    ask: {
      ...ask,
      rows: [human, agent],
      error: "maximum duration is 30m",
    },
  },
};
