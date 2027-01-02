// 右下に積み、閉じるまで残る知らせ。つながらないなど（Notices）と、新しい版（UpdateBar）。
import { For, Show, type JSX, onMount } from "solid-js";

import "#support/ui/components/card/card.css";
import { Button } from "#support/ui/components/button/button.tsx";
import {
  CardBody,
  CardTitle,
  CardText,
  CardError,
  CardActions,
} from "#support/ui/components/card/card.tsx";
import { glass } from "#support/ui/components/glass/glass.tsx";
import { T } from "../../../i18n/index.ts";
import { IS_MAC } from "../../../features/commands/gui_keys.ts";
import { leaderKeyName } from "../../../features/commands/commands.ts";
import type { Updates } from "../../../features/updates/store.ts";

// 右下に積む知らせのカード。後ろの画面は触れたまま、閉じるまで残す。
// ただし内蔵ブラウザのページの上では、浮かべるもの（data-overlay。pane-apps/browser/ui/views/overlay.ts）として重ねる。
// macOS では、閉じるまでページを操作できない（#439）。
// つながらない（failed）・別の GUI に移った（C7）・ワークスペースに移れなかった、と、
// 新しい版の知らせ（C8。UpdateBar。children で受ける）。

/** 知らせ 1 つ。 */
export interface Notice {
  title: string;
  text?: string;
  /** 等幅で出す長いエラー */
  error?: string;
  /** 主ボタン（右端） */
  primary?: { label: string; run: () => void };
  /** ほかのボタン（主ボタンの左） */
  secondary?: { label: string; run: () => void }[];
  /** 閉じる（リーダーの `i d`）。閉じるボタンの動きと同じ */
  dismiss?: () => void;
}

/**
 * notices を右下に上から積み、その下に children（新しい版の知らせ）を置く。
 * 知らせは閉じるまで残り、後ろの画面は触れたまま。同じ Notice のオブジェクトは描き直さないので、
 * 渡す側は、中身が変わらない知らせには同じオブジェクトを渡す（読み上げ直しとフォーカスの喪失を避ける）。
 */
export function Notices(props: {
  notices: Notice[];
  children?: JSX.Element;
}): JSX.Element {
  return (
    <div class="card-notices" data-overlay="">
      <For each={props.notices}>
        {(n) => (
          <aside
            class="card card-notice"
            {...glass("float")}
            role="alert"
            aria-label={n.title}
          >
            <CardBody>
              <CardTitle level={2}>{n.title}</CardTitle>
              <Show when={n.text}>
                <CardText>{n.text}</CardText>
              </Show>
              <Show when={n.error}>
                <CardError>{n.error}</CardError>
              </Show>
            </CardBody>
            <CardActions>
              <For each={n.secondary ?? []}>
                {(b) => <Button onClick={b.run}>{b.label}</Button>}
              </For>
              <Show when={n.primary}>
                {(b) => (
                  <Button variant="primary" onClick={b().run}>
                    {b().label}
                  </Button>
                )}
              </Show>
            </CardActions>
          </aside>
        )}
      </For>
      {props.children}
    </div>
  );
}

// 自動更新の知らせ（C8）。起動したら 1 度だけ新しい版があるかを native 側に聞き（`kisui update` でも調べ直す。store.ts）、あれば右下の知らせ（Notices）に積む。
// 入れ替えは「更新して再起動」を押したときだけ行う（編集中に勝手に起動し直さないため）。
// 自動更新は AppImage と .dmg の版だけが持つ。Nix で作る版では native 側がいつも「無い」と答えるので、何も出ない。

export function UpdateBar(props: { updates: Updates }): JSX.Element {
  const u = props.updates;
  onMount(() => u.checkOnStart());

  return (
    <Show when={u.info()}>
      {(info) => (
        <aside
          class="card card-notice"
          {...glass("float")}
          role="status"
          aria-label={T("update.label")}
        >
          <CardBody>
            <CardTitle level={2}>
              {T("update.title", { version: info().version })}
            </CardTitle>
            <CardText>
              {T("update.text", {
                current: info().current,
                leader: leaderKeyName(IS_MAC),
              })}
            </CardText>
            <Show when={u.error()}>
              <CardError role="alert">{u.error()}</CardError>
            </Show>
          </CardBody>
          <CardActions>
            <Button disabled={u.busy()} onClick={() => u.dismiss()}>
              {T("update.later")}
            </Button>
            <Button
              variant="primary"
              busy={u.busy()}
              onClick={() => void u.install()}
            >
              {u.busy() ? T("update.busy") : T("update.install")}
            </Button>
          </CardActions>
        </aside>
      )}
    </Show>
  );
}
