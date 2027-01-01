// ssh 先のマシンの localhost を、マシンの名前の付いたホスト（`http://dev-vm.localhost:3000/`）で指す決まり（設計は
// docs/design/browser-and-proxy.md の「マシンの名前の付いた localhost」）。DOM も Tauri も使わない（node --test で確かめられる）。
//
// 人に見せる URL も、ページが実際に開く URL も、このホストにする（ポートだけは、手元の待ち受けのもの）。`.localhost` で終わる名前は、
// OS がこのマシン自身につなぎ、WebView が localhost と同じく安全な文脈（secure context）として扱う。ホストがマシンごとに違うので、
// Cookie と保存したデータも、マシンごとに分かれる。手元のマシンの localhost は、`localhost` のまま。

import { LOCAL } from "#desktop/features/sessions/native.ts";
import { isLoopback } from "./loopback.ts";

/** ホストに使うマシン 1 台。 */
export interface NamedMachine {
  target: string;
  /** 画面に出す名前 */
  label: string;
}

/** ホストに書くマシンの名前の長さの上限（ホストの 1 区切りは 63 字まで。重なりを分ける字を足せるように、短くする） */
const MAX_NAME = 40;

/** マシンの名前を、ホストの 1 区切りに書ける字（英小文字・数字・`-`）だけにする。書ける字が無ければ ""。 */
const slug = (label: string): string =>
  label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .slice(0, MAX_NAME)
    .replace(/^-+|-+$/g, "");

/** 行き先から決まる短い字（FNV-1a）。名前がほかのマシンと重なるときに、見分けるために足す。 */
function mark(target: string): string {
  let h = 0x811c9dc5;
  for (const b of new TextEncoder().encode(target))
    h = Math.imul(h ^ b, 0x01000193);
  return (h >>> 0).toString(36);
}

/** マシンの、行き先の字を足した名前。ほかのマシンが増えても減っても変わらない。 */
const marked = (target: string, name: string) => `${name}-${mark(target)}`;

/**
 * ssh 先のマシンの行き先 → ホストに書く名前。同じ字になるマシンでは、先に並ぶものが字を足さない名前を使う（あとからマシンを足しても、
 * 前からあるマシンの URL とブックマークが、そのまま使えるように）。
 */
export function hostNames(
  machines: readonly NamedMachine[],
): ReadonlyMap<string, string> {
  const names = new Map<string, string>();
  const used = new Set<string>();
  for (const { target, label } of machines) {
    if (target === LOCAL || names.has(target)) continue;
    const s = slug(label);
    let name = s === "" ? marked(target, "machine") : s;
    // 字を足した名前が、ほかのマシンの名前そのものと同じこともある
    while (used.has(name)) name = marked(target, name);
    names.set(target, name);
    used.add(name);
  }
  return names;
}

/**
 * ホストに書いた名前 written のマシンの行き先。今は字を足さない名前のマシンも、字を足した名前で指せる（同じ字になる、前に並ぶ
 * マシンを外したあとも、前の URL が使えるように）。
 */
function machineNamed(
  written: string,
  names: ReadonlyMap<string, string>,
): string | undefined {
  const all = [...names];
  return (
    all.find(([, name]) => name === written) ??
    all.find(([target, name]) => marked(target, name) === written)
  )?.[0];
}

/** マシンを指す名前の全部（machineNamed が読むもの）。同じ名前は 1 つだけ。 */
export function writtenNames(
  names: ReadonlyMap<string, string>,
): { name: string; target: string }[] {
  const all = [...names].flatMap(([target, name]) => [
    name,
    marked(target, name),
  ]);
  return [...new Set(all)].map((name) => ({
    name,
    target: machineNamed(name, names)!,
  }));
}

/** URL の指す所。 */
export interface Place {
  /** つなぐマシン */
  target: string;
  /** そのマシンから見た URL（`http://localhost:3000/`） */
  url: string;
  /** 人に見せる URL（`http://dev-vm.localhost:3000/`） */
  shown: string;
}

/** `*.localhost` の、`.localhost` より前。`localhost` そのものは ""。ほかのホストは undefined。 */
function sub(hostname: string): string | undefined {
  const h = hostname.replace(/\.$/, "");
  if (h === "localhost") return "";
  return h.endsWith(".localhost")
    ? h.slice(0, -".localhost".length)
    : undefined;
}

/** `localhost` と同じ所を指す、アドレスのホスト（open_url.rs の reaches_localhost と同じ） */
const SAME_AS_LOCALHOST: ReadonlySet<string> = new Set([
  "127.0.0.1",
  "0.0.0.0",
  "[::1]",
]);

const withHost = (u: URL, hostname: string): string => {
  const v = new URL(u);
  v.hostname = hostname;
  return v.href;
};

/**
 * マシン target から見た URL url を、人に見せる形にする。ssh 先の localhost 系に、マシンの名前を付ける。url の中の区切りは、
 * マシンの名前として読まない（`http://app.localhost/` は、app という名前のマシンがあっても、target のもの）。
 */
export function shownOn(
  target: string,
  url: string,
  names: ReadonlyMap<string, string>,
): string {
  const own = names.get(target);
  if (own === undefined || !isLoopback(url)) return url;
  const u = new URL(url);
  const before = sub(u.hostname);
  if (before !== undefined)
    return withHost(u, `${before === "" ? "" : `${before}.`}${own}.localhost`);
  return SAME_AS_LOCALHOST.has(u.hostname)
    ? withHost(u, `${own}.localhost`)
    : url;
}

/**
 * マシン target のタブで url を開くとき、どのマシンの、どの URL かを決める。
 *   - `dev-vm.localhost`（その前に区切りがあってもよい）は、タブのマシンによらず、dev-vm の localhost。
 *   - ほかの localhost 系は、タブのマシンのもの。ssh 先なら、マシンの名前を付けて見せる。
 *   - localhost 系でない URL は、そのまま。
 */
export function placeOf(
  target: string,
  url: string,
  names: ReadonlyMap<string, string>,
): Place {
  const here = { target, url, shown: shownOn(target, url, names) };
  if (!isLoopback(url)) return here;
  const u = new URL(url);
  const before = sub(u.hostname);
  if (before !== undefined && before !== "") {
    const at = before.lastIndexOf(".") + 1;
    const named = machineNamed(before.slice(at), names);
    if (named !== undefined) {
      const inside = withHost(u, `${before.slice(0, at)}localhost`);
      return {
        target: named,
        url: inside,
        shown: shownOn(named, inside, names),
      };
    }
  }
  return here;
}

/**
 * native 側が返した、手元の待ち受けの URL opened（`http://127.0.0.1:<ポート>/`）を、見せる URL shown と同じホストで開く形にする。
 * マシンの名前が付いていない shown（`http://[::]:3000/` など）では、待ち受けにつながらないことがあるので、opened のまま。
 */
export function openedAt(shown: string, opened: string): string {
  const { hostname } = new URL(shown);
  return sub(hostname) === undefined
    ? opened
    : withHost(new URL(opened), hostname);
}
