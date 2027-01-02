// 空のタブ（まだ Pane の無いタブ）を出している間に、右のペインに出す画面（empty.tsx の EmptyTab）を、アプリと同じ部品・CSS・字・翻訳で出す。
import { createSignal } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import type { PaneView } from "../../../panes/app.ts";
import type { MachineChoice } from "../../../features/workspaces/empty_tabs.ts";
import { EmptyTab } from "./empty.tsx";

const LOCAL: MachineChoice = {
  target: "@local",
  label: "Local",
  color: "#7aa2f7",
  up: true,
};
const DEV: MachineChoice = {
  target: "dev",
  label: "devbox",
  color: "#9ece6a",
  up: true,
};

const view: PaneView = {
  place: () => ({ inset: "0" }),
  hidden: () => false,
  active: () => true,
  onFocus: () => {},
  focusRef: () => {},
} as unknown as PaneView;

const meta = {
  title: "main_window/content/EmptyTab",
  component: EmptyTab,
  args: {
    view,
    kinds: ["terminal", "browser", "incognito", "db"],
    machines: [LOCAL],
    machine: LOCAL,
    onMachine: fn(),
    onMake: fn(),
    onClose: fn(),
    onHelp: fn(),
  },
  decorators: [
    (Story) => (
      <div style={{ position: "relative", height: "460px" }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof EmptyTab>;

export default meta;
type Story = StoryObj<typeof meta>;

/** つながっているマシンが 1 台だけ。マシンの行は出さない。 */
export const Default: Story = {};

/** 内蔵ブラウザが無効のとき。ブラウザとシークレットのブラウザが無い。 */
export const BrowserDisabled: Story = { args: { kinds: ["terminal", "db"] } };

/** 2 台以上つながっているとき。Tab か、名前のボタンの一覧で替える。 */
export const Machines: Story = {
  args: { machines: [LOCAL, DEV] },
  render: (args) => {
    const [target, setTarget] = createSignal(LOCAL.target);
    return (
      <EmptyTab
        {...args}
        machine={args.machines.find((m) => m.target === target())}
        onMachine={setTarget}
      />
    );
  },
};

/** 選んだマシンの接続が切れたとき。ほかのマシンには替えず、切れたことを書く。 */
export const MachineGone: Story = {
  args: { machines: [LOCAL], machine: { ...DEV, up: false } },
};
