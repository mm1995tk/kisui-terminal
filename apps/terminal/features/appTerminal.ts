// App のペインの隣のターミナル：App（エディタなど）の頼みで出し、隠し、行を走らせる。Main Window と Detached Window の画面で使う。
import type { AppTerminalAct } from "#gui/features/apps/port.ts";
import { closeRefusal } from "#gui/features/sessions/closing.ts";
import { T } from "#gui/i18n/index.ts";
import type { TermId } from "#gui/infrastructure/rpc/protocol.ts";
import { RpcError } from "#gui/infrastructure/rpc/message.ts";
import type { TermGroup } from "./group.ts";
import type { TermLink } from "./link.ts";

/** 足したばかりのシェルが、設定ファイルのコマンドを終えるのを待つ間隔（ms）と回数。 */
const START_WAIT_MS = 100;
const START_TRIES = 20;

const running = (e: unknown) => closeRefusal(e, false) === "running";

/** ターミナル link のシェルに、フォルダ path へ移ってもらう。断られたら、人に見せる理由を持って投げる。 */
async function cd(
  link: TermLink | undefined,
  path: string,
  /** 足したばかりか */
  fresh: boolean,
): Promise<void> {
  for (let left = fresh ? START_TRIES : 1; link; left--)
    try {
      return await link.cd(path);
    } catch (e) {
      if (!running(e))
        throw new Error(
          T("err.cd.send", {
            error: e instanceof RpcError ? e.reason : String(e),
          }),
        );
      if (left <= 1) throw new Error(T("err.cd.running"));
      await new Promise((r) => setTimeout(r, START_WAIT_MS));
    }
}

/**
 * App のペイン pane（ターミナルの場所に出している App なら、そのターミナル）の隣のターミナルに頼む関数を作る。ペイン 1 つに 1 つ作り、
 * 使い続ける。cd が断られたら、理由を持って失敗する。
 */
export function createAppTerminal(deps: {
  pane: string;
  /** App のペインのあるタブ。無ければ undefined */
  group: () => TermGroup | undefined;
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
   * それとみなす。App がターミナルの場所に出ているときは、人が前に分けたターミナルかもしれないので、字を打ち込む頼みではみなさない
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
    const types = act === "run" || act === "paste" || act === "cd";
    const sure = !types || g.extras.some((x) => x.id === pane);
    const link = () =>
      g.list.find((l) => l.id === made) ??
      (sure ? g.list : []).find((l) => {
        const p = g.placeOf(l.id);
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
    // 断られたら、キーは App に残す
    if (used && act === "cd") await cd(used, text, false);
    if (used) deps.show(used.id);
    else {
      made = await deps.split(env);
      if (made === undefined) return;
    }
    if (act === "cd") {
      if (!used) await cd(link(), text, true);
    } else if (types)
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
