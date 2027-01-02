// タブの段とその下の境目（#634）。アプリと同じ CSS（sidebar.css）と同じクラス名の並びで出す。
// 境目を動かす前は、--tabs-h（元は 40%）を上限に、タブの段が中身の高さまで縮む。
// 境目を動かしたら（main.app の data-tabs-fixed）、その高さをタブの段の高さそのものにする（タブが少なければ下が空く）。ダブルクリックで動かす前に戻す。
import { createSignal, For, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import "../../../panes/pane_grid.css";
import "./sidebar.css";

const TABS = [
  ["shijimi-editor", "Local"],
  ["~/workspaces", "dev-vm"],
  ["shijimi-editor", "dev-vm"],
];
const FILES = [
  ".claude/",
  ".github/",
  "cmd/",
  "app/core/",
  "  acptest/",
  "  config/",
  "  ctl/",
  "  agent.go",
  "  agent_test.go",
  "  app.go",
  "  build.go",
  "go.mod",
  "README.md",
];
const LIMITS = [10, 90] as const;

function Column(props: {
  title: string;
  /** 初めの --tabs-h（%）。undefined なら境目を動かす前 */
  initial?: number;
}): JSX.Element {
  const [pct, setPct] = createSignal<number | undefined>(props.initial);
  let band!: HTMLLIElement;
  let rows!: HTMLUListElement;
  function drag(e: PointerEvent) {
    if (e.button !== 0) return;
    const el = e.currentTarget as HTMLElement;
    e.preventDefault();
    el.setPointerCapture(e.pointerId);
    const total = band.getBoundingClientRect().height;
    // 動かし始めは、画面に出ているタブの段の高さ（pane_resize.ts の dragTabs と同じ）
    const start = (rows.getBoundingClientRect().height / total) * 100;
    const startY = e.clientY;
    const move = (ev: PointerEvent) =>
      setPct(
        Math.min(
          LIMITS[1],
          Math.max(LIMITS[0], start + ((ev.clientY - startY) / total) * 100),
        ),
      );
    const end = () => {
      el.removeEventListener("pointermove", move);
      el.removeEventListener("pointerup", end);
    };
    el.addEventListener("pointermove", move);
    el.addEventListener("pointerup", end);
  }
  return (
    <div style={{ display: "flex", "flex-direction": "column", gap: "8px" }}>
      <div style={{ color: "var(--gh-text-muted)", "font-size": "12px" }}>
        {props.title}
      </div>
      <div
        class="app sidebar-column"
        data-tabs-fixed={pct() !== undefined ? "" : undefined}
        style={{
          width: "260px",
          height: "520px",
          "--tabs-h": String(pct() ?? 40),
        }}
      >
        <nav class="sidebar" data-sections="" style={{ height: "100%" }}>
          <ul class="bands">
            <li ref={band} class="band-item" data-sections="">
              <div
                class="band-slot"
                style={{ padding: "6px 8px", "font-weight": "600" }}
              >
                ws1
              </div>
              <ul ref={rows} class="tab-rows" style={{ margin: "0" }}>
                <For each={TABS}>
                  {([name, machine], i) => (
                    <li class="tab-row" data-shown={i() === 2 ? "" : undefined}>
                      <div
                        class="tab-line"
                        style={{
                          display: "flex",
                          "justify-content": "space-between",
                          padding: "10px 8px",
                        }}
                      >
                        <span>{name}</span>
                        <span style={{ color: "var(--gh-text-muted)" }}>
                          {machine}
                        </span>
                      </div>
                    </li>
                  )}
                </For>
              </ul>
              <div class="panes">
                <div
                  class="pane-bar tabs-resizer"
                  data-dir="down"
                  aria-hidden="true"
                  onPointerDown={drag}
                  onDblClick={() => setPct(undefined)}
                />
                <div class="side-panel">
                  <div class="app-side">
                    <ul
                      style={{
                        margin: "0",
                        padding: "6px 8px",
                        "list-style": "none",
                        "white-space": "pre",
                      }}
                    >
                      <For each={FILES}>
                        {(f) => <li style={{ padding: "2px 0" }}>{f}</li>}
                      </For>
                    </ul>
                  </div>
                </div>
              </div>
            </li>
          </ul>
        </nav>
      </div>
    </div>
  );
}

const meta = {
  title: "main_window/sidebar/TabsHeight",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** 実際に境目をつかんで確かめる（タブが 3 つでも、下へ動かした所で止まる。ダブルクリックで動かす前に戻す） */
export const Interactive: Story = {
  render: () => <Column title="Drag the border" />,
};

/** 静止画：動かす前（中身の高さまで縮む）と、境目を下へ 60% まで動かしたあと（タブの下が空く） */
export const BeforeAndAfterDrag: Story = {
  render: () => (
    <div style={{ display: "flex", gap: "32px" }}>
      <Column title="Before drag" />
      <Column title="Dragged to 60%" initial={60} />
    </div>
  ),
};
