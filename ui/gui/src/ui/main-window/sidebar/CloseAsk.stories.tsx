// サイドバーの行の中で、閉じてよいかを聞いているところ（ConfirmInline.tsx の ConfirmBelow）。Sidebar.tsx を、見本の行（Row）で出す。
// 帯・タブの行の ✕ を押すと聞き、y・n・Esc か、行のボタンで答えると消える（アプリで聞く条件は features/workspaces/closeAsk.ts）。
import { createSignal, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type {
  CloseAsk,
  CloseLoss,
} from "../../../features/workspaces/closeAsk.ts";
import type { Row, TabItem } from "../../../features/workspaces/rows.ts";
import { Sidebar } from "./Sidebar.tsx";

const tab = (key: string, title: string): TabItem => ({
  key,
  kind: "term",
  title,
  path: "",
  tip: "",
  incognito: false,
  machine: { name: "local", color: "#58a6ff", health: "up" },
  health: "up",
  term: { target: "local", ws: key },
  closable: true,
});

const ROW: Row = {
  gws: "g1",
  target: "local",
  machine: "local",
  color: "#58a6ff",
  health: "up",
  band: {
    id: "g1",
    title: "kisui-terminal",
    label: "",
    autoTitle: "kisui-terminal",
    path: false,
    unset: false,
    detail: "",
    dir: "",
    branch: "main",
    sha: "81c705b",
    note: "",
    num: "",
    root: "",
    focused: true,
  },
  tabs: {
    items: [tab("t1", "kisui-terminal"), tab("t2", "npm run dev")],
    shown: "t1",
    active: "t1",
    focused: true,
  },
};

function Demo(props: {
  width: number;
  key?: string;
  losses?: readonly CloseLoss[];
}): JSX.Element {
  const ask = (key?: string): CloseAsk => ({
    place: "sidebar",
    gws: "g1",
    key,
    name: "kisui-terminal",
    losses: props.losses ?? [],
  });
  const [asking, setAsking] = createSignal<CloseAsk | null>(ask(props.key));
  return (
    <div
      class="app sidebar-column"
      style={{ width: `${props.width}px`, height: "420px" }}
    >
      <Sidebar
        rows={[ROW]}
        asking={asking()}
        onAskAnswer={() => setAsking(null)}
        onAskLeave={() => setAsking(null)}
        onClose={() => setAsking(ask())}
        onTabClose={(_gws, key) => setAsking(ask(key))}
        onTabRename={() => {}}
        onRenameWorkspace={() => {}}
        onAddTab={() => {}}
      />
    </div>
  );
}

const meta = {
  title: "main-window/sidebar/CloseAsk",
  component: Demo,
  parameters: { layout: "centered" },
  args: { width: 260 },
} satisfies Meta<typeof Demo>;

export default meta;
type Story = StoryObj<typeof meta>;

/** ワークスペースを閉じる（帯の ✕）。帯のすぐ下で聞く。 */
export const Workspace: Story = {};

/** プログラムが動いているタブを閉じる（タブの行の ✕）。その行のすぐ下で聞く。 */
export const Tab: Story = { args: { key: "t2", losses: ["running"] } };

/** サイドバーが狭いとき。問いとボタンが折り返す。 */
export const Narrow: Story = {
  args: { key: "t2", losses: ["unsaved"], width: 170 },
};
