// ファイルをダウンロードする App（内蔵ブラウザ）が、終わったダウンロードを kisui の知らせとコマンドに渡す口。

/** 終わったダウンロード 1 つ（#204。native 側の download.rs が知らせる）。 */
export interface DownloadDone {
  /** 開く・表示するときの番号（保存できなかったときは 0） */
  id: number;
  /** ファイルの名前 */
  name: string;
  /** 保存したフォルダ */
  dir: string;
  /** 保存できたか */
  ok: boolean;
}

export interface DownloadNotices {
  /** 知らせているもの（古い順） */
  downloads(): readonly DownloadDone[];
  /** 知らせをやめる */
  dropDownload(d: DownloadDone): void;
  /** ファイルを開く・フォルダを表示する。できなければ、App が理由を知らせて false */
  useDownload(d: DownloadDone, how: "open" | "reveal"): Promise<boolean>;
  /** いちばん新しい、保存できたもの */
  lastDownload(): DownloadDone | undefined;
}
