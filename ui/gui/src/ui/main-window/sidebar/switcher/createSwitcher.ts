// Workspace switcher（リーダーの w・t）の状態と動き：選んでいる行・キーの効く列・名前を変える・閉じる・並べ替える・タブをつかんで移す。
// サイドバーの中で選ぶ。並びは、左がワークスペース、右がタブ：
// - t：タブの一覧はサイドバーのその場のまま、キーだけを移す。ワークスペースの一覧は出さない。
// - w（と、タブの一覧で h）：サイドバーの中身がその幅だけ右へずれて、グリッドの上に重なり、空いた所にワークスペースの一覧が出る（wsShown）。l で、t の形に戻る。
// 選んでいる間だけある持ち物で、始めるたびに作る（createSwitching.ts）。描くのは ../Sidebar.tsx（ずらす。slide.ts）・../workspaces/BandItem.tsx（タブ）・
// WorkspaceColumn.tsx（ワークスペース）・SwitcherFooter.tsx（Key footer）。要素は bind… で受け取る。
// キーは switcherKey.ts、決まりは docs/key-design.md。
import { createEffect, createMemo, createSignal, onCleanup } from "solid-js";

import { createScrollSelected } from "../../../components/scrollSelected.ts";
import { startDrag } from "../drag.ts";
import type { Row } from "../../../../features/workspaces/rows.ts";
import type { RowEdit } from "./WorkspaceColumn.tsx";
import type { SwitcherStart } from "../../../../features/commands/run.ts";
import type { CloseAsk } from "../../../../features/workspaces/closeAsk.ts";
import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";
import { takeConfirmKey } from "../../../components/confirmKey.ts";
import { moveRow } from "../../../../features/sessions/machineList.ts";
import { holdKey, switcherKey, type SwitcherState } from "./switcherKey.ts";
import { createSwitcherColumns } from "./switcherColumns.ts";
import { createSwitcherTabActions } from "./switcherTabActions.ts";
import {
  createSwitcherHold,
  dropTarget,
  holdItems,
  startPos,
  stepPos,
  without,
  type Hold,
} from "./switcherHold.ts";
import { startTabDrag } from "./tabMoveDrag.ts";

/** ワークスペースの行の要素の id（aria-activedescendant が指す） */
export const rowId = (i: number) => `switcher-row-${i}`;
/** タブの行の要素の id（aria-activedescendant が指す） */
export const tabId = (key: string) => `switcher-tab-${key}`;

/** createSwitcher が返すもの */
export type Switcher = ReturnType<typeof createSwitcher>;

