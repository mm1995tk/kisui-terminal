// ターミナルのタブの Pane の並び。ターミナルと、ターミナルでないペイン（動画・画像・PDF）を、Pane の土台（base/panes/）に
// 渡す形（PaneContent）にする。並べ方・枠・Pane border は土台が受け持つ。
import type { JSX } from "solid-js";
import type { UrlClick } from "coneko-term";

import type { PaneContent, PaneView } from "#base/panes/app.ts";
import { PaneGrid } from "#base/panes/PaneGrid.tsx";
import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import type { TermLink } from "../../../features/terminal/link.ts";
import { T } from "../../../i18n/index.ts";
import type {
  ExtraPane,
  PaneLayout,
} from "../../../infrastructure/rpc/protocol.ts";
import { TerminalView } from "./TerminalView.tsx";

/** ターミナルでないペイン 1 つを描く部品に渡すもの。view の中身は変わるので、関数で読む。 */
export interface ExtraPaneView {
  pane: ExtraPane;
  view: PaneView;
  onClose: () => void;
  /** ペインから、ターミナルへ戻る（画像のペインの Esc） */
  onLeave: () => void;
}

/** 物ごとに 1 つだけ PaneContent を作る（土台は、同じ Pane に同じオブジェクトが渡ることを当てにする）。 */
function contentsOf<P extends object>(make: (p: P) => PaneContent) {
  const made = new WeakMap<P, PaneContent>();
  return (p: P): PaneContent => {
    const was = made.get(p);
    if (was) return was;
    const now = make(p);
    made.set(p, now);
    return now;
  };
}

/** ターミナルのペインの並び（F1・F4）。ターミナルのあとに、ターミナルでないペインを、同じ分割の木に並べる。 */
export function TerminalGrid(props: {
  /** 並べるターミナル（TermGroup の list） */
  links: readonly TermLink[];
  /** ペインの配置（分割の木）。無ければペインの数から自動で決める */
  layout?: PaneLayout;
  /** ペインの名前（kisui pane title。ペインの id -> 名前）。ペインの上の細い帯に出す */
  titles?: Readonly<Record<string, string>>;
  /** ペインどうしの Pane border を key の割合 ratio に動かす（ドラッグ。#18）。割合の範囲は呼ぶ側が収める */
  onBorder?: (key: string, ratio: number) => void;
  /** リサイズモードで選んでいる Pane border（key）。光らせる */
  litBorder?: string;
  /** 今使っているターミナル */
  active: TermLink | undefined;
  /** ターミナルでないペイン（動画。#555） */
  extras?: readonly ExtraPane[];
  /** キーを向けているターミナルでないペイン。ターミナルを使っているときは undefined */
  activeExtra?: ExtraPane;
  /**
   * ターミナルでないペインを描く。ペインの部品（動画・画像・PDF）は画面ごとに違うので、置く画面が渡す（Main Window は
   * ui/main-window/content/media/ の部品）
   */
  renderExtra: (p: ExtraPaneView) => JSX.Element;
  onActivateExtra: (id: string) => void;
  onCloseExtra: (id: string) => void;
  /** 画像のペインで Esc を押した（ターミナルへ戻る） */
  onLeaveExtra: () => void;
  /** キーを向けているペインだけを出しているか（隠したペインのターミナルは動かし続ける） */
  zoomed?: boolean;
  /** 画面の URL がクリックされた（#47） */
  onUrl?: (click: UrlClick) => void;
  /** ターミナルのペイン（links の i 番目）を押した・キーを向けた */
  onActivate: (i: number) => void;
  /** 今使っているペインにキーを向ける関数を受け取る */
  focusRef?: (focusActive: () => void) => void;
}): JSX.Element {
  const terminal = contentsOf((link: TermLink) => ({
    id: link.id,
    drawsLater: true,
    render: (view) => (
      <TerminalView
        link={link}
        active={view.active()}
        hidden={view.hidden()}
        leaving={view.leaving()}
        place={view.place()}
        name={props.titles?.[link.id]}
        onFocus={view.onFocus}
        onUrl={props.onUrl}
        focusRef={view.focusRef}
        onDrawn={view.onDrawn}
      />
    ),
  }));
  const extra = contentsOf((pane: ExtraPane) => ({
    id: pane.id,
    render: (view) =>
      props.renderExtra({
        pane,
        view,
        onClose: () => props.onCloseExtra(pane.id),
        onLeave: () => props.onLeaveExtra(),
      }),
  }));
  const extras = () => props.extras ?? [];
  return (
    <PaneGrid
      label={T("terminal.label")}
      panes={[...props.links.map(terminal), ...extras().map(extra)]}
      layout={props.layout}
      active={props.activeExtra?.id ?? props.active?.id}
      zoomed={props.zoomed}
      othersText={(n) =>
        T("terminal.others", {
          n,
          key: IS_MAC ? "Cmd+Shift+Enter" : "Ctrl+Shift+M",
        })
      }
      onActivate={(id) => {
        const i = props.links.findIndex((l) => l.id === id);
        if (i >= 0) props.onActivate(i);
        else props.onActivateExtra(id);
      }}
      onBorder={props.onBorder}
      litBorder={props.litBorder}
      focusRef={props.focusRef}
    />
  );
}
