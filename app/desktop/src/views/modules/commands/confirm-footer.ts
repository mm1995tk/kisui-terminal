// 行の中で確かめている間（support/ui/components/confirm/confirm.tsx の ConfirmInline）の、Dialog の Key footer（共通フッタ）に出す操作。
import type { FooterRow } from "../../../features/commands/place_keys.ts";
import { T } from "../../../i18n/index.ts";

/** 確かめている間に効くのは y と n だけ。yes は、y で起きる操作の名前。 */
export function confirmFooter(yes: string): FooterRow[] {
  return [
    {
      title: T("confirm.foot.asking"),
      items: [
        { keys: ["y"], label: yes, probes: ["y"] },
        { keys: ["n"], label: T("confirm.keys.no"), probes: ["n"] },
      ],
    },
  ];
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { confirmKey } =
    await import("#support/ui/components/confirm/confirm-key.ts");
  const { footerKeys, footerProbes, press } =
    await import("../../../../tests/support/keys.ts");

  it("確かめている間の Key footer は、y と n だけ。どちらも問いの判定が受ける", () => {
    const rows = confirmFooter("close");
    expect(footerKeys(rows)).toStrictEqual([["Asking", ["y", "n"]]]);
    expect(footerProbes(rows).map((p) => confirmKey(press(p)))).toStrictEqual([
      "yes",
      "no",
    ]);
  });
}