/** 呼んだ側から受け取るもの。 */
export interface SwitcherProps {
  /** 開いたときにキーを置く列（w は ws、t は tab。タブが無いワークスペースでは、t でも左のワークスペース） */
  start: SwitcherStart;
  /** サイドバーの行（GUI のワークスペース 1 つが 1 行）。並びは、ユーザーが並べた順 */
  rows: readonly Row[];
  /** 左の行を開いた（ワークスペースの列の Enter・番号・行のダブルクリック） */
  onGo: (row: Row) => void;
  /** 右のタブの行を開いた（タブの列の Enter・番号・行を押した） */
  onTab: (gws: string, key: string) => void;
  /** 1 つ下・上へ並べ替える（J K） */
  onReorder: (gws: string, dir: "up" | "down") => void;
  /** つかんで落とした（before は、その行のすぐ前の GUI のワークスペースの id。一番後ろなら null） */
  onDrop: (gws: string, before: string | null) => void;
  /** 右のタブの行をつかんで落とした（タブ key を、ワークスペース gws の before のタブの前へ。一番後ろなら null。別のワークスペースへも移せる） */
  onTabMove: (key: string, gws: string, before: string | null) => void;
  /** 名前の入力欄で名前を決めた（空なら番号の名前）。タブの無い空のワークスペースを作って id を返す。名前が断られたら、その理由を返す（入力欄は開けたまま。Workspace switcher は閉じない） */
  onCreate: (name: string) => { id: string } | { error: string };
  /** 作る入力欄を開くときの、空にしたときの番号の名前 */
  createInit: () => string;
  /** 名前を変える入力欄を開くときの、今の名前と、空にしたときの番号の名前 */
  renameInit: (gws: string) => { current: string; auto: string } | undefined;
  /** 入力欄で名前を決めた。断られたら、その理由を返す（入力欄は開けたまま） */
  onRename: (gws: string, name: string) => string | undefined;
  /** ワークスペースを閉じる（x・✕）。タブがあれば、呼んだ側が asking を渡し、その行の中で聞く。Workspace switcher は開けたまま */
  onClose: (gws: string) => void;
  /** 閉じてよいかを、行の中で聞いているもの（key があればタブの行、無ければワークスペースの行） */
  asking?: CloseAsk;
  /** 問いに答えた（y・n・Esc と、行のボタン） */
  onAskAnswer: (yes: boolean) => void;
  /** 聞くのをやめる（ほかの行を選んだ・ほかの操作を始めた・選び終えた） */
  onAskCancel: () => void;
  /** タブの名前を変える入力欄を開くときの、今の名前と、空にしたときの名前（タブが無ければ undefined） */
  tabRenameInit: (
    gws: string,
    key: string,
  ) => { current: string; auto: string } | undefined;
  /** タブの入力欄で名前を決めた。断られたら、その理由を返す（入力欄は開けたまま） */
  onTabRename: (gws: string, key: string, name: string) => string | undefined;
  /** タブを閉じる（x・✕。失うものがあるときだけ、呼んだ側が asking を渡す。Workspace switcher は開けたまま） */
  onTabClose: (gws: string, key: string) => void;
  /** タブを 1 つ下・上へ並べ替える（タブの列の J K） */
  onTabReorder: (gws: string, key: string, dir: "up" | "down") => void;
  /** 空のタブを作る（n・N・「＋」）。作ったタブの key を返す。Workspace switcher は閉じない */
  onNewTab: (gws: string) => string | undefined;
  /** 選ぶのをやめた（Esc） */
  onCancel: () => void;
}

