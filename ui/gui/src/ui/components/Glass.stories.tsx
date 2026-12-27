// リキッドグラスの面（Glass.tsx・glass.css）の種類と、面の中に置くものの見え方。どの画面の面も、これと同じ見た目になる。
// 使い分け（使う場面・使わない場面）は docs/design/design-system.md の「リキッドグラス」。ライトとダークは、上の道具の「Appearance」で替える。
import { For, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { MACHINE_COLORS } from "../../features/sessions/colors.ts";
import { T } from "../../i18n/index.ts";
import { Button } from "./Button.tsx";
import "./card.css";
import { Glass, glass, type GlassKind } from "./Glass.tsx";
import { Kbd } from "./KeyHints.tsx";
import { PaneHead } from "./PaneHead.tsx";
import "#base/panes/pane.css";
import { WindowGround } from "../modules/window-ground/WindowGround.tsx";

/** 面の中に置くものの見本：見出し・補いの字・キーの印・入力欄・選んでいる行・確かめている行・ボタン */
function Inside(): JSX.Element {
  return (
    <div class="card-body">
      <h2 class="card-title">{T("keys.label")}</h2>
      <p class="card-text">
        {T("leader.foot.esc")} <Kbd>g</Kbd>
      </p>
      <input class="card-input" aria-label={T("keys.label")} />
      <ul class="card-rows" role="listbox" aria-label={T("keys.label")}>
        <li class="card-row" role="option" aria-selected="false">
          <span class="card-row-name">{T("button.close")}</span>
        </li>
        <li class="card-row" role="option" aria-selected="true">
          <span class="card-row-name">{T("button.close")}</span>
        </li>
        <li
          class="card-row"
          role="option"
          aria-selected="false"
          data-confirming=""
        >
          <span class="card-row-name">{T("button.close")}</span>
        </li>
      </ul>
      <div class="card-actions">
        <Button onClick={() => {}}>{T("button.cancel")}</Button>
        <Button variant="primary" onClick={() => {}}>
          {T("button.close")}
        </Button>
        <Button variant="danger" onClick={() => {}}>
          {T("button.close")}
        </Button>
      </div>
    </div>
  );
}

/** 地に敷く面は、いつも Window の地（WindowGround）の中にある */
function PlateSample(): JSX.Element {
  return (
    <div
      style={{ position: "relative", height: "420px", isolation: "isolate" }}
    >
      <WindowGround sidebar />
      <div class="card" {...glass("on")} style={{ "max-width": "480px" }}>
        <Inside />
      </div>
    </div>
  );
}

/** 帯は、地の上に直接並ぶ Pane の、上の端にある。マシンの色をすべて並べ、最初の Pane にキーを向けている */
function BarSample(): JSX.Element {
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

function Sample(props: { kind: GlassKind; size?: "small" }): JSX.Element {
  return (
    <div style={{ padding: "40px", "max-width": "480px" }}>
      <Glass kind={props.kind} size={props.size} class="card">
        <Inside />
      </Glass>
    </div>
  );
}

const meta = {
  title: "components/Glass",
  component: Sample,
} satisfies Meta<typeof Sample>;
export default meta;
type Story = StoryObj<typeof meta>;

/** 地に敷く面。サイドバー。後ろの形が見える弱いぼかし */
export const Plate: Story = {
  args: { kind: "plate" },
  render: () => <PlateSample />,
};

/** Pane の上の端の帯。面の色とぼかしは plate と同じで、マシンの Pane では、マシンの色をうっすら混ぜる。マシンの名前は、色の札に入れる */
export const Bar: Story = {
  args: { kind: "bar" },
  render: () => <BarSample />,
};

/** 重ねて出す面。Dialog・知らせ。下の字と混ざらないように、敷く面より濃い */
export const Float: Story = { args: { kind: "float" } };

/** 重ねて出す、小さい面。右クリックのメニュー・リーダーの案内・トースト・ページ内検索の欄。角の丸みが小さい */
export const FloatSmall: Story = { args: { kind: "float", size: "small" } };
