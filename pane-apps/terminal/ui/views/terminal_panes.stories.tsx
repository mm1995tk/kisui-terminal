// ターミナルのペインを、アプリと同じ並び（PaneGrid）・枠（program_pane.tsx）・部品で出す。kisui serve の返事だけが見本。
import { init } from "coneko-term";
import { createResource, Show, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";
import { fn } from "storybook/test";

import { MACHINE_COLORS } from "#desktop/features/sessions/colors.ts";
import type { PaneProgram } from "#desktop/features/serve_panes/program.ts";
import type { Requests } from "#desktop/infrastructure/rpc/protocol.ts";
import { PaneGrid } from "#desktop/panes/pane_grid.tsx";
import type { ProgramOutside } from "#desktop/views/modules/apps/program_view.ts";
import {
  othersText,
  servePanes,
} from "#desktop/views/modules/apps/serve_panes.tsx";
import { encodeBase64 } from "../features/base64.ts";
import { newTermLink } from "../features/link.ts";
import { TerminalView } from "./terminal_view.tsx";

const PROMPT = "\x1b[34m~/work\x1b[0m \x1b[32m❯\x1b[0m ";
const SCREEN = `${PROMPT}git status -s\r\n \x1b[31mM\x1b[0m src/driver.rs\r\n\x1b[31m??\x1b[0m notes.md\r\n${PROMPT}`;

/** 画面の書き出しに screen を返す、動いているターミナル */
const running = (id: string, screen: string): PaneProgram =>
  newTermLink(
    {
      request: async <M extends keyof Requests>(method: M) =>
        (method === "term.attach"
          ? {
              seq: 0,
              snapshot: encodeBase64(new TextEncoder().encode(screen)),
              cols: 80,
              rows: 24,
            }
          : {}) as Requests[M]["result"],
      ackTerm() {},
    },
    id,
    fn(),
  );

const no = () => Promise.reject(new Error("not available in Storybook"));
const denied = () => ({ allowed: Promise.resolve(false), cancel() {} });

const OUTSIDE: ProgramOutside = {
  clipboard: {
    write: fn(async () => {}),
    available: async () => [],
    readFirst: async () => undefined,
  },
  askClipboardRead: denied,
  transfer: {
    dest: no,
    writeBegin: no,
    writeOpen: no,
    writeChunk: no,
    writeEnd: no,
    writeClose: no,
    readList: no,
    readApprove: no,
    readOpen: no,
    readNext: no,
    readClose: no,
  },
  askTransfer: denied,
  notify: no,
  copied: fn(),
  failed: fn(),
  cellWidth() {},
};

function Demo(props: {
  /** マシンが 2 台以上あるか（帯にマシンを出す） */
  machines: boolean;
  /** 左のペインの名前（kisui pane title） */
  name: string | undefined;
  /** 左のペインの通信を記録しているか */
  proxied: boolean;
}): JSX.Element {
  const [ready] = createResource(async () => {
    await init();
    return true;
  });
  const contents = servePanes({
    program: TerminalView,
    outside: OUTSIDE,
    machine: () =>
      props.machines
        ? { label: "devbox", color: MACHINE_COLORS[1]! }
        : undefined,
    titleOf: (id) => (id === "t1" ? props.name : undefined),
    proxied: (id) => id === "t1" && props.proxied,
    coverOf: () => undefined,
    renderExtra: () => null,
    onCloseExtra: fn(),
    onLeaveExtra: fn(),
  });
  const programs = [running("t1", SCREEN), running("t2", PROMPT)];
  return (
    <div style={{ height: "320px", display: "grid" }}>
      <Show when={ready()}>
        <PaneGrid
          label="terminals"
          tab={{
            panes: contents(programs, []),
            layout: undefined,
            active: "t1",
            zoomed: false,
          }}
          othersText={othersText}
          onBorder={fn()}
          onActivate={fn()}
        />
      </Show>
    </div>
  );
}

const meta = {
  title: "main_window/content/TerminalPanes",
  component: Demo,
  args: { machines: true, name: "build", proxied: false },
} satisfies Meta<typeof Demo>;

export default meta;
type Story = StoryObj<typeof meta>;

/** マシンが 2 台以上あるとき。左には、付けた名前も出る */
export const WithMachine: Story = {};

/** 左だけ、名前があって、通信を記録している。右は、出すものが無いので帯ごと無い */
export const NamedAndRecording: Story = {
  args: { machines: false, proxied: true },
};

/** 出すものが無い。どちらも帯が無い */
export const Bare: Story = { args: { machines: false, name: undefined } };
