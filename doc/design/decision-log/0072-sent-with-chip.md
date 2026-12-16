# 0072 app 経由の投稿の Sent with chip

- 状態: decided
- 作成日: 2026-12-16
- 最終更新日: 2026-12-16
- 関連: `doc/design/html-rendering.md`, [0070-sent-using-footer.md](0070-sent-using-footer.md), [0054-bot-author-resolution.md](0054-bot-author-resolution.md)

## 背景

Issue #310。0070 で、Slack の MCP server が `text` の末尾に付ける `*使用して送信されました* <app 名>` / `*Sent using* <app 名>` の footer を本文から切り離し、本文の直下に控えめな 1 行として表示した。その後 Slack は表示を変え、この投稿の投稿者名の右に `Sent with` と app icon の chip を出し、本文の下には何も出さなくなった。

ユーザーが 2026-12-16 に slapex で export した実データでは、新しい表示になった 2026-12 の投稿も `text` の末尾に `*使用して送信されました* <app 名>` を持っていた。0070 の判別はそのまま当たり、footer は本文の下に出ていた。データは変わらず、Slack の client の描画だけが変わったと読める。

一方、ユーザーによれば、Slack では以前の投稿(0070 で扱った投稿など)は今も本文の下の 1 行として表示される。

Slack の文書(docs.slack.dev の changelog、Slack MCP server の概要、`conversations.history` と `message` event の reference)を 2026-12-16 に確かめたが、この表示(`Sent with` / `Sent using`)と、user が投稿した message で送信元の app の名前や icon を持つ field は記述されていなかった。Help Center の MCP の guide は取得できなかった(HTTP 429)。

## 候補

- (A) footer を判別した投稿はすべて、投稿者名の右の chip として表示する。
- (B) 新旧の投稿を見分け、新しい投稿だけ chip にし、以前の投稿は本文の下の 1 行のままにする。
- (C) 0070 の表示(本文の下の 1 行)を続ける。

chip の中身:

- (a) `Sent with <app 名>`(`Sent with` は固定の英語)。
- (b) footer の label と app 名をそのまま(`使用して送信されました <app 名>` など)。
- (c) app 名だけ。

## 検討内容

- (B) は Slack の今の表示に最も近いが、見分ける根拠が要る。`text` は新旧で同じ形であり、Slack の文書にも根拠となる field が無い。生の API response(`app_id`、`metadata` など)は確かめておらず、推測の field で実装すると、外れた場合に新しい投稿の chip が出なくなる。
- (A) は `text` だけで完結し、0070 の判別をそのまま使える。以前の投稿の表示が Slack の今の表示とずれるが、内容は失われず、位置と見た目が変わるだけである。
- (C) は Issue の求める追従にならない。
- chip の中身について、ユーザーは「なるべく Slack のデザインに合わせる。app icon が取れないなら app 名だけ」と判断した。Slack の chip は `Sent with` と app icon であり、icon の位置に app 名を置く (a) がこれに当たる。app icon は、user が投稿した message から app を引く手段を文書で確かめられないため使わない。
- (b) は footer の label(`使用して送信されました` / `Sent using`)が Slack の chip の文言(`Sent with`)と異なり、Slack の表示から離れる。slapex の出力は言語を持たず、`APP` chip も固定の英語であるため、`Sent with` も固定の英語にする。
- (c) は label を失い、何の chip か分かりにくい。

## 決定

(A) と (a) を採用する。

- 判別は 0070 の規則(`text` の最後の行の `*<label>* <app 名>`)をそのまま使う。
- chip は投稿者名の右(`APP` chip がある場合はその右)、投稿時刻の左に、`Sent with <app 名>` と表示する。app 名は mrkdwn から変換して太字にし、mention はハイライトしない。
- chip は灰色の背景に小さい muted color の文字で 1 行に収め、長い app 名は省略記号で切る。行の幅が足りない場合は投稿者名より先に chip を縮め、投稿者名を折り返さない(PR #311 の review の指摘)。
- footer だけの `text` は本文を表示せず、chip だけを表示する。
- 本文の下の 1 行(0070 の `message-footer`)は廃止する。

0070 の表示の決定は本ログで上書きし、0070 の状態を `superseded` にする。判別の規則は 0070 のまま維持する。

## 理由

- 実データで確かめられた `text` の形だけで判別でき、推測の実装を避けられる。
- Slack の今の表示(投稿者名の右の chip)に、取得できる情報の範囲で最も近い。
- 以前の投稿のずれは表示の位置にとどまり、内容は失われない。

## 影響

- `internal/export/message_view.go` の `splitSentUsingFooter` は本文と app 名を返し、`render.MessageView.SentWith` に app 名を渡す。`Footer` は廃止した。
- template は `message-head` の `APP` chip の後に `badge-sent-with` を出し、本文の下の `message-footer` を出さない。`style.css` の `.message-footer` を `.badge-sent-with` に置き換えた。
- 同梱 sample export の `style.css` が変わる。sample の fixture には footer を持つ投稿が無いため、`index.html` の見た目は変わらない。

## 後から見直す条件

- 生の API response で、新しい表示の投稿だけが持つ field(`app_id`、`metadata` など)が確かめられた場合。(B) と app icon の表示を検討する。
- Slack が chip の文言や形を変えた場合、または `text` への footer の付加をやめた場合。
- 他の locale の footer や、`_Sent using_`(斜体)、`, with interactive elements` の付く形などが実データで確かめられた場合。判別の規則の拡張を検討する(0070)。
