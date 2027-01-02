// Detached Window の画面の、そこに置いた Database tab の持ち物（#611）。Main Window の画面が渡す状態（入力欄の SQL・見出し・
// 結果）を signal にし、操作を中継（detached_relay-client.ts の DetachedDbClient）に渡す。画面にも Tauri にも触らない。
// 書きかけの SQL は、webview の記録に書かない（書くのは Main Window の画面だけ）。
import { createSignal, onCleanup, onMount } from "solid-js";

import {
  DetachedDbClient,
  type DetachedDbOs,
} from "./detached_relay-client.ts";
import type { DbHead, DbOp } from "./detached_relay-messages.ts";
import { EMPTY_RUN, type DbRun } from "./results.ts";
import type { DbStructureState } from "./structure.ts";

/** createDetachedDb が返す持ち物。 */
export type DetachedDb = ReturnType<typeof createDetachedDb>;

/** Detached Window の画面の、Database tab の持ち物を作る。Solid の所有者の中で呼ぶ。 */
export function createDetachedDb(deps: {
  os: DetachedDbOs;
  /** 中継（テストで渡す。省くと作る） */
  client?: DetachedDbClient;
}) {
  const client = deps.client ?? new DetachedDbClient(deps.os);
  const [sql, setSqlState] = createSignal("");
  /** 見出し。届くまでは undefined（この Window が Database tab を持っていない間も） */
  const [head, setHead] = createSignal<DbHead | undefined>();
  const [run, setRun] = createSignal<DbRun>(EMPTY_RUN);
  const [structure, setStructure] = createSignal<
    DbStructureState | undefined
  >();

  const offs = [
    client.onSql((s) => setSqlState(s)),
    client.onHead((h) => setHead(h)),
    client.onRun((r, s) => {
      setRun(r);
      setStructure(s);
    }),
  ];
  onMount(() => {
    client
      .start()
      .catch((e) => console.error("detached database tab: cannot listen", e));
  });
  onCleanup(() => {
    offs.forEach((f) => f());
    client.dispose();
  });

  return {
    head,
    sql,
    run,
    structure,
    /** SQL の入力欄のエディタとやりとりする口 */
    fieldPort: client.fieldPort,
    /** 入力欄の字が変わった（入力欄は、この字をすぐ出す。Main Window の画面にも渡す） */
    setSql(s: string) {
      setSqlState(s);
      client.setSql(s);
    },
    /** 操作を Main Window の画面に渡す */
    op(o: Exclude<DbOp, { kind: "sql" }>) {
      client.op(o);
    },
  };
}
