// サイドバーの部品が、外（views/main_window/page.tsx）へ頼むこと。Sidebar が受け取り、帯・タブの行に渡す。
import type { AppSide } from "./app_side.ts";
import type { Switcher } from "./switcher/create_switcher.ts";
import type { CloseAsk } from "../../../features/workspaces/close_ask.ts";

/** サイドバーの部品が外へ頼む処理と、外から受け取る値。どれも省ける（省いた操作は出さない）。 */
export interface Handlers {
  /** ヘッダーの名前を押した（Workspace switcher を開く） */
  onSwitch?: () => void;
  /** タブの行を押した（gws は GUI のワークスペースの id、key は TabItem.key） */
  onTab?: (gws: string, key: string) => void;
  /** タブの行の ✕（ターミナルのタブもブラウザのタブも） */
  onTabClose?: (gws: string, key: string) => void;
  /** タブの行の鉛筆（名前を変える。呼ぶ側が tabRenaming を渡す） */
  onTabRename?: (gws: string, key: string) => void;
  /** 名前をその場で変えているタブの行（key は TabItem.key。current・auto・error は renaming と同じ）。無ければ undefined か null */
  tabRenaming?: {
    gws: string;
    key: string;
    current: string;
    auto: string;
    error?: string;
  } | null;
  /** タブの行の入力欄で Enter を押した（空なら、つけた名前を外す） */
  onTabRenameSubmit?: (name: string) => void;
  /** タブの行の入力欄で Esc を押した（byKey が true）・フォーカスが外れた */
  onTabRenameCancel?: (byKey?: boolean) => void;
  /** タブの行のつかむ所からドラッグして落とした（同じワークスペースの中だけ。before は、そのすぐ前のタブのキー。一番後ろなら null） */
  onTabMove?: (gws: string, key: string, before: string | null) => void;
  /** ヘッダーの「+」を押した（空のタブを作って出す）。省くと「+」を出さない */
  onAddTab?: (gws: string) => void;
  /** 帯の [×]（GUI のワークスペースを閉じる）。省くと出さない */
  onClose?: (gws: string) => void;
  /** 閉じてよいかを、サイドバーの行の中で聞いているもの（ワークスペースなら帯、key があればタブの行）。無ければ undefined か null */
  asking?: CloseAsk | null;
  /** 閉じてよいかの問いに答えた */
  onAskAnswer?: (yes: boolean) => void;
  /** 問いからフォーカスが外れた（聞くのをやめる） */
  onAskLeave?: () => void;
  /** 帯のメニューの「名前を変える」・帯の鉛筆のボタン（呼ぶ側が renaming を渡す） */
  onRenameWorkspace?: (gws: string) => void;
  /** 名前をその場で変えている帯（current は入力欄の初めの値、auto は空にしたときの名前、error は断られた理由）。無ければ undefined */
  renaming?: {
    /** GUI のワークスペースの id */
    gws: string;
    current: string;
    auto: string;
    error?: string;
  } | null;
  /** その場の入力欄で Enter を押した（空なら、つけた名前を外す） */
  onRenameSubmit?: (name: string) => void;
  /** その場の入力欄で Esc を押した（byKey が true）・フォーカスが外れた */
  onRenameCancel?: (byKey?: boolean) => void;
  /** 帯を右クリックした（Sidebar が内側に渡す。呼ぶ側は onRenameWorkspace を使う） */
  onBandMenu?: (gws: string, x: number, y: number) => void;
  /** タブの段とその下の境目をつかんだ（ドラッグは views/main_window/pane_resize.ts が受け持つ） */
  onTabsResize?: (e: PointerEvent) => void;
  /** タブの段とその下の境目をダブルクリックした（高さを設定の値に戻す） */
  onTabsResizeReset?: () => void;
  /** Pane の App が、サイドバーに出すものの置き場 */
  appSide?: Pick<AppSide, "shown" | "setPlace" | "heading">;
  /** Workspace switcher（リーダーの w・t）を開いている間の持ち物。開いていなければ undefined */
  switcher?: Switcher;
}

/** 子に渡す処理だけを取り出す（getter にして、props の追跡を保つ）。 */
export function handlers(
  props: Handlers,
  onBandMenu: Handlers["onBandMenu"] = props.onBandMenu,
): Handlers {
  return {
    onBandMenu,
    get switcher() {
      return props.switcher;
    },
    get onAddTab() {
      return props.onAddTab;
    },
    get onTabRename() {
      return props.onTabRename;
    },
    get tabRenaming() {
      return props.tabRenaming;
    },
    get onTabRenameSubmit() {
      return props.onTabRenameSubmit;
    },
    get onTabRenameCancel() {
      return props.onTabRenameCancel;
    },
    get onSwitch() {
      return props.onSwitch;
    },
    get onTabMove() {
      return props.onTabMove;
    },
    get onTab() {
      return props.onTab;
    },
    get onTabClose() {
      return props.onTabClose;
    },
    get appSide() {
      return props.appSide;
    },
    get onClose() {
      return props.onClose;
    },
    get asking() {
      return props.asking;
    },
    get onAskAnswer() {
      return props.onAskAnswer;
    },
    get onAskLeave() {
      return props.onAskLeave;
    },
    get onTabsResize() {
      return props.onTabsResize;
    },
    get onTabsResizeReset() {
      return props.onTabsResizeReset;
    },
    get renaming() {
      return props.renaming;
    },
    get onRenameSubmit() {
      return props.onRenameSubmit;
    },
    get onRenameCancel() {
      return props.onRenameCancel;
    },
    get onRenameWorkspace() {
      return props.onRenameWorkspace;
    },
  };
}

/** この帯（focused は、フォーカスしている Workspace band か）に、App が出すものを出すか。 */
export function appSideShown(h: Handlers, focused: boolean): boolean {
  return focused && h.appSide?.shown() === true;
}
