// Main Window の画面の側の中継（detachedRelay.ts の TermRelay）を、接続とワークスペースの一覧の持ち物につなぐ（#609）。
// 作るのは features/compose.ts。画面にも Tauri にも触らない。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  untrack,
  type Accessor,
} from "solid-js";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";
import {
  TermRelay,
  type RelaySession,
  type TermRelayOs,
} from "./detachedRelay.ts";

/** createTermRelay が返す持ち物。 */
export type TermRelayStore = ReturnType<typeof createTermRelay>;

/**
 * Detached Window に置いた Terminal tab の中継を始める。native 側の知らせ（タブを持つ Window が替わった・Detached Window の画面からの要求）と、
 * 接続に届くターミナルの通知・接続の状態・ワークスペースの一覧を、TermRelay に渡す。
 * Solid の所有者の中で呼ぶ。
 */
export function createTermRelay(deps: {
  os: TermRelayOs;
  /** つないでいるマシンの接続 */
  sessions: Accessor<Record<string, Session>>;
  /**
   * Detached Window の画面からの頼みを渡す先（ペインの並びの持ち主。layouts.ts）。つないでいないマシンは undefined。
   * 接続に直に渡すと、並びへの頼みが手元の木に届かない
   */
  port: (machine: string) => RelaySession | undefined;
  /** マシンごとの、kisui serve のワークスペースの一覧 */
  workspaces: Accessor<Record<string, Workspace[]>>;
  /**
   * Terminal tab（マシンと、kisui serve のワークスペース）を閉じる。利用者が Detached Window を閉じようとしたときに呼ぶ
   * （Detached Window を閉じると、そのタブも閉じる）。プログラムが動いていれば、渡す側が確認の Dialog を出す（Main Window で
   * タブを閉じるときと同じもの）。返す値は、タブがもう無いか（閉じた・記録から外した）。確認を待っている・閉じられなかった
   * ときは false。渡さなければ、閉じようとしても何もしない。
   */
  closeTab?: (machine: string, workspace: string) => Promise<boolean>;
}) {
  const { os, sessions, workspaces } = deps;
  // Detached Window にあるタブが変わったら進める（TermRelay は signal ではない）
  const [version, setVersion] = createSignal(0);
  const relay = new TermRelay({
    os,
    session: (machine) => deps.port(machine),
    appSession: (machine) => untrack(sessions)[machine],
    workspaces: (machine) => untrack(workspaces)[machine],
    onChange: () => setVersion((v) => v + 1),
  });

  // 接続ごとに、ターミナルの通知と状態の変化を聞く。接続が替わった・外れたら、聞き直す
  const heard = new Map<string, { session: Session; off: () => void }>();
  createEffect(() => {
    const all = sessions();
    for (const [machine, h] of [...heard]) {
      if (all[machine] === h.session) continue;
      h.off();
      heard.delete(machine);
      untrack(() => relay.sessionChanged(machine));
    }
    for (const [machine, session] of Object.entries(all)) {
      if (heard.has(machine)) continue;
      const offTerm = session.onTerm((e) => relay.termEvent(machine, e));
      const offApp = session.onApp((e) => relay.appEvent(machine, e));
      const offState = session.onState(() => relay.sessionChanged(machine));
      heard.set(machine, {
        session,
        off: () => {
          offTerm();
          offApp();
          offState();
        },
      });
    }
  });
  onCleanup(() => {
    for (const h of heard.values()) h.off();
    heard.clear();
  });

  // ワークスペースの一覧が変わったマシンの、タブの状態を渡し直す
  let before: Record<string, Workspace[]> = {};
  createEffect(() => {
    const now = workspaces();
    const was = before;
    before = now;
    untrack(() => {
      for (const machine of new Set([...Object.keys(was), ...Object.keys(now)]))
        if (was[machine] !== now[machine]) relay.listChanged(machine);
    });
  });

  // await の後は Owner が無いので、onCleanup は先に登録する
  const offs: (() => void)[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(async () => {
    const listening = [
      await os.onTermDetached((e) => relay.moved(e)),
      await os.onFromDetached((e) =>
        relay.fromDetached(e.label, e, e.messages),
      ),
    ];
    const closeTab = deps.closeTab;
    if (os.onCloseRequested && closeTab)
      listening.push(
        await os.onCloseRequested((e) => {
          void closeTab(e.machine, e.workspace).then(
            (gone) => {
              // タブが無くなったら、Window から外す（native 側が Window を閉じる）。つながっている kisui serve の一覧から消えたときは
              // TermRelay も外すが、つながっていないマシンのタブは記録から外れるだけなので、ここでも外す（もう外したタブを
              // もう一度外しても、何も起きない）。TermRelay がその Window を覚えているかは見ない：この画面が読み込み直された
              // あとは、TermRelay は忘れているが、native 側は覚えたまま閉じるのを止めるので、ここで外さないと Window が残る
              if (gone)
                os.release({
                  machine: e.machine,
                  workspace: e.workspace,
                }).catch(() => {});
            },
            () => {},
          );
        }),
      );
    if (disposed) listening.forEach((f) => f());
    else offs.push(...listening);
  });

  return {
    /**
     * Terminal tab（マシンと、kisui serve のワークスペース）を今持っている Detached Window のラベル。Main Window にあれば undefined。
     * signal として読める。
     */
    holder(machine: string, workspace: string): string | undefined {
      void version();
      return relay.holder(machine, workspace);
    },
  };
}
