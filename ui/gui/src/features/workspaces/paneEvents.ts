// ペインの中のコマンド（kisui pane …・kisui open・kisui update など）で GUI に頼んだことを、受け持つ所へ振り分ける。
import type {
  DbProposeReport,
  DbProposeRequest,
  Notifications,
  PaneOpenReport,
  PaneOpenRequest,
  PaneOrigin,
  PaneRunReply,
  PaneRunRequest,
  WindowRunReport,
  WindowRunRequest,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { createMicLink, type MicLink, type MicStart } from "../mic/micLink.ts";
import type { Session } from "../sessions/session.ts";
import type { UpdateOutcome } from "../updates/store.ts";
import {
  parseBrowserOpen,
  parseDbPropose,
  parseId,
  parseMicStart,
  parsePaneOpen,
  parsePaneRelay,
  parsePaneShow,
  parseWindowRun,
} from "./paneRequests.ts";

/** 頼みごとの行き先。 */
export interface PaneEventTargets {
  /** 欄を出した。隠していれば戻し、その欄にキーを向ける */
  paneShow(target: string, id: WorkspaceId, termId: string): void;
  /** 動画などの欄を出した */
  paneShowExtra(target: string, id: WorkspaceId, extraId: string): void;
  /** URL を開く（`kisui open`） */
  openUrlFor(target: string, url: string, ws?: WorkspaceId): void;
  /** 新しい版を調べ直す（`kisui update`） */
  checkNow(): Promise<UpdateOutcome>;
  /** マシン target に、ワークスペースのターミナルのタブを開く（`kisui pane open`。投げずに、開けなければ理由を返す） */
  openTab(target: string, rq: PaneOpenRequest): Promise<PaneOpenReport>;
  /**
   * マシン from のペインが頼んだ、別のマシン machine のペインへの頼みを中継する（`kisui pane … --machine`。投げずに、できなければ理由を返す）。
   * from は頼みの通知を送ってきた serve のマシン（中継してよいかを、これで決める）
   */
  relay(
    from: string,
    machine: string,
    rq: PaneRunRequest,
    /** 待ちの id（取り下げで使う）・頼んだペインの id（from の serve でのもの）・open-tab で作るタブに持たせる系譜 */
    by: { id?: string; pane?: string; ancestry?: PaneOrigin[] },
  ): Promise<PaneRunReply>;
  /** マシン from の serve が、頼み id を取り下げた（人に聞いている途中なら、聞くのをやめる） */
  relayCancel(from: string, id: string): void;
  /** マシン target の接続の DB のタブの入力欄に、SQL を書く（`kisui db propose`。投げずに、書けなければ理由を返す） */
  dbPropose(target: string, rq: DbProposeRequest): Promise<DbProposeReport>;
  /** マシン target の `kisui db propose` の取り下げ（人に聞いている途中なら、聞くのをやめる） */
  dbProposeCancel(target: string, id: string): void;
  /** Machine from の Pane が Window に頼んだコマンドを行う（`kisui tab` など。投げずに、行えなければ理由を返す） */
  windowRun(from: string, rq: WindowRunRequest): Promise<WindowRunReport>;
  /** Machine from の serve が、window.run の頼み id を取り下げた */
  windowRunCancel(from: string, id: string): void;
  /** マシン target の `kisui arecord` が、マイクで録りたい（#717）。聞いて、許せば録って link で送る */
  micStart(target: string, rq: MicStart, link: MicLink): void;
  /** マシン target の `kisui arecord` の録音 id が止まった。マイクを閉じる */
  micStop(target: string, id: string): void;
}

/** 知らせ 1 種類の受け方。read で中身を読み、読めたら take に渡す（形が違えば捨てる）。 */
interface Route<M extends keyof Notifications, V> {
  method: M;
  read(params: unknown): V | undefined;
  take(v: V): void;
}

/**
 * マシン target の接続 s に届く、ペインの中のコマンドの頼みを、to の受け持ちへ渡し、答えを返す。返す関数でやめる。
 * 頼みを足すときは、ここの表に 1 つ足す（中身の読み方・渡す先・答えの知らせ）。答えるときに切れていれば、答えは送らない
 * （serve は時間切れで断る）。
 */
export function routePaneEvents(
  to: PaneEventTargets,
  target: string,
  s: Pick<Session, "on" | "notify" | "connection">,
): () => void {
  const offs: (() => void)[] = [];
  const route = <M extends keyof Notifications, V>(r: Route<M, V>) => {
    offs.push(
      s.on(r.method, (params) => {
        const v = r.read(params);
        if (v !== undefined) r.take(v);
      }),
    );
  };

  route({
    method: "pane.show",
    read: parsePaneShow,
    take: (v) =>
      "termId" in v
        ? to.paneShow(target, v.workspaceId, v.termId)
        : to.paneShowExtra(target, v.workspaceId, v.extraId),
  });
  route({
    method: "browser.open",
    read: parseBrowserOpen,
    take: (v) => to.openUrlFor(target, v.url, v.workspaceId),
  });
  route({
    method: "update.check",
    read: parseId,
    take: (id) =>
      void to.checkNow().then((r) => s.notify("update.result", { ...r, id })),
  });
  route({
    method: "pane.open",
    read: parsePaneOpen,
    take: (rq) =>
      void to
        .openTab(target, rq)
        .then((r) => s.notify("pane.opened", { ...r, id: rq.id })),
  });
  route({
    method: "pane.relay",
    read: parsePaneRelay,
    take: ({ id, machine, request, pane, ancestry }) =>
      void to
        .relay(target, machine, request, { id, pane, ancestry })
        .then((reply) => s.notify("pane.relayed", { id, reply })),
  });
  route({
    method: "pane.relayCancel",
    read: parseId,
    take: (id) => to.relayCancel(target, id),
  });
  route({
    method: "window.run",
    read: parseWindowRun,
    take: (rq) =>
      void to
        .windowRun(target, rq)
        .then((r) => s.notify("window.ran", { ...r, id: rq.id })),
  });
  route({
    method: "window.runCancel",
    read: parseId,
    take: (id) => to.windowRunCancel(target, id),
  });
  route({
    method: "db.propose",
    read: parseDbPropose,
    take: (rq) =>
      void to
        .dbPropose(target, rq)
        .then((r) => s.notify("db.proposed", { ...r, id: rq.id })),
  });
  route({
    method: "db.proposeCancel",
    read: parseId,
    take: (id) => to.dbProposeCancel(target, id),
  });
  route({
    method: "mic.start",
    read: parseMicStart,
    take: (rq) => to.micStart(target, rq, createMicLink(s, rq.id)),
  });
  route({
    method: "mic.stop",
    read: parseId,
    take: (id) => to.micStop(target, id),
  });
  return () => offs.forEach((off) => off());
}
