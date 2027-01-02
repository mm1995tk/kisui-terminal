import { describe, expect, it } from "vitest";

import { setLang } from "#desktop/i18n/index.ts";
import { T } from "../i18n/index.ts";
import type { DbConnection } from "#desktop/infrastructure/rpc/protocol.ts";
import { LOCAL } from "#desktop/features/sessions/native.ts";
import { createDbConnections } from "./connectionController.ts";
import {
  editErrorLines,
  emptyFields,
  localMark,
  rowEditNote,
  rowEditState,
  type DbConnectionEdit,
  type LocalDbConnections,
  type LocalDbEntry,
} from "./connectionForm.ts";
import type { DbChoice } from "./model.ts";
import { dbPickerFooter, dbPickerKey } from "./pickerKeys.ts";

const conn = (name: string, variant = ""): DbConnection => ({
  name,
  variant,
  kind: "postgres",
  host: "localhost",
  port: 5432,
  user: "app",
  database: "",
  readOnly: false,
});
const choice = (name: string, target = LOCAL, variant = ""): DbChoice => ({
  target,
  machine: target,
  color: "#000",
  connection: conn(name, variant),
});
const entry = (
  name: string,
  editable = true,
  overrides = false,
): LocalDbEntry => ({
  ...emptyFields(),
  name,
  user: "app",
  editable,
  overrides,
});
const local: LocalDbConnections = {
  local: [entry("dev"), entry("hand", false), entry("shop", true, true)],
  fixed: ["prod"],
};

describe("rowEditState（接続を選ぶ Dialog の行を、Dialog から変えられるか）", () => {
  it("この PC の config.local.toml の接続は直せる・消せる", () => {
    expect(rowEditState(choice("dev"), local).kind).toBe("edit");
    expect(rowEditNote(rowEditState(choice("dev"), local))).toBeUndefined();
  });

  it("Dialog で入れないキーを書いた接続・変種の行は、消せるだけ", () => {
    expect(rowEditState(choice("hand"), local).kind).toBe("removeOnly");
    expect(rowEditState(choice("dev", LOCAL, "prod"), local).kind).toBe(
      "removeOnly",
    );
    expect(rowEditNote(rowEditState(choice("hand"), local))).toBe(
      T("dbConn.note.fileOnly"),
    );
  });

  it("config.toml の接続・リモートのマシンの接続は変えられず、理由を出す", () => {
    expect(rowEditState(choice("prod"), local).kind).toBe("fixed");
    expect(rowEditNote(rowEditState(choice("prod"), local))).toBe(
      T("dbConn.note.fixed"),
    );
    expect(rowEditState(choice("dev", "dev-vm"), local).kind).toBe("remote");
    expect(rowEditState(choice("dev"), undefined).kind).toBe("unknown");
  });
});

describe("localMark（config.local.toml で登録している行の印）", () => {
  it("手元の config.local.toml の接続（上書きも）に付け、config.toml の接続・リモートの接続には付けない", () => {
    expect(localMark(choice("dev"), local)).toBe(true);
    expect(localMark(choice("shop"), local)).toBe(true);
    expect(localMark(choice("prod"), local)).toBe(false);
    expect(localMark(choice("dev", "dev-vm"), local)).toBe(false);
    expect(localMark(choice("dev"), undefined)).toBe(false);
  });
});

describe("editErrorLines（native 側が書けなかった理由）", () => {
  it("項目の間違いは、キーと理由を 1 つずつ 1 行に（kisui と同じ理由。値は入れる）", () => {
    setLang("en");
    expect(
      editErrorLines({
        kind: "invalid",
        detail: [
          { key: "port", code: "config.err.port", args: [] },
          { key: "name", code: "config.err.toolong", args: ["100"] },
          { key: "host", code: "gui.db.hosturl", args: [] },
        ],
      }),
    ).toStrictEqual([
      "port: must be from 1 to 65535",
      "name: must be 100 characters or fewer",
      `host: ${T("dbConn.err.hosturl")}`,
    ]);
    setLang("ja");
    expect(
      editErrorLines({
        kind: "invalid",
        detail: [{ key: "user", code: "config.err.required", args: [] }],
      }),
    ).toStrictEqual(["user：省けません"]);
    setLang("en");
  });

  it("config.toml の接続・重なり・そのほか", () => {
    expect(editErrorLines({ kind: "fixed", detail: "prod" })).toStrictEqual([
      T("dbConn.err.fixed", { name: "prod" }),
    ]);
    expect(editErrorLines({ kind: "exists", detail: "dev" })).toStrictEqual([
      T("dbConn.err.exists", { name: "dev" }),
    ]);
    expect(editErrorLines("boom")).toStrictEqual([
      T("dbConn.err.failed", { error: "boom" }),
    ]);
  });
});

