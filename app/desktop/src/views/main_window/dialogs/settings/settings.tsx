// 設定の画面。Dialog の並べ方（SettingsDialogs）、設定の Dialog（SettingsDialog）、行の値の部品（SettingControl）。
import {
  createEffect,
  createResource,
  createSignal,
  Show,
  type JSX,
  createMemo,
  For,
} from "solid-js";

import {
  writeKey,
  commandChoices,
} from "../../../../features/commands/shortcuts.ts";
import { IS_MAC } from "../../../../features/commands/gui_keys.ts";
import type { SettingsStore } from "../../../../features/settings/controller.ts";
import { T, type Key } from "../../../../i18n/index.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import {
  placeItem,
  type FooterItem,
} from "../../../../features/commands/place_keys.ts";
import { moveRow } from "../../../../features/sessions/machine_list.ts";
import { settingsKey } from "../../../../features/settings/keys.ts";
import {
  changed,
  readInput,
  sameValue,
  settingSections,
  stepValue,
  valueOf,
  type Setting,
  type SettingId,
  type SettingValue,
  type Written,
  inputText,
} from "../../../../features/settings/settings.ts";
import { Badge } from "#support/ui/components/badge/badge.tsx";
import {
  CardError,
  CardText,
  CardTitle,
  ModalCard,
} from "#support/ui/components/card/card.tsx";
import { takeConfirmKey } from "#support/ui/components/confirm/confirm-key.ts";
import {
  KeyFooter,
  type FooterRow,
  Kbd,
} from "#support/ui/components/key_guide/key_guide.tsx";
import { openKeyList } from "../../../modules/commands/key_list_dialog.tsx";
import { confirmFooter } from "../../../modules/commands/confirm-footer.ts";
import { InlineInput } from "#support/ui/components/input/input.tsx";
import styles from "./settings_dialog.module.css";
import { ShortcutsDialog } from "./shortcuts_dialog.tsx";

// 設定の画面の Dialog を並べる：設定の Dialog と、その「Shortcuts」の行から開く Shortcut の Dialog。開いているかと値は features/settings/ が持つ。
// マシン・キャラクター・DB の接続の Dialog は、もとからあるものを開く（onOpen。page.tsx）。

/** 設定の画面の Dialog。開いていなければ何も出さない。 */
export function SettingsDialogs(props: {
  settings: SettingsStore;
  /** ほかの Dialog で変えるものの、今の様子（行の右に出す） */
  now: {
    machines: () => number;
    /** キャラクターを替えると変わる値（名前を読み直すため） */
    mascot: () => unknown;
    mascotName: () => Promise<string | undefined>;
    dbConnections: () => Promise<number | undefined>;
  };
  /** onOpen で開く Dialog（マシン・キャラクター）を出している */
  covered: boolean;
  onOpen: (dialog: Exclude<OtherDialog, "shortcuts">) => void;
}): JSX.Element {
  // 持ち物は作り直さないので、1 回だけ取り出す
  const { settings } = props;
  const [shortcuts, setShortcuts] = createSignal(false);
  /** ここから開いた Dialog を出している（ほかの所から開いたものは、下に隠れる理由にしない） */
  const [sent, setSent] = createSignal(false);
  createEffect(() => {
    if (!props.covered) setSent(false);
  });
  const [mascot] = createResource(
    () => settings.opened() && [props.now.mascot()],
    () => props.now.mascotName(),
  );
  const [db] = createResource(settings.opened, () => props.now.dbConnections());
  return (
    <Show when={settings.opened()}>
      <SettingsDialog
        written={settings.written()}
        started={settings.started()}
        sounds={settings.sounds()}
        others={{
          shortcuts: T("settings.now.shortcuts", {
            n: settings.addedShortcuts(),
          }),
          machines: T("settings.now.machines", { n: props.now.machines() }),
          mascot: mascot() ?? T("settings.now.none"),
          db: T("settings.now.db", { n: db() ?? 0 }),
        }}
        behind={shortcuts() || (sent() && props.covered)}
        onWrite={settings.write}
        onOpen={(d) => {
          if (d === "shortcuts") return setShortcuts(true);
          props.onOpen(d);
          setSent(true);
        }}
        onRestart={settings.restart}
        onCancel={settings.close}
      />
      <Show when={shortcuts()}>
        <ShortcutsDialog
          shortcuts={settings.shortcuts()}
          commands={commandChoices()}
          writeKey={(e) => writeKey(e, IS_MAC)}
          onWrite={settings.writeShortcut}
          onCancel={() => setShortcuts(false)}
        />
      </Show>
    </Show>
  );
}

