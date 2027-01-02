// ワークスペースを作るマシンを選ぶ Dialog（machine.tsx の MachinePicker）を、アプリと同じ部品・CSS・字・翻訳で出す。
// Key footer は、Dialog だけの操作が無いので、何を選ぶかの見出しだけ（#489）。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import type { MachineRow } from "../../../../features/sessions/machine_list.ts";
import { MachinePicker } from "./machine.tsx";

const row = (target: string, label: string): MachineRow => ({
  target,
  label,
  health: "up",
  status: "",
  title: "",
  terminalTabs: 0,
  removable: true,
  fixed: false,
  hasSession: true,
});

const meta = {
  title: "main_window/dialogs/sessions/MachinePicker",
  component: MachinePicker,
  args: {
    rows: [row("local", "local"), row("dev@build.example.com", "build-server")],
    initial: "local",
    onChoose: fn(),
    onCancel: fn(),
  },
} satisfies Meta<typeof MachinePicker>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 開いたところ。Key footer は「Machine for the workspace」の見出しだけ。 */
export const Default: Story = {};
