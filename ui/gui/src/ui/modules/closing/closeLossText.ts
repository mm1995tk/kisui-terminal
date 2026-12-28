// 閉じると一緒に失うもの（features/workspaces/closeAsk.ts の CloseLoss）の、行の中の問い（ui-kit/components/confirm/ConfirmInline.tsx）に添える短い文。
import type { CloseLoss } from "../../../features/workspaces/closeAsk.ts";
import { T } from "../../../i18n/index.ts";

/** 失うものの文（無ければ undefined）。 */
export const closeLossText = (
  loss: CloseLoss | undefined,
): string | undefined =>
  loss &&
  (typeof loss === "object"
    ? T("closeLoss.held", { what: loss.what })
    : T(`closeLoss.${loss}`));
