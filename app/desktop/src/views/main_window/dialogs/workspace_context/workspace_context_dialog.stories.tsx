// Workspace context の一覧の Dialog（workspace_context_dialog.tsx。#607）を、アプリと同じ部品・CSS・字・翻訳で出す。
// 行には、題と、実際の URL・マシンとパスを出す。Key footer は、選んでいる項目に今できる操作だけ。
// 直す（`e`）入力欄を出したところも出す（メモは題の入力欄）。
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn, userEvent } from "storybook/test";

import {
  cannotDo,
  type ContextMachine,
} from "../../../../features/workspace_context/actions.ts";
import { WorkspaceContextDialog } from "./workspace_context_dialog.tsx";

const machines: Record<string, ContextMachine> = {
  "@local": {
    label: "Local",
    connected: true,
    canOpenDir: true,
    canOpenPane: true,
  },
  "dev.example": {
    label: "dev",
    connected: true,
    canOpenDir: true,
    canOpenPane: true,
  },
  "old.example": {
    label: "old",
    connected: true,
    canOpenDir: false,
    canOpenPane: false,
  },
};
const machineOf = (target: string) => machines[target];

const meta = {
  title: "main_window/dialogs/workspace_context/WorkspaceContextDialog",
  component: WorkspaceContextDialog,
  args: {
    name: "ws1",
    items: [
      { kind: "url", url: "https://example.com/design", title: "Design doc" },
      { kind: "url", url: "http://localhost:3000/", title: "" },
      { kind: "path", machine: "@local", path: "~/work/api", title: "API" },
      { kind: "path", machine: "dev.example", path: "/srv/data", title: "" },
      {
        kind: "path",
        machine: "old.example",
        path: "~/legacy",
        title: "Old serve",
      },
      { kind: "path", machine: "gone.example", path: "/srv", title: "Gone" },
      { kind: "memo", id: "m0123456789abcdef", title: "Release steps" },
      { kind: "memo", id: "mfedcba9876543210", title: "" },
    ],
    globalItems: [
      { kind: "url", url: "https://example.com/rules", title: "Team rules" },
      { kind: "path", machine: "dev.example", path: "/srv/samples", title: "" },
      { kind: "memo", id: "m00112233445566aa", title: "How I work" },
    ],
    start: "workspace",
    failed: false,
    machines: [
      { target: "@local", label: "Local" },
      { target: "dev.example", label: "dev" },
      { target: "old.example", label: "old" },
    ],
    defaultMachine: "@local",
    machineOf,
    // 今出している Terminal tab は、手元のマシンのもの（手元のパスにだけ、ペインで開く操作が出る）
    cannotDo: (item, action) => cannotDo(item, action, machineOf, "@local"),
    onOpen: fn(),
    onCopy: fn(),
    onAdd: fn(async () => undefined),
    onRemove: fn(async () => undefined),
    onReplace: fn(async () => undefined),
    // メモは、プレビューのコマンドが無いときのように、中身を一覧の中に出す
    onPreviewMemo: fn(async (item) => ({
      kind: "text" as const,
      item,
      text: "# Release steps\n\n1. Run the nightly first.\n2. <b>Not HTML</b> is shown as text.\n",
      truncated: false,
    })),
    onAddMemo: fn(async () => undefined),
    onEditMemo: fn(async () => undefined),
    onCancel: fn(),
  },
} satisfies Meta<typeof WorkspaceContextDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/**
 * 開いたところ。古い kisui serve のマシン・一覧に無いマシンのパスを選ぶと、Key footer から open が消える。
 * 今のタブのペインで開く操作（open in pane）は、今出している Terminal tab と同じマシン（Local）のパスにだけ出る。
 */
export const Default: Story = {};

/** まだ何も登録していない。 */
export const Empty: Story = { args: { items: [], globalItems: [] } };

/** リーダーの `g` で開いたところ。Global context の最初の行を選んでいて、a m は Global context に足す。 */
export const Global: Story = { args: { start: "global" } };

/** ワークスペースの側だけが空のとき。空の行にも番号があるので、`j` で Global context の最初の行へ移る。 */
export const WorkspaceEmpty: Story = { args: { items: [] } };

/** Global context が空のとき。空の行を選んでいるので、a m で足せる。 */
export const GlobalEmpty: Story = {
  args: { start: "global", globalItems: [] },
};

/** 読めなかった。 */
export const Failed: Story = {
  args: { items: undefined, globalItems: undefined, failed: true },
};

/** URL を直す（`e`）。足すのと同じ入力欄に、今の URL と題を入れて出す。Enter で一覧の同じ場所に覚える。 */
export const EditUrl: Story = {
  play: async () => {
    await userEvent.keyboard("e");
  },
};

/** パスを直す（`e`）。マシンも、そのパスのマシンを選んだ状態で出す。 */
export const EditPath: Story = {
  play: async () => {
    await userEvent.keyboard("jje");
  },
};

/** メモを直す（`e`）。題の入力欄に今の題を入れて出し、Enter で題を覚えて $EDITOR で書き始める。 */
export const EditMemo: Story = {
  play: async () => {
    await userEvent.keyboard("jjjjjje");
  },
};

/**
 * メモのプレビューの答えを待っている間（native 側がログインシェルに $EDITOR を聞くので、数秒かかることがある）。
 * 待つ間は `e`・`a`・`m` を押しても入力欄を出さない（届いた答えが、あとから出した入力欄を消さないように）。Esc は Dialog を閉じる。
 */
export const PreviewPending: Story = {
  args: {
    // 答えが届かない
    onPreviewMemo: fn(async (item) => {
      await new Promise(() => {});
      return { kind: "text" as const, item, text: "", truncated: false };
    }),
  },
  play: async () => {
    await userEvent.keyboard("jjjjjj{Enter}eam");
  },
};

/** 消す（`d`）。消す行を赤くし、行の右に問いとキー（y・n）を、Key footer に y delete・n cancel を出す。 */
export const ConfirmRemove: Story = {
  play: async () => {
    await userEvent.keyboard("d");
  },
};

/** メモを消す（`d`）。書いた中身のファイルも消えることを、Key footer の上に出す。 */
export const ConfirmRemoveMemo: Story = {
  play: async () => {
    await userEvent.keyboard("jjjjjjd");
  },
};

/** 消すかを聞いている間に別の行を押すと、問いをやめてその行を選ぶ。 */
export const ConfirmRemoveClickOther: Story = {
  play: async ({ canvasElement }) => {
    await userEvent.keyboard("d");
    const rows =
      canvasElement.ownerDocument.querySelectorAll('[role="option"]');
    await userEvent.click(rows[2]!);
  },
};

/** Global context（#736）の項目を選んだところ。できる操作は、ワークスペースの項目と同じ。 */
export const GlobalSelected: Story = {
  args: {
    items: [
      { kind: "url", url: "https://example.com/design", title: "Design doc" },
    ],
  },
  play: async () => {
    await userEvent.keyboard("j");
  },
};

/** Global context の項目を消す（`d`）。すべてのワークスペースから消えることを、Key footer の上に出す。 */
export const ConfirmRemoveGlobal: Story = {
  play: async () => {
    await userEvent.keyboard("Gd");
  },
};

/** Global context に足す（Global context の行で `a`）。どちらに足すかを、Key footer の見出しに出す。 */
export const AddGlobal: Story = {
  args: { start: "global" },
  play: async () => {
    await userEvent.keyboard("a");
  },
};
