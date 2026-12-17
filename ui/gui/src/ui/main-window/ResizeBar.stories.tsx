// Resize bar（#706）。リサイズモードの組ごとに、アプリと同じ部品・CSS（layout.css）で出す。
// 置き場所は、右の欄の下の真ん中（サイドバーの幅は --sidebar-w-eff）。
import type { JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { ResizeBar } from "./ResizeBar.tsx";
import type { ResizeBarState } from "./resizeBar.ts";
import "./layout.css";

function Frame(props: { state: ResizeBarState }): JSX.Element {
  return (
    <main
      class="app"
      style={{
        width: "760px",
        height: "220px",
        "--sidebar-w-eff": "240px",
        border: "1px solid var(--gh-border)",
        background: "var(--gh-bg)",
      }}
    >
      <ResizeBar state={props.state} />
    </main>
  );
}

const base: ResizeBarState = {
  scope: "panes",
  canPick: true,
  picked: false,
  tabsShown: true,
};

const meta = {
  title: "main-window/ResizeBar",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** タブのリサイズモード（Terminal tab の Dialog の r・Cmd+R）：そのタブのペインどうしの境目 */
export const Panes: Story = { render: () => <Frame state={base} /> };

/** Sidebar resize（リーダーの B）：サイドバーの幅とタブの段の境目 */
export const Sidebar: Story = {
  render: () => <Frame state={{ ...base, scope: "sidebar" }} />,
};

/** ファイルツリーと CHANGES の境目（その欄の S） */
export const Tree: Story = {
  render: () => <Frame state={{ ...base, scope: "tree" }} />,
};
