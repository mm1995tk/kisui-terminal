// ワークスペースの中のタブを指す記録（TabRef）と、それを 1 つの文字列で指すキー（refKey）。model.ts と mixed.ts が使う。
// DOM も Tauri も Solid も使わない（node --test で確かめられる）。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";

/** ターミナルのタブ 1 つ（どのマシンの、どのワークスペースか）。 */
export interface TermRef {
  kind: "term";
  target: string;
  ws: WorkspaceId;
  /** 最後に分かったタブの名前（つながっていないマシンのタブを出すのに使う） */
  title: string;
}

/** 内蔵ブラウザのタブ 1 つ（タブの中身は apps/browser/features/tabs.ts が持つ）。 */
export interface BrowserRef {
  kind: "browser";
  id: string;
  /** タブにつけた名前（無ければ省く。出すときはこれがページの題より先） */
  name?: string;
}

/**
 * DB のタブ 1 つ（#347）。どのマシンの kisui serve の、どの接続（そのマシンの設定の [[db.connections]] の name）の、
 * どの環境の変種か。書きかけの SQL と結果は apps/db/features/ が持つ。マシン・接続・変種は、開いたときから変わらない。
 */
export interface DbRef {
  kind: "db";
  id: string;
  /** 接続を書いたマシン（ssh の行き先か `@local`）。そのマシンの kisui serve が DB につなぐ */
  target: string;
  /** そのマシンの接続の名前 */
  connection: string;
  /** 接続の環境の変種の名前（[[db.connections.variants]] の name）。変種の無い接続では省く */
  variant?: string;
  /** タブにつけた名前（無ければ省く。出すときはこれが接続の名前より先） */
  name?: string;
}

/** 画面に出す接続の名前：変種があれば `接続 (変種)`、無ければ接続の名前。 */
export function dbLabel(connection: string, variant?: string): string {
  return variant ? `${connection} (${variant})` : connection;
}

/** DB のタブの接続の、画面に出す名前（dbLabel）。 */
export function dbRefLabel(r: Pick<DbRef, "connection" | "variant">): string {
  return dbLabel(r.connection, r.variant);
}

/** db.* の要求で DB のタブの接続を指す引数（変種の無い接続では variant を付けない）。 */
export function dbRefParams(r: Pick<DbRef, "connection" | "variant">): {
  connection: string;
  variant?: string;
} {
  return r.variant
    ? { connection: r.connection, variant: r.variant }
    : { connection: r.connection };
}

export type TabRef = TermRef | BrowserRef | DbRef;

/** ページのタブ（ターミナルのタブでないもの。選ぶとグリッドの場所すべてがその画面になる）。 */
export type PageRef = BrowserRef | DbRef;

/** ターミナルのタブ（マシンと、そのマシンのワークスペース）を指すキー。 */
export const termKey = (target: string, ws: WorkspaceId): string =>
  JSON.stringify(["t", target, ws]);

/** termKey の中身。termKey でなければ undefined。 */
export function termOfKey(
  key: string,
): { target: string; ws: WorkspaceId } | undefined {
  if (!key.startsWith('["t",')) return undefined;
  const [, target, ws] = JSON.parse(key) as string[];
  return { target, ws };
}

/** ブラウザのタブ（id）を指すキー。 */
export const browserKey = (id: string): string => JSON.stringify(["b", id]);

/** DB のタブ（id）を指すキー。 */
export const dbKey = (id: string): string => JSON.stringify(["d", id]);

/** タブを指すキー（サイドバーの行・出しているタブの印）。termKey・browserKey・dbKey と同じ形。 */
export const refKey = (r: TabRef): string =>
  r.kind === "browser"
    ? browserKey(r.id)
    : r.kind === "db"
      ? dbKey(r.id)
      : termKey(r.target, r.ws);
