// 閉じると一緒に失うもの（features/workspaces/close_ask.ts の CloseLoss）の、行の中の問い（support/ui/components/confirm/confirm.tsx の ConfirmInline）に添える短い文。
import type { CloseLoss } from "../../../features/workspaces/close_ask.ts";
import { T } from "../../../i18n/index.ts";

/** 失うもの losses の文。1 つに 1 行（confirm.css の .confirm-note が改行を出す）。無ければ undefined。 */
export const closeLossText = (
  losses: readonly CloseLoss[] = [],
): string | undefined =>
  losses
    .map((loss) =>
      typeof loss === "object"
        ? T("closeLoss.held", { what: loss.what })
        : T(`closeLoss.${loss}`),
    )
    .join("\n") || undefined;
