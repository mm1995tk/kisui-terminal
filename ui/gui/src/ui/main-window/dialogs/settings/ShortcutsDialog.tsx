// Shortcut の Dialog（設定の Dialog の「Shortcut」の行から、その上に出す）。既定の Shortcut と、設定で足したもの（[gui.shortcuts]）を並べ、
// 足す（a：キーを押して、操作を選ぶ）・操作を変える（Enter）・消す（d）を行う。書くのは config.local.toml だけ（書くのは呼んだ側）。
// 既定の Shortcut を消すと、config.local.toml に "キー" = "none" と書く。もう一度 d で戻る。config.toml に書いてある Shortcut は、消せない（操作は変えられる）。
import { createMemo, createSignal, For, Show, type JSX } from "solid-js";

import type { ListedShortcut } from "../../../../features/commands/commands.ts";
import type { KeyLike } from "../../../../features/commands/guiKeys.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
import { placeItem } from "../../../../features/commands/placeKeys.ts";
import { moveRow } from "../../../../features/sessions/machineList.ts";
import { shortcutsKey } from "../../../../features/settings/keys.ts";
import { T } from "../../../../i18n/index.ts";
import { Badge } from "#ui-kit/components/badge/Badge.tsx";
import {
  CardBody,
  CardError,
  CardText,
  CardTitle,
  ModalCard,
} from "#ui-kit/components/card/Card.tsx";
import { Input } from "#ui-kit/components/input/Field.tsx";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import { Kbd } from "#ui-kit/components/key-guide/KeyHints.tsx";
import { createScrollSelected } from "#ui-kit/behaviors/scrollSelected.ts";
import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";
import styles from "./SettingsDialog.module.css";

const LOCAL = 1;

/** Shortcut の Dialog。 */
export function ShortcutsDialog(props: {
  shortcuts: readonly ListedShortcut[];
  commands: readonly { command: string; label: string }[];
  /** 押したキーを、設定に書く書き方にする（features/commands/commands.ts の writeKey） */
  writeKey: (e: KeyLike) => { key: string; error?: string } | null;
  /** config.local.toml に書く（command が null なら消す）。書けなかったら理由を返す */
  onWrite: (key: string, command: string | null) => Promise<string | undefined>;
  onCancel: () => void;
}): JSX.Element {
  const [index, setIndex] = createSignal(0);
  /** キーを押すのを待っている（断られたら、押したキーと理由） */
  const [pressing, setPressing] = createSignal<{
    key?: string;
    error?: string;
  }>();
  /** 操作を選んでいるキー */
  const [choosing, setChoosing] = createSignal<string>();
  const [note, setNote] = createSignal<string>();
  let list: HTMLUListElement | undefined;
  createScrollSelected(
    () => index(),
    (i) => list?.children[i],
  );
  const selected = () => props.shortcuts[index()];

  async function write(key: string, command: string | null) {
    const error = await props.onWrite(key, command);
    setNote(error);
    const at = props.shortcuts.findIndex((s) => s.key === key);
    if (at >= 0) setIndex(at);
    else setIndex(Math.min(index(), props.shortcuts.length - 1));
    list?.focus();
  }

  function remove(s: ListedShortcut) {
    if (s.source === LOCAL) void write(s.key, null);
    else if (s.source === undefined) void write(s.key, "none");
    else setNote(T("settings.shortcuts.fixed"));
  }

  /** 選んでいる Shortcut の d の名前：既定のものは止め、止めたものは戻し、足したものは消す */
  const removeLabel = () => {
    const s = selected();
    if (s?.source === undefined) return T("settings.shortcuts.keys.off");
    return s.command === "none"
      ? T("settings.keys.reset")
      : T("settings.shortcuts.keys.remove");
  };

  function onKeyDown(e: KeyboardEvent) {
    if (pressing()) {
      if (e.key === "Escape" && !e.ctrlKey && !e.metaKey && !e.altKey) {
        e.preventDefault();
        setPressing(undefined);
        return;
      }
      const w = props.writeKey(e);
      if (!w) return;
      e.preventDefault();
      e.stopPropagation();
      if (w.error) setPressing(w);
      else {
        setPressing(undefined);
        setChoosing(w.key);
      }
      return;
    }
    const k = shortcutsKey(e);
    if (!k) return;
    e.preventDefault();
    setNote(undefined);
    const s = selected();
    switch (k.kind) {
      case "move":
        return setIndex(moveRow(index(), k.to, props.shortcuts.length));
      case "choose":
        if (s) setChoosing(s.key);
        return;
      case "add":
        return setPressing({});
      case "remove":
        if (s) remove(s);
        return;
      case "help":
        openKeyList("shortcuts");
    }
  }

  return (
    <ModalCard
      label={T("settings.shortcuts.title")}
      width={640}
      behind={choosing() !== undefined}
      closeOnOutside
      onCancel={props.onCancel}
      header={<CardTitle>{T("settings.shortcuts.title")}</CardTitle>}
      status={
        <Show
          when={pressing()}
          fallback={
            <Show when={note()}>
              {(n) => <CardError role="alert">{n()}</CardError>}
            </Show>
          }
        >
          {(p) => (
            <>
              <CardText role="status">{T("settings.shortcuts.press")}</CardText>
              <Show when={p().error}>
                <CardError role="alert">{`${p().key}: ${p().error}`}</CardError>
              </Show>
            </>
          )}
        </Show>
      }
      footer={
        <KeyFooter
          rows={
            pressing()
              ? [
                  {
                    title: T("settings.foot.typing"),
                    items: [
                      { keys: ["Esc"], label: T("settings.keys.cancel") },
                    ],
                  },
                ]
              : [
                  {
                    title: T("settings.shortcuts.foot.selected"),
                    items: [
                      placeItem(
                        "shortcuts",
                        "Enter",
                        T("settings.keys.change"),
                      ),
                      // config.toml に書いてあるものは、消せない
                      ...(selected()?.source === LOCAL ||
                      selected()?.source === undefined
                        ? [placeItem("shortcuts", "d", removeLabel())]
                        : []),
                    ],
                  },
                  {
                    title: T("settings.shortcuts.foot.list"),
                    items: [
                      placeItem(
                        "shortcuts",
                        "a",
                        T("settings.shortcuts.keys.add"),
                      ),
                    ],
                  },
                ]
          }
        />
      }
    >
      <ul
        class={`card-rows ${styles.rows}`}
        tabIndex={0}
        role="listbox"
        aria-label={T("settings.shortcuts.list")}
        data-takes-keys={pressing() ? "" : undefined}
        onKeyDown={onKeyDown}
        ref={(el) => {
          list = el;
          queueMicrotask(() => el.focus());
        }}
      >
        <For each={props.shortcuts}>
          {(s, i) => (
            <li
              class={`card-row ${styles.row}`}
              role="option"
              aria-selected={index() === i() ? "true" : "false"}
              onClick={() => {
                setNote(undefined);
                setIndex(i());
              }}
              onDblClick={() => setChoosing(s.key)}
            >
              <span class={styles.key}>
                <Kbd>{s.key}</Kbd>
              </span>
              <span
                class="card-row-name"
                classList={{ [styles.off!]: s.command === "none" }}
              >
                {s.label}
              </span>
              <Show when={s.command === "none"}>
                <span class="card-row-state">
                  {T("settings.shortcuts.off")}
                </span>
              </Show>
              <span class={styles.file}>
                <Show when={s.source === LOCAL}>
                  <Badge kind="active">{T("settings.changed")}</Badge>
                </Show>
              </span>
            </li>
          )}
        </For>
      </ul>
      <Show when={choosing()}>
        {(key) => (
          <CommandPicker
            shortcut={key()}
            now={props.shortcuts.find((s) => s.key === key())}
            commands={props.commands}
            onChoose={(command) => {
              const k = key();
              setChoosing(undefined);
              void write(k, command);
            }}
            onCancel={() => setChoosing(undefined)}
          />
        )}
      </Show>
    </ModalCard>
  );
}