// 設定の Dialog（Cmd+,・リーダーの `,`）。左に区画、右に設定の一覧を出し、選んだ設定をその場で変える。変えたものは、すぐに config.local.toml に書く
// （書くのは呼んだ側。書けなかったら理由を返し、入力欄の下か Key footer の上に出す）。config.toml は読むだけ。
// 1 行は、左に名前と説明、右に値の部品（SettingControl。形で変え方が分かる）。config.local.toml に書いてある設定には「変更済み」と元の値を出し、
// d で config.local.toml から消して元に戻す。h・l で前・次の値、Enter で選び直すか字を入れる。1〜4 で区画へ移る（右の一覧はひと続きで、j・k は区画をまたぐ）。
// 再起動しないと効かない設定を変えると、一覧の下に知らせ、R で再起動できる（聞いてから）。
// Shortcut・マシン・キャラクター・DB の接続の行は、Enter でそれぞれの Dialog を開く（呼んだ側）。

/** Enter でほかの Dialog を開く行。 */
type OtherDialog = "shortcuts" | "machines" | "mascot" | "db";

type Row =
  | { kind: "setting"; id: string; name: Key; about: Key; setting: Setting }
  | { kind: "open"; id: OtherDialog; name: Key; about: Key };

const rowId = (id: string) => `settings-row-${id.replaceAll(".", "-")}`;

const open = (id: OtherDialog, name: Key, about: Key): Row => ({
  kind: "open",
  id,
  name,
  about,
});

