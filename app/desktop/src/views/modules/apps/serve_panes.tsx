// kisui serve が持つペイン（プログラム（ターミナル）と、そうでないペイン（App・動画・画像・PDF））を、Pane の土台（panes/）に渡す形
// （PaneContent）にする。並べ方・枠・Pane border は土台が受け持つ。
import type { Component, JSX } from "solid-js";

import type { PaneContent, PaneView } from "../../../panes/app.ts";
import { IS_MAC } from "../../../features/commands/gui_keys.ts";
import type { PaneProgram } from "../../../features/serve_panes/program.ts";
import type { PaneMachine } from "../../../features/sessions/pane_machine.ts";
import type { UrlClick } from "../../../features/url_open.ts";
import { T } from "../../../i18n/index.ts";
import type { ExtraPane } from "../../../infrastructure/rpc/protocol.ts";
import { CoverablePane } from "./program_pane.tsx";
import type { ProgramOutside, ProgramViewProps } from "./program_view.ts";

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

/** プログラムと、そうでないペインを PaneContent にする関数を作る。同じペインには、いつも同じものを返す。 */
export function servePanes(deps: {
  /** プログラムを描く部品（App の登録表から） */
  program: Component<ProgramViewProps>;
  outside: ProgramOutside;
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
  /** プログラム id のペインを、別の Tab のものでも前に出し、キーを向ける（通知が押されたとき）。通知を出さない画面では渡さない */
  onFront?: (id: string) => void;
  /**
   * ターミナルでないペインを描く。ペインの部品（動画・画像・PDF）は画面ごとに違うので、置く画面が渡す（Main Window は
   * pane-apps/media-viewer/ui/views/ の部品）
   */
  renderExtra: (p: ExtraPaneView) => JSX.Element;
  onCloseExtra: (id: string) => void;
  /** 画像のペインで Esc を押した（ターミナルへ戻る） */
  onLeaveExtra: () => void;
}): (
  programs: readonly PaneProgram[],
  extras: readonly ExtraPane[],
) => PaneContent[] {
  const keyOf = deps.keyOf ?? ((id: string) => id);
  const program = contentsOf((program: PaneProgram) => ({
    id: keyOf(program.id),
    drawsLater: true,
    layers: ["http"],
    render: (view) => (
      <CoverablePane
        app={deps.program}
        program={program}
        outside={deps.outside}
        view={view}
        machine={deps.machine()}
        name={deps.titleOf(program.id)}
        proxied={deps.proxied?.(program.id)}
        onUrl={deps.onUrl}
        onFront={() => deps.onFront?.(program.id)}
        cover={deps.coverOf(program.id)}
        renderCover={renderExtra}
      />
    ),
  }));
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
  return (programs, extras) => [...programs.map(program), ...extras.map(extra)];
}
