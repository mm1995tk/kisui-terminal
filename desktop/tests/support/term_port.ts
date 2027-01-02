// ペインの並び（TermGroup）を通すテストで使う、偽の kisui serve への口と、偽のペインのプログラム。
import type { TermEvent } from "../../src/features/sessions/session.ts";
import type {
  NewProgram,
  PaneProgram,
  TermPort,
} from "../../src/features/serve-panes/program.ts";
import type { ExtraPane } from "../../src/infrastructure/rpc/protocol.ts";

/** 待っている返事が届くまで待つ。 */
export const settle = async (): Promise<void> => {
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
};

/**
 * 返事をすぐ返す偽の kisui serve。返事は handlers で決める（Error を返すか投げると断る。書いていないものは {}）。
 * term.create は t10, t11, … と作る。pane.focus（キーを向けているペインの知らせ）は calls に入れず、ペインの id を focus に並べる。term.ack は
 * acks に並べる。
 */
export function fakeTermPort(
  handlers: Record<string, (params: any) => unknown> = {},
) {
  const calls: { method: string; params: any }[] = [];
  const focus: string[] = [];
  const acks: { termId: string; seq: number }[] = [];
  let made = 9;
  const port: TermPort = {
    async request(method, params) {
      if (method === "pane.focus")
        focus.push((params as { pane: string }).pane);
      else calls.push({ method, params });
      const r =
        handlers[method]?.(params) ??
        (method === "term.create"
          ? { termId: `t${++made}`, pid: 1, cwd: "/w" }
          : {});
      if (r instanceof Error) throw r;
      return r as never;
    },
    ackTerm: (termId, seq) => void acks.push({ termId, seq }),
  };
  return {
    port,
    calls,
    focus,
    acks,
    handlers,
    /** method に渡した params（送った順） */
    params: (method: string) =>
      calls.filter((c) => c.method === method).map((c) => c.params),
  };
}

/** ペインのプログラムの代わり。受けた知らせと打たれた字を覚える。 */
export interface FakeProgram extends PaneProgram {
  readonly events: TermEvent[];
  readonly typed: string[];
}

/** 大きさ 80×24 のプログラムを作る。cd は、その口の term.cd に頼む。 */
export const fakeProgram: NewProgram = (port, id): FakeProgram => {
  const events: TermEvent[] = [];
  const typed: string[] = [];
  return {
    id,
    size: { cols: 80, rows: 24 },
    events,
    typed,
    handle: (e) => void events.push(e),
    reconnected() {},
    input: (data) => void typed.push(new TextDecoder().decode(data)),
    cd: async (path) => {
      await port.request("term.cd", { termId: id, path });
    },
  };
};

/** エディタ（App）のペイン。over があれば、そのターミナルの場所に出す。 */
export const appPane = (id = "x1", over?: string): ExtraPane => ({
  id,
  kind: "app",
  app: "editor",
  path: "/a",
  mime: "",
  size: 0,
  ...(over === undefined ? {} : { over }),
});

/** 動画のペイン。 */
export const videoPane = (id = "x1"): ExtraPane => ({
  id,
  kind: "video",
  path: `/v/${id}.mp4`,
  mime: "video/mp4",
  size: 5,
});