/** 設定の Dialog。 */
export function SettingsDialog(props: {
  /** 2 つのファイルに書いてある値 */
  written: Partial<Record<SettingId, Written>>;
  /** 起動したときの、再起動しないと効かない設定の値（今の値と違えば、再起動がいると知らせる） */
  started: Partial<Record<SettingId, SettingValue>>;
  sounds: readonly string[];
  /** ほかの Dialog で変えるものの、行の右に出す今の様子 */
  others: Record<OtherDialog, string>;
  /** config.local.toml に書く（null なら、そのキーを消す）。書けなかったら理由を返す */
  onWrite: (
    id: SettingId,
    value: SettingValue | null,
  ) => Promise<string | undefined>;
  /** 開いた Dialog を、上に出している */
  behind?: boolean;
  onOpen: (dialog: OtherDialog) => void;
  onRestart: () => void;
  onCancel: () => void;
}): JSX.Element {
  const sections: { title: Key; rows: Row[] }[] = [
    ...settingSections(props.sounds).map((s) => ({
      title: s.title,
      rows: s.items.map((setting): Row => ({
        kind: "setting",
        id: setting.id,
        name: setting.name,
        about: setting.about,
        setting,
      })),
    })),
    {
      title: "settings.section.others",
      rows: [
        open(
          "shortcuts",
          "settings.name.shortcuts",
          "settings.about.shortcuts",
        ),
        open("machines", "settings.name.machines", "settings.about.machines"),
        open("mascot", "settings.name.mascot", "settings.about.mascot"),
        open("db", "settings.name.db", "settings.about.db"),
      ],
    },
  ];
  const rows = sections.flatMap((s) => s.rows);

  const [index, setIndex] = createSignal(0);
  /** 入力欄を開いている設定と、断られた理由 */
  const [editing, setEditing] = createSignal<{ id: string; error?: string }>();
  const [note, setNote] = createSignal<string>();
  const [asking, setAsking] = createSignal(false);
  let list: HTMLUListElement | undefined;

  const selected = () => rows[index()]!;
  const written = (id: SettingId): Written => props.written[id] ?? {};
  /** 再起動すると新しい値になる設定 */
  const waiting = createMemo(() =>
    rows.flatMap((r) =>
      r.kind === "setting" &&
      r.setting.restart &&
      !sameValue(
        valueOf(r.setting, written(r.setting.id)),
        props.started[r.setting.id] ?? r.setting.fallback,
      )
        ? [r.setting]
        : [],
    ),
  );

  /** 行を選ぶ。区画の最初の行なら、見出しも見えるように動かす */
  function select(i: number, toTop = false) {
    setNote(undefined);
    setAsking(false);
    setIndex(i);
    const row = document.getElementById(rowId(rows[i]!.id));
    const first = sections.some((s) => s.rows[0] === rows[i]);
    if (first)
      row?.previousElementSibling?.scrollIntoView?.({
        block: toTop ? "start" : "nearest",
      });
    if (!toTop) row?.scrollIntoView?.({ block: "nearest" });
  }

  async function write(s: Setting, value: SettingValue | null) {
    const error = await props.onWrite(s.id, value);
    if (editing()) {
      if (error) setEditing({ id: s.id, error });
      else {
        setEditing(undefined);
        list?.focus();
      }
    } else setNote(error);
  }

  function change(r: Row) {
    if (r.kind === "open") return props.onOpen(r.id);
    const s = r.setting;
    if (s.input.type !== "choice") return setEditing({ id: s.id });
    const now = valueOf(s, written(s.id));
    const next =
      stepValue(s, written(s.id), 1) ??
      s.input.values.find((v) => !sameValue(v, now));
    if (next !== undefined) void write(s, next);
  }

  function step(r: Row, by: 1 | -1) {
    if (r.kind !== "setting") return;
    const v = stepValue(r.setting, written(r.setting.id), by);
    if (v !== undefined) void write(r.setting, v);
  }

  function onKeyDown(e: KeyboardEvent) {
    // 入力欄の中のキーは、入力欄が受ける
    if (e.target instanceof HTMLInputElement || isComposingKey(e)) return;
    if (asking()) {
      takeConfirmKey(e, {
        yes: () => {
          setAsking(false);
          props.onRestart();
        },
        no: () => setAsking(false),
      });
      return;
    }
    const k = settingsKey(e);
    if (!k) return;
    e.preventDefault();
    setNote(undefined);
    const r = selected();
    switch (k.kind) {
      case "move":
        return select(moveRow(index(), k.to, rows.length));
      case "choose":
        return change(r);
      case "help":
        return openKeyList("settings");
      case "section":
        return select(rows.indexOf(sections[k.n]!.rows[0]!), true);
      case "step":
        return step(r, k.by);
      case "reset":
        if (r.kind === "setting" && changed(written(r.setting.id)))
          void write(r.setting, null);
        return;
      case "restart":
        if (waiting().length > 0) setAsking(true);
    }
  }

  const footer = (): FooterRow[] => {
    if (asking()) return confirmFooter(T("settings.keys.restart"));
    if (editing())
      return [
        {
          title: T("settings.foot.typing"),
          items: [
            { keys: ["Enter"], label: T("settings.keys.save") },
            { keys: ["Esc"], label: T("settings.keys.cancel") },
          ],
        },
      ];
    const r = selected();
    const type = r.kind === "setting" ? r.setting.input.type : undefined;
    const items: FooterItem[] = [];
    if (type === "choice" || type === "number")
      items.push(
        placeItem("settings", "h l / ← →", T("settings.keys.change"), [
          "h",
          "l",
        ]),
      );
    // Enter の働きは、行の種類で変わる
    if (type !== "choice")
      items.push(
        placeItem(
          "settings",
          "Enter",
          T(
            type === "number"
              ? "settings.keys.type"
              : type === undefined
                ? "settings.keys.open"
                : "settings.keys.edit",
          ),
        ),
      );
    if (r.kind === "setting" && changed(written(r.setting.id)))
      items.push(placeItem("settings", "d", T("settings.keys.reset")));
    if (waiting().length > 0)
      items.push(placeItem("settings", "R", T("settings.keys.restart")));
    return [{ title: T("settings.foot.selected"), items }];
  };

  const restartNote = () =>
    asking()
      ? T("settings.restartAsk")
      : waiting().length > 0
        ? T("settings.pendingAll", {
            names: waiting()
              .map((s) => T(s.name))
              .join(T("settings.nameSep")),
          })
        : undefined;

  return (
    <ModalCard
      label={T("settings.title")}
      width={820}
      behind={props.behind}
      closeOnOutside={!editing()}
      onCancel={props.onCancel}
      header={
        <div class={styles.head}>
          <CardTitle>{T("settings.title")}</CardTitle>
          <span class={styles.lead}>{T("settings.lead")}</span>
        </div>
      }
      status={
        <Show when={note()}>
          {(n) => <CardError role="alert">{n()}</CardError>}
        </Show>
      }
      footer={
        <KeyFooter
          note={
            <Show when={restartNote()}>
              {(n) => <CardText role="status">{n()}</CardText>}
            </Show>
          }
          rows={footer()}
        />
      }
    >
      <div class={styles.panes}>
        <ul class={styles.nav}>
          <For each={sections}>
            {(s, i) => (
              <li
                data-on={s.rows.includes(selected()) ? "" : undefined}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => select(rows.indexOf(s.rows[0]!), true)}
              >
                {T(s.title)}
                <Kbd>{String(i() + 1)}</Kbd>
              </li>
            )}
          </For>
        </ul>
        <ul
          class={`card-rows ${styles.rows}`}
          tabIndex={0}
          role="listbox"
          aria-label={T("settings.list")}
          aria-activedescendant={rowId(selected().id)}
          onKeyDown={onKeyDown}
          ref={(el) => {
            list = el;
            queueMicrotask(() => el.focus());
          }}
        >
          <For each={sections}>
            {(section) => (
              <>
                <li class={styles.section} role="presentation">
                  {T(section.title)}
                </li>
                <For each={section.rows}>
                  {(r) => (
                    <li
                      id={rowId(r.id)}
                      class={`card-row ${styles.row} ${styles.setting}`}
                      role="option"
                      aria-selected={selected() === r ? "true" : "false"}
                      onClick={() => {
                        if (selected() !== r) select(rows.indexOf(r));
                        if (r.kind === "open") change(r);
                      }}
                    >
                      <SettingText
                        row={r}
                        written={
                          r.kind === "setting" ? written(r.setting.id) : {}
                        }
                      />
                      <Show
                        when={r.kind === "setting" ? r.setting : undefined}
                        fallback={
                          <span class={styles.go}>
                            {r.kind === "open" ? props.others[r.id] : ""}
                            {"　›"}
                          </span>
                        }
                      >
                        {(s) => (
                          <SettingControl
                            setting={s()}
                            written={written(s().id)}
                            editing={
                              editing()?.id === r.id ? editing() : undefined
                            }
                            onPick={(v) => void write(s(), v)}
                            onEdit={() => setEditing({ id: r.id })}
                            onSubmit={(typed) => {
                              const v = readInput(s(), typed);
                              if ("error" in v)
                                setEditing({ id: r.id, error: v.error });
                              else void write(s(), v.value);
                            }}
                            onCancelEdit={(byKey) => {
                              setEditing(undefined);
                              if (byKey) list?.focus();
                            }}
                          />
                        )}
                      </Show>
                    </li>
                  )}
                </For>
              </>
            )}
          </For>
        </ul>
      </div>
    </ModalCard>
  );
}

