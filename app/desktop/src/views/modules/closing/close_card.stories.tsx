// 閉じてよいかを聞く Dialog（close_card.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す（#315）。
// Dialog の枠（ModalCard、focusSelf）・見出しと本文（.card-body）・やめるボタンと主ボタン（Button）の組み合わせの例でもある。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { T } from "#pane-apps/db-client/ui/i18n/index.ts";
import { CloseCard } from "./close_card.tsx";

const meta = {
  title: "modules/closing/CloseCard",
  component: CloseCard,
  args: {
    what: "workspace",
    name: "kisui-terminal",
    onYes: fn(),
    onNo: fn(),
  },
} satisfies Meta<typeof CloseCard>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 失うものが無いとき。フォーカスは Dialog そのもの（Tab でボタンへ移る）。Enter では何も起きず、Esc は「やめる」。 */
export const Workspace: Story = {};

/** プログラムが動いているタブを閉じるとき。 */
export const Running: Story = {
  args: { what: "tab", name: "zsh", losses: ["running"] },
};

/** 保存していない変更のある App があるとき。 */
export const Unsaved: Story = { args: { losses: ["unsaved"] } };

/** App が、閉じると失うものを知らせているとき（まだ実行していない SQL がある DB のタブ）。 */
export const Held: Story = {
  args: {
    what: "tab",
    name: "main",
    losses: [{ name: T("db.unrun.name"), what: T("db.unrun") }],
  },
};

/** 動いているプログラムと、App が知らせている失うものの両方があるとき。 */
export const Several: Story = {
  args: {
    losses: ["running", { name: T("db.unrun.name"), what: T("db.unrun") }],
  },
};

/** プログラムが動いているペイン（名前は付いていない）を閉じるとき。 */
export const Pane: Story = {
  args: { what: "pane", name: undefined, losses: ["running"] },
};
