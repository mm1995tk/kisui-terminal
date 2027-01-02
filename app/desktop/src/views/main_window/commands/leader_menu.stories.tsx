// リーダーの案内（leader_menu.tsx）。リーダーを押すと右下に出る、次に押せるキーの一覧。中身は、アプリと同じコマンドの表から出す。
import { createSignal, onCleanup, onMount, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { Path } from "../../../features/commands/commands.ts";
import type { Mascot, MascotOs } from "../../../features/mascot/mascot.ts";
import { createMascotStore } from "../../../features/mascot/mascot-store.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import { LeaderMenu, setLeaderPath } from "./leader_menu.tsx";

/** native 側への頼みが無い所（キャラクターは出ない） */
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
  title: "main_window/commands/LeaderMenu",
  component: Sample,
  args: { path: [], appWindow: true },
} satisfies Meta<typeof Sample>;
export default meta;
type Story = StoryObj<typeof meta>;

/** リーダーを押した直後 */
export const Root: Story = {};

/** 今の Pane の App に、専用の Dialog が無いとき（a を出さない） */
export const WithoutAppWindow: Story = { args: { appWindow: false } };

/**
 * 見本のキャラクターの絵 1 枚（右向き）。step は足の開き、word は絵の中の字。lean は体の傾き（度。負は後ろ、正は前）で、
 * 書くと、案内板へ手を伸ばす
 */
const drawing = (step: number, word = "", lean?: number): string =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" width="144" height="144" viewBox="0 0 72 72">
      <g stroke="#8fa0cf" stroke-width="5" stroke-linecap="round">
        <path d="M30 52L${30 - step} 68M40 52L${40 + step} 68"/>
        ${lean === undefined ? "" : `<path d="M44 40L69 40"/>`}
      </g>
      <g transform="rotate(${lean ?? 0} 35 56)">
        <rect x="18" y="16" width="34" height="40" rx="15" fill="#f2b84b"/>
        <circle cx="44" cy="30" r="3" fill="#3b4a6b"/>
      </g>
      <text x="2" y="13" font-size="13" fill="#3b4a6b" stroke="#fff" stroke-width="3" paint-order="stroke">${word}</text>
    </svg>`,
  )}`;

const still = { frameMs: 200, loop: false, speed: 90 };
const walk = { frameMs: 200, loop: true, speed: 90 };

/** 場面を全部書いたキャラクター。引っ張る絵は後ろへ、押す絵は前へ傾いている */
const everyScene: Mascot = {
  peek: { ...still, frames: [drawing(3, "!")] },
  carry: { ...walk, frames: [drawing(8, "", -12), drawing(1, "", -12)] },
  sigh: { ...still, frames: [drawing(3, "ふぅ")] },
  rest: [],
  restAfterMs: 3000,
  bye: [
    { ...still, frameMs: 400, frames: [drawing(3, "bye"), drawing(6, "bye")] },
  ],
  push: { ...walk, frames: [drawing(8, "", 12), drawing(1, "", 12)] },
};

function Carried(props: { mascot: Mascot }): JSX.Element {
  const store = createMascotStore({
    load: () => Promise.resolve(props.mascot),
    reload: () => Promise.resolve(props.mascot),
    commit: () => Promise.resolve(),
    list: none,
    select: none,
    frameUrl: (id) => id,
  } satisfies MascotOs);
  const [ready, setReady] = createSignal(false);
  onMount(async () => {
    await store.init();
    setReady(true);
    setLeaderPath([]);
  });
  onCleanup(() => setLeaderPath(null));
  return (
    <div style={{ height: "100vh" }}>
      <Button disabled={!ready()} onClick={() => setLeaderPath([])}>
        Open
      </Button>
      <Button onClick={() => setLeaderPath(null, true)}>Close with Esc</Button>
      <Button onClick={() => setLeaderPath(null)}>Close another way</Button>
      <LeaderMenu mascot={store} appWindow={() => true} />
    </div>
  );
}

/** キャラクターが、右の端から顔を出し、案内を引っ張り出して、左隣に立つ。Esc で閉じると、押して帰る（docs/mascot.md） */
export const WithMascot: Story = {
  render: () => <Carried mascot={everyScene} />,
};

/** `[peek]` と `[push]` を書いていないキャラクター。顔を出すときは一息つく絵、押すときは運ぶ絵を使う */
export const WithoutPeekAndPush: Story = {
  render: () => <Carried mascot={{ ...everyScene, peek: null, push: null }} />,
};