/** 行の左（名前・変更済みの印と元の値・説明）。 */
function SettingText(props: { row: Row; written: Written }): JSX.Element {
  const setting = () =>
    props.row.kind === "setting" ? props.row.setting : undefined;
  const was = (s: Setting) =>
    s.show(props.written.base ?? s.fallback) || T("settings.unset");
  return (
    <span class={styles.text}>
      <span class={styles.name}>
        {T(props.row.name)}
        <Show when={changed(props.written)}>
          <Badge kind="active">{T("settings.changed")}</Badge>
        </Show>
      </span>
      <span class={styles.about}>
        {T(props.row.about)}
        <Show when={setting()?.restart}>
          {`（${T("settings.restartNeeded")}）`}
        </Show>
        <Show when={changed(props.written) ? setting() : undefined}>
          {(s) => (
            <>
              <br />
              {T("settings.was", { value: was(s()) })}
            </>
          )}
        </Show>
      </span>
    </span>
  );
}

// 設定の行の右に出す、値の部品。形で、変え方が分かるようにする。
// - 2 つから選ぶもの：両方を並べ、今の方を塗る
// - 3 つ以上から選ぶもの・数：‹ 値 ›（端では、その向きの印を薄くする）
// - 字で入れるもの：枠の付いた欄。空なら例を薄く出す。変えている間は入力欄になる
// キーは一覧（SettingsDialog）が受ける。ここのボタンはマウス用で、フォーカスは動かさない。

