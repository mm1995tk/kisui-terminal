// Tab に置く App の持ち物（内蔵ブラウザのページ・DB のタブなど）を、kisui の持ち物とつなぐ口。
// App を作るのは登録表（registry/tabApps.ts）で、compose.ts はここに書いたことだけを使う。

import type {
  DbProposeReport,
  DbProposeRequest,
} from "../../infrastructure/rpc/protocol.ts";
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import type { CommandUi } from "../commands/run.ts";
import type { WindowCommandTable } from "../commands/windowRun.ts";
import type { FeatureUi } from "../compose.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import type { ReportProblem } from "../problem.ts";
import type { Sessions } from "../sessions/controller.ts";
import type { OpenUrlExternally, UrlClick } from "../urlOpen.ts";
import type { Workspaces } from "../workspaces/controller.ts";
import type { PageRef } from "../workspaces/model.ts";
import type { ShownPages } from "../workspaces/shownPages.ts";
import type { TabPanes } from "../workspaces/tabPanes.ts";
import type { Tabs } from "../workspaces/tabs/controller.ts";
import type { AppCommandRunners } from "./commands.ts";
import type { AppStates } from "./states.ts";
import type { FieldApp } from "./fieldPort.ts";
import type { AppPort } from "./port.ts";
import type { DownloadNotices } from "./downloads.ts";
import type { PageOpener, PageTab, PageTabs } from "./pageTabs.ts";
import type { TabPicker } from "./tabPicker.ts";

/** App に渡す、kisui の持ち物。 */
export interface AppHost {
  store: KeyValueStore | undefined;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled。#202） */
  browser: boolean;
  /** macOS か */
  mac: boolean;
  sessions: Sessions;
  workspaces: Workspaces;
  shownPages: ShownPages;
  /** タブの操作。App のあとで作るので、作っている間は呼べない */
  tabs(): Tabs;
  /** 今出している Tab の Pane。App のあとで作るので、作っている間は呼べない */
  tabPanes(): TabPanes;
  /** プロキシの単位 scope に、リモートのマシンのポート port が手元の 127.0.0.1 の local に中継されていることを伝える */
  relayToProxy(scope: string, port: number, local: number): Promise<void>;
  /** App の知らせ（名前と、閉じると失うもの）。key は refKey */
  tell: AppStates["tell"];
  /** App の中に置く欄の App とやりとりする口を作る（fieldPort.ts） */
  fieldPort(field: FieldApp): AppPort;
  /** URL を手元の外部ブラウザで開く */
  openUrlExternally: OpenUrlExternally;
  setFocusError: ReportProblem;
  /** 今使っているペインにキーを向ける */
  focusTerminal(): void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる */
  forgetPageReturn(): void;
  ui: FeatureUi;
  commandUi: CommandUi;
}

/** ページを開く App に、kisui が頼むこと。 */
export interface PagesPort extends PageOpener {
  /** まだ出していないタブ id のページを作っておく。作れなければ false */
  preparePage(id: string): Promise<boolean>;
  /** タブ id のページができるのを待つ。できなければ false */
  whenPage(id: string): Promise<boolean>;
  /** マシン target のターミナルが出した URL を、設定に合う所で開く。開けなければ、画面に理由を出す */
  openUrlFor(target: string, url: string, ws?: WorkspaceId): void;
  /** openUrlFor と同じ。開けなければ、画面に出さずに理由で断る */
  openUrlChecked(target: string, url: string, ws?: WorkspaceId): Promise<void>;
  /** ターミナルの URL を押した */
  openUrl(click: UrlClick): void;
  /** 手元の外部ブラウザで開く */
  openOutside: OpenUrlExternally;
  /** タブのページの localhost が指すマシン */
  machineOf(tab: PageTab): string;
}

/** ペインの中のコマンド（`kisui db propose`）が書いた SQL を、DB のタブに入れる口。 */
export interface ProposalPort {
  propose(target: string, rq: DbProposeRequest): Promise<DbProposeReport>;
  cancelPropose(target: string, id: string): void;
}

/** 作った App。kisui が使うのはここまでで、登録表が足したもの（画面が使う持ち物）には触らない。 */
export interface TabAppFeatures {
  pages: PagesPort;
  db: TabPicker & ProposalPort;
  downloads: DownloadNotices;
  commands: AppCommandRunners;
  /** ページにキーがあるときに押されたキーを聞く（ページを使わなければ undefined） */
  onPageKey:
    | ((h: (e: KeyLike & { tab: string }) => void) => Promise<() => void>)
    | undefined;
  /** ページのタブ ref を持つ Detached Window のラベル。Main Window にあれば undefined */
  holderOf(ref: PageRef): string | undefined;
  /** ペインの中のコマンド（`kisui browser`・`kisui db`）の受け持ちの表 */
  windowCommands(): readonly WindowCommandTable[];
}

/** Tab に置く App の作り方。ワークスペースは、ページのタブの一覧を元に作るので、2 回に分けて作る。 */
export interface TabAppSetup<A extends TabAppFeatures> {
  /** 1. ページのタブの一覧（ワークスペースより先） */
  pageTabs: PageTabs;
  /** 2. 残り。Solid の所有者の中で 1 回だけ呼ぶ */
  connect(host: AppHost): A;
}