/** Shortcut で行う操作を選ぶ Dialog。字で絞り込み、↓ ↑（Ctrl+J・Ctrl+K）で選び、Enter で決める。 */
function CommandPicker(props: {
  shortcut: string;
  now: ListedShortcut | undefined;
  commands: readonly { command: string; label: string }[];
  onChoose: (command: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const [filter, setFilter] = createSignal("");
  const [index, setIndex] = createSignal(0);
  let list: HTMLUListElement | undefined;
  const found = createMemo(() => {
    const words = filter().toLowerCase().split(/\s+/).filter(Boolean);
    return props.commands.filter((c) => {
      const s = `${c.label} ${c.command}`.toLowerCase();
      return words.every((w) => s.includes(w));
    });
  });
  createScrollSelected(
    () => index(),
    (i) => list?.children[i],
  );
  return (
    <ModalCard
      label={T("settings.shortcuts.choose", { key: props.shortcut })}
      onCancel={props.onCancel}
      header={
        <CardTitle>
          {T("settings.shortcuts.choose", { key: props.shortcut })}
        </CardTitle>
      }
      footer={
        <KeyFooter
          note={
            <Show when={props.now && props.now.command !== "none" && props.now}>
              {(n) => (
                <CardText role="status">
                  {T("settings.shortcuts.replaces", {
                    key: props.shortcut,
                    label: n().label,
                  })}
                </CardText>
              )}
            </Show>
          }
          rows={[
            {
              title: T("settings.foot.typing"),
              items: [
                { keys: ["Enter"], label: T("settings.keys.save") },
                { keys: ["Esc"], label: T("settings.keys.cancel") },
              ],
            },
          ]}
        />
      }
    >
      <CardBody>
        <Input
          type="text"
          aria-label={T("settings.shortcuts.filter")}
          placeholder={T("settings.shortcuts.filter")}
          autofocus
          onInput={(e) => {
            setFilter(e.currentTarget.value);
            setIndex(0);
          }}
          onKeyDown={(e) => {
            if (isComposingKey(e)) return;
            const down = e.key === "ArrowDown" || (e.ctrlKey && e.key === "j");
            const up = e.key === "ArrowUp" || (e.ctrlKey && e.key === "k");
            if (down || up)
              setIndex(
                moveRow(index(), down ? "next" : "prev", found().length),
              );
            else if (e.key === "Enter") {
              const c = found()[index()];
              if (c) props.onChoose(c.command);
            } else return;
            e.preventDefault();
            e.stopPropagation();
          }}
        />
      </CardBody>
      <Show
        when={found().length > 0}
        fallback={<p class="card-empty">{T("settings.shortcuts.noMatch")}</p>}
      >
        <ul
          class="card-rows"
          role="listbox"
          style={{ height: "320px" }}
          ref={(el) => (list = el)}
        >
          <For each={found()}>
            {(c, i) => (
              <li
                class={`card-row ${styles.row}`}
                role="option"
                aria-selected={index() === i() ? "true" : "false"}
                onClick={() => setIndex(i())}
                onDblClick={() => props.onChoose(c.command)}
              >
                <span class="card-row-name">{c.label}</span>
                <span class="card-row-state card-mono">{c.command}</span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </ModalCard>
  );
}
