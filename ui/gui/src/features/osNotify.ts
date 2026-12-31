// OS の通知を出してもらう口。kisui の部分も App（ターミナル）も、ここの形で頼む。

/** OS の通知に渡すもの。`silent` が真なら音を鳴らさない。 */
export interface OsNotification {
  title: string;
  body?: string;
  silent: boolean;
}

/**
 * OS の通知を出す。`onResponse` は押された・閉じられたのとき 1 回だけ呼ばれる。出せなければ例外。
 * `focus` が真なら、押されたとき native 側が Window を前に出す。返す関数は、欄が無くなるときに呼ぶ（以後の返事を捨てる）。
 * 本物は infrastructure/tauri/notify.ts。
 */
export type ShowOsNotification = (
  n: OsNotification,
  focus: boolean,
  onResponse: (kind: "activated" | "closed") => void,
) => Promise<() => void>;
