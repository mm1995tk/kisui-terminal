// リキッドグラスの面（glass.tsx・glass.css）の種類と、面の中に置くものの見え方。どの画面の面も、これと同じ見た目になる。
// 使い分け（使う場面・使わない場面）は docs/design/design-system.md の「リキッドグラス」。ライトとダークは、上の道具の「Appearance」で替える。
import type { JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { T } from "#desktop/i18n/index.ts";
import { Button } from "../button/button.tsx";
import "../card/card.css";
import { Glass, glass, type GlassKind } from "./glass.tsx";
import { Kbd } from "../key_guide/key_guide.tsx";
import { PaneHead } from "#desktop/views/modules/pane_head/pane_head.tsx";
import "#desktop/panes/pane.css";
import { WindowGround } from "#desktop/views/modules/window_ground/window_ground.tsx";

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

/** 帯は、地の上に直接並ぶ Pane の、上の端にある */
function BarSample(): JSX.Element {
  return (
    <div
      style={{ position: "relative", height: "220px", isolation: "isolate" }}
    >
      <WindowGround />
      <div
        class="pane"
        style={{
          position: "absolute",
          inset: "24px",
          background:
            "linear-gradient(transparent var(--pane-head-h), var(--color-bg) var(--pane-head-h))",
        }}
      >
        <PaneHead
          machine={{ label: "dev-vm", color: "var(--gh-purple)" }}
          name="logs"
        />
      </div>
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

/** Pane の上の端の帯。面の色とぼかしは plate と同じ。マシンの色ごとの見え方は modules/pane_head/PaneHead */
export const Bar: Story = {
  args: { kind: "bar" },
  render: () => <BarSample />,
};

/** 重ねて出す面。Dialog・知らせ。下の字と混ざらないように、敷く面より濃い */
export const Float: Story = { args: { kind: "float" } };

/** 重ねて出す、小さい面。右クリックのメニュー・リーダーの案内・トースト・ページ内検索の欄。角の丸みが小さい */
export const FloatSmall: Story = { args: { kind: "float", size: "small" } };
