// `kisui arecord`（#717）の 1 つの録音の、kisui serve への口。
import type {
  GuiNotifications,
  TermId,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";

/** `kisui arecord` の頼み（mic.start）。 */
export interface MicStart {
  id: string;
  /** 録りたいプログラムのいるターミナル */
  pane: TermId;
  /** そのターミナルの Terminal tab（マシンのワークスペース） */
  workspaceId: WorkspaceId;
  /** 録りたいプログラムの名前（ターミナルの中のプログラムが決める。信じてよい名前ではない）。分からなければ "" */
  program: string;
}

/** 1 つの録音の、serve への口。頼みを受けた接続に結び付いていて、つなぎ直したら alive が false になる。 */
export interface MicLink {
  /** 録り始めた（error 無し）か、断った・録れなかった（理由） */
  started(error?: string): void;
  /** 録った音（16kHz・16 bit・モノラルの raw の base64） */
  send(data: string): void;
  /** 録るのをやめた */
  stopped(): void;
  /** 頼みを受けた接続がまだ生きているか */
  alive(): boolean;
  /** 頼みを受けた接続が切れたら h を呼ぶ（もう切れていれば、すぐ呼ぶ）。返す関数で外す */
  onGone(h: () => void): () => void;
}

/** 録音 id の、s の今の接続への口を作る。 */
export function createMicLink(
  s: Pick<Session, "connection">,
  id: string,
): MicLink {
  const conn = s.connection;
  const alive = () => conn !== undefined && s.connection === conn;
  const notify = <M extends "mic.started" | "mic.data" | "mic.stopped">(
    method: M,
    params: GuiNotifications[M],
  ) => {
    if (alive()) conn?.client.notify(method, params);
  };
  return {
    started: (error) =>
      notify("mic.started", error === undefined ? { id } : { id, error }),
    send: (data) => notify("mic.data", { id, data }),
    stopped: () => notify("mic.stopped", { id }),
    alive,
    onGone: (h) => {
      if (!alive() || conn === undefined) {
        h();
        return () => {};
      }
      return conn.client.onClose(() => h());
    },
  };
}
