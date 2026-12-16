# 0072 app 経由の投稿の Sent with chip

- 状態: decided
- 作成日: 2026-12-16
- 最終更新日: 2026-12-16
- 関連: `doc/design/html-rendering.md`, `doc/design/slack-api-usage.md`, [0070-sent-using-footer.md](0070-sent-using-footer.md), [0054-bot-author-resolution.md](0054-bot-author-resolution.md)

## 背景

Issue #310。0070 で、Slack の MCP server が `text` の末尾に付ける `*使用して送信されました* <app 名>` / `*Sent using* <app 名>` の footer を本文から切り離し、本文の直下に控えめな 1 行として表示した。その後 Slack は表示を変え、新しい投稿では投稿者名の右に `Sent with` と app icon の chip を出し、本文の下には何も出さなくなった。ユーザーによれば、以前の投稿は今も本文の下の 1 行として表示される。

Slack の文書(docs.slack.dev の changelog、Slack MCP server の概要、`conversations.history` と `message` event の reference)を 2026-12-16 に確かめたが、この表示と、送信元の app を表す field は記述されていなかった。Help Center の MCP の guide は取得できなかった(HTTP 429)。

そこで同日、ユーザーが同じ workspace の 2 件の投稿を `conversations.history` で取得し、生の response を比べた。

| field | 2026-11 の投稿(Slack では本文の下) | 2026-12 の投稿(Slack では chip) |
| --- | --- | --- |
| `text` の末尾 | `*使用して送信されました* <app 名>` | 同じ形 |
| `blocks` | 本文の block の後に、`block_id` が `mcp_attribution_footer` の `context` block。その `mrkdwn` element は `text` の末尾の footer と同じ文字列 | 同じ |
| `mcp_app` | 無い | `id`、`name`(app 名)、`icons`(`image_32` から `image_72`) |
| `app_id` | ある | 前の投稿と同じ値。app ごとの値ではなく、Slack の MCP server 側の app を指すとみられる |
| `bot_id` / `bot_profile` / `subtype` / `metadata` | 無い | 無い |

`mcp_app` の icon の URL は、`bot_profile` の icon と同じ公開 asset の host だった。

当初、この PR は `text` だけで判別し、すべての投稿を app 名の chip にした(app icon と新旧の区別は取得手段を確かめられないとした)。生の response を確かめた結果、icon が取得でき、新旧も見分けられると分かったため、決定を改めた。

## 候補

表示:

- (A) footer を判別した投稿はすべて、投稿者名の右の chip として表示する。
- (B) `mcp_app` を持つ投稿だけ chip にし、持たない投稿は 0070 のとおり本文の下の 1 行にする。
- (C) 0070 の表示(本文の下の 1 行)を続ける。

chip の中身:

- (a) `Sent with <app 名>`。
- (b) `Sent with <app icon>`。icon を保存できない場合は app 名で代える。
- (c) `Sent with <app icon> <app 名>`。

判別:

- (i) 0070 の規則(`text` の最後の行の既知の label)だけで判別する。
- (ii) attribution block だけで判別する。
- (iii) attribution block を優先し、block が無い、または `text` の末尾と一致しない場合は 0070 の規則で判別する。

## 検討内容

- (B) は、比べた 2 件で Slack の表示と一致した。`mcp_app` の有無を見るだけで、新しい投稿を chip、以前の投稿を本文の下に出せる。
- (A) は以前の投稿の表示が Slack とずれる。(C) は Issue の求める追従にならない。
- chip の中身について、ユーザーは「なるべく Slack のデザインに合わせる。app icon が取れないなら app 名だけ」と判断した。icon は `mcp_app.icons` から取れるため、Slack と同じ (b) にする。app 名は icon の代替テキストと chip の `title` に入れ、hover で読めるようにする。(c) は Slack に無い app 名を足す。
- `Sent with` は footer の label の言語によらず固定の英語とする。slapex の出力は言語を持たず、`APP` chip も固定の英語である。
- (ii) は locale に依存せず、本文がたまたま label で終わる場合の誤判別も無い。ただし block を確かめたのは 2 件だけで、0070 で扱った投稿や既存の fixture は `text` しか持たない。block が無い投稿を判別できなくなる。
- (iii) は block があれば locale に依存せず判別し、無ければ 0070 と同じ結果になる。本文の表示は `text` から作るため、どちらの判別でも `text` の末尾から footer を切り離す。
- icon は `bot_profile` の icon と同じく avatar として保存する。公開 asset なので Authorization header を付けない(`doc/guidelines/credential-scope-guidelines.md`)。認証情報の付与条件は変わらない。

