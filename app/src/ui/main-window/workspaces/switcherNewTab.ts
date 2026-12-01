// Workspace switcher（WorkspaceSwitcher.tsx）の右の列の、タブを作る操作：種類を選んでいる間の状態と、種類ごとの作る操作（ターミナルのタブを作る行・ブラウザのタブ・DB のタブ）。
import { createEffect, createSignal } from "solid-js";

import type { Row } from "../../../features/workspaces/rows.ts";
import { newTabKinds, type NewTabChoice } from "./newTabKey.ts";

/**
 * タブを作る操作（n・N・「＋」・リーダーの n）の状態と、決めたあとの操作を持つ（#456）。
 * まず種類を選ばせ（choosing。種類は「+」の下のメニューで、項目を押すか、字か ↑↓ と Enter で選ぶ）、決めた種類ごとに、今ある作る操作へつなぐ：
 * ターミナルは名前とマシンの行（creating）、ブラウザ・シークレットはすぐ開く、DB は接続を選ぶ Dialog（呼んだ側が出す）。
 * clearOthers は、ほかの入力欄・確認をやめる（この操作を始めるとき、ほかのものは残さない）。
 */
export function createSwitcherNewTab(args: {
  selected: () => Row | undefined;
  /** 選んでいるワークスペースの id */
  sel: () => string | undefined;
  /** その id のワークスペースがあるか（Workspace switcher の外の理由で消えたら、種類を選ぶのも行もやめる） */
  has: (gws: string) => boolean;
  /** タブを作れるマシン（つながっているマシン）の数 */
  machineCount: () => number;
  browser: () => boolean;
  /** 名前とマシンを決めた。断られたら理由、作れそうなら作ったタブの key を待てる形で返す */
  create: (
    gws: string,
    machine: string,
    name: string,
  ) => { error: string } | { key: Promise<string | undefined> };
  /** ブラウザのタブ（incognito ならシークレットのタブ）を開いて、その key を返す */
  openBrowser: (gws: string, incognito: boolean) => string | undefined;
  /** DB のタブを作る（接続を選ぶ Dialog を出すのは、呼んだ側） */
  openDb: (gws: string) => void;
  /** マシンが 1 つも無い（できないことを、呼んだ側が伝える） */
  noMachine: () => void;
  /** タブを選んで、タブの列へ移る */
  pickTab: (key: string) => void;
  focusList: () => void;
  clearOthers: () => void;
}) {
  // 作るタブの種類のメニューを開いている間（gws はそのワークスペースの id）
  const [choosing, setChoosing] = createSignal<{ gws: string } | undefined>();
  // ターミナルのタブを作る行を出している間（gws はそのワークスペースの id、machine は初めに選んでおくマシン（無ければワークスペースのマシン）、error は断られた理由）
  const [creating, setCreating] = createSignal<
    { gws: string; machine?: string; error?: string } | undefined
  >();
  const stop = () => {
    setChoosing(undefined);
    setCreating(undefined);
  };
  /** いま選べる種類（内蔵ブラウザが無効なら、ブラウザとシークレットは無い） */
  const kinds = () => newTabKinds(args.browser());

  createEffect(() => {
    const g = choosing()?.gws ?? creating()?.gws;
    if (g !== undefined && !args.has(g)) stop();
  });

  /** ターミナルのタブを作る行を出す（machine は初めに選んでおくマシン）。マシンが 1 つも無ければ、出さずに伝える（choosing は残るが、メニューは項目を選ぶと必ず閉じるので、閉じたあとにほかの種類は選べない。PopupMenu の choose が onClose を呼ぶ） */
  function startTerminal(gws: string, machine?: string) {
    if (args.machineCount() === 0) {
      args.noMachine();
      return;
    }
    stop();
    setCreating(machine === undefined ? { gws } : { gws, machine });
  }

  /** 種類 what に決めた。ワークスペース gws に、その種類のタブを作る操作へ進む */
  function pick(what: NewTabChoice) {
    const c = choosing();
    if (!c || !kinds().includes(what)) return;
    if (what === "terminal") {
      startTerminal(c.gws);
      return;
    }
    stop();
    if (what === "db") {
      args.openDb(c.gws);
      return;
    }
    // ブラウザのタブはすぐ開き、できたタブを右の列で選ぶ（Dialog は閉じない）
    const key = args.openBrowser(c.gws, what === "incognito");
    if (key !== undefined && args.sel() === c.gws) args.pickTab(key);
    args.focusList();
  }

  /** 作るタブの種類のメニューを開く */
  function start() {
    const r = args.selected();
    if (!r) return;
    args.clearOthers();
    setChoosing({ gws: r.gws });
  }

  /** メニューを閉じるだけにする（Esc・メニューの外を押す。Dialog は閉じない）。開いていなければ何もしない（項目を選んだあとにも、メニューは閉じる処理を呼ぶ） */
  function cancel() {
    if (!choosing()) return;
    setChoosing(undefined);
    args.focusList();
  }

  return {
    choosing,
    creating,
    kinds,
    stop,
    /** 「＋」を押した：種類のメニューが開いていれば閉じ、閉じていれば開く */
    toggle() {
      if (choosing()) cancel();
      else start();
    },
    /** 作るタブの種類のメニューを開く（n・N・「＋」・リーダーの n）。ワークスペースを選んでいなければ何もしない */
    start,
    /**
     * 種類を選ぶのを飛ばして、選んでいるワークスペースに、マシン machine を選んでおいたターミナルのタブを作る行を出す
     * （マシンのダイアログの Enter で開いたとき。#461）。ほかの入力欄・確認はやめる。ワークスペースを選んでいなければ何もしない
     */
    startTerminalOn(machine: string) {
      const r = args.selected();
      if (!r) return;
      args.clearOthers();
      startTerminal(r.gws, machine);
    },
    pick,
    cancel,
    /** 名前とマシンを決めた。作れそうなら行を閉じ、できたタブを右の列で選ぶ（Dialog は閉じない）。断られたら、理由を出して行は開けたまま */
    submit(name: string, machine: string) {
      const c = creating();
      if (!c) return;
      const res = args.create(c.gws, machine, name);
      if ("error" in res) {
        setCreating({ ...c, error: res.error });
        return;
      }
      stop();
      args.focusList();
      void res.key.then((key) => {
        if (key !== undefined && args.sel() === c.gws) args.pickTab(key);
      });
    },
  };
}
