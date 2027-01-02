// キーの案内。キー 1 つ（Kbd）、ヒントの並び（KeyHints）、Dialog の Key footer（KeyFooter）。
import { For, Show, type JSX } from "solid-js";

// CSS は import の順に並ぶ。キーの字（key_hints.css）は、カード（card.css）より先に読む
import "./key_hints.css";
import { CardBody } from "../card/card.tsx";
import "./key_footer.css";

// キー操作のヒント。Dialog の Key footer・空のワークスペースの画面などで、「どのキーで何をするか」を同じ形で並べる。
// 1 つの項目は、キー（Kbd）を並べたあとに、何をするかの字。項目は横に流し、入りきらなければ次の行へ折り返す。
// 行の中に 1 つのキーだけを出すとき（閉じる確認の y・n など）は、Kbd だけを使う。

/** キー 1 つ。字はそのまま出す（Esc・Enter・j など） */
export function Kbd(props: { children: string }): JSX.Element {
  return <kbd class="kbd">{props.children}</kbd>;
}

/** ヒントの 1 項目。keys は続けて押すキー、または同じ操作のキーの組（j と k など） */
export interface KeyHint {
  keys: string[];
  label: string;
}

/** キー操作のヒントの並び。 */
export function KeyHints(props: { items: KeyHint[] }): JSX.Element {
  return (
    <ul class="key-hints">
      <For each={props.items}>
        {(h) => (
          <li class="key-hint">
            <span class="key-hint-keys">
              <For each={h.keys}>{(k) => <Kbd>{k}</Kbd>}</For>
            </span>
            {h.label}
          </li>
        )}
      </For>
    </ul>
  );
}

// Dialog の Key footer（共通フッタ）。ModalCard の footer に渡す。上から、理由などの知らせ（あれば）・今効く操作の行。
// 行（rows）は、何に効くかでまとめた今効く操作（作るのは features/commands/place_keys.ts の placeItem を使う各 Dialog）。行の頭に見出しを置き、操作は右に流す。
// 効かない操作と、どの Dialog でも同じ意味のキー（Enter・Esc・h j k l・`?`）は、渡す側が入れない。操作が無い行も見出しは出す（Key footer は出たり消えたりしない）。
// まだ行の形にしていない Dialog（クリップボードの履歴・DB の履歴）は、基本操作の並び（items。place_keys.ts の basicHints）を渡す。
// 決まりは docs/design/design-system.md の「共通フッタ」と docs/design/ui-ux-review.md の「ヒントとヘルプ」。

/** Key footer の 1 行（features/commands/place_keys.ts の FooterRow と同じ形。部品は機能の知識を持たないので、形だけを書く）。 */
export interface FooterRow {
  /** 何に効くか（説明の文） */
  title: string;
  /** 今効く操作 */
  items: readonly { keys: string[]; label: string }[];
}

/** Dialog の Key footer の中身。rows か items のどちらかを渡す。 */
export function KeyFooter(props: {
  /** 今効く操作の行（何に効くかの見出し付き） */
  rows?: readonly FooterRow[];
  /** 基本操作のヒント（まだ行の形にしていない Dialog） */
  items?: KeyHint[];
  /** ヒントの上に出す知らせ（できなかった理由など。ふつうは role を付けた CardText） */
  note?: JSX.Element;
}): JSX.Element {
  return (
    <CardBody>
      {props.note}
      <Show when={props.rows} fallback={<KeyHints items={props.items ?? []} />}>
        {(rows) => (
          <div class="key-footer-rows">
            <For each={rows()}>
              {(r) => (
                <div class="key-footer-row">
                  <span class="key-footer-title">{r.title}</span>
                  <KeyHints items={[...r.items]} />
                </div>
              )}
            </For>
          </div>
        )}
      </Show>
    </CardBody>
  );
}
