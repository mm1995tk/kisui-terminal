// 見本（本体にはまだ入れない）：サイドバーを、上下 2 枚の面に分ける。
// 画面は、ほかの stories（EditorSide・SideHead・WorkspaceSwitcher）の本物の部品をそのまま使い、見た目だけを sidebar-split-story.css で替える。
import { onCleanup, onMount, type Component, type JSX } from "solid-js";
import { Dynamic } from "solid-js/web";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import editorSide from "./EditorSide.stories.tsx";
import sideHead, { Database, SameFolder } from "./SideHead.stories.tsx";
import switcher from "./switcher/WorkspaceSwitcher.stories.tsx";
import "./sidebar-split-story.css";

function Split(props: {
  of: Component<never>;
  args: object;
  /** false なら今の見た目 */
  split?: boolean;
  /** 自分の色の地を持たないもの（DB の木）が入るときの下の面 */
  ground?: "pane" | "glass";
  /** リーダーの t・w で一覧を開いている間の下の面 */
  leader?: "hide" | "stay";
}): JSX.Element {
  let root!: HTMLDivElement;
  onMount(() => {
    if (props.split === false) return;
    const app = root.querySelector<HTMLElement>(".app")!;
    const ground = app.querySelector<HTMLElement>(".window-ground")!;
    // ガラスの面は Window の地に描かれるので、下の面の分を足す
    for (const el of ground.querySelectorAll<HTMLElement>(
      '[data-at="sidebar"]',
    )) {
      const copy = el.cloneNode(true) as HTMLElement;
      copy.dataset.at = "lower";
      ground.append(copy);
    }
    let frame = 0;
    const update = () => {
      frame = requestAnimationFrame(update);
      const panes = root.querySelector<HTMLElement>(".panes");
      root.toggleAttribute("data-lower", panes !== null);
      if (!panes) return;
      const top = app.getBoundingClientRect().top;
      app.style.setProperty(
        "--lower-top",
        `${panes.getBoundingClientRect().top - top}px`,
      );
      const own = panes.querySelector("[data-own-ground]");
      root.toggleAttribute("data-opaque", !!own || props.ground !== "glass");
      if (own)
        app.style.setProperty(
          "--lower-bg",
          getComputedStyle(own).backgroundColor,
        );
      // 見出しは、Pane の上の端の帯と同じ部品にする
      const head = panes.querySelector<HTMLElement>(".side-head");
      if (head && root.hasAttribute("data-opaque") && !head.dataset.glass) {
        head.dataset.glass = "bar";
        head.classList.add("pane-head");
        const color = head
          .querySelector<HTMLElement>(".pane-head-machine")
          ?.style.getPropertyValue("--machine-color");
        if (color) head.style.setProperty("--machine-color", color);
      }
    };
    update();
    onCleanup(() => cancelAnimationFrame(frame));
  });
  return (
    <div
      ref={root}
      class={props.split === false ? "" : "mock-split"}
      data-leader={props.leader ?? "hide"}
    >
      <Dynamic component={props.of as Component<object>} {...props.args} />
    </div>
  );
}

const meta = {
  title: "main-window/sidebar/SidebarSplit",
  component: Split,
  globals: { lang: "ja" },
} satisfies Meta<typeof Split>;
export default meta;
type Story = StoryObj<typeof meta>;

const editor = { of: editorSide.component, args: { focused: false } };
const twoEditors = { of: sideHead.component, args: SameFolder.args! };
const db = { of: sideHead.component, args: Database.args! };
const pick = (args: object) => ({
  of: switcher.component,
  args: { sidebarOpen: true, fileTree: true, ...args },
});
const story = (args: object) => ({ args }) as unknown as Story;

/** 今 */
export const Now = story({ ...editor, split: false });
export const NowDatabase = story({ ...db, split: false });
export const NowLeader = story({ ...pick({ start: "ws" }), split: false });
/** ふだん（エディタ） */
export const Editor = story(editor);
/** 見出しがあるとき */
export const Heading = story(twoEditors);
/** 下に出すものが無いタブ */
export const TerminalOnly = story(pick({ fileTree: false }));
/** DB の木：Pane と同じ地・ガラスの面 */
export const DatabasePane = story(db);
export const DatabaseGlass = story({ ...db, ground: "glass" });
/** リーダーの w：下の面を隠す・残す */
export const LeaderHide = story(pick({ start: "ws" }));
export const LeaderStay = story({ ...pick({ start: "ws" }), leader: "stay" });
