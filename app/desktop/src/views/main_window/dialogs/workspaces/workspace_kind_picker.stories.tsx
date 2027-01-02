// ワークスペースの種類（ターミナルかブラウザか）を選ぶ Dialog（picker.tsx の WorkspaceKindPicker）を、アプリと同じ部品・CSS・字・翻訳で出す。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { WorkspaceKindPicker } from "./picker.tsx";

const meta = {
  title: "main_window/dialogs/workspaces/WorkspaceKindPicker",
  component: WorkspaceKindPicker,
  args: { onChoose: fn(), onCancel: fn() },
} satisfies Meta<typeof WorkspaceKindPicker>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 開いたところ。j / k で選び、Enter かダブルクリックで決める。Esc かボタンでやめる。 */
export const Default: Story = {};
