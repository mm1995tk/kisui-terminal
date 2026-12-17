// 見本（案を決めるためのもの）：リサイズモードに入ったことが見て分かるか。ペインが 1 つのとき、h j k l で何も動かず、入ったかどうかも分からなかった。
// 画面を押して（クリックしてフォーカスを渡して）から h j k l・Tab・=・Esc を押すと、境目が動く。
import { createSignal, For, Show, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { isComposingKey } from "../../features/commands/ime.ts";
import { KeyHints, type KeyHint } from "../components/KeyHints.tsx";
import "./layout.css";

type Variant = "now" | "bar" | "frame";
type Sel = "sidebar" | "split";

const TABS = ["coneko-term", "~/workspaces"];

function Mock(props: {
  variant: Variant;
  /** ペインの数（1 か 2） */
  panes: 1 | 2;
  title: string;
}): JSX.Element {
  const [side, setSide] = createSignal(220);
  const [split, setSplit] = createSignal(50);
  const [on, setOn] = createSignal(true);
  // 今の作り：Tab を押すまでは「フォーカスしているペインの境目」を動かす（ペインが 1 つなら何も無い）
  // 案：フォーカスしているペインに境目が無ければ、入った時からサイドバーの幅を選んでおく
  const startSel = () =>
    props.variant === "now" ? "focus" : props.panes === 1 ? "sidebar" : "focus";
  const [sel, setSel] = createSignal<"focus" | "sidebar" | "split">(startSel());
  const [touched, setTouched] = createSignal(false);
  const borders = () =>
    props.panes === 1
      ? (["sidebar"] as const)
      : (["sidebar", "split"] as const);

  function key(e: KeyboardEvent) {
    if (isComposingKey(e)) return;
    if (!on()) {
      if (e.key === "r") {
        setOn(true);
        setSel(startSel());
        setTouched(false);
      }
      return;
    }
    e.preventDefault();
    const dx = e.key === "h" ? -1 : e.key === "l" ? 1 : 0;
    if (e.key === "Escape" || e.key === "q" || e.key === "Enter") {
      setOn(false);
      return;
    }
    if (e.key === "Tab") {
      const list = borders() as readonly string[];
      const cur = sel() === "focus" ? -1 : list.indexOf(sel());
      const n = (cur + (e.shiftKey ? -1 : 1) + list.length) % list.length;
      setSel(list[n] as Sel);
      return;
    }
    if (e.key === "=") {
      if (sel() === "sidebar") setSide(220);
      if (sel() === "split") setSplit(50);
      return;
    }
    if (!dx) return;
    if (sel() === "sidebar")
      setSide((w) => Math.max(140, Math.min(420, w + dx * 20)));
    else if (sel() === "split" || (sel() === "focus" && props.panes === 2)) {
      setSplit((s) => Math.max(20, Math.min(80, s + dx * 4)));
      setTouched(true);
    }
  }

  const litSide = () => on() && sel() === "sidebar";
  const litSplit = () =>
    on() && (sel() === "split" || (sel() === "focus" && touched()));
  const showBar = () => on() && props.variant !== "now";

  const what = () =>
    sel() === "sidebar"
      ? "サイドバーの幅"
      : sel() === "split"
        ? "ペインどうしの境目"
        : "フォーカスしているペインの境目";
  const hints = (): KeyHint[] => [
    {
      keys:
        sel() === "sidebar" || sel() === "split"
          ? ["h", "l"]
          : ["h", "j", "k", "l"],
      label: "move",
    },
    ...(borders().length > 1 ? [{ keys: ["Tab"], label: "next border" }] : []),
    ...(sel() !== "focus" ? [{ keys: ["="], label: "reset" }] : []),
    { keys: ["Esc"], label: "exit" },
  ];

  return (
    <figure style={{ margin: 0 }}>
      <figcaption
        style={{
          color: "var(--gh-text)",
          "font-size": "13px",
          margin: "0 0 6px",
        }}
      >
        {props.title}
      </figcaption>
      <div
        tabIndex={0}
        onKeyDown={key}
        style={{ outline: "none", width: "760px", height: "420px" }}
      >
        <main
          class="app"
          data-lit-tabs={undefined}
          style={{
            "--sidebar-w": `${side()}px`,
            "--sidebar-w-eff": `${side()}px`,
            height: "100%",
            background: "var(--gh-bg)",
            border: "1px solid var(--gh-border)",
            outline:
              props.variant === "frame" && on()
                ? "2px solid var(--gh-accent-text)"
                : undefined,
            "outline-offset": "-2px",
          }}
        >
          <div
            style={{
              width: `${side()}px`,
              "flex-shrink": 0,
              background: "#010409",
              "border-right": "1px solid var(--gh-border)",
              "font-size": "11px",
              color: "var(--gh-text)",
            }}
          >
            <div
              style={{
                padding: "6px 8px",
                "border-bottom": "1px solid var(--gh-border)",
              }}
            >
              ws1
            </div>
            <For each={TABS}>
              {(t, i) => (
                <div
                  style={{
                    padding: "6px 10px",
                    "border-left":
                      i() === 1 ? "2px solid #3fb950" : "2px solid transparent",
                  }}
                >
                  {t}
                </div>
              )}
            </For>
          </div>
          <div
            class="resizer"
            data-axis="x"
            data-border="sidebar"
            data-lit={litSide() ? "" : undefined}
          />
          <div
            style={{
              flex: 1,
              display: "flex",
              position: "relative",
              "min-width": 0,
            }}
          >
            <Term flex={props.panes === 2 ? split() : 100} focused />
            <Show when={props.panes === 2}>
              <div
                style={{
                  width: "3px",
                  background: litSplit()
                    ? "var(--gh-accent-text)"
                    : "var(--gh-border)",
                }}
              />
              <Term flex={100 - split()} />
            </Show>
            <Show when={showBar()}>
              <div
                role="status"
                style={{
                  position: "absolute",
                  left: "50%",
                  bottom: "14px",
                  transform: "translateX(-50%)",
                  padding: "8px 12px",
                  background: "var(--gh-bg-raised, #161b22)",
                  border: "1px solid var(--gh-accent-text)",
                  "border-radius": "8px",
                  display: "flex",
                  "flex-direction": "column",
                  gap: "4px",
                  "white-space": "nowrap",
                  "box-shadow": "0 4px 16px rgba(0,0,0,.4)",
                }}
              >
                <div style={{ "font-size": "12px", color: "var(--gh-text)" }}>
                  <strong>Resize mode</strong>
                  <span style={{ color: "var(--color-text-dim)" }}>
                    　動かす境目：{what()}
                  </span>
                </div>
                <KeyHints items={hints()} />
              </div>
            </Show>
          </div>
        </main>
      </div>
      <p
        style={{
          color: "var(--color-text-dim)",
          "font-size": "11px",
          margin: "6px 0 0",
        }}
      >
        {on()
          ? "リサイズモード中（Esc で出る）"
          : "リサイズモードの外（r で入る）"}
      </p>
    </figure>
  );
}

function Term(props: { flex: number; focused?: boolean }): JSX.Element {
  return (
    <div
      style={{
        flex: `${props.flex} 1 0`,
        padding: "6px 8px",
        "font-family": "var(--font-mono)",
        "font-size": "11px",
        "min-width": 0,
      }}
    >
      <div style={{ color: "#d2a8ff" }}>mm1995tk @standard</div>
      <div style={{ color: "#79c0ff" }}>~/workspaces</div>
      <div style={{ color: "var(--gh-text)" }}>
        ❯{" "}
        <span
          style={{
            background: props.focused ? "#58a6ff" : "transparent",
            border: "1px solid #58a6ff",
          }}
        >
          &nbsp;
        </span>
      </div>
    </div>
  );
}

const meta = {
  title: "main-window/ResizeMode",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

/** 今：ペインが 1 つでリサイズモードに入っても何も出ず、h j k l も効かない（Tab を押すとサイドバーの境目が光る） */
export const Now: Story = {
  render: () => <Mock variant="now" panes={1} title="今" />,
};

/** 案 A：下に Resize mode の帯（今効くキー）。ペインが 1 つなら、入った時からサイドバーの幅を選んで光らせる */
export const A_Bar: Story = {
  render: () => (
    <Mock variant="bar" panes={1} title="案 A：帯＋サイドバーを選んでおく" />
  ),
};

/** 案 B：案 A に、Window の縁をマシンの色で囲む */
export const B_BarAndFrame: Story = {
  render: () => (
    <Mock variant="frame" panes={1} title="案 B：案 A＋Window の縁を囲む" />
  ),
};

/** 案 A を、ペインが 2 つのときに（入った直後はフォーカスしているペインの境目） */
export const A_TwoPanes: Story = {
  render: () => <Mock variant="bar" panes={2} title="案 A（ペインが 2 つ）" />,
};

/** 並べる */
export const All: Story = {
  render: () => (
    <div
      style={{
        display: "grid",
        "grid-template-columns": "1fr 1fr",
        gap: "24px",
      }}
    >
      <Mock variant="now" panes={1} title="今" />
      <Mock variant="bar" panes={1} title="案 A：帯＋サイドバーを選んでおく" />
      <Mock variant="frame" panes={1} title="案 B：案 A＋Window の縁を囲む" />
      <Mock variant="bar" panes={2} title="案 A（ペインが 2 つ）" />
    </div>
  ),
};
