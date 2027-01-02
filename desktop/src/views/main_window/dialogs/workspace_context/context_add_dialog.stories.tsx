// `kisui workspace context add`・`kisui global-context add` を許すかを聞く Dialog（context_add_dialog.tsx）を、アプリと同じ部品・CSS・字・翻訳で出す。
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import {
  askContextAdd,
  type ContextAddAsk,
} from "../../../../features/workspace_context/add_prompt.ts";
import { ContextAddDialog } from "./context_add_dialog.tsx";

const meta = {
  title: "main_window/dialogs/workspace_context/ContextAddDialog",
  component: ContextAddDialog,
} satisfies Meta<typeof ContextAddDialog>;

export default meta;
type Story = StoryObj<typeof meta>;

/** 頼みを 1 つ出す。story を離れたら取り下げる（次の story に残さない） */
const asking = (workspace: string | undefined): Story => ({
  beforeEach: () => {
    const ask: ContextAddAsk = {
      machine: "dev",
      tab: "claude",
      workspace,
      item: {
        kind: "url",
        title: "Design doc",
        url: "https://example.com/design",
      },
    };
    const q = askContextAdd(ask);
    return () => q.cancel();
  },
});

/** ワークスペースの Workspace context に足す頼み。 */
export const ToWorkspace: Story = asking("api");

/** Global context に足す頼み。足す先は見出しにだけ出す。 */
export const ToGlobal: Story = asking(undefined);
