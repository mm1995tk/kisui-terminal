// ワークスペースごとに、どのページのタブ（ターミナルのタブでないもの。model.ts）を出しているか。ページの中身は知らず、id だけを持つ。
// 覚えない（起動したときは、どのワークスペースもターミナルから始める）。DOM も Tauri も使わない。
import { createSignal } from "solid-js";

import {
  refKey,
  shownContent,
  shownPage,
  type Gws,
  type PageRef,
  type TabRef,
} from "./model.ts";

/** ワークスペースの id → 出しているページのタブの id。無ければターミナルのタブを出している。 */
export type Views = Readonly<Record<string, string>>;

/** ワークスペース gid で出すものを、ページのタブ id に替える（null はターミナルのタブ）。 */
export function showIn(v: Views, gid: string, id: string | null): Views {
  if (id !== null) return v[gid] === id ? v : { ...v, [gid]: id };
  if (!(gid in v)) return v;
  const { [gid]: _, ...rest } = v;
  return rest;
}

/** ページのタブ id を出しているワークスペースを、ターミナルのタブに戻す（そのタブを閉じたとき）。 */
export const dropIn = (v: Views, id: string): Views =>
  Object.values(v).includes(id)
    ? Object.fromEntries(Object.entries(v).filter(([, x]) => x !== id))
    : v;

/** タブを、ワークスペース from から to へ移したときのこと（所属と並びは membership.ts の moveTabTo）。 */
export interface Moved {
  /** 移したページのタブの id。ターミナルのタブを移したときは null */
  tab: string | null;
  from: string;
  to: string;
  /** to で、移したタブを出すか（ターミナルのタブなら、to が覚えているページのタブを外す） */
  show: boolean;
  /** 移す前に to が出していたページのタブの id（覚えずに出していたものも。ターミナルのタブを出していれば undefined） */
  destShown?: string;
}

/**
 * タブを移したときの書き換え（#308）。
 * - from がそのタブを出していたなら、出すのをやめる（from は、ターミナルのタブを出す。無ければ、残りの最初のページのタブ）。
 * - show でなければ、to が出しているもの（destShown）を覚えさせて、変えない。覚えさせないと、ページのタブだけのワークスペースは
 *   「最初のページのタブ」か、入ってきたターミナルのタブを出すので、先頭に入れたタブ・移したターミナルのタブに替わってしまう。
 */
export function moveIn(v: Views, p: Moved): Views {
  const left =
    p.tab !== null && v[p.from] === p.tab ? showIn(v, p.from, null) : v;
  if (p.show) return showIn(left, p.to, p.tab);
  return p.destShown === undefined ? left : showIn(left, p.to, p.destShown);
}

/** createShownPages が返す持ち物。 */
export type ShownPages = ReturnType<typeof createShownPages>;

/** 出しているページのタブの持ち物を作る。 */
export function createShownPages(deps: {
  /** 内蔵ブラウザのタブ id があるか（記録だけが残っていて出せないものは、出さない） */
  hasBrowser: (id: string) => boolean;
}) {
  const [views, setViews] = createSignal<Views>({});
  const { hasBrowser } = deps;
  const contentOf = (g: Gws): TabRef | undefined =>
    shownContent(g, views()[g.id], hasBrowser);
  return {
    views,
    hasBrowser,
    /** ワークスペース g が今出しているページのタブ。ターミナルのタブを出していれば undefined */
    pageOf: (g: Gws): PageRef | undefined =>
      shownPage(g, views()[g.id], hasBrowser),
    /** ワークスペース g が今出している中身（model.ts の shownContent）。今いるワークスペースのものは、controller.ts の shownContent で読む */
    contentOf,
    /** contentOf の key（refKey） */
    keyOf: (g: Gws): string | undefined => {
      const r = contentOf(g);
      return r && refKey(r);
    },
    /** ワークスペース gid で、ページのタブ ref を出す（null はターミナルのタブ）。出せないものなら、替えない */
    show(gid: string, ref: Pick<PageRef, "kind" | "id"> | null): void {
      if (ref?.kind === "browser" && !hasBrowser(ref.id)) return;
      setViews((v) => showIn(v, gid, ref && ref.id));
    },
    drop: (id: string): void => void setViews((v) => dropIn(v, id)),
    move: (p: Moved): void => void setViews((v) => moveIn(v, p)),
  };
}
