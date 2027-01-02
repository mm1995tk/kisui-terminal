// Workspace band。帯 1 つ（BandItem）と、そのヘッダー（BandHeader・EmptyHeader）。
import { createEffect, For, on, Show, type JSX } from "solid-js";

import { T } from "../../../../i18n/index.ts";
import type { Row } from "../../../../features/workspaces/rows.ts";
import {
  tabToReveal,
  type TabsSnapshot,
} from "../../../../features/workspaces/tab_scroll.ts";
import { appSideShown, type Handlers } from "../handlers.ts";
import { tabId } from "../switcher/create_switcher.ts";
import { numberAt } from "../switcher/switcher-key.ts";
import { askedIn } from "../../../../features/workspaces/close_ask.ts";
import { closeLossText } from "../../../modules/closing/close_loss_text.ts";
import { ConfirmBelow } from "#support/ui/components/confirm/confirm.tsx";
import { Panes } from "../panes.tsx";
import { leaderKeyName } from "../../../../features/commands/commands.ts";
import { IS_MAC } from "../../../../features/commands/gui_keys.ts";
import { screenPoint } from "../../css_zoom.ts";
import { ICON } from "../icons.ts";
import { Nf } from "./parts.tsx";
import { InlineInput } from "#support/ui/components/input/input.tsx";
import { grabTab, TabRow } from "./tab_row.tsx";

// Workspace band 1 つ。ヘッダー（BandHeader）と、中のタブの行（tab_row.tsx）、その下の部分（../panes.tsx。Pane の App が出すもの）。

/**
 * タブの段の中で、足したタブ・出しているタブが替わったタブが見える所までスクロールする（見せるタブの決め方は tab_scroll.ts の tabToReveal）。
 */
function revealTabs(
  rows: () => HTMLElement | undefined,
  now: () => TabsSnapshot,
): void {
  createEffect(
    on(now, (cur, prev) => {
      const key = tabToReveal(prev, cur);
      if (!key) return;
      for (const el of rows()?.querySelectorAll<HTMLElement>("li.tab-row") ??
        []) {
        if (el.dataset.key === key) {
          el.scrollIntoView({ block: "nearest" });
          return;
        }
      }
    }),
  );
}

