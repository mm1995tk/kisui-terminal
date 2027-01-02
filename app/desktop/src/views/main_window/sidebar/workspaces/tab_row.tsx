// ワークスペースの中のタブの行（ターミナルのタブ・ブラウザのタブ・DB のタブ）。サイドバーの帯が使う（Workspace switcher を開いている間も、同じ行）。
import { T } from "../../../../i18n/index.ts";
import { createMemo, Show, type JSX } from "solid-js";

import type { TabItem } from "../../../../features/workspaces/rows.ts";
import type { Health } from "../../../../features/workspaces/machine_bands.ts";
import {
  tabMark,
  type TabMark,
} from "../../../../features/workspaces/tab_mark.ts";
import { startDrag } from "../drag.ts";
import type { Handlers } from "../handlers.ts";
import { ICON } from "../icons.ts";
import { Grip, Nf, RowNumber, titleIfClipped } from "./parts.tsx";
import type { CloseAsk } from "../../../../features/workspaces/close_ask.ts";
import { closeLossText } from "../../../modules/closing/close_loss_text.ts";
import { ConfirmBelow } from "#support/ui/components/confirm/confirm.tsx";
import { InlineInput } from "#support/ui/components/input/input.tsx";

const healthLabel = (h: Health): string => T(`health.${h}`);

/** 一覧にいまある帯（li.band-item）。上から順。 */
const bandElements = (scroller: HTMLElement): HTMLElement[] => [
  ...scroller.querySelectorAll<HTMLElement>("li.band-item[data-gws]"),
];

/** タブの行のつかむ所を押した。同じ帯の中のタブの行だけを相手にする（別の帯には落とせない）。 */
export function grabTab(
  e: PointerEvent,
  gws: string,
  key: string,
  onMove: NonNullable<Handlers["onTabMove"]>,
) {
  const nav = (e.currentTarget as HTMLElement).closest<HTMLElement>(
    "nav.sidebar",
  );
  if (!nav) return;
  // 3 段のときは、タブの段がスクロールする
  const scroller =
    (nav.hasAttribute("data-sections")
      ? nav.querySelector<HTMLElement>(".tab-rows")
      : null) ?? nav;
  startDrag(e, {
    scroller,
    self: key,
    confine: true,
    // 帯もタブの行も、描き直されて作り直されることがあるので、そのたびに一覧から引き直す
    rows: () => {
      const band = bandElements(nav).find((el) => el.dataset.gws === gws);
      return [
        ...(band?.querySelectorAll<HTMLElement>(
          ":scope > ul.tab-rows > li.tab-row[data-key]",
        ) ?? []),
      ].map((el) => ({
        key: el.dataset.key!,
        el,
        ref: el.querySelector<HTMLElement>(".tab-line") ?? el,
      }));
    },
    onDrop: (before) => onMove(gws, key, before),
  });
}

/** アイコン（分割か、種類） */
const MARK_ICON: Readonly<Record<TabMark["icon"], string>> = {
  split: ICON.split,
  term: ICON.terminal,
  browser: ICON.globe,
  db: ICON.database,
  empty: ICON.emptyTab,
};

/**
 * タブのアイコン 1 つ。2 つ以上の Pane を並べた Tab は、分割のアイコン。Pane が 1 つなら、種類のアイコン（ブラウザのタブは favicon があればそれ）。
 * 中身のマシンが 1 台なら、そのマシンの色で出し、つながっていないマシンがあれば、すぐ右に丸を 1 つ付ける（マシンの名前は、行のツールチップと、
 * ペインの Dialog で見られる）。どれを出すかは features/workspaces/tab_mark.ts が決める。
 */
