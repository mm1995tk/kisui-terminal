/**
 * 通信の層。Pane の中身（App）ごとに、どの層を傍受できるかが違う（app.ts の PaneContent.layers）。傍受するかは、Pane ごと・層ごとに
 * 切り替える。今、傍受できるのは http（HTTPS を含む）だけ。sql（データベースとのやりとり）と tcp（そのほかの通信）は、名前だけがある。
 */
export type Layer = "http" | "sql" | "tcp";