/** 帯 1 つ（ヘッダーとコンテンツ）。 */
export function BandItem(props: Handlers & { row: Row }): JSX.Element {
  const b = () => props.row.band;
  const tabs = () => props.row.tabs;
  /** ヘッダーのボタン。選んでいる間は、同じ操作を Workspace switcher に渡す（名前を押すとやめる、「+」は空のタブを足す） */
  const headerActions = (): Partial<Handlers> => {
    const p = switcher();
    if (!p) return {};
    return {
      onSwitch: p.pressTitle,
      onAddTab: p.newTab,
      onRenameWorkspace: () => p.startRename(props.row),
      onClose: () => p.startClose(props.row),
      onBandMenu: undefined,
    };
  };
  // この帯の名前をその場で変えているときだけ、その内容
  const editing = () => {
    const r = props.renaming;
    return r && r.gws === props.row.gws ? r : undefined;
  };
  // Pane の App が出すものがある間は、段に分ける（#284）
  const sections = () =>
    appSideShown(props, b().focused || props.switcher !== undefined);
  // サイドバーの中で選んでいる間（リーダーの t・w）は、行の操作は Workspace switcher が受ける
  const switcher = () => props.switcher;
  /** 出すタブの行。タブをつかんで移している間は、入る位置に入れたもの */
  const items = () => switcher()?.heldItems() ?? tabs().items;
  /** 選んでいる間に名前を変えているタブが key なら、入力欄の状態 */
  const switcherEdit = (key: string) => {
    const e = switcher()?.tabActions.editing();
    return e?.key === key ? e : undefined;
  };
  let tabRows!: HTMLUListElement;
  revealTabs(
    () => tabRows,
    () => ({
      gws: props.row.gws,
      keys: tabs().items.map((t) => t.key),
      shown: tabs().shown,
    }),
  );
  return (
    <li
      class="band-item"
      data-gws={props.row.gws}
      style={{ "--machine-color": props.row.color }}
      data-focused={b().focused ? "" : undefined}
      data-sections={sections() ? "" : undefined}
      data-health={props.row.health}
    >
      <BandHeader {...props} {...headerActions()} editing={editing()} />
      {/* 断られた理由は、帯の下に流れで置く（下の行が押し下がる）。重ねると、箱の overflow: clip（#170）で切り取られる */}
      <Show when={editing()?.error}>
        {(e) => (
          <div class="band-rename-error" role="alert">
            {e()}
          </div>
        )}
      </Show>
      <Show when={!switcher() && askedIn(props.asking, props.row.gws)}>
        {(a) => (
          <div class="band-ask">
            <ConfirmBelow
              ask={T("confirm.close")}
              label={T("confirm.closeLabel", { name: a().name })}
              note={closeLossText(a().losses)}
              yes={T("confirm.keys.close")}
              no={T("confirm.keys.no")}
              takeFocus
              onYes={() => props.onAskAnswer?.(true)}
              onNo={() => props.onAskAnswer?.(false)}
              onLeave={() => props.onAskLeave?.()}
            />
          </div>
        )}
      </Show>
      <ul
        class="tab-rows"
        ref={tabRows}
        aria-label={T("sidebar.tabsOf", { title: b().title })}
      >
        {/* 行はタブのキーで対応づける。タブの行のデータは、マシンの状態・フォルダ・ページの題などが変わるたびに作り直されるので、
            データのオブジェクトで対応づけると、名前を打っている入力欄ごと作り直されてしまう */}
        <For each={items().map((t) => t.key)}>
          {(key, i) => (
            <Show when={items().find((t) => t.key === key)}>
              {(t) => (
                <TabRow
                  t={t()}
                  shown={tabs().shown === key}
                  current={tabs().shown === key && tabs().focused}
                  id={switcher() ? tabId(key) : undefined}
                  selected={
                    !switcher()?.hold.held() &&
                    switcher()?.selectedTab()?.key === key
                  }
                  held={switcher()?.hold.held()?.tab.key === key}
                  number={
                    switcher()?.numbered() === "tab" ? numberAt(i()) : undefined
                  }
                  onTab={() =>
                    (switcher()?.openTab ?? props.onTab)?.(props.row.gws, key)
                  }
                  onClose={() =>
                    (switcher()?.tabActions.close ?? props.onTabClose)?.(
                      props.row.gws,
                      key,
                    )
                  }
                  onRename={
                    props.onTabRename
                      ? () =>
                          (switcher()?.tabActions.start ?? props.onTabRename)?.(
                            props.row.gws,
                            key,
                          )
                      : undefined
                  }
                  onGrab={
                    props.onTabMove
                      ? (e) => {
                          const p = switcher();
                          // 選んでいる間は、左の一覧の、別のワークスペースへも落とせる
                          if (p) p.grabTab(e, key);
                          else grabTab(e, props.row.gws, key, props.onTabMove!);
                        }
                      : undefined
                  }
                  edit={
                    switcher()
                      ? switcherEdit(key)
                      : props.tabRenaming?.gws === props.row.gws &&
                          props.tabRenaming.key === key
                        ? props.tabRenaming
                        : undefined
                  }
                  asking={askedIn(
                    switcher() ? switcher()?.asking() : props.asking,
                    props.row.gws,
                    key,
                  )}
                  askTakesFocus={!switcher()}
                  onAskAnswer={(yes) =>
                    (switcher()?.answerAsk ?? props.onAskAnswer)?.(yes)
                  }
                  onAskLeave={() => props.onAskLeave?.()}
                  onRenameSubmit={(name) =>
                    (
                      switcher()?.tabActions.submit ?? props.onTabRenameSubmit
                    )?.(name)
                  }
                  onRenameCancel={(byKey) =>
                    (switcher()?.cancelTabRename ?? props.onTabRenameCancel)?.(
                      byKey,
                    )
                  }
                />
              )}
            </Show>
          )}
        </For>
        <Show when={switcher() && items().length === 0}>
          <li class="switcher-no-tabs">{T("switcher.noTabs")}</li>
        </Show>
      </ul>
      <Show when={sections()}>
        <Panes {...props} />
      </Show>
    </li>
  );
}

// Workspace band のヘッダー（名前と切り替え・「+」・鉛筆・✕）。名前をその場で変える入力欄と、フォーカスしているワークスペースが無いときのヘッダーも持つ。

/**
 * 名前をその場で変える入力欄（Enter で onRenameSubmit、Esc・フォーカスが外れたら onRenameCancel）。
 * 入力欄はボタンの中に置けないので、名前を変えている間は、フォーカスを移すボタンの所がこの div になる。
 * 断られた理由は、帯の高さが変わらないよう、帯の下に出す（BandItem）。
 */
function BandRenameInput(
  props: Handlers & { edit: NonNullable<Handlers["renaming"]> },
): JSX.Element {
  return (
    <div class="band-main">
      <InlineInput
        value={props.edit.current}
        label={T("sidebar.nameLabel")}
        placeholder={T("sidebar.namePlaceholder", { auto: props.edit.auto })}
        invalid={!!props.edit.error}
        onSubmit={(name) => props.onRenameSubmit?.(name)}
        onCancel={(byKey) => props.onRenameCancel?.(byKey)}
      />
    </div>
  );
}

