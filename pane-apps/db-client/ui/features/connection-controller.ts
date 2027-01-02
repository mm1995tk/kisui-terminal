// 接続を選ぶ Dialog から、手元の PC の DB の接続を足す・直す・消す（#486）の操作。決まりは connection_form.ts。
// 書くのは native 側（config.local.toml）。書けたら、接続を選ぶ Dialog の一覧を聞き直す（手元の kisui serve は要求のたびに設定を読み直す）。
// パスワードは扱わない。画面にも Tauri にも触らない。
import { createSignal, untrack } from "solid-js";

import { T } from "../i18n/index.ts";
import {
  editErrorLines,
  emptyFields,
  fieldsOf,
  rowEditState,
  type DbConfigFiles,
  type DbConnectionFields,
  type LocalDbConnections,
} from "./connection_form.ts";
import type { DbChoice } from "./connections.ts";

/** 足す・直す Dialog に出すもの。 */
export interface DbConnForm {
  mode: "add" | "edit";
  /** 直す接続の、今の名前 */
  name?: string;
  /** 入力欄の初めの中身 */
  fields: DbConnectionFields;
  /** 書いている最中 */
  busy: boolean;
  /** 直前に書けなかった理由（1 つずつ 1 行） */
  errors: string[];
}

/** 足す・直す・消すの持ち物を作る。 */
export function createDbConnections(deps: {
  config: DbConfigFiles;
  /** 書けたあと、接続を選ぶ Dialog の一覧を聞き直す */
  refresh: () => void;
}) {
  const [local, setLocal] = createSignal<LocalDbConnections | undefined>();
  const [localError, setLocalError] = createSignal<string | undefined>();
  const [form, setForm] = createSignal<DbConnForm | null>(null);

  /** 手元の設定を読み直す（接続を選ぶ Dialog を開くたび）。 */
  async function loadLocal() {
    try {
      setLocal(await deps.config.list());
      setLocalError(undefined);
    } catch (e) {
      setLocal(undefined);
      setLocalError(
        T("dbConn.note.listFailed", { error: editErrorLines(e).join(" ") }),
      );
    }
  }

  /** 足す Dialog を開く。 */
  function openAdd() {
    setForm({ mode: "add", fields: emptyFields(), busy: false, errors: [] });
  }

  /** 選んでいる接続 c を直す Dialog を開く。直せない接続なら何もしない（理由は Dialog の Key footer に出ている）。 */
  function openEdit(c: DbChoice | undefined) {
    const s = rowEditState(c, untrack(local));
    if (s.kind !== "edit") return;
    setForm({
      mode: "edit",
      name: s.entry.name,
      fields: fieldsOf(s.entry),
      busy: false,
      errors: [],
    });
  }

  /**
   * 接続 c を消す（接続を選ぶ Dialog の行で確かめたあと）。消せたら一覧を聞き直す。消せない接続なら何もしない。
   * 書けなければ、その理由を返す。
   */
  async function remove(c: DbChoice): Promise<string[]> {
    const s = rowEditState(c, untrack(local));
    if (s.kind !== "edit" && s.kind !== "removeOnly") return [];
    try {
      setLocal(await deps.config.edit({ kind: "remove", name: s.entry.name }));
      setLocalError(undefined);
      deps.refresh();
      return [];
    } catch (e) {
      return editErrorLines(e);
    }
  }

  /** Dialog の「Save」：書く。書けたら Dialog を閉じて一覧を聞き直し、書けなければ理由を出す。 */
  async function submit(fields: DbConnectionFields) {
    const f = untrack(form);
    if (!f || f.busy) return;
    setForm({ ...f, busy: true, errors: [] });
    try {
      const after = await deps.config.edit(
        f.mode === "add"
          ? { kind: "add", connection: fields }
          : { kind: "update", name: f.name ?? "", connection: fields },
      );
      setLocal(after);
      setLocalError(undefined);
      // 書いている間に Dialog を閉じていても、ファイルは変わったので一覧は聞き直す
      if (untrack(form) !== null) setForm(null);
      deps.refresh();
    } catch (e) {
      const now = untrack(form);
      if (now)
        setForm({ ...now, fields, busy: false, errors: editErrorLines(e) });
    }
  }

  function close() {
    setForm(null);
  }

  return {
    /** 手元の config.local.toml の接続と config.toml の接続の名前（読めていなければ undefined） */
    localDb: local,
    /** 手元の設定を読めなかった理由 */
    localDbError: localError,
    loadLocal,
    /** 足す・直す Dialog（出していなければ null） */
    connForm: form,
    openConnAdd: openAdd,
    openConnEdit: openEdit,
    removeConn: remove,
    submitConnForm: (fields: DbConnectionFields) => void submit(fields),
    closeConnForm: close,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dbChoice, localDb } = await import("../tests/support/connection.ts");

  /** 手元の設定を読んだ所から。edit は native 側の書き込み（省くと書ける）。 */
  async function setup(edit: DbConfigFiles["edit"] = async () => localDb) {
    const sent: unknown[] = [];
    let refreshed = 0;
    const c = createDbConnections({
      config: {
        list: async () => localDb,
        edit: (e) => {
          sent.push(e);
          return edit(e);
        },
      },
      refresh: () => refreshed++,
    });
    await c.loadLocal();
    return { c, sent, refreshed: () => refreshed };
  }
  const refuse = (kind: string, detail: string) => () =>
    Promise.reject({ kind, detail });
  const settle = () => new Promise((r) => setTimeout(r, 0));

  describe("足す・直す", () => {
    it("書けたら Dialog を閉じて一覧を聞き直す。直すときは元の名前を渡す", async () => {
      const { c, sent, refreshed } = await setup();
      c.openConnEdit(dbChoice("dev"));
      expect(c.connForm()?.name).toBe("dev");
      const fields = { ...c.connForm()!.fields, name: "dev2" };
      c.submitConnForm(fields);
      await settle();
      expect(sent).toStrictEqual([
        { kind: "update", name: "dev", connection: fields },
      ]);
      expect(c.connForm()).toBeNull();
      expect(refreshed()).toBe(1);
    });

    it("書いている間に Dialog を閉じても、書けたら一覧を聞き直す", async () => {
      const { c, refreshed } = await setup();
      c.openConnAdd();
      c.submitConnForm({ ...emptyFields(), name: "x" });
      c.closeConnForm();
      await settle();
      expect(c.connForm()).toBeNull();
      expect(refreshed()).toBe(1);
    });

    it("書けなければ Dialog を開けたまま、入れた値と理由を残す", async () => {
      const { c, refreshed } = await setup(refuse("fixed", "prod"));
      c.openConnAdd();
      const fields = { ...emptyFields(), name: "prod" };
      c.submitConnForm(fields);
      await settle();
      expect(c.connForm()).toStrictEqual({
        mode: "add",
        fields,
        busy: false,
        errors: [T("dbConn.err.fixed", { name: "prod" })],
      });
      expect(refreshed()).toBe(0);
    });

    it("変えられない行と、消せるだけの行では、直す Dialog を開かない", async () => {
      const { c } = await setup();
      for (const name of ["prod", "hand"]) {
        c.openConnEdit(dbChoice(name));
        expect(c.connForm(), name).toBeNull();
      }
    });
  });

  describe("消す", () => {
    it("消せる行だけを消し、一覧を聞き直す", async () => {
      const { c, sent, refreshed } = await setup();
      expect(await c.removeConn(dbChoice("prod"))).toStrictEqual([]);
      expect(sent).toStrictEqual([]);
      expect(await c.removeConn(dbChoice("hand"))).toStrictEqual([]);
      expect(sent).toStrictEqual([{ kind: "remove", name: "hand" }]);
      expect(refreshed()).toBe(1);
    });

    it("消せなければ、理由を返す", async () => {
      const { c, refreshed } = await setup(refuse("missing", "hand"));
      expect(await c.removeConn(dbChoice("hand"))).toStrictEqual([
        T("dbConn.err.missing", { name: "hand" }),
      ]);
      expect(refreshed()).toBe(0);
    });
  });
}
