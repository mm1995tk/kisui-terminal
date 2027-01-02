// `kisui db` の返すエラーの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const command = {
  "dbCli.err.notDb": {
    ja: 'タブ "{tab}" は Database tab ではありません（kisui tab list で各タブの種類が分かります）',
    en: 'The tab "{tab}" is not a database tab (kisui tab list prints the kind of each tab)',
  },
  "dbCli.err.reach": {
    ja: "{from} の Pane が Database tab を開けるのは、Window の前の人が {from} を許している間だけです（Machine の Dialog で {from} を選び p を押す）。ユーザーに開いてもらってください。",
    en: "A pane of {from} may open a database tab only while the person at the window allows {from} (in the machine dialog, choose {from} and press p). Ask the user to open it.",
  },
  "dbCli.err.askEach": {
    ja: "この PC の Pane に「操作のたびに聞く」が設定されているので、リモートの Machine は、この PC の Database tab の結果と履歴を読めません。ユーザーに Window で行ってもらってください。",
    en: "A pane of this computer is set to ask the person every time, so a remote machine may not read the result or the history of a database tab of this computer. Ask the user to do it in the window.",
  },
  "dbCli.err.agentNone": {
    ja: "この接続でのコーディングエージェントの権限は SQL の実行を許していない（kisui db connections の RUN が none）ので、このタブの結果と履歴は渡しません。結果と履歴は、人が人の権限で実行したものです。",
    en: "The permission of a coding agent on this connection does not allow running SQL (RUN is none in kisui db connections), so the result and the history of this tab are not given. The result and the history are what the person ran with the permission of the person.",
  },
  "dbCli.err.agentUser": {
    ja: "この接続では、コーディングエージェントは別の DB のユーザー（agent-user）でログインするので、このタブの結果と履歴は渡しません。人は接続の user で実行したので、エージェントのユーザーが読めない行を読んでいることがあります。",
    en: "The coding agent logs in to this connection as another database user (agent-user), so the result and the history of this tab are not given: the person ran them as the user of the connection, and may have read rows that the agent's user may not.",
  },
  "dbCli.err.noOwnWorkspace": {
    ja: "この Pane の Workspace が見つかりません。--workspace で Workspace を指してください。",
    en: "The workspace of this pane was not found. Point at a workspace with --workspace.",
  },
  "dbCli.err.running": {
    ja: "この Database tab は文を実行している間です。終わってからもう一度実行してください。",
    en: "A statement is running in this database tab. Run the command again when it ends.",
  },
  "dbCli.err.noResult": {
    ja: "この Database tab には、閉じる結果のタブがありません。",
    en: "This database tab has no result tab to close.",
  },
} as const satisfies Entries;
