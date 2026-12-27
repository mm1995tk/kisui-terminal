// Pane の上の端の帯（ui/components/PaneHead.tsx）を、マシンの色（features/sessions/colors.ts）ごとに並べる。
// 部品の隣でなくここに置くのは、ui/components/ から features/ を読まない決まりのため（architecture.test.ts）。
import { For, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { MACHINE_COLORS } from "../../../features/sessions/colors.ts";
import "../../../panes/pane.css";
import { PaneHead } from "../../components/PaneHead.tsx";
import { WindowGround } from "../../modules/window-ground/WindowGround.tsx";

/** 帯は、地の上に直接並ぶ Pane の、上の端にある。マシンの色をすべて並べ、最初の Pane にキーを向けている */
function Demo(): JSX.Element {
  return (
    <div
      style={{ position: "relative", height: "480px", isolation: "isolate" }}
    >
      <WindowGround />
      <div
        data-split
        style={{
          position: "absolute",
          inset: "24px",
          display: "grid",
          "grid-template-columns": "2fr 2fr 1fr",
          "grid-auto-rows": "1fr",
          gap: "var(--pane-gap)",
        }}
      >
        <For each={MACHINE_COLORS}>
          {(color, i) => (
            <PaneSample active={i() === 0}>
              <PaneHead machine={{ label: MACHINE_NAMES[i()]!, color }} />
            </PaneSample>
          )}
        </For>
        <PaneSample>
          <PaneHead name="logs" />
        </PaneSample>
      </div>
    </div>
  );
}

/** 帯に出すマシンの名前。長くて入らない名前も混ぜる */
const MACHINE_NAMES = [
  "local",
  "dev-vm",
  "build-server-for-nightly.example.com",
  "db-1",
  "ip-10-0-12-34.ap-northeast-1.compute.internal",
  "開発用のサーバー",
  "staging",
  "web",
];

/** 帯の下に、不透明な地を敷いた Pane */
function PaneSample(props: {
  active?: boolean;
  children: JSX.Element;
}): JSX.Element {
  return (
    <div
      class="pane"
      data-active={props.active ? "" : undefined}
      style={{
        position: "relative",
        "min-width": "0",
        background:
          "linear-gradient(transparent var(--pane-head-h), var(--color-bg) var(--pane-head-h))",
      }}
    >
      {props.children}
    </div>
  );
}

const meta = {
  title: "main-window/content/PaneHead",
  component: Demo,
} satisfies Meta<typeof Demo>;
export default meta;
type Story = StoryObj<typeof meta>;

/** どのマシンの色でも、色の札の名前が読める。入らない長い名前は「…」で切る。最後は、マシンの無い Pane */
export const Machines: Story = {};
