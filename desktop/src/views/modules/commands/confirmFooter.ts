// 行の中で確かめている間（ui-kit/components/confirm/ConfirmInline.tsx）の、Dialog の Key footer（共通フッタ）に出す操作。
import type { FooterRow } from "../../../features/commands/placeKeys.ts";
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
  const { describe, expect, it } = import.meta.vitest;
  const { confirmKey } =
    await import("#ui-kit/components/confirm/confirmKey.ts");

  describe("確かめている間の Key footer", () => {
    it("y と n だけを出し、どちらも問いの判定が受ける", () => {
      const rows = confirmFooter("close");
      expect(
        rows.map((r) => r.items.map((i) => i.keys.join(" "))),
      ).toStrictEqual([["y", "n"]]);
      for (const i of rows[0]!.items)
        for (const p of i.probes)
          expect(
            confirmKey({
              key: p,
              ctrlKey: false,
              altKey: false,
              metaKey: false,
            }),
            p,
          ).not.toBeNull();
    });
  });
}
