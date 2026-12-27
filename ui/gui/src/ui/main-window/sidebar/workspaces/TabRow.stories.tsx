// サイドバーのタブの行（TabRow.tsx）を、サイドバーの幅ごとに、付くことのある印を並べて出す。
// 行（TabItem）は見本のデータ。アプリでは features/workspaces/rows.ts の gwsRows が作る。
import { For, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { Health, TabItem } from "../../../../features/workspaces/rows.ts";
import { T } from "../../../../i18n/index.ts";
import { DEFAULT_SIZES, LIMITS } from "../../panes.ts";
import "../sidebar.css";
import { TabRow } from "./TabRow.tsx";

const machine = (name: string, health: Health = "up") => ({
  name,
  color: name === T("machine.local") ? "#58a6ff" : "#d2a8ff",
  health,
});

const item = (key: string, more: Partial<TabItem>): TabItem => ({
  key,
  kind: "term",
  title: "kisui-terminal",
  path: "",
  tip: "",
  incognito: false,
  closable: true,
  ...more,
});

/** 種類の違う Pane（ターミナル・ブラウザ・DB）を並べた Tab の行。 */
const mixed = (
  key: string,
  machine: TabItem["machine"],
  more: Partial<TabItem> = {},
): TabItem =>
  item(key, {
    title: "kisui-terminal + Example Domain + app",
    members: [
      item(`${key}1`, { machine }),
      item(`${key}2`, { kind: "browser" }),
      item(`${key}3`, { kind: "db", machine }),
    ],
    ...more,
  });

function rows(): TabItem[] {
  const local = machine(T("machine.local"));
  const long = machine("build-server-tokyo-01", "pending");
  return [
    item("a", { machine: local }),
    item("b", { machine: long }),
    item("c", { machine: local, detached: true }),
    item("d", { machine: long, proxied: true, mic: true }),
    item("e", { machine: long, detached: true, proxied: true, mic: true }),
    item("f", {
      kind: "browser",
      title: "Example Domain",
      path: "https://example.com/a/long/path",
      incognito: true,
      detached: true,
      proxied: true,
    }),
    item("m", {
      kind: "browser",
      title: "Example Domain",
      path: "https://example.com/",
      pageAsk: true,
    }),
    item("k", { machine: machine("devbox", "down"), health: "down" }),
    item("l", { kind: "empty", title: T("emptyTab.name") }),
    mixed("g", local),
    mixed("h", long),
    mixed("i", local, { detached: true }),
    mixed("j", long, {
      incognito: true,
      detached: true,
      proxied: true,
      mic: true,
    }),
  ];
}

function Column(props: { width: number }): JSX.Element {
  return (
    <div class="sidebar-column" style={{ width: `${props.width}px` }}>
      <nav class="sidebar">
        <ul class="bands">
          <li class="band-item" data-focused="">
            <ul class="tab-rows">
              <For each={rows()}>
                {(t, i) => (
                  <TabRow
                    t={t}
                    shown={i() === 0}
                    current={i() === 0}
                    onTab={() => {}}
                    onClose={() => {}}
                    onRename={() => {}}
                  />
                )}
              </For>
            </ul>
          </li>
        </ul>
      </nav>
    </div>
  );
}

const meta = {
  title: "main-window/sidebar/TabRow",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** いちばん狭くしたサイドバーと、元の幅。印がいくつ付いても、名前と鉛筆・✕ が重ならない */
export const Marks: Story = {
  render: () => (
    <div style={{ display: "flex", gap: "32px" }}>
      <Column width={LIMITS.sidebar[0]} />
      <Column width={DEFAULT_SIZES.sidebar} />
    </div>
  ),
};
