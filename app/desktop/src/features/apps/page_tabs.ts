// Web のページのタブを受け持つ App（内蔵ブラウザ）と、kisui（ワークスペース・タブ・プロキシ）の間の口。
// タブの中身（URL・題・履歴・表示の大きさ）は App が持ち、kisui はここに書いたことだけを読み、頼む。

import type { WorkspaceId } from "#desktop/infrastructure/rpc/protocol.ts";

/** タブのページを、通信を記録するプロキシ（#409）に通すための、プロキシの単位と待ち受け口。 */
export interface PageProxy {
  scope: string;
  /** 手元のマシンの 127.0.0.1 のポート */
  port: number;
  /** プロキシの認証局の証明書（PEM） */
  ca?: string;
  /** localhost などのページを開くときの別名 */
  loopback?: string;
  /** その別名が指すマシン */
  machine: string;
}

/** ページのタブを開いたところ（リモートの localhost を、どのマシンで開くか）。 */
export interface PageOrigin {
  /** マシン（ssh の行き先か `@local`） */
  target: string;
  /** 開いたターミナルのタブ（マシンの kisui serve のワークスペース）。無ければ空 */
  workspace: WorkspaceId;
}

/** ページのタブ 1 つについて、kisui が知ること。 */
export interface PageTab extends PageOrigin {
  id: string;
  /** 今出しているページの URL。まだ何も開いていなければ空 */
  url: string;
  /** ページの題（まだ分からなければ空） */
  title: string;
  /** ディスクに残さないタブ */
  incognito?: boolean;
  /** サイトのアイコン（data: URL） */
  favicon?: string;
  proxy?: PageProxy;
  /** ページのある Detached Window のラベル。Main Window にあれば無し */
  detached?: string;
  /** ページが、人の答えを待っている問い。kisui は、あるかだけを見る */
  ask?: unknown;
}

/** ページのタブの一覧と、kisui が頼むこと。 */
export interface PageTabs {
  /** 開いた順 */
  list(): readonly PageTab[];
  /** 前の起動で開いていたタブを読み終えたか（読む前の空のまま、ワークスペースの記録からタブを外さないため） */
  ready(): boolean;
  /** 人が名前を付けていないときに、タブの名前として出すもの */
  nameOf(tab: Pick<PageTab, "title" | "url">): string;
  /** タブを足して、その id を返す。url と title を省くと、まだ何も開いていないタブ。ワークスペースに入れて出すのは、呼んだほう */
  add(at: PageOrigin & { url?: string; title?: string }): string;
  /** タブを、ページごと閉じる。ワークスペースの記録から外すのは、呼んだほう */
  close(id: string): void;
  /** ページを通すプロキシを替える（undefined なら、通さない）。ページは読み直される */
  setProxy(id: string, proxy: PageProxy | undefined): void;
}

/** ワークスペースに、ページのタブを足して出す口。 */
export interface PageOpener {
  /** 何も開いていないタブを足して出す。gid を省くと、開いたターミナルのタブのワークスペース。タブの id を返す */
  openNewTab(
    target: string,
    ws: WorkspaceId,
    incognito: boolean,
    gid?: string,
  ): string;
  /** ページ url のタブを足して出す。開けなければ、理由で断る。タブの id を返す */
  openUrlTab(
    target: string,
    ws: WorkspaceId,
    url: string,
    incognito: boolean,
    gid: string,
  ): Promise<string>;
}
