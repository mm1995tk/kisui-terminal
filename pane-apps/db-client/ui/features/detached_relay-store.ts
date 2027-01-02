// Main Window の画面の側の、Detached Window に置いた Database tab の中継（detached_relay-main_window.ts の DbRelay）を、Database tab の
// 持ち物（controller.ts）につなぐ（#611）。作るのは、App の登録表 registry/tab_apps.ts。画面にも Tauri にも触らない。
import {
  createEffect,
  createSignal,
  on,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import {
  DbRelay,
  type DbRelayOs,
  type DbRelayTabs,
} from "./detached_relay-main_window.ts";

/** createDbRelay が返す持ち物。 */
export type DbRelayStore = ReturnType<typeof createDbRelay>;

/**
 * Detached Window に置いた Database tab の中継を始める。native 側の知らせ（タブを持つ Window が替わった・Detached Window の画面の操作）を
 * DbRelay に渡し、タブの状態が変わるたびに、その Window の画面に渡す。
 * tabs の読み出し（exists・sql・head・run・structure）は signal として読めるもの（変わったら渡し直す）。
 * Solid の所有者の中で呼ぶ。
 */
export function createDbRelay(deps: {
  os: DbRelayOs;
  tabs: DbRelayTabs;
  /**
   * Main Window で人に聞いている Dialog（パスワード・kisui db propose の上書き）の、相手の Database tab（聞いていなければ
   * undefined）。Detached Window にあるタブのためなら、Main Window を前に出す。signal として読めるもの
   */
  askedTab: () => string | undefined;
  /**
   * Database tab を閉じる。利用者が Detached Window を閉じようとしたときに呼ぶ（Detached Window を閉じると、そのタブも閉じる）。
   * 書きかけの SQL があれば、渡す側が Main Window で確認の Dialog を出す。返す値は、タブがもう無いか（確認を待っているときは false）。
   * 渡さなければ、閉じようとしても何もしない。
   */
  closeTab?: (tab: string) => boolean;
}) {
  const { os, tabs } = deps;
  // Detached Window にあるタブが変わったら進める（DbRelay は signal ではない）
  const [version, setVersion] = createSignal(0);
  const relay = new DbRelay({
    os,
    tabs: {
      ...tabs,
      // 操作を行うときと、渡すものを読むときに、ここの effect が読むものを増やさない
      exists: (t) => untrack(() => tabs.exists(t)),
      sql: (t) => untrack(() => tabs.sql(t)),
      head: (t) => untrack(() => tabs.head(t)),
      run: (t) => untrack(() => tabs.run(t)),
      structure: (t) => untrack(() => tabs.structure(t)),
    },
    onChange: () => setVersion((v) => v + 1),
  });

  // Detached Window にあるタブの状態が変わったら、渡し直す（DbRelay が、前に渡したものと違う部分だけを渡す）
  createEffect(() => {
    void version();
    for (const tab of relay.detachedTabs()) {
      // 読んで、変わったら、ここをもう一度動かす
      tabs.exists(tab);
      tabs.sql(tab);
      tabs.head(tab);
      tabs.run(tab);
      tabs.structure(tab);
      untrack(() => relay.sync(tab));
    }
  });

  // Detached Window にあるタブのために、Main Window で人に聞いている（パスワード・kisui db propose の上書き）。Main Window を
  // 前に出し、答えたら、そのタブの Detached Window を前に戻す（結果はそこに出るので、続けて作業できるように）
  let askedFrom: { tab: string; label: string } | undefined;
  createEffect(
    on(deps.askedTab, (tab) => {
      const back = askedFrom;
      askedFrom = undefined;
      const label = tab === undefined ? undefined : relay.holder(tab);
      if (tab !== undefined && label !== undefined) {
        askedFrom = { tab, label };
        os.focusMain().catch(() => {});
        return;
      }
      if (tab === undefined && back && relay.holder(back.tab) === back.label)
        os.focusWindow(back.label).catch(() => {});
    }),
  );

  // await の後は Owner が無いので、onCleanup は先に登録する
  const offs: (() => void)[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(async () => {
    const listening = [
      await os.onDbDetached((e) => relay.moved(e)),
      await os.onFromDetached((e) =>
        relay.fromDetached(e.label, e.tab, e.messages),
      ),
    ];
    const closeTab = deps.closeTab;
    if (os.onCloseRequested && closeTab)
      listening.push(
        await os.onCloseRequested((e) => {
          // タブを閉じてから、Window から外す（native 側が Window を閉じる）。DbRelay がその Window を覚えているかは見ない：この画面が
          // 読み込み直されたあとは、DbRelay は忘れているが、native 側は覚えたまま閉じるのを止めるので、ここで外さないと Window が残る
          // 確認を待っている間は、Window を残す（閉じると決めて、タブが無くなったら、DbRelay が外す）
          if (closeTab(e.tab)) os.release(e.tab).catch(() => {});
        }),
      );
    if (disposed) listening.forEach((f) => f());
    else offs.push(...listening);
  });

  return {
    /** Database tab を今持っている Detached Window のラベル。Main Window にあれば undefined。signal として読める。 */
    holder(tab: string): string | undefined {
      void version();
      return relay.holder(tab);
    },
  };
}
