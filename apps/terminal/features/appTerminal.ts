// App のペインの隣のターミナル：App（エディタなど）の頼みで出し、隠し、行を走らせる。Main Window と Detached Window の画面で使う。
import type { AppTerminalAct } from "#gui/features/apps/port.ts";
import type { PanePlace, TermId } from "#gui/infrastructure/rpc/protocol.ts";
import type { TermGroup } from "./group.ts";

/**
 * App のペイン pane（ターミナルの場所に出している App なら、そのターミナル）の隣のターミナルに頼む関数を作る。ペイン 1 つに 1 つ作り、
 * 使い続ける。
 */
export function createAppTerminal(deps: {
  pane: string;
  /** App のペインのあるタブ。無ければ undefined */
  group: () => TermGroup | undefined;
  /** 足したペインの場所（Workspace.places）。分からなければ undefined */
  places?: () => Record<string, PanePlace> | undefined;
  /** キーを向けているペインだけを出しているか */
  zoomed: () => boolean;
  /** キーを向けているペインだけを出す */
  zoom: () => void;
  /** 隠しているペインを戻し、ターミナル id にキーを向ける */
  show: (id: TermId) => void;
  /** App のペインを下に分けて、環境変数 env を渡してターミナルを足し、キーを向ける。足せなければ undefined */
  split: (
    env: Readonly<Record<string, string>> | undefined,
  ) => Promise<TermId | undefined>;
}): (
  act: AppTerminalAct,
  text: string,
  env?: Readonly<Record<string, string>>,
) => Promise<void> {
  const { pane } = deps;
  /**
   * 足したターミナル。App のペイン 1 つに 1 つを、使い回す。画面を作り直したあとは、App のペインを下に分けて足したターミナルを、
   * それとみなす。App がターミナルの場所に出ているときは、みなさない（人が前に分けたターミナルかもしれない。行を走らせる先を間違える）
   */
  let made: TermId | undefined;
  /** 最後の頼み。足し終わる前に次の頼みが来ても、2 つ足さないように、順に行う */
  let last: Promise<void> = Promise.resolve();

  async function run(
    act: AppTerminalAct,
    text: string,
    env: Readonly<Record<string, string>> | undefined,
  ): Promise<void> {
    const g = deps.group();
    if (!g) return;
    const link = () =>
      g.list.find((l) => l.id === made) ??
      (g.extras.some((x) => x.id === pane) ? g.list : []).find((l) => {
        const p = deps.places?.()?.[l.id];
        return p?.target === pane && p.dir === "down";
      });
    const used = link();
    const seen = !!used && !deps.zoomed();
    if (act === "hide" || (act === "toggle" && seen)) {
      // 隠すのは、App のペインだけを出すこと（ターミナルは止めない）
      if (!seen) return;
      g.activatePane(pane);
      deps.zoom();
      return;
    }
    if (used) deps.show(used.id);
    else {
      made = await deps.split(env);
      if (made === undefined) return;
    }
    if (act === "run" || act === "paste")
      link()?.input(
        new TextEncoder().encode(act === "run" ? `${text}\r` : text),
      );
  }

  return (act, text, env) => {
    const work = last.then(() => run(act, text, env));
    last = work.catch(() => {});
    return work;
  };
}
