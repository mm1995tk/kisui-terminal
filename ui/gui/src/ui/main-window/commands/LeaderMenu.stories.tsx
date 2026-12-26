// リーダーの案内（LeaderMenu.tsx）。リーダーを押すと右下に出る、次に押せるキーの一覧。中身は、アプリと同じコマンドの表から出す。
import { createSignal, onCleanup, onMount, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import type { Path } from "../../../features/commands/commands.ts";
import type { Mascot, MascotOs } from "../../../features/mascot/mascot.ts";
import { createMascotStore } from "../../../features/mascot/mascotStore.ts";
import { Button } from "../../components/Button.tsx";
import { LeaderMenu, setLeaderPath } from "./LeaderMenu.tsx";

/** 殻への頼みが無い所（キャラクターは出ない） */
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
  title: "main-window/commands/LeaderMenu",
  component: Sample,
  args: { path: [], appWindow: true },
} satisfies Meta<typeof Sample>;
export default meta;
type Story = StoryObj<typeof meta>;

/** リーダーを押した直後 */
export const Root: Story = {};

/** 今の Pane の App に、専用の Dialog が無いとき（a を出さない） */
export const WithoutAppWindow: Story = { args: { appWindow: false } };

/** 見本のキャラクターの絵 1 枚（右向き）。step は足の開き、word は絵の中の字 */
const drawing = (step: number, word = ""): string =>
  `data:image/svg+xml,${encodeURIComponent(
    `<svg xmlns="http://www.w3.org/2000/svg" width="144" height="144" viewBox="0 0 72 72">
      <g stroke="#3b4a6b" stroke-width="5" stroke-linecap="round">
        <path d="M30 52L${30 - step} 68M40 52L${40 + step} 68"/>
        ${word ? "" : `<path d="M46 40L66 38"/>`}
      </g>
      <rect x="18" y="16" width="34" height="40" rx="15" fill="#f2b84b"/>
      <circle cx="44" cy="30" r="3" fill="#3b4a6b"/>
      <text x="2" y="13" font-size="13" fill="#3b4a6b" stroke="#fff" stroke-width="3" paint-order="stroke">${word}</text>
    </svg>`,
  )}`;

const sample: Mascot = {
  carry: {
    frames: [drawing(8), drawing(1)],
    frameMs: 200,
    loop: true,
    speed: 90,
  },
  sigh: {
    frames: [drawing(3, "ふぅ")],
    frameMs: 200,
    loop: false,
    speed: 90,
  },
  rest: [],
  restAfterMs: 3000,
  bye: [
    {
      frames: [drawing(3, "bye"), drawing(6, "bye")],
      frameMs: 400,
      loop: false,
      speed: 90,
    },
  ],
  push: null,
};

function Carried(): JSX.Element {
  const store = createMascotStore({
    load: () => Promise.resolve(sample),
    reload: () => Promise.resolve(sample),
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

/** キャラクターが、右の画面の外から案内を押して運んでくる（docs/mascot.md）。止まると、左に案内、右端にキャラクターと並ぶ */
export const WithMascot: Story = { render: () => <Carried /> };
