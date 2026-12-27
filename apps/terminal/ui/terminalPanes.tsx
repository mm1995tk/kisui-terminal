// ターミナルのタブのペイン（ターミナルと、ターミナルでないペイン（動画・画像・PDF））を、Pane の土台（ui/gui/src/panes/）に渡す形
// （PaneContent）にする。並べ方・枠・Pane border は土台が受け持つ。
import type { JSX } from "solid-js";
import type { UrlClick } from "coneko-term";

import type { PaneContent, PaneView } from "#gui/panes/app.ts";
import { IS_MAC } from "#gui/features/commands/guiKeys.ts";
import type { PaneProgram } from "#gui/features/serve-panes/program.ts";
import { TermLink } from "../features/link.ts";
import type { PaneMachine } from "#gui/features/sessions/paneMachine.ts";
import { T } from "#gui/i18n/index.ts";
import type { ExtraPane } from "#gui/infrastructure/rpc/protocol.ts";
import { CoverableTerminal } from "./CoverableTerminal.tsx";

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

/** 1 つのペインだけを出している間、隠しているペインの数を伝える文（PaneGrid の othersText）。 */
export const othersText = (n: number): string =>
  T("terminal.others", { n, key: IS_MAC ? "Cmd+Shift+Enter" : "Ctrl+Shift+M" });

/** ターミナルと、ターミナルでないペインを PaneContent にする関数を作る。同じペインには、いつも同じものを返す。 */
export function terminalPanes(deps: {
  /** ペイン id の、並べる Tab の中でのキー（分割の木の葉）。省くと id のまま */
  keyOf?: (id: string) => string;
  /** このタブのマシン。ペインの上の帯に出す（見分ける相手がいなければ undefined） */
  machine: () => PaneMachine | undefined;
  /** ペイン id の名前（kisui pane title）。ペインの上の帯に出す */
  titleOf: (id: string) => string | undefined;
  /** ペイン id の通信を記録しているか（プロキシに通している印を、ペインの上の帯に出す） */
  proxied?: (id: string) => boolean;
  /** ターミナル id の場所に出している App（TermGroup.coverOf） */
  coverOf: (id: string) => ExtraPane | undefined;
  /** 画面の URL がクリックされた（#47） */
  onUrl?: (click: UrlClick) => void;
  /**
   * ターミナルでないペインを描く。ペインの部品（動画・画像・PDF）は画面ごとに違うので、置く画面が渡す（Main Window は
   * apps/media/ui/ の部品）
   */
  renderExtra: (p: ExtraPaneView) => JSX.Element;
  onCloseExtra: (id: string) => void;
  /** 画像のペインで Esc を押した（ターミナルへ戻る） */
  onLeaveExtra: () => void;
}): (
  links: readonly PaneProgram[],
  extras: readonly ExtraPane[],
) => PaneContent[] {
  const keyOf = deps.keyOf ?? ((id: string) => id);
  const terminal = contentsOf((program: PaneProgram) => {
    // kisui は中身を見ずに渡してくるので、ここで自分の作ったものに戻す
    if (!(program instanceof TermLink))
      throw new Error(`not a terminal: ${program.id}`);
    const link = program;
    return {
      id: keyOf(link.id),
      drawsLater: true,
      layers: ["http"],
      render: (view) => (
        <CoverableTerminal
          link={link}
          view={view}
          machine={deps.machine()}
          name={deps.titleOf(link.id)}
          proxied={deps.proxied?.(link.id)}
          onUrl={deps.onUrl}
          cover={deps.coverOf(link.id)}
          renderCover={renderExtra}
        />
      ),
    };
  });
  const renderExtra = (pane: ExtraPane, view: PaneView) =>
    deps.renderExtra({
      pane,
      view,
      onClose: () => deps.onCloseExtra(pane.id),
      onLeave: deps.onLeaveExtra,
    });
  const extra = contentsOf((pane: ExtraPane) => ({
    id: keyOf(pane.id),
    drawsLater: pane.kind === "app",
    render: (view) => renderExtra(pane, view),
  }));
  return (links, extras) => [...links.map(terminal), ...extras.map(extra)];
}
