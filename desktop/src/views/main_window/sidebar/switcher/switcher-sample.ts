// サイドバーの中で選ぶ story の、見本の持ち物（行と、今いるワークスペース）。操作の結果は、ここだけで起きる。
import { createMemo, createSignal } from "solid-js";

import type { CloseAsk } from "../../../../features/workspaces/close_ask.ts";
import { nameErrorText } from "../../../../features/workspaces/names.ts";
import type { Row, TabItem } from "../../../../features/workspaces/rows.ts";
import { T } from "../../../../i18n/index.ts";
import { emptyTab, row, sampleRows } from "./switcher-fixtures.ts";

/** 並び items の中で、key のものを before の前（null なら一番後ろ）へ動かす */
function moveBefore<X>(
  items: readonly X[],
  id: (x: X) => string,
  key: string,
  before: string | null,
): X[] {
  const it = items.find((x) => id(x) === key);
  const rest = items.filter((x) => id(x) !== key);
  if (!it) return rest;
  const at = before === null ? -1 : rest.findIndex((x) => id(x) === before);
  return at < 0 ? [...rest, it] : [...rest.slice(0, at), it, ...rest.slice(at)];
}
/** 1 つ上・下へ動かす（端では動かない） */
function step<X>(
  items: readonly X[],
  id: (x: X) => string,
  key: string,
  dir: "up" | "down",
): X[] {
  const i = items.findIndex((x) => id(x) === key);
  const to = i + (dir === "up" ? -1 : 1);
  const it = items[i];
  if (!it || to < 0 || to >= items.length) return [...items];
  const rest = [...items.slice(0, i), ...items.slice(i + 1)];
  return [...rest.slice(0, to), it, ...rest.slice(to)];
}

/** 見本の持ち物：行と、今いるワークスペース。操作の結果は、ここだけで起きる */
export function createSample(at: string, start: Row[] = sampleRows()) {
  const [raw, setRaw] = createSignal<Row[]>(start);
  const [now, setNow] = createSignal(at);
  const [ask, setAsk] = createSignal<CloseAsk | null>(null);
  let made = 0;
  const rows = createMemo(() =>
    raw().map((r) => {
      const focused = r.gws === now();
      return {
        ...r,
        band: { ...r.band, focused },
        tabs: { ...r.tabs, focused },
      };
    }),
  );
  const editTabs = (
    gws: string,
    f: (items: readonly TabItem[]) => TabItem[],
    show?: string,
  ) =>
    void setRaw((rs) =>
      rs.map((r) => {
        if (r.gws !== gws) return r;
        const items = f(r.tabs.items);
        const want = show ?? r.tabs.shown;
        const shown =
          items.find((t) => t.key === want)?.key ?? items[0]?.key ?? "";
        return { ...r, tabs: { ...r.tabs, items, shown, active: shown } };
      }),
    );
  const show = (gws: string, key: string) => {
    editTabs(gws, (x) => [...x], key);
    setNow(gws);
  };
  return {
    current: () => rows().find((r) => r.gws === now()),
    /** ワークスペースの操作（features/workspaces/controller.ts と同じ形） */
    workspaces: {
      rows,
      goRow: (r: Row) => void setNow(r.gws),
      reorder: (gws: string, dir: "up" | "down") =>
        void setRaw((rs) => step(rs, (r) => r.gws, gws, dir)),
      dropBefore: (gws: string, before: string | null) =>
        void setRaw((rs) => moveBefore(rs, (r) => r.gws, gws, before)),
      createEmptyWorkspace(name: string) {
        const error = nameErrorText(name);
        if (error) return { error };
        const id = `new${++made}`;
        setRaw((rs) => [...rs, row(id, name || `ws${rs.length + 1}`, [])]);
        return { id };
      },
      newWorkspaceAuto: () => `ws${raw().length + 1}`,
      renameInit(gws: string) {
        const r = raw().find((x) => x.gws === gws);
        return r && { current: r.band.title, auto: r.band.autoTitle };
      },
      renameWorkspace(gws: string, name: string) {
        const bad = nameErrorText(name);
        if (bad) return bad;
        setRaw((rs) =>
          rs.map((r) =>
            r.gws === gws
              ? { ...r, band: { ...r.band, title: name || r.band.autoTitle } }
              : r,
          ),
        );
        return undefined;
      },
      async askCloseWorkspace(gws: string) {
        const r = raw().find((x) => x.gws === gws);
        if (!r || gws === now()) return;
        if (r.tabs.items.length > 0)
          setAsk({ place: "switcher", gws, name: r.band.title, losses: [] });
        else setRaw((rs) => rs.filter((x) => x.gws !== gws));
      },
    },
    /** タブの操作（features/workspaces/tabs/controller.ts と同じ形） */
    tabs: {
      selectTab: show,
      moveTabBefore(gws: string, key: string, before: string | null) {
        const from = raw().find((r) => r.tabs.items.some((t) => t.key === key));
        const t = from?.tabs.items.find((x) => x.key === key);
        if (!from || !t) return;
        if (from.gws !== gws) {
          editTabs(from.gws, (x) => x.filter((y) => y.key !== key));
          editTabs(gws, (x) => [...x, t]);
        }
        editTabs(gws, (x) => moveBefore(x, (y) => y.key, key, before));
      },
      moveTabByStep(gws: string, key: string, dir: "up" | "down") {
        editTabs(gws, (x) => step(x, (t) => t.key, key, dir));
        return true;
      },
      tabRenameInit(gws: string, key: string) {
        const t = raw()
          .find((r) => r.gws === gws)
          ?.tabs.items.find((x) => x.key === key);
        return t && { current: t.title, auto: t.title };
      },
      renameTab(gws: string, key: string, name: string) {
        const bad = nameErrorText(name);
        if (!bad)
          editTabs(gws, (x) =>
            x.map((t) =>
              t.key === key ? { ...t, title: name || t.title } : t,
            ),
          );
        return bad;
      },
      closeTabRow: async (gws: string, key: string) =>
        editTabs(gws, (x) => x.filter((t) => t.key !== key)),
    },
    emptyTabs: {
      add(gws: string) {
        const key = `empty${++made}`;
        editTabs(gws, (x) => [...x, emptyTab(key, T("emptyTab.name"))]);
        return key;
      },
    },
    asks: {
      at: () => ask() ?? undefined,
      answer(_place: string, yes: boolean) {
        const a = ask();
        setAsk(null);
        if (a && yes) setRaw((rs) => rs.filter((x) => x.gws !== a.gws));
      },
      cancel: () => void setAsk(null),
    },
  };
}
