// サイドバーのタブの行（tab_row.tsx）を、サイドバーの幅ごとに、付くことのある印を並べて出す。
// 行（TabItem）は見本のデータ。アプリでは features/workspaces/rows.ts の gwsRows が作る。
import { For, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { TabItem } from "../../../../features/workspaces/rows.ts";
import type { Health } from "../../../../features/workspaces/machine_bands.ts";
import { T } from "../../../../i18n/index.ts";
import { DEFAULT_SIZES, LIMITS } from "../../panes.ts";
import "../sidebar.css";
import { glass } from "#support/ui/components/glass/glass.tsx";
import { TabRow } from "./tab_row.tsx";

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
    split: true,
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

/** 2 つ以上の Pane を並べた Tab の行。アイコンは、中身によらず分割のもの 1 つ */
function splitRows(): TabItem[] {
  const local = machine(T("machine.local"));
  const devbox = machine("devbox");
  const lost = machine("devbox", "down");
  const page = item("page", { kind: "browser" });
  const of = (key: string, title: string, ...members: TabItem[]) =>
    item(key, { title, split: true, members });
  const term = (m: TabItem["machine"]) => item("term", { machine: m });
  return [
    of("a", "同じマシン", term(local), page, term(local)),
    of("b", "devbox だけ", term(devbox), page),
    of("c", "違うマシン", term(local), term(devbox), page),
    of("d", "ページだけ", page, page),
    of("e", "1 台が切れている", term(local), term(lost)),
    of("f", "つなぎ直し中", term(local), term(machine("build", "pending"))),
    item("g", { title: "ターミナルだけ", split: true, machine: devbox }),
    of("h", "docs/design/frontend-structure.md を直す", term(local), page),
    item("i", { title: "分けていないタブ", machine: local }),
  ];
}

/** サイドバーと同じリキッドグラスの面に載せる（アイコンのマシンの色は、面の上でだけ決まる） */
function Column(props: { width: number; rows: TabItem[] }): JSX.Element {
  return (
    <div
      class="sidebar-column"
      style={{ width: `${props.width}px` }}
      {...glass("plate")}
    >
      <nav class="sidebar" {...glass("on")}>
        <ul class="bands">
          <li class="band-item" data-focused="">
            <ul class="tab-rows">
              <For each={props.rows}>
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
  title: "main_window/sidebar/TabRow",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** いちばん狭くしたサイドバーと、元の幅。印がいくつ付いても、名前と鉛筆・✕ が重ならない */
export const Marks: Story = {
  render: () => (
    <div style={{ display: "flex", gap: "32px" }}>
      <Column width={LIMITS.sidebar[0]} rows={rows()} />
      <Column width={DEFAULT_SIZES.sidebar} rows={rows()} />
    </div>
  ),
};

/** 2 つ以上の Pane を並べた Tab。Pane がいくつあってもアイコンは 1 つで、名前が見える */
export const Split: Story = {
  render: () => (
    <div style={{ display: "flex", gap: "32px" }}>
      <Column width={LIMITS.sidebar[0]} rows={splitRows()} />
      <Column width={DEFAULT_SIZES.sidebar} rows={splitRows()} />
    </div>
  ),
};