describe("dbPickerKey・dbPickerFooter（接続を選ぶ Dialog のキーと Key footer）", () => {
  const ev = (key: string, mods: Partial<KeyboardEvent> = {}) =>
    ({ key, ...mods }) as KeyboardEvent;

  it("a e d は足す・直す・消す。修飾キー付きは受けない。動かす・決めるは一覧から選ぶ Dialog と同じ", () => {
    expect(dbPickerKey(ev("a"))).toStrictEqual({ kind: "add" });
    expect(dbPickerKey(ev("e"))).toStrictEqual({ kind: "edit" });
    expect(dbPickerKey(ev("d"))).toStrictEqual({ kind: "remove" });
    expect(dbPickerKey(ev("a", { metaKey: true }))).toBeNull();
    expect(dbPickerKey(ev("D", { shiftKey: true }))).toBeNull();
    expect(dbPickerKey(ev("Enter"))).toStrictEqual({ kind: "choose" });
  });

  it("変換中の a e d は受けない", () => {
    for (const key of ["a", "e", "d"]) {
      expect(dbPickerKey(ev(key, { isComposing: true })), key).toBeNull();
      expect(dbPickerKey(ev(key, { keyCode: 229 })), key).toBeNull();
    }
  });

  it("直せない行では edit・remove を出さない（行の見出しは出す）", () => {
    const keys = (o: { editable: boolean; removable: boolean }) =>
      dbPickerFooter(o).map((r) => r.items.map((i) => i.keys.join(" ")));
    expect(keys({ editable: true, removable: true })).toStrictEqual([
      ["e", "d"],
      ["a"],
    ]);
    expect(keys({ editable: false, removable: true })).toStrictEqual([
      ["d"],
      ["a"],
    ]);
    expect(keys({ editable: false, removable: false })).toStrictEqual([
      [],
      ["a"],
    ]);
  });
});

describe("createDbConnections（足す・直す・消すの流れ）", () => {
  function setup(edit: (e: DbConnectionEdit) => Promise<LocalDbConnections>) {
    const sent: DbConnectionEdit[] = [];
    let refreshed = 0;
    const c = createDbConnections({
      config: {
        list: async () => local,
        edit: (e) => {
          sent.push(e);
          return edit(e);
        },
      },
      refresh: () => refreshed++,
    });
    return { c, sent, refreshed: () => refreshed };
  }

  it("書けたら Dialog を閉じて一覧を聞き直す。直すときは元の名前を渡す", async () => {
    const { c, sent, refreshed } = setup(async () => local);
    await c.loadLocal();
    c.openConnEdit(choice("dev"));
    expect(c.connForm()?.name).toBe("dev");
    const fields = { ...c.connForm()!.fields, name: "dev2" };
    c.submitConnForm(fields);
    await new Promise((r) => setTimeout(r, 0));
    expect(sent).toStrictEqual([
      { kind: "update", name: "dev", connection: fields },
    ]);
    expect(c.connForm()).toBeNull();
    expect(refreshed()).toBe(1);
  });

  it("書いている間に Dialog を閉じても、書けたら一覧を聞き直す", async () => {
    const { c, refreshed } = setup(async () => local);
    c.openConnAdd();
    c.submitConnForm({ ...emptyFields(), name: "x", user: "u" });
    c.closeConnForm();
    await new Promise((r) => setTimeout(r, 0));
    expect(c.connForm()).toBeNull();
    expect(refreshed()).toBe(1);
  });

  it("書けなければ Dialog を開けたまま、入れた値と理由を残す", async () => {
    const { c, refreshed } = setup(async () => {
      throw { kind: "fixed", detail: "prod" };
    });
    c.openConnAdd();
    const fields = { ...emptyFields(), name: "prod", user: "u" };
    c.submitConnForm(fields);
    await new Promise((r) => setTimeout(r, 0));
    expect(c.connForm()?.fields).toStrictEqual(fields);
    expect(c.connForm()?.errors).toStrictEqual([
      T("dbConn.err.fixed", { name: "prod" }),
    ]);
    expect(c.connForm()?.busy).toBe(false);
    expect(refreshed()).toBe(0);
  });

  it("変えられない行と、消せるだけの行では、直す Dialog を開かない", async () => {
    const { c } = setup(async () => local);
    await c.loadLocal();
    c.openConnEdit(choice("prod"));
    expect(c.connForm()).toBeNull();
    c.openConnEdit(choice("hand"));
    expect(c.connForm()).toBeNull();
  });

  it("消せる行だけを消し、一覧を聞き直す。Dialog は開かない", async () => {
    const { c, sent, refreshed } = setup(async () => local);
    await c.loadLocal();
    expect(await c.removeConn(choice("prod"))).toStrictEqual([]);
    expect(sent).toStrictEqual([]);
    expect(await c.removeConn(choice("hand"))).toStrictEqual([]);
    expect(sent).toStrictEqual([{ kind: "remove", name: "hand" }]);
    expect(c.connForm()).toBeNull();
    expect(refreshed()).toBe(1);
  });

  it("消せなければ、理由を返す", async () => {
    const { c, refreshed } = setup(async () => {
      throw { kind: "missing", detail: "hand" };
    });
    await c.loadLocal();
    expect(await c.removeConn(choice("hand"))).toStrictEqual([
      T("dbConn.err.missing", { name: "hand" }),
    ]);
    expect(refreshed()).toBe(0);
  });
});