function TabIcon(props: { t: TabItem }): JSX.Element {
  const mark = createMemo(() => tabMark(props.t));
  return (
    <>
      <Show
        when={mark().favicon}
        fallback={
          <Nf
            class="tab-icon"
            style={{ "--machine-color": mark().color }}
            c={MARK_ICON[mark().icon]}
          />
        }
      >
        {(src) => <img class="tab-icon tab-favicon" src={src()} alt="" />}
      </Show>
      <Show when={mark().lost}>
        {(lost) => {
          const text = () =>
            lost()
              .machines.map((m) =>
                T("sidebar.machineHealth", {
                  machine: m.name,
                  health: healthLabel(m.health),
                }),
              )
              .join("\n");
          return (
            <span
              class="health"
              data-health={lost().health}
              role="img"
              aria-label={text()}
              title={text()}
            />
          );
        }}
      </Show>
    </>
  );
}

/**
 * ふだんの行のボタンの中身。1 行目にアイコン 1 つと名前。2 行目は、ブラウザのタブは URL、DB のタブは接続の名前、
 * ターミナルのタブは出さない（フォルダの行も git の行も出さない。#550・#564）。
 */
function TabLines(props: { t: TabItem }): JSX.Element {
  const t = () => props.t;
  return (
    <>
      <span class="tab-l1">
        <TabIcon t={t()} />
        <Show when={t().incognito}>
          <span class="tab-incognito">{T("sidebar.incognito")}</span>
        </Show>
        <Show when={t().detached}>
          <span class="tab-detached" title={T("sidebar.detached.tip")}>
            {T("sidebar.detached")}
          </span>
        </Show>
        <Show when={t().mic}>
          <span class="tab-mic" title={T("sidebar.mic.tip")}>
            <span class="tab-mic-dot" />
            {T("sidebar.mic")}
          </span>
        </Show>
        <Show when={t().pageAsk}>
          <span class="tab-page-ask" title={T("sidebar.pageAsk.tip")}>
            {T("sidebar.pageAsk")}
          </span>
        </Show>
        <Show when={t().proxied}>
          <span class="tab-proxied" title={T("sidebar.proxied.tip")}>
            {T("sidebar.proxied")}
          </span>
        </Show>
        <span class="tab-title">{t().title}</span>
      </span>
      <Show when={t().path}>
        <span class="tab-l2">
          <Nf c={t().kind === "db" ? ICON.plug : ICON.link} />
          <span class="tab-text" {...titleIfClipped(t().path)}>
            {t().path}
          </span>
        </span>
      </Show>
    </>
  );
}

/** 名前を変えている行の中身。1 行目の名前の所が、その場の入力欄になる。 */
function TabRenameLine(props: {
  t: TabItem;
  edit: { current: string; auto: string; error?: string };
  onSubmit: (name: string) => void;
  onCancel: (byKey: boolean) => void;
}): JSX.Element {
  return (
    <div class="tab-main">
      <span class="tab-l1">
        <TabIcon t={props.t} />
        <InlineInput
          value={props.edit.current}
          label={T("sidebar.tabNameLabel")}
          placeholder={T("sidebar.namePlaceholder", { auto: props.edit.auto })}
          error={props.edit.error}
          onSubmit={props.onSubmit}
          onCancel={props.onCancel}
        />
      </span>
    </div>
  );
}

/**
 * タブの行 1 つ（ターミナルのタブもブラウザのタブも）。ふだんは TabLines を行のボタンに入れ、名前を変えている間（edit を渡したとき）は TabRenameLine を出す。
 * 入力欄はボタンの中に置けないので、名前を変えている間は、行のボタンの代わりに div になる。
 * 鉛筆と ✕ は、1 行目の右に場所を空けておき、出ているときだけ見せる（選んでも行の高さが変わらないように）。
 */
