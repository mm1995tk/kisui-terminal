// ターミナルのプログラムが手元のファイルを書く・読もうとしたとき、許すかをユーザーに聞く Dialog（kitty の OSC 5113）。
// ssh 先のプログラムでも同じ頼みができるので、そのたびに聞く。
// 手元のファイルを読む頼みでは、許すと読まれるものを省かずに全部並べる（一覧の行は transfer-rows.ts）。
import { For, Show, type JSX } from "solid-js";

import { T } from "../../../../i18n/index.ts";
import { CardText } from "#support/ui/components/card/card.tsx";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";
import { formatBytes } from "../../../../features/format_bytes.ts";
import {
  canAllowTransfer,
  currentTransferPrompt,
} from "../../../../features/file_transfer/transfer_prompt.ts";
import { readRows } from "./transfer-rows.ts";

/** 頼みが無ければ何も出さない。 */
export function TransferDialog(): JSX.Element {
  return (
    <Show when={currentTransferPrompt()} keyed>
      {(ask) => (
        <ConfirmCard
          label={T("transfer.label")}
          title={T(
            ask.info.direction === "read"
              ? "transfer.read.title"
              : "transfer.write.title",
          )}
          yes={T("transfer.allow")}
          no={T("confirm.deny")}
          asked
          canAllow={canAllowTransfer()}
          onYes={() => ask.resolve(true)}
          onNo={() => ask.resolve(false)}
        >
          <Show
            when={ask.info.direction === "read" ? ask.info : undefined}
            keyed
            fallback={
              <>
                <CardText>{T("transfer.write.direction")}</CardText>
                <CardText>{T("transfer.write.ask")}</CardText>
                <CardText>
                  {T("transfer.write.destination", {
                    path:
                      ask.info.direction === "write"
                        ? ask.info.destination
                        : "",
                  })}
                </CardText>
                <CardText>{T("transfer.write.note")}</CardText>
              </>
            }
          >
            {(read) => (
              <>
                <CardText>{T("transfer.read.direction")}</CardText>
                <CardText>{T("transfer.read.ask")}</CardText>
                <CardText>
                  {T("transfer.read.total", {
                    files: read.files,
                    size: formatBytes(read.totalSize),
                  })}
                </CardText>
                {/* 許すと読まれるものの全部。多いときは、この一覧の中でスクロールする
                      （Tab で一覧にフォーカスを移すと、矢印・PageDown などブラウザのふつうのキーで動く） */}
                <ul
                  class="transfer-list"
                  tabIndex={0}
                  aria-label={T("transfer.read.list")}
                >
                  <For each={readRows(read.items)}>
                    {(row) => <li>{row}</li>}
                  </For>
                </ul>
              </>
            )}
          </Show>
        </ConfirmCard>
      )}
    </Show>
  );
}
