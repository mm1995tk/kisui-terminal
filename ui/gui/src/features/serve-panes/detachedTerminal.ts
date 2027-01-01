// Detached Window の画面の、Terminal tab の持ち物（#609）。設計は docs/design/ の、Detached Window の文書の「Terminal tab を移す」。
//
// この Window にある Terminal tab のペイン（TermGroup）を、Main Window の画面から届くタブの状態で作り、保つ。kisui serve には
// 自分ではつながず、中継（detachedRelay.ts の DetachedTermClient）に頼む。ターミナルの持ち物（TermGroup・PaneProgram）は、
// Main Window の画面と同じもの。
// 画面にも Tauri にも触らない。native 側とのやりとりは、受け取った DetachedTermOs で行う。
import { createSignal, onCleanup, onMount } from "solid-js";

import { createAppPort } from "../apps/link.ts";
import type { AppPort } from "../apps/port.ts";
import { DetachedTermClient, type DetachedTermOs } from "./detachedRelay.ts";
import type { NewProgram } from "./program.ts";
import { TermGroup, type KeptReason, type RunningPane } from "./group.ts";

/** createDetachedTerminal が返す持ち物。 */
export type DetachedTerminal = ReturnType<typeof createDetachedTerminal>;

/**
 * この Window にある Terminal tab の持ち物を作り、中継を始める。Solid の所有者の中で呼ぶ。
 * client は、中継（テストで差し替えるためのもの。省くと os から作る）。
 */
export function createDetachedTerminal(deps: {
  os: DetachedTermOs;
  /** ペインのプログラムを受け持つものの作り方（App の登録表から） */
  newProgram: NewProgram;
  client?: DetachedTermClient;
  /** ターミナルでないペインを閉じられなかった（TermGroup の onKept） */
  onKept?: (why: KeptReason) => void;
  /** 閉じようとしたターミナルで、プログラムが動いている（TermGroup の onRunning） */
  onRunning?: (pane: RunningPane) => void;
}) {
  const client = deps.client ?? new DetachedTermClient(deps.os);
  // ペインの並びが変わったら進める（TermGroup は signal ではない）
  const [version, setVersion] = createSignal(0);
  const changed = () => setVersion((v) => v + 1);
  const [connected, setConnected] = createSignal(false);
  /**
   * この Window が、このタブを持たなくなったか。最後のターミナルを閉じると、返事より先にタブが無くなることがある。待っていた頼みは
   * 失敗になるが、閉じられなかったのではないので、伝えない
   */
  let gone = false;
  /** この Window のタブのペイン。タブを持っていない・タブが無くなったら undefined */
  let group: { id: string; terms: TermGroup } | undefined;

  const offs = [
    client.onState((s) => {
      setConnected(s.connected);
      const w = s.workspace;
      if (!w) {
        // タブが無くなった（Main Window の画面が、この Window を閉じる）
        if (group) {
          group = undefined;
          changed();
        }
        return;
      }
      if (group?.id === w.id) {
        group.terms.update(w);
        return;
      }
      group = {
        id: w.id,
        terms: new TermGroup(
          client,
          deps.newProgram,
          w,
          changed,
          (m) => console.warn(`[detached terminal] ${m}`),
          undefined,
          (why) => {
            if (!gone) deps.onKept?.(why);
          },
          deps.onRunning,
        ),
      };
      changed();
    }),
    client.onEvent((e) => group?.terms.handle(e)),
    // マシンにつなぎ直した。画面の状態を取り直す
    client.onConnected(() => group?.terms.reconnected()),
  ];
  onCleanup(() => {
    gone = true;
    offs.forEach((f) => f());
    client.dispose();
  });
  onMount(() => {
    void client
      .start()
      .catch((e) => console.error("detached terminal: cannot listen", e));
  });

  return {
    /** この Window のタブのペイン。signal として読める。タブを持っていなければ undefined */
    group(): TermGroup | undefined {
      void version();
      return group?.terms;
    },
    /** この Window のタブの、App のペイン id の App とやりとりする口 */
    appPort: (id: string): AppPort =>
      createAppPort(client.apps, { workspaceId: group?.id ?? "", id }),
    /** タブのマシンに、Main Window の画面がつながっているか */
    connected,
  };
}
