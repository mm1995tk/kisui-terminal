// DB の接続を選ぶ Dialog（pane-apps/db-client/ui/views/dialog/connection.tsx の DbConnectionPicker）のキーと、Dialog の Key footer（#486）。
// 動かす・決める・`?` は、ほかの一覧から選ぶ Dialog と同じ（machine_list.ts の pickerKey）。足す・直す・消すは、この Dialog だけの字（a e d）。
// 画面の仕組み（Solid）に依らない。決まりは docs/key-design.md。
import type { KeyLike } from "#desktop/features/commands/gui_keys.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import {
  placeItem,
  type FooterRow,
} from "#desktop/features/commands/place_keys.ts";
import {
  pickerKey,
  type PickerKey,
} from "#desktop/features/sessions/machine_list.ts";
import { T } from "../i18n/index.ts";

/** Dialog の中のキーが表す動き。add は手元の PC に接続を足す、edit・remove は選んでいる接続を直す・消す。 */
export type DbPickerKey =
  | PickerKey
  | { kind: "add" }
  | { kind: "edit" }
  | { kind: "remove" };

/** Dialog の中のキー。入力欄は無いので字をそのまま使う。変換中のキーと、Alt・Cmd・Ctrl・Shift を重ねた字は受けない（動かす・決めるキーは pickerKey の決まり）。 */
export function dbPickerKey(e: KeyLike): DbPickerKey | null {
  if (isComposingKey(e)) return null;
  const k = pickerKey(e);
  if (k) return k;
  if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return null;
  switch (e.key) {
    case "a":
      return { kind: "add" };
    case "e":
      return { kind: "edit" };
    case "d":
      return { kind: "remove" };
  }
  return null;
}

/**
 * Dialog の Key footer：選んでいる接続に効く操作（直せるなら edit、消せるなら remove）と、この PC の接続の一覧に効く操作（add）。
 * 効かない操作は出さない（行の見出しは出す）。
 */
export function dbPickerFooter(o: {
  editable: boolean;
  removable: boolean;
}): FooterRow[] {
  return [
    {
      title: T("dbPicker.foot.selected"),
      items: [
        ...(o.editable
          ? [placeItem("dbPicker", "e", T("dbPicker.keys.edit"))]
          : []),
        ...(o.removable
          ? [placeItem("dbPicker", "d", T("dbPicker.keys.remove"))]
          : []),
      ],
    },
    {
      title: T("dbPicker.foot.list"),
      items: [placeItem("dbPicker", "a", T("dbPicker.keys.add"))],
    },
  ];
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { keyEvent } = await import("../tests/support/key_event.ts");

  describe("dbPickerKey（接続を選ぶ Dialog のキー）", () => {
    it.each([
      ["a", { kind: "add" }],
      ["e", { kind: "edit" }],
      ["d", { kind: "remove" }],
      ["Enter", { kind: "choose" }], // 動かす・決めるは、一覧から選ぶ Dialog と同じ
      ["Cmd+a", null],
      ["Shift+D", null],
    ])("%s は %j", (keys, want) => {
      expect(dbPickerKey(keyEvent(keys))).toStrictEqual(want);
    });

    it("変換中の a e d は受けない", () => {
      for (const key of ["a", "e", "d"]) {
        expect(dbPickerKey(keyEvent(key, { isComposing: true }))).toBeNull();
        expect(dbPickerKey(keyEvent(key, { keyCode: 229 }))).toBeNull();
      }
    });
  });

  describe("dbPickerFooter（接続を選ぶ Dialog の Key footer）", () => {
    it.each([
      [{ editable: true, removable: true }, [["e", "d"], ["a"]]],
      [{ editable: false, removable: true }, [["d"], ["a"]]],
      [{ editable: false, removable: false }, [[], ["a"]]],
    ])("行に効く操作だけを出す（行の見出しは出す）：%j", (row, want) => {
      const keys = dbPickerFooter(row).map((r) =>
        r.items.map((i) => i.keys.join(" ")),
      );
      expect(keys).toStrictEqual(want);
    });
  });
}
