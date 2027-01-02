// 開くものを人に選んでもらってからタブを作る App（DB。接続を選ぶ）に、kisui が頼む口。

import type { GwsState } from "../workspaces/model.ts";

/** できたタブ key を、ワークスペースの記録 s のどこに置くかを決める（足した記録を受け取り、置き直した記録を返す）。 */
export type PlaceTab = (s: GwsState, key: string) => GwsState;

export interface TabPicker {
  /** 選ぶ Dialog を出す。選んだもののタブを、ワークスペース gid（省くと今のワークスペース）に足し、place で置く */
  openPicker(gid?: string, place?: PlaceTab): void;
}
