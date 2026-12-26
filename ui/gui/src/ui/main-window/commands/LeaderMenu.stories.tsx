// リーダーの案内（LeaderMenu.tsx）。リーダーを押すと右下に出る、次に押せるキーの一覧。中身は、アプリと同じコマンドの表から出す。
import { onCleanup, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { Path } from "../../../features/commands/commands.ts";
import { createMascotStore } from "../../../features/mascot/mascotStore.ts";
import { LeaderMenu, setLeaderPath } from "./LeaderMenu.tsx";

/** 殻への頼みが無い所（キャラクターは出ない） */
const none = () => Promise.reject(new Error("storybook"));
const mascot = createMascotStore({
  load: none,
  reload: none,
  commit: none,
  list: none,
  select: none,
} as unknown as Parameters<typeof createMascotStore>[0]);

function Sample(props: { path: Path; appWindow: boolean }): JSX.Element {
  setLeaderPath(props.path);
  onCleanup(() => setLeaderPath(null));
  return (
    <div style={{ height: "100vh" }}>
      <LeaderMenu mascot={mascot} appWindow={() => props.appWindow} />
    </div>
  );
}

const meta = {
  title: "main-window/commands/LeaderMenu",
  component: Sample,
  args: { path: [], appWindow: true },
} satisfies Meta<typeof Sample>;
export default meta;
type Story = StoryObj<typeof meta>;

/** リーダーを押した直後 */
export const Root: Story = {};

/** 今の Pane の App に、専用の Dialog が無いとき（a を出さない） */
export const WithoutAppWindow: Story = { args: { appWindow: false } };
