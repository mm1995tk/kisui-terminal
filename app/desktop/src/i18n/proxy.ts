// プロキシのパネル（#409）の文。
import type { Entries } from "./entry.ts";

export const proxy = {
  "proxyCli.err.kind": {
    ja: "Tab「{tab}」は Database tab です。プロキシに通せるのは Terminal tab と Browser tab だけです。",
    en: 'Tab "{tab}" is a database tab. Only terminal tabs and browser tabs go through the proxy.',
  },
  "proxyCli.err.held": {
    ja: "Tab「{tab}」に、止めている要求が {count} 件あります。パネルを閉じる・止めるのをやめると、そのまま行き先に送られるので、断りました。プロキシのパネルで流すか捨てるよう、ユーザーに頼んでください。",
    en: 'Tab "{tab}" has {count} held requests. Closing the panel or turning holding off would send them on as they are, so it was refused: ask the user to forward or drop them in the proxy panel.',
  },
  "proxyCli.err.busy": {
    ja: "その Tab は今、プロキシに通し始めているところです。少し待ってから、もう一度試してください。",
    en: "The proxy is starting for that tab now. Try again in a moment.",
  },
  "proxy.title": "Proxy",
  "proxy.mark.hint": {
    ja: "このペインの HTTP・HTTPS は、記録するプロキシを通っています（リーダーの x s でやめる）",
    en: "The HTTP and HTTPS of this pane go through the recording proxy (leader x s stops it)",
  },
  "proxy.layer.http": "HTTP",
  "proxy.layer.http.hint": {
    ja: "このペインの HTTP・HTTPS を記録する。やめている間は、プロキシを通るだけで、何も記録しない（t）",
    en: "Record the HTTP and HTTPS of this pane. When off, they only pass through the proxy and nothing is recorded (t)",
  },
  "proxy.layer.sql": "SQL",
  "proxy.layer.tcp": "TCP",
  "proxy.layer.later": { ja: "まだ使えません", en: "Not available yet" },
  "proxy.where.term": {
    ja: "{machine} · 127.0.0.1:{port} · このペイン",
    en: "{machine} · 127.0.0.1:{port} · this pane",
  },
  "proxy.where.browser": {
    ja: "127.0.0.1:{port} · このペイン（ログインは別）",
    en: "127.0.0.1:{port} · this pane, with its own logins",
  },
  "proxy.empty.term": {
    ja: "まだ何も通っていません。このペインで curl などを動かしてください。HTTPS_PROXY の変数を読まないプログラムは通りません。",
    en: "Nothing has passed yet. Run a command such as curl in this pane. Programs that do not read HTTPS_PROXY do not pass.",
  },
  "proxy.empty.browser": {
    ja: "まだ何も通っていません。ページは、このタブだけのデータで、プロキシを通して読み直しました。ほかのタブのログインは、ここでは見えません。ページを開くか、読み込み直してください。",
    en: "Nothing has passed yet. The page was reloaded through the proxy with data of its own, so the logins of the other tabs are not visible here. Open a page or reload it.",
  },
  "proxy.empty.off": {
    ja: "HTTP を切っているので、何も記録しません。このペインの通信は、プロキシを通り続けます。記録するには、HTTP を入れてください。",
    en: "HTTP is off, so nothing is recorded. The traffic of this pane still goes through the proxy. Turn HTTP on to record it.",
  },
  "proxy.col.method": { ja: "メソッド", en: "Method" },
  "proxy.col.status": { ja: "状態", en: "Status" },
  "proxy.col.url": { ja: "ホストとパス", en: "Host and path" },
  "proxy.col.size": { ja: "大きさ", en: "Size" },
  "proxy.col.time": { ja: "時間", en: "Time" },
  "proxy.detail.none": {
    ja: "通信を選ぶと、要求と応答が出ます。",
    en: "Select an exchange to see its request and response.",
  },
  "proxy.detail.loading": { ja: "読んでいます…", en: "Reading…" },
  "proxy.side.request": { ja: "要求", en: "Request" },
  "proxy.side.response": { ja: "応答", en: "Response" },
  "proxy.headers": { ja: "ヘッダー", en: "Headers" },
  "proxy.body": { ja: "本文", en: "Body" },
  "proxy.body.empty": { ja: "本文はありません。", en: "No body." },
  "proxy.body.binary": {
    ja: "本文は字ではありません（{size}）。",
    en: "The body is not text ({size}).",
  },
  "proxy.body.encoded": {
    ja: "本文は {encoding} で圧縮されていて、出せません（{size}）。",
    en: "The body is compressed with {encoding}, which cannot be shown ({size}).",
  },
  "proxy.body.truncated": {
    ja: "本文は {size} あり、先頭だけを残しています。",
    en: "The body is {size}; only its beginning is kept.",
  },
  "proxy.hint.side": "request / response",
  "proxy.hint.back": "back to the pane",
  "proxy.hint.edit": "edit and resend",
  "proxy.hint.send": "send",
  "proxy.hint.cancelEdit": "stop editing",
  "proxy.hold.start": "Hold requests",
  "proxy.hold.stop": "Stop holding",
  "proxy.hold.hint": {
    ja: "このタブの要求を、送る前に止めて、1 つずつ流す・書き換える・捨てる（i）",
    en: "Hold the requests of this tab before they are sent, to forward, edit or drop each one (i)",
  },
  "proxy.hold.count": {
    ja: "要求を止めています · {count} 件",
    en: "Holding requests · {count} held",
  },
  "proxy.held.note": {
    ja: "止めています。この要求は、まだ送っていません。",
    en: "Held: this request has not been sent yet.",
  },
  "proxy.held.forward": "Forward",
  "proxy.held.edit": "Edit",
  "proxy.held.drop": "Drop",
  "proxy.edited": {
    ja: "送る前に、パネルで書き換えたもの",
    en: "Edited in the panel before it was sent",
  },
  "proxy.body.unread": {
    ja: "止めている間、本文は読んでいません（大きさが分からないか、記録に残せる大きさを超えています）。そのまま送ります。",
    en: "The body has not been read while the request is held (its size is unknown, or it is larger than the record keeps). It is sent as it is.",
  },
  "proxy.hint.hold": "hold requests",
  "proxy.hint.holdOff": "stop holding",
  "proxy.hint.forward": "forward",
  "proxy.hint.editHeld": "edit and forward",
  "proxy.hint.drop": "drop",
  "proxy.hint.http": "record HTTP",
  "proxy.hint.httpOff": "stop HTTP",
  "proxy.edit.heldTitle": "Edit and forward #{id}",
  "proxy.edit.forward": "Forward",
  "proxy.edit.body.unread": {
    ja: "止めている要求の本文は読んでいない（大きさが分からないか、記録に残せる大きさを超えています）ので、ここでは書き換えられません。そのまま送ります。",
    en: "The body of the held request has not been read (its size is unknown, or it is larger than the record keeps), so it cannot be edited here. It is sent as it is.",
  },
  "proxy.resentFrom": { ja: "#{id} を送り直したもの", en: "Resent from #{id}" },
  "proxy.edit.title": "Edit and resend #{id}",
  "proxy.edit.method": { ja: "メソッド", en: "Method" },
  "proxy.edit.url": "URL",
  "proxy.edit.connectTo": { ja: "つなぐ先", en: "Connect to" },
  "proxy.edit.connectToHint": {
    ja: "元の通信は、URL のホストではなく、ここ（host:port）につないでいました（curl --connect-to と同じ）。要求はここに送り、URL の名前を Host にします。空にすると、URL のホストに送ります。",
    en: "The original exchange connected here (host:port) instead of the host of the URL, as curl --connect-to does. The request is sent here, with the name in the URL as Host. Clear it to send to the host of the URL.",
  },
  "proxy.edit.headersHint": {
    ja: "1 行に 1 つ、「名前: 値」の形で書きます。Host は URL から、Content-Length は本文から決まります。",
    en: "One header on each line, as Name: value. Host comes from the URL, and Content-Length from the body.",
  },
  "proxy.edit.body.binary": {
    ja: "本文は字ではありません（{size}）。元のまま送ります。",
    en: "The body is not text ({size}); it is sent as it was.",
  },
  "proxy.edit.body.encoded": {
    ja: "本文は圧縮されています（{size}）。元のまま送ります。",
    en: "The body is compressed ({size}); it is sent as it was.",
  },
  "proxy.edit.body.cut": {
    ja: "本文は先頭だけを残しているので（{size}）、元のままでは送れません。ここに書いた本文を送ります。",
    en: "Only the beginning of the body ({size}) was kept, so it cannot be sent as it was. The body you write here is sent.",
  },
  "proxy.edit.send": "Send",
  "proxy.edit.sending": { ja: "送っています…", en: "Sending…" },
  "proxy.edit.cancel": "Cancel",
  "proxy.edit.badHeader": {
    ja: "ヘッダーの {line} 行目が「名前: 値」の形ではありません。",
    en: "Line {line} of the headers is not in the form Name: value.",
  },
} as const satisfies Entries;
