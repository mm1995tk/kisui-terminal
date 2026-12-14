// サイドバーの CHANGES の行（ChangeTreeRow）。アプリと同じ部品と CSS（changes.css）で出す。
// 一覧は shj が知らせる差分モードの一覧（PrimaryDiff）の見本。押したときとキーは fn() で受ける。
import { For, type JSX } from "solid-js";
import { fn } from "storybook/test";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { changeRows, changeTree } from "../../../../features/changes/model.ts";
import type { PrimaryDiff } from "../../../../infrastructure/rpc/protocol.ts";
import { ChangeTreeRow } from "./ChangeTreeRow.tsx";

import "./changes.css";

/** サイドバーの CHANGES と同じ幅の中に、一覧の行を上から並べる */
function Frame(props: { diff: PrimaryDiff }): JSX.Element {
  const entries = () => changeTree(changeRows(props.diff, "/w"), new Set());
  return (
    <section
      class="changes"
      aria-label="CHANGES"
      style={{ width: "280px", "border-top": "none" }}
    >
      <h3 class="changes-title">CHANGES</h3>
      <div class="changes-list" role="tree">
        <For each={entries()}>
          {(entry) => (
            <ChangeTreeRow entry={entry} onPress={fn()} onKeyDown={fn()} />
          )}
        </For>
      </div>
    </section>
  );
}

const meta = {
  title: "main-window/sidebar/ChangeTreeRow",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** HEAD との差分。Mark の無い行 */
export const Plain: Story = {
  render: () => (
    <Frame
      diff={{
        files: [
          { path: "/w/server.go", added: 11, deleted: 1 },
          { path: "/w/store.go", status: "added", added: 15 },
        ],
        selected: "/w/server.go",
      }}
    />
  ),
};

/** エージェントが shj mark で Mark を付けたファイルは、増減の数の左に紫の ◆n（Mark の数）を出す。Mark の無いファイルには出さない */
export const WithMarks: Story = {
  render: () => (
    <Frame
      diff={{
        files: [
          { path: "/w/server.go", added: 11, deleted: 1, marks: 2 },
          { path: "/w/store.go", added: 15, marks: 1 },
          { path: "/w/docs/README.md", added: 3, deleted: 2 },
        ],
        selected: "/w/server.go",
      }}
    />
  ),
};

/** PR との差分。viewed のチェックボックスはファイル名の前、Mark の数と増減は右端に寄る */
export const WithMarksPR: Story = {
  render: () => (
    <Frame
      diff={{
        base: "pr",
        files: [
          {
            path: "/w/server.go",
            added: 11,
            deleted: 1,
            viewed: true,
            marks: 2,
          },
          { path: "/w/store.go", added: 15, marks: 1 },
        ],
      }}
    />
  ),
};