export function TabRow(props: {
  t: TabItem;
  /** そのワークスペースで出しているタブか */
  shown: boolean;
  /** 出しているタブで、そのワークスペースにフォーカスしているか（強く光らせる） */
  current: boolean;
  onTab: () => void;
  /** Workspace switcher で、キーで選んでいる行か（印は switcher.css） */
  selected?: boolean;
  /** Workspace switcher で、キーでつかんで移しているタブか（印は switcher.css） */
  held?: boolean;
  /** Workspace switcher で、行の右に出す番号（押すとその行へ移るキー）。マウスを乗せると、番号の代わりに鉛筆と ✕ を出す */
  number?: number;
  /** li の id（Workspace switcher の aria-activedescendant が指す） */
  id?: string;
  /** 省くと ✕ を出さない */
  onClose?: () => void;
  onRename?: () => void;
  /** つかむ所を押した（ドラッグで並べ替える）。省くと動かせない */
  onGrab?: (e: PointerEvent) => void;
  /** 名前を変えているなら、入力欄の初めの値・空にしたときの名前・断られた理由 */
  edit?: { current: string; auto: string; error?: string };
  onRenameSubmit?: (name: string) => void;
  onRenameCancel?: (byKey: boolean) => void;
  /** 閉じてよいかを、この行で聞いているなら、その問い（行のすぐ下に出す） */
  asking?: CloseAsk;
  /** 問いが自分でフォーカスを取って y・n を受けるか（キーを受ける一覧が無いサイドバー） */
  askTakesFocus?: boolean;
  onAskAnswer?: (yes: boolean) => void;
  onAskLeave?: () => void;
}): JSX.Element {
  const t = () => props.t;
  return (
    <li
      id={props.id}
      class="tab-row"
      data-key={t().key}
      data-kind={t().kind}
      data-health={t().health}
      data-detached={t().detached ? "" : undefined}
      data-shown={props.shown ? "" : undefined}
      data-current={props.current ? "" : undefined}
      data-selected={props.selected ? "" : undefined}
      data-numbered={props.number !== undefined ? "" : undefined}
      data-held={props.held ? "" : undefined}
      data-confirming={props.asking ? "" : undefined}
    >
      <div class="tab-line">
        <Grip onGrab={props.onGrab} />
        <Show
          when={props.edit}
          fallback={
            <button
              type="button"
              class="tab-main"
              title={t().tip || undefined}
              aria-current={props.current ? "page" : undefined}
              onClick={() => props.onTab()}
            >
              <TabLines t={t()} />
            </button>
          }
        >
          {(edit) => (
            <TabRenameLine
              t={t()}
              edit={edit()}
              onSubmit={(name) => props.onRenameSubmit?.(name)}
              onCancel={(byKey) => props.onRenameCancel?.(byKey)}
            />
          )}
        </Show>
        <Show when={props.number}>{(n) => <RowNumber n={n()} />}</Show>
        <div class="tab-actions">
          <button
            type="button"
            class="band-btn band-close tab-edit"
            data-off={props.onRename ? undefined : ""}
            aria-label={T("sidebar.renameTabLabel", { title: t().title })}
            title={T("sidebar.renameTab")}
            onClick={() => props.onRename?.()}
          >
            <Nf c={ICON.pencil} />
          </button>
          <button
            type="button"
            class="band-btn band-close tab-close"
            data-off={t().closable && props.onClose ? undefined : ""}
            aria-label={T(
              t().incognito
                ? "sidebar.closeTabLabelIncognito"
                : "sidebar.closeTabLabel",
              { title: t().title },
            )}
            title={T("sidebar.closeTab")}
            onClick={() => props.onClose?.()}
          >
            <Nf c={ICON.close} />
          </button>
        </div>
      </div>
      <Show when={props.asking}>
        {(a) => (
          <ConfirmBelow
            ask={T("confirm.close")}
            label={T("confirm.closeLabel", { name: a().name })}
            note={closeLossText(a().losses)}
            yes={T("confirm.keys.close")}
            no={T("confirm.keys.no")}
            takeFocus={props.askTakesFocus}
            onYes={() => props.onAskAnswer?.(true)}
            onNo={() => props.onAskAnswer?.(false)}
            onLeave={() => props.onAskLeave?.()}
          />
        )}
      </Show>
    </li>
  );
}