const keepFocus = (e: MouseEvent) => e.preventDefault();

/** 設定 1 つの、値の部品。 */
function SettingControl(props: {
  setting: Setting;
  written: Written;
  /** 入力欄を開いているとき、断られた理由（無ければ空） */
  editing: { error?: string } | undefined;
  onPick: (v: SettingValue) => void;
  onEdit: () => void;
  onSubmit: (typed: string) => void;
  onCancelEdit: (byKey: boolean) => void;
}): JSX.Element {
  const value = () => valueOf(props.setting, props.written);
  const input = () => props.setting.input;
  const pair = () => {
    const i = input();
    return i.type === "choice" && i.values.length === 2 ? i.values : undefined;
  };
  const steps = () => !pair() && ["choice", "number"].includes(input().type);
  const arrow = (by: 1 | -1) => {
    const next = () => stepValue(props.setting, props.written, by);
    return (
      <button
        type="button"
        class={styles.arrow}
        tabIndex={-1}
        aria-hidden="true"
        disabled={next() === undefined}
        onMouseDown={keepFocus}
        onClick={() => {
          const v = next();
          if (v !== undefined) props.onPick(v);
        }}
      >
        {by < 0 ? "‹" : "›"}
      </button>
    );
  };
  return (
    <Show
      when={!props.editing}
      fallback={
        <div class={styles.box} data-editing="">
          <InlineInput
            value={inputText(value())}
            label={T(props.setting.name)}
            placeholder={props.setting.example && T(props.setting.example)}
            error={props.editing?.error}
            onSubmit={props.onSubmit}
            onCancel={props.onCancelEdit}
          />
        </div>
      }
    >
      <Show when={pair()}>
        {(values) => (
          <div class={styles.pair}>
            <For each={values()}>
              {(v) => (
                <button
                  type="button"
                  tabIndex={-1}
                  data-on={sameValue(v, value()) ? "" : undefined}
                  onMouseDown={keepFocus}
                  onClick={() => props.onPick(v)}
                >
                  {props.setting.show(v)}
                </button>
              )}
            </For>
          </div>
        )}
      </Show>
      <Show when={steps()}>
        <div class={styles.stepper}>
          {arrow(-1)}
          <span onClick={() => input().type === "number" && props.onEdit()}>
            {props.setting.show(value())}
          </span>
          {arrow(1)}
        </div>
      </Show>
      <Show when={!pair() && !steps()}>
        <div class={styles.box} onClick={() => props.onEdit()}>
          <Show
            when={props.setting.show(value())}
            fallback={
              <span class={styles.example}>
                {props.setting.example && T(props.setting.example)}
              </span>
            }
          >
            {(v) => <span>{v()}</span>}
          </Show>
        </div>
      </Show>
    </Show>
  );
}
