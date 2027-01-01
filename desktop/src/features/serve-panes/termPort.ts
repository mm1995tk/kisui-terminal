// マシンの接続（Session）の上の、ターミナルへの頼みの口（layouts.ts が包む）。古い kisui serve との違いと、手元の設定のシェルを付けるのを、
// ここで済ませる。
import type { Requests } from "../../infrastructure/rpc/protocol.ts";
import type { Session, SessionState } from "../sessions/session.ts";
import { shellParam, TERM_DIR_CAPABILITY } from "../sessions/termDefaults.ts";
import {
  defaultsFor,
  dirRefusal,
  shellChecked,
  type ReadTermDefaults,
} from "../sessions/termStart.ts";
import type { LayoutPort } from "./layouts.ts";
import type { TermMethod } from "./program.ts";

/** 接続 s の上に、ターミナルへの頼みの口を作る。readDefaults が無ければ、手元の設定を付けない。 */
export function createTermPort(
  s: Session,
  readDefaults?: ReadTermDefaults,
): LayoutPort<SessionState> {
  /** term.create・term.restart。手元の設定のシェルを付ける（termDefaults.ts）。 */
  async function start<M extends "term.create" | "term.restart">(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]> {
    // フォルダを決めてペインを足す指定（term.create の dir。#610）は、受けられる kisui serve にだけ送る
    // （古い serve は dir を無視して、分けるペインの cwd で始めるので、送らずに断る）
    const dir =
      method === "term.create"
        ? (params as Requests["term.create"]["params"]).dir
        : undefined;
    const { client } = s.need(
      dir === undefined ? undefined : TERM_DIR_CAPABILITY,
    );
    const defaults = defaultsFor(s, readDefaults);
    try {
      return await (defaults
        ? shellChecked(
            client.request(method, {
              ...shellParam(await defaults),
              ...params,
            }),
          )
        : client.request(method, params));
    } catch (e) {
      throw (dir === undefined ? undefined : dirRefusal(e, dir, "pane")) ?? e;
    }
  }

  return {
    get state() {
      return s.state;
    },
    /** つながっていなければ何もしない（つなぎ直したら term.attach で取り直す） */
    ackTerm: (termId, seq) => s.notify("term.ack", { termId, seq }),
    async request<M extends TermMethod | "media.read">(
      method: M,
      params: Requests[M]["params"],
    ): Promise<Requests[M]["result"]> {
      // フォーカスしているペインの知らせは、受けられる kisui serve にだけ送る（古い serve は method を知らずに断る）
      if (method === "pane.focus" && s.connection && !s.has("pane.focus"))
        return {} as Requests[M]["result"];
      if (method === "term.create" || method === "term.restart")
        return start(method, params as never) as Promise<Requests[M]["result"]>;
      return s.request(method, params);
    },
  };
}
