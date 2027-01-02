// 右クリックのメニュー（popup_menu.tsx）。開いたら最初の項目にキーが向く。↑↓ で選び、Enter で決め、Esc で閉じる。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { T } from "#desktop/i18n/index.ts";
import { PopupMenu } from "./popup_menu.tsx";

const meta = {
  title: "components/PopupMenu",
  component: PopupMenu,
  args: { x: 60, y: 60, label: "", items: [], onClose: fn() },
  // 字は story を出すときの言語で引く
  render: (args) => (
    <PopupMenu
      {...args}
      label={T("sidebar.workspaces")}
      items={[
        { label: T("sidebar.rename"), run: fn() },
        { label: T("button.close"), run: fn() },
        { label: T("button.cancel"), run: fn(), disabled: true },
      ]}
      note={args.note && T("emptyWorkspace.text")}
    />
  ),
} satisfies Meta<typeof PopupMenu>;
export default meta;
type Story = StoryObj<typeof meta>;

/** ふだん。選んでいる項目は 1 つだけで、押せない項目は薄い */
export const Items: Story = {};

/** 項目の下に、理由などを出す */
export const WithNote: Story = { args: { note: "note" } };
