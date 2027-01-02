// ssh 先のプログラムが、このコンピュータのマイクで録りたいときに許すかを聞く Dialog（mic_dialog.tsx。#717）を、アプリと同じ部品・CSS・字・翻訳で出す。
// 聞く仕組みは本物（features/mic/mic_prompt.ts の askMic）で、聞く中身だけが見本のデータ。
import { onCleanup } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import {
  askMic,
  type MicAskInfo,
} from "../../../../features/mic/mic_prompt.ts";
import { MicDialog } from "./mic_dialog.tsx";

type Args = { info: MicAskInfo };

const meta = {
  title: "main_window/dialogs/mic/MicDialog",
  args: {
    info: { machine: "dev-vm", tab: "shijimi-editor", program: "claude" },
  },
  render: (args) => {
    // story を出している間だけ聞く。離れたら取り下げる（次の story に残さない）
    const asking = askMic(args.info);
    onCleanup(asking.cancel);
    return <MicDialog />;
  },
} satisfies Meta<Args>;

export default meta;
type Story = StoryObj<typeof meta>;

/** Claude Code の /voice が録りたい。 */
export const Ask: Story = {};

/** プログラムの名前が分からないとき（括弧ごと省く）。 */
export const UnknownProgram: Story = {
  args: { info: { machine: "dev-vm", tab: "~/workspaces", program: "" } },
};