## 決定

(B)、(b)、(iii) を採用する。

- footer の判別: `blocks` に `block_id` が `mcp_attribution_footer` の `context` block があり、その最初の `mrkdwn` element の文字列で `text` が終わり、その直前が `text` の先頭または空白の場合は、それを footer とする。それ以外は 0070 の規則で判別する。
- 表示の出し分け: `mcp_app` が空でない `name` を持つ投稿は、投稿者名の右(`APP` chip がある場合はその右)、投稿時刻の左に、`Sent with` と app icon の chip を出す。footer は本文から切り離し、本文の下には出さない。`mcp_app` を持たない投稿で footer を判別した場合は、0070 のとおり本文の下の 1 行として出す。
- chip の中身: icon は `mcp_app.icons` の `image_72`(無ければ `image_48`)を avatar として保存する。chip の `title` と icon の代替テキストには app 名を入れる。icon を保存できない場合は、icon の位置に app 名を太字で出す。
- chip の見た目: 灰色の背景に小さい muted color の文字で 1 行に収め、長い app 名は省略記号で切る。行の幅が足りない場合は投稿者名より先に chip を縮め、投稿者名を折り返さない(PR #311 の 1 回目の review の指摘)。icon のある chip は `Sent with` の文字から縮め、icon と余白の幅(22px)より狭くしない。幅の狭い画面で投稿者名が長いと、chip が余白だけの帯になり icon が見えなくなるためである(2 回目の review の指摘)。この幅の分だけ、chip が無い場合より投稿者名が早く折り返すことがある。icon を求める順は、表示と同じく本文の emoji より前にする。
- footer だけの `text` は本文を表示しない。

0070 の表示は、`mcp_app` を持たない投稿にそのまま残る。0070 の判別の規則は、attribution block が無い場合の fallback として残る。

## 理由

- 比べた 2 件で、`mcp_app` の有無が Slack の新旧の表示と対応した。
- icon を取得できるため、ユーザーの判断(icon が取れないなら app 名だけ)に従うと icon を出すことになる。
- attribution block を優先しつつ 0070 の規則を残すことで、block を持たない投稿の判別を失わない。

## 影響

- `internal/slack` の `Message` は `mcp_app` と `blocks` を読む。`blocks` の element は block の種類ごとに形が異なるため、attribution block の element だけを読む。
- `internal/export/message_view.go` の `splitSentUsingFooter` は attribution block を優先して footer を切り離す。`mcp_app` を持つ投稿は `render.MessageView.SentWith`(app 名)と `SentWithIcon`(保存した icon)を、持たない投稿は `Footer` を埋める。
- template は `message-head` に `badge-sent-with` を、本文の下に `message-footer` を出す。`style.css` は両方を持つ。
- `doc/design/output-format.md` の保存する asset と、`doc/design/cache.md` の manifest の `assets` の順に、`mcp_app` の icon を加えた。
- 同梱 sample export の `style.css` が変わる。sample の fixture には app 経由の投稿が無いため、`index.html` の見た目は変わらない。

## 後から見直す条件

- 比べた投稿は 1 件ずつで、投稿日と app の両方が異なる。`mcp_app` の有無が投稿日ではなく app の違いによるものと分かった場合、または `mcp_app` を持つのに Slack で本文の下に出る投稿が見つかった場合。
- `mcp_app.icons` が送信元の app の icon ではなく、Slack の MCP server の icon と分かった場合。
- Slack が chip の文言や形を変えた場合、または `text` への footer の付加や attribution block をやめた場合。
- 他の locale の footer や、`_Sent using_`(斜体)、`, with interactive elements` の付く形などが、attribution block の無い実データで確かめられた場合。0070 の規則の拡張を検討する。
