// ワークスペースの記録（features/workspaces/model.ts）と分割の木を、短い字で書くための作り手。
//
// タブは、ターミナルのタブを `<マシン>:<マシンのワークスペース>`、ほかを `page:<id>`（ブラウザ）・`db:<id>`・`empty:<id>` と書く。
import type { Gws, GwsState } from "../../src/features/workspaces/model.ts";
import {
  refKey,
  type BrowserRef,
  type DbRef,
  type EmptyRef,
  type TabRef,
  type TermRef,
} from "../../src/features/workspaces/refs.ts";
import type { PaneLayout, TreeDir } from "../../src/panes/tree.ts";

type RefOf<S extends string> = string extends S
  ? TabRef
  : S extends `page:${string}`
    ? BrowserRef
    : S extends `db:${string}`
      ? DbRef
      : S extends `empty:${string}`
        ? EmptyRef
        : TermRef;

/** 短い字のタブ。ターミナルのタブの名前はマシンのワークスペースの id、DB の接続はマシン `dev` の `main`。 */
export function tab<S extends string>(short: S): RefOf<S> {
  const at = short.indexOf(":");
  const [kind, id] = [short.slice(0, at), short.slice(at + 1)];
  const ref: TabRef =
    kind === "page"
      ? { kind: "browser", id }
      : kind === "db"
        ? { kind, id, target: "dev", connection: "main" }
        : kind === "empty"
          ? { kind, id }
          : { kind: "term", target: kind, ws: id, title: id };
  return ref as RefOf<S>;
}

/** 短い字のタブの key（refKey）。 */
export const key = (short: string): string => refKey(tab(short));

const shortOf = (r: TabRef): string =>
  r.kind === "term"
    ? `${r.target}:${r.ws}`
    : `${r.kind === "browser" ? "page" : r.kind}:${r.id}`;

/** ワークスペースの id → 中のタブ、から記録を作る。番号は 1 から順、最後に使ったターミナルのタブは最初のもの。 */
export function workspaces(
  spec: Record<string, readonly string[]>,
  over: Record<string, Partial<Gws>> = {},
): GwsState {
  return {
    list: Object.entries(spec).map(([id, shorts], i): Gws => {
      const tabs = shorts.map((s) => tab(s));
      const term = tabs.find((r) => r.kind === "term");
      return {
        id,
        name: "",
        num: i + 1,
        tabs,
        ...(term ? { term: { target: term.target, ws: term.ws } } : {}),
        ...over[id],
      };
    }),
  };
}

/** 記録の並び：ワークスペースの id と、中のタブ（短い字）。 */
export const order = (s: GwsState): string[] =>
  s.list.map((g) => [g.id, ...g.tabs.map(shortOf)].join(" "));

/** ワークスペース id の記録。 */
export const gwsOf = (s: GwsState, id: string): Gws =>
  s.list.find((g) => g.id === id)!;

type Sub = string | PaneLayout;
const node = (x: Sub): PaneLayout => (typeof x === "string" ? { pane: x } : x);
const split =
  (dir: TreeDir) =>
  (a: Sub, b: Sub, ratio = 0.5): PaneLayout => ({
    dir,
    ratio,
    a: node(a),
    b: node(b),
  });

/** 左右・上下に分けた木。Pane は、そのキーの字で書ける。 */
export const right = split("right");
export const down = split("down");