/**
 * フォーカスしているワークスペースが無いとき（1 つも無いときなど）のヘッダー。Workspace switcher を開くボタンと、「+ ワークスペースを作る」だけを置く。
 * ワークスペースが 1 つも無ければ、そのボタンは出さない（開いても何も無い）。
 */
export function EmptyHeader(props: {
  onSwitch?: () => void;
  onNew?: () => void;
  total: number;
}): JSX.Element {
  return (
    <div class="sidebar-empty">
      <Show when={props.total > 0 && props.onSwitch}>
        <button
          type="button"
          class="band-btn-wide band-switch"
          aria-haspopup="dialog"
          title={switchTip()}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => props.onSwitch?.()}
        >
          <span class="band-title">{T("sidebar.noFocus")}</span>
          <SwitchIcon />
        </button>
      </Show>
      <button
        type="button"
        class="new-workspace"
        onClick={() => props.onNew?.()}
      >
        <svg
          width="16"
          height="16"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          aria-hidden="true"
        >
          <path d="M12 5v14M5 12h14" />
        </svg>
        {T("sidebar.newWorkspace")}
      </button>
    </div>
  );
}

/** 切り替えのボタンのツールチップ：「Switch workspace」と、Dialog を開くキー（リーダーの後の w。#296） */
function switchTip(): string {
  return T("sidebar.switchWorkspace", { leader: leaderKeyName(IS_MAC) });
}

/** 切り替えのボタンの印：双方向の矢印（⇄。GitHub のダッシュボードの切り替えと同じ印） */
function SwitchIcon(): JSX.Element {
  return (
    <svg
      class="band-swap"
      width="14"
      height="14"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path d="M2 5.5h11M10.5 3l2.5 2.5-2.5 2.5M14 10.5H3M5.5 8 3 10.5 5.5 13" />
    </svg>
  );
}

/**
 * 帯のヘッダー（名前と切り替え・「+」・鉛筆・✕）。上に固定する。
 * 名前のボタンは、押すと Workspace switcher を開く（名前の右に ⇄。名前から ⇄ までが 1 つのボタンで、右の「+」・鉛筆・✕とは線で区切る）。
 * ヘッダーは行にして、ボタンを並べる。名前を変えている間は、名前のボタンの所が入力欄の div になる（ボタンの中に入力欄もボタンも置けない）。
 */
function BandHeader(
  props: Handlers & {
    row: Row;
    editing: Handlers["renaming"];
  },
): JSX.Element {
  const b = () => props.row.band;
  const editing = () => props.editing ?? undefined;
  return (
    <div class="band-slot" data-sticky="top">
      <div
        class="band"
        aria-current="true"
        title={b().root || undefined}
        onContextMenu={(e) => {
          if (!props.onBandMenu) return;
          e.preventDefault();
          // zoom-outside: 右クリックのメニュー（.popup-menu）は .sidebar の外に出るので、画面の値のまま渡す
          const { x, y } = screenPoint(e);
          props.onBandMenu(props.row.gws, x, y);
        }}
      >
        <Show
          when={editing()}
          fallback={
            <button
              type="button"
              class="band-main band-switch"
              aria-haspopup="dialog"
              aria-label={T("sidebar.switchWorkspaceFrom", {
                title: b().title,
              })}
              title={switchTip()}
              // 押してもキーを奪わない（閉じたときに、キーを開く前の所へ戻せるように）
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => props.onSwitch?.()}
            >
              <span class="band-title">{b().title}</span>
              <SwitchIcon />
            </button>
          }
        >
          {(r) => <BandRenameInput {...props} edit={r()} />}
        </Show>
        <Show when={props.onAddTab}>
          <button
            type="button"
            class="band-btn band-add"
            aria-label={T("sidebar.addTabTo", { title: b().title })}
            title={T("sidebar.addTab")}
            onClick={() => props.onAddTab?.(props.row.gws)}
          >
            <Nf c={ICON.plus} />
          </button>
        </Show>
        <button
          type="button"
          class="band-btn band-close band-edit"
          data-off={props.onRenameWorkspace && !editing() ? undefined : ""}
          aria-label={T("sidebar.renameBand", { title: b().title })}
          title={T("sidebar.rename")}
          onClick={() => props.onRenameWorkspace?.(props.row.gws)}
        >
          <Nf c={ICON.pencil} />
        </button>
        <button
          type="button"
          class="band-btn band-close"
          data-off={props.onClose ? undefined : ""}
          aria-label={T("sidebar.closeBand", { title: b().title })}
          title={T("sidebar.closeWorkspace")}
          onClick={() => props.onClose?.(props.row.gws)}
        >
          <Nf c={ICON.close} />
        </button>
      </div>
    </div>
  );
}