/** Workspace switcher 1 回分の状態と操作を作る。 */
export function createSwitcher(props: SwitcherProps) {
  // 選んでいるのは位置ではなくワークスペース。並べ替えても、同じワークスペースを選び続ける
  const [sel, setSel] = createSignal<string | undefined>(
    (props.rows.find((r) => r.band.focused) ?? props.rows[0])?.gws,
  );
  // 選んでいたワークスペースが消えたら、前の位置に寄せる（memo の前の値を使う）
  const index = createMemo((prev: number) => {
    const i = props.rows.findIndex((r) => r.gws === sel());
    return i >= 0 ? i : Math.min(prev, Math.max(0, props.rows.length - 1));
  }, 0);
  const selected = (): Row | undefined => props.rows[index()];
  // 名前を変えている行（その行のワークスペースの id。ほかの行を選んだら、やめる）
  const [editing, setEditing] = createSignal<
    (RowEdit & { gws: string }) | undefined
  >();
  /** 閉じてよいかを聞いているもの。その行が Workspace switcher に見えている間だけ（見えないまま、キーが効かなくならないように） */
  const asking = () => {
    const a = props.asking;
    if (!a) return undefined;
    if (a.key === undefined)
      return props.rows.some((r) => r.gws === a.gws) ? a : undefined;
    return selected()?.gws === a.gws && tabs().some((t) => t.key === a.key)
      ? a
      : undefined;
  };
  onCleanup(() => props.onAskCancel());
  // 左側の列の一番下に、新しいワークスペースの名前の入力欄を出している間（auto は空にしたときの番号の名前、error は断られた理由）
  const [creating, setCreating] = createSignal<
    { auto: string; error?: string } | undefined
  >();
  // キーが効いている列と、右の列で選んでいるタブ（switcherColumns.ts）
  const { tabs, activeCol, selectedTab, toWs, toTabs, moveTab, pickTab } =
    createSwitcherColumns(selected, props.start);
  // ワークスペースの一覧は、一度出したら、l で閉じるか、選び終えるまで出しておく（タブを作る・落とすなどで、キーがタブの列へ移っても消えない）
  const [wsShown, setWsShown] = createSignal(activeCol() === "ws");
  createEffect(() => {
    if (activeCol() === "ws") setWsShown(true);
  });
  // ワークスペースを閉じてよいかの問いは、一覧の行に出る。失うものを調べている間に l で一覧を閉じていたら、また出す
  // （出さないと、何を閉じるのか見えないまま y を受けてしまう）
  createEffect(() => {
    const a = asking();
    if (a && a.key === undefined) toWs();
  });
  /** ワークスペースの一覧を閉じて、タブの一覧だけの形（t）に戻す（l）。選んでいるワークスペースは変えない。タブが無ければ、キーを移す所が無いので閉じない */
  function hideWs() {
    if (tabs().length === 0) return;
    toTabs();
    setWsShown(false);
  }
  // キーでつかんでいるタブ（m）と、入る位置（switcherHold.ts）
  const hold = createSwitcherHold();
  // つかんでいるタブが、Workspace switcher の外の理由（閉じた・移したなど）でつかんだときのワークスペースから消えたら、やめる
  createEffect(() => {
    const h = hold.held();
    if (!h) return;
    const r = props.rows.find((x) => x.gws === h.from);
    if (!r?.tabs.items.some((t) => t.key === h.tab.key)) hold.stop();
  });
  /** つかんでいる間、右の列に出すタブ（つかんだタブを入る位置に入れたもの） */
  const heldItems = () => {
    const h = hold.held();
    const r = selected();
    return h && r ? holdItems(r.tabs.items, h, hold.pos()) : undefined;
  };
  // 描いた側（view）が渡す要素
  let list: HTMLUListElement | undefined;
  let right: HTMLElement | undefined;
  let root: HTMLElement | undefined;

  // 選ぶ行が見える所へ（一覧に収まらないと、一覧がスクロールする）
  createScrollSelected(index, (i) => document.getElementById(rowId(i)));
  createScrollSelected(
    () => selectedTab() ?? null,
    () => right?.querySelector(".tab-row[data-selected]"),
  );
  // つかんでいる間は、つかんだタブ（入る位置）が見える所へ（移す先や入る位置を動かしたとき）
  createScrollSelected(
    () => (hold.held() ? [sel(), hold.pos()] : undefined),
    () => right?.querySelector(".tab-row[data-held]"),
  );

  // 入力欄を出している行が、Workspace switcher の外の理由（マシンが切れて記録から外れたなど）で消えたら、やめる
  createEffect(() => {
    const has = (g: string) => props.rows.some((r) => r.gws === g);
    const e = editing();
    if (e && !has(e.gws)) setEditing(undefined);
  });

  /** 選ぶ行を変える。名前を変える・閉じる確認は、その行のものなので、やめる。 */
  function select(gws: string | undefined) {
    if (gws !== sel()) {
      setEditing(undefined);
      props.onAskCancel();
      tabActions.stop();
    }
    setSel(gws);
  }
  /** 入力欄・確認を全部やめる（どれかを始める前に呼び、ほかのものを残さない） */
  function resetInputs() {
    setEditing(undefined);
    props.onAskCancel();
    setCreating(undefined);
    hold.stop();
    tabActions.stop();
  }
  /** キーを受ける所（サイドバーの要素）にフォーカスを戻す（ボタンや入力欄を使ったあと） */
  const focusList = () => root?.focus({ preventScroll: true });
  // 右の列のタブの操作（switcherTabActions.ts）。選ぶワークスペースを変えたら、名前を変えているタブはやめる
  const tabActions = createSwitcherTabActions({
    tabs,
    selected,
    selectedTab,
    pickTab,
    clearRowState: resetInputs,
    focusList,
    init: props.tabRenameInit,
    rename: props.onTabRename,
    close: props.onTabClose,
  });
  /** 選んでいるワークスペースに空のタブを作り、それを選んで、タブの列へ移る（ワークスペースが無ければ、何もしない） */
  function newTab() {
    const r = selected();
    if (!r) return;
    resetInputs();
    const key = props.onNewTab(r.gws);
    if (key !== undefined) pickTab(key);
    focusList();
  }

  /** ワークスペースの行を押した：選ぶだけ（開くのは openRow）。 */
  function pressRow(r: Row) {
    // つかんでいる間は、キーで決める（押しても何もしない）
    if (hold.held()) return;
    select(r.gws);
    toWs();
    if (!editing()) focusList();
  }
  /** 見出しの、ワークスペースの名前（⇄）を押した：一覧を出す。出していれば、選ぶのをやめる（Esc と同じ） */
  function pressTitle() {
    // つかんでいる間は、キーで決める（押しても何もしない）
    if (hold.held()) return;
    if (wsShown()) props.onCancel();
    else {
      toWs();
      focusList();
    }
  }
  /** ワークスペースの行をダブルクリックした：開く（Enter と同じ）。名前を変えている間・閉じてよいかを聞いている間は開かない。 */
  function openRow(r: Row) {
    if (!hold.held() && !editing() && asking() === undefined) props.onGo(r);
  }
  /** タブの行を押した：出す（ふだんのサイドバーと同じく、1 回で）。 */
  function openTab(gws: string, key: string) {
    if (!hold.held()) props.onTab(gws, key);
  }

  function startRename(r: Row) {
    const init = props.renameInit(r.gws);
    if (!init) return;
    // 押した行の操作なので、その行を選ぶ（選ぶ行が変わると、ほかの行の入力欄や確認はやめる）
    select(r.gws);
    toWs();
    resetInputs();
    setEditing({ gws: r.gws, ...init });
  }
  function startClose(r: Row) {
    select(r.gws);
    toWs();
    resetInputs();
    props.onClose(r.gws);
    focusList();
  }
  /** 閉じてよいかの問いに答えた（キーでも、行のボタンでも） */
  function answerAsk(yes: boolean) {
    focusList();
    props.onAskAnswer(yes);
  }
  /** 左側の列の一番下に、名前の入力欄を出す（n・「ワークスペースを作る」）。ほかの入力欄・確認はやめる */
  function startCreate() {
    toWs();
    resetInputs();
    setCreating({ auto: props.createInit() });
  }
  /** 入力欄で名前を決めた。作れたら、作ったワークスペースを選ぶ（Workspace switcher は閉じない）。断られたら、理由を出して入力欄は開けたまま */
  function submitCreate(name: string) {
    const c = creating();
    if (!c) return;
    const r = props.onCreate(name);
    if ("error" in r) {
      setCreating({ ...c, error: r.error });
      return;
    }
    setCreating(undefined);
    select(r.id);
    toWs();
    focusList();
  }
  function submitRename(name: string) {
    const e = editing();
    if (!e) return;
    const bad = props.onRename(e.gws, name);
    if (bad) setEditing({ ...e, error: bad });
    else {
      setEditing(undefined);
      focusList();
    }
  }

  /** 選んでいるタブをつかむ（タブの列の m）。つかむと、キーは左側の列（移す先を選ぶ列）へ移る */
  function startHold() {
    const r = selected();
    const t = selectedTab();
    if (!r || !t) return;
    const index = r.tabs.items.findIndex((x) => x.key === t.key);
    resetInputs();
    hold.start(t, r.gws, index);
    toWs();
  }
  /** つかんだタブを、右の列で見えている位置に落とす。元のワークスペースの元の位置のままなら、何も動かさない */
  function dropHold(h: Hold) {
    const r = selected();
    hold.stop();
    if (!r) return;
    const to = dropTarget(h, r.gws, r.tabs.items, hold.pos());
    if (to) props.onTabMove(h.tab.key, to.gws, to.before);
    // 落としたタブを選んだまま、タブの列へ（移した結果が見える。今いるワークスペースは変えない）
    pickTab(h.tab.key);
  }
  /** やめて、つかんだときのワークスペースとタブに戻す（Workspace switcher は閉じない） */
  function cancelHold(h: Hold) {
    hold.stop();
    select(h.from);
    pickTab(h.tab.key);
  }
  /** つかんでいる間のキー。動かすのは、移す先のワークスペース（左側の列）と入る位置（右の列）だけ */
  function onHoldKey(e: KeyboardEvent, h: Hold) {
    const k = holdKey(e);
    if (!k) {
      // ほかのキーは何もしない。Tab と、修飾キー付きのキーは、そのまま通す
      if (e.key !== "Tab" && !e.metaKey && !e.ctrlKey && !e.altKey)
        e.preventDefault();
      return;
    }
    e.preventDefault();
    switch (k.kind) {
      case "move":
        if (activeCol() === "ws") {
          const to = props.rows[moveRow(index(), k.to, props.rows.length)];
          // 別のワークスペースへ移ったときだけ、入る位置を決め直す（別なら一番後ろ、元のワークスペースなら元の位置）
          if (to && to.gws !== sel()) {
            select(to.gws);
            hold.setPos(startPos(h, to.gws, to.tabs.items));
          }
        } else
          hold.setPos(
            stepPos(
              hold.pos(),
              k.to,
              without(selected()?.tabs.items ?? [], h.tab.key).length,
            ),
          );
        break;
      // 列を移るだけでは、入る位置は変えない
      case "col":
        if (k.to === "ws") toWs();
        else toTabs();
        break;
      case "drop":
        dropHold(h);
        break;
      case "cancel":
        cancelHold(h);
        break;
    }
  }

  /** 効いている列の、上から n 番目の行を開く（Enter と同じ）。その行が無ければ何もしない */
  function openNumber(n: number) {
    if (activeCol() === "ws") {
      const r = props.rows[n - 1];
      if (r) openRow(r);
      return;
    }
    const r = selected();
    const t = r?.tabs.items[n - 1];
    if (r && t) openTab(r.gws, t.key);
  }

  function onKeyDown(e: KeyboardEvent) {
    // 名前を変える入力欄の中のキーは、入力欄が受ける（j や n を打てるように）
    if (e.target instanceof HTMLInputElement) return;
    const h = hold.held();
    if (h) {
      onHoldKey(e, h);
      return;
    }
    if (asking()) {
      // 聞いている間は y / n / Esc だけ（Esc は、選ぶのではなく問いをやめる）
      takeConfirmKey(e, {
        yes: () => answerAsk(true),
        no: () => answerAsk(false),
      });
      return;
    }
    const k = switcherKey(e);
    if (!k) return;
    e.preventDefault();
    const inTabs = activeCol() === "tab";
    switch (k.kind) {
      case "move":
        if (inTabs) moveTab(k.to);
        else select(props.rows[moveRow(index(), k.to, props.rows.length)]?.gws);
        break;
      case "col":
        if (k.to === "ws") toWs();
        else hideWs();
        break;
      case "go": {
        const r = selected();
        if (!r) break;
        const t = selectedTab();
        if (inTabs && t) props.onTab(r.gws, t.key);
        else if (!inTabs) props.onGo(r);
        break;
      }
      // 並べ替える・名前を変える・閉じる・作る（n）は、効いている列の行に効く（ワークスペースの列ならワークスペース、タブの列ならタブ）。タブを作る（N）は、どちらの列でも
      case "reorder": {
        const r = selected();
        const t = selectedTab();
        if (r && inTabs && t) props.onTabReorder(r.gws, t.key, k.dir);
        else if (r && !inTabs) props.onReorder(r.gws, k.dir);
        break;
      }
      case "new":
        if (inTabs) newTab();
        else startCreate();
        break;
      case "newTab":
        newTab();
        break;
      case "rename": {
        const r = selected();
        const t = selectedTab();
        if (r && inTabs && t) tabActions.start(r.gws, t.key);
        else if (r && !inTabs) startRename(r);
        break;
      }
      case "close": {
        const r = selected();
        const t = selectedTab();
        if (r && inTabs && t) tabActions.close(r.gws, t.key);
        else if (r && !inTabs) startClose(r);
        break;
      }
      // タブの列だけ（ワークスペースの列の m は、何もしない）
      case "hold":
        if (inTabs) startHold();
        break;
      case "number":
        openNumber(k.n);
        break;
      case "cancel":
        props.onCancel();
        break;
      // 効いている列のキーを先に、もう片方の列のキーを後に出す
      case "help":
        openKeyList(
          inTabs ? ["switcherTabs", "switcher"] : ["switcher", "switcherTabs"],
        );
        break;
    }
  }

  /** つかむ所を押した。左の一覧の行を、真ん中の高さで比べて、落とした先の行の前へ動かす。 */
  function grab(e: PointerEvent, gws: string) {
    const el = list;
    if (hold.held() || !el) return;
    startDrag(e, {
      scroller: el,
      self: gws,
      rows: () =>
        [...el.querySelectorAll<HTMLElement>("li.switch-row[data-gws]")].map(
          (r) => ({ key: r.dataset.gws!, el: r, ref: r }),
        ),
      onDrop: (before) => props.onDrop(gws, before),
    });
  }

  /**
   * 右のタブの行のつかむ所を押した。左の行の上へ来たら、その行を選んで右の列を替える。やめたら、つかんだときのワークスペースを選び直す。
   * 落としたあとは、落とした先のワークスペースを選んだままにする（移した結果が見える）。
   */
  function grabTab(e: PointerEvent, key: string) {
    if (hold.held()) return;
    const from = selected()?.gws;
    const row = (e.currentTarget as HTMLElement).closest<HTMLElement>(
      "li.tab-row",
    );
    if (from === undefined || !row || !list || !right) return;
    startTabDrag(e, {
      row,
      self: key,
      left: list,
      right,
      shown: () => selected()?.gws,
      onOver: select,
      onDrop: (gws, before) => {
        props.onTabMove(key, gws, before);
        // 落としたタブを選んだまま、タブの列へ（移した結果が見える）
        pickTab(key);
      },
      onCancel: () => select(from),
    });
  }

  /** Key footer を決める、今の状態（キーを受ける判定の順と同じ。つかんでいる → 名前を打っている → 確かめている → 列） */
  const footerState = (): SwitcherState => {
    if (hold.held()) return { mode: "hold" };
    if (editing() || creating() || tabActions.editing())
      return { mode: "typing" };
    if (asking()) return { mode: "confirm" };
    if (activeCol() === "tab" && selectedTab())
      return { mode: "tab", wsShown: wsShown() };
    return {
      mode: "ws",
      hasWs: selected() !== undefined,
      hasTabs: tabs().length > 0,
    };
  };

  return {
    rows: () => props.rows,
    index,
    selected,
    editing,
    asking,
    creating,
    activeCol,
    wsShown,
    selectedTab,
    /** 番号を出して、番号のキーが効く列（名前を打っている間・確かめている間・つかんでいる間は無し） */
    numbered: () => {
      const m = footerState().mode;
      return m === "tab" || m === "ws" ? activeCol() : undefined;
    },
    toWs,
    toTabs,
    hold,
    heldItems,
    tabActions,
    newTab,
    pressTitle,
    pressRow,
    openRow,
    openTab,
    startRename,
    startClose,
    answerAsk,
    startCreate,
    submitCreate,
    cancelCreate(byKey: boolean) {
      setCreating(undefined);
      if (byKey) focusList();
    },
    submitRename,
    cancelRename(byKey: boolean) {
      setEditing(undefined);
      if (byKey) focusList();
    },
    cancelTabRename(byKey: boolean) {
      tabActions.stop();
      if (byKey) focusList();
    },
    grab,
    grabTab,
    onKeyDown,
    focusList,
    footerState,
    /** aria-activedescendant（キーで選んでいる行の id） */
    activeId: () =>
      activeCol() === "tab"
        ? tabId(hold.held()?.tab.key ?? selectedTab()?.key ?? "")
        : selected()
          ? rowId(index())
          : undefined,
    bindList: (el: HTMLUListElement | undefined) => (list = el),
    bindTabs: (el: HTMLElement | undefined) => (right = el),
    bindRoot: (el: HTMLElement | undefined) => (root = el),
  };
}
