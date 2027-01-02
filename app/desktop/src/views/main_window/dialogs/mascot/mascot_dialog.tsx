// キャラクターを選ぶ Dialog（リーダーの `c s`）。`mascot/` の中のキャラクターを名前の順に並べ、j / k（矢印）で選び、
// Enter かダブルクリックで決め、Esc かボタンでやめる。使えないキャラクター（`mascot.toml` が読めない）は、
// 理由を付けて並べ、選べない。Dialog のキーはマシンを選ぶ Dialog と同じ（features/sessions/machine_list.ts の pickerKey）。決まりは docs/key-design.md。
import { createScrollSelected } from "#support/ui/behaviors/scroll_selected.ts";
import { T } from "../../../../i18n/index.ts";
import {
  createEffect,
  createResource,
  createSignal,
  For,
  Show,
  type JSX,
} from "solid-js";

import { KeyFooter } from "#support/ui/components/key_guide/key_guide.tsx";
import {
  ModalCard,
  CardBody,
  CardTitle,
  CardText,
} from "#support/ui/components/card/card.tsx";
import { pickOnlyRows } from "../../../../features/commands/place_keys.ts";
import { openKeyList } from "../../../modules/commands/key_list_dialog.tsx";
import {
  moveRow,
  pickerKey,
} from "../../../../features/sessions/machine_list.ts";
import type { MascotListing } from "../../../../features/mascot/mascot.ts";

const rowId = (i: number) => `mascot-dialog-row-${i}`;

/** 開いたときに選んでおく行（今のキャラクター。無ければ最初の使えるもの、それも無ければ最初） */
function initialIndex(l: MascotListing): number {
  const cur = l.entries.findIndex((e) => e.name === l.current);
  if (cur >= 0) return cur;
  return Math.max(
    0,
    l.entries.findIndex((e) => e.error === null),
  );
}

/** キャラクターを選ぶ Dialog。選べたら onChoose（Dialog を閉じて書くのは呼んだ側）、Esc・ボタンで onCancel を呼ぶ */
export function MascotDialog(props: {
  /** `mascot/` の中のキャラクターの一覧を読む */
  list: () => Promise<MascotListing>;
  onChoose: (name: string) => void;
  onCancel: () => void;
}): JSX.Element {
  // 一覧を読めなかったときは、読めなかった理由を Dialog に出す
  const [loaded] = createResource<{ l?: MascotListing; failure?: string }>(
    async () => {
      try {
        return { l: await props.list() };
      } catch (e) {
        return { failure: String(e) };
      }
    },
  );
  const listing = () => loaded()?.l;
  const [index, setIndex] = createSignal(0);
  const [note, setNote] = createSignal<string | undefined>();
  let list: HTMLUListElement | undefined;

  // 一覧が届いたら、今のキャラクターを選んでおく
  createEffect(() => {
    const l = listing();
    if (l) setIndex(initialIndex(l));
  });
  createScrollSelected(
    () => index(),
    (i) => list?.children[i],
  );

  const entries = () => listing()?.entries ?? [];

  function choose(i: number) {
    const e = entries()[i];
    if (!e) return;
    if (e.error)
      setNote(T("mascot.unusable", { name: e.name, error: e.error }));
    else props.onChoose(e.name);
  }

  function onKeyDown(e: KeyboardEvent) {
    const k = pickerKey(e);
    if (!k) return;
    e.preventDefault();
    setNote(undefined);
    if (k.kind === "move") setIndex(moveRow(index(), k.to, entries().length));
    else if (k.kind === "help") openKeyList("picker");
    else choose(index());
  }

  return (
    <ModalCard
      label={T("mascot.label")}
      closeOnOutside
      width={560}
      onCancel={props.onCancel}
      footer={
        <KeyFooter
          note={
            <Show when={note()}>
              {(n) => <CardText role="alert">{n()}</CardText>}
            </Show>
          }
          rows={pickOnlyRows(T("mascot.foot.mascot"))}
        />
      }
      header={<CardTitle>{T("mascot.title")}</CardTitle>}
    >
      <div class="machine-dialog">
        <Show
          when={entries().length > 0}
          fallback={
            <CardBody>
              <CardText role="status">
                {loaded.loading
                  ? T("mascot.loading")
                  : (loaded()?.failure ??
                    T("mascot.none", { root: listing()?.root ?? "" }))}
              </CardText>
            </CardBody>
          }
        >
          <ul
            class="card-rows"
            tabIndex={0}
            role="listbox"
            aria-label={T("mascot.listLabel")}
            aria-activedescendant={rowId(index())}
            onKeyDown={onKeyDown}
            ref={(el) => {
              list = el;
              queueMicrotask(() => el.focus());
            }}
          >
            <For each={entries()}>
              {(e, i) => (
                <li
                  id={rowId(i())}
                  class="card-row machine-row"
                  role="option"
                  aria-selected={index() === i() ? "true" : "false"}
                  aria-disabled={e.error ? "true" : undefined}
                  title={e.error ?? undefined}
                  onClick={() => {
                    setNote(undefined);
                    setIndex(i());
                  }}
                  onDblClick={() => choose(i())}
                >
                  <span class="card-row-name">
                    {e.name}
                    <Show when={e.name === listing()?.current}>
                      <span class="machine-row-mark">
                        {T("mascot.current")}
                      </span>
                    </Show>
                  </span>
                  <Show when={e.error}>
                    <span class="card-row-state">
                      {T("mascot.rowUnusable")}
                    </span>
                  </Show>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </div>
    </ModalCard>
  );
}
