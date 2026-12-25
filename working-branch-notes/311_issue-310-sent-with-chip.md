# 作業ブランチメモ

- ブランチ: `issue-310-sent-with-chip`(Issue に推奨ブランチ名の記載は無い)
- PR: #311
- 最終更新: 2026-12-16

## 目的

Issue #310。#303(PR #304、decision log 0070)で、app 経由の投稿の `*Sent using* <app 名>` footer を本文の下に控えめな 1 行として表示した。その後 Slack は表示を変え、投稿者名の右に `Sent with` と app icon の chip を出すようになった。slapex もこれに追従する。

本 Issue は `drive-issue-to-reviewed-pr` skill で、review と再確認を済ませた PR まで進める。

## 現在の状況

- 1 回目の review cycle(`claude-code-2624eb3-20261216022339`)は収束した。その後、ユーザーが生の API response を取得し、`mcp_app` と attribution block が見つかった。ユーザーの判断で PR #311 のまま表示と判別を作り直した(2 回目の変更)。2 回目の review cycle(`claude-code-3cf0ec8-20261216061138`)も収束した(指摘 4 件はすべて修正確認済み、未対応 0 件)。P6(終了)。人間の手番だけが残る。

## 決定事項

- 実データの確認経路:
  - Issue のスクリーンショット(公開の attachment URL を認証なしで取得)では、投稿者名の右に `Sent with` と app icon の chip が出て、本文の下には何も出ていない。
  - スクリーンショットだけでは API の `text` に footer が残るかが分からないため、ユーザーに確かめた。ユーザーが 2026-12-16 に slapex で export した実データ(repo 内の gitignore 済みの出力 directory。commit しない)では、新しい表示の投稿も `text` の末尾に `*使用して送信されました* <app 名>` を持ち、0070 の判別で本文の下に出ていた。データは変わらず、Slack の client の描画だけが変わったと読める。
  - ユーザーによれば、Slack では以前の投稿(footer を `text` に持つもの)は今も本文の下の 1 行のまま表示される。
  - Slack の文書(docs.slack.dev の changelog、Slack MCP server の概要、`conversations.history`、`message` event)を確かめたが、この表示と、user が投稿した message で送信元 app の名前・icon を持つ field の記述は無かった。Help Center の MCP の guide は HTTP 429 で読めなかった。第三者の GitHub Issue / PR にも field の記述は無い。
- ユーザーの判断(2026-12-16):
  - 「なるべく Slack のデザインに合わせる。必要な情報が API から取得できるかをドキュメントで確認したうえで判断。app の icon が取れないなら app 名だけ」。
  - 新旧の扱いは「Slack の API 仕様を最新ドキュメントで確認してほしい」。文書には根拠が無く、1 回目の変更では footer を判別した投稿をすべて app 名の chip にした。
  - 1 回目の review cycle の後、ユーザーが follow-up として生の JSON を取得した(`conversations.history` を curl で、user token は 1Password から `op run` で注入。値は agent に渡していない。保存先は gitignore 済み directory で commit しない)。同じ workspace の 2026-11 の投稿(Slack では本文の下)と 2026-12 の投稿(Slack では chip)を比べた:
    - 両方: `text` の末尾の footer と、`block_id` が `mcp_attribution_footer` の `context` block(mrkdwn は footer と同じ文字列)。`bot_id` / `bot_profile` / `subtype` / `metadata` は無い。`app_id` は 2 件で同じ値(送信元の app ごとの値ではない)。
    - 2026-12 の投稿だけ: `mcp_app`(`id`、`name`、`icons` の `image_32`〜`image_72`)。icon の URL は bot icon と同じ公開 asset の host。
  - ユーザーの判断「PR #311 で対応する」(2026-12-16)。表示は `mcp_app` の有無で出し分ける(agent の提案。decision log 0072 を書き直した)。
- 表示(2 回目の変更):
  - `mcp_app` が空でない `name` を持つ投稿: 投稿者名の右(`APP` chip の右)、時刻の左に `Sent with` + app icon の chip。icon は `mcp_app.icons`(`image_72`、無ければ `image_48`)を `output.KindAvatar` で保存する(bot_profile の icon と同じ経路。`downloadNeedsAuth` は `files.slack.com` だけなので Authorization header は付かない)。chip の `title` は `Sent with <app 名>`、icon の `alt` は app 名。icon を保存できなければ app 名を太字で出す。footer は本文から切り離して出さない。
  - `mcp_app` を持たない投稿で footer を判別した場合: 0070 の `message-footer`(本文の直下の 1 行)に戻した。
  - chip の CSS は 1 回目の P4 の修正(`flex: 1 1 0`、`max-width: max-content`、`min-width: 0`、省略記号)を保ち、`.sent-with-icon`(14px 四方、角丸 3px)を足した。2 回目の P4 で、icon のある chip を `.badge-sent-with.has-icon`(`inline-flex`、`min-width: 22px`)にし、`Sent with` を `.sent-with-label`(省略記号)に分け、icon を `flex: none` にした。chip が縮むときは文字から削り、icon は残る。
  - icon を求める順は、表示と同じく本文の emoji より前(2 回目の P4 で `addSentWith` を本文の変換より前に移した)。`output-format.md` と `cache.md` の列挙に加えた。chip に mrkdwn を通さなくなったため `.badge-sent-with .mention` は消した。
  - `Sent with` は固定の英語(出力は言語を持たず、`APP` chip も英語のため)。
- 判別(2 回目の変更): attribution block の最初の mrkdwn element の文字列で `text` が終わり、その直前が先頭か空白なら footer とする(locale を問わない)。それ以外は 0070 の正規表現(1 回目の変更で足した app 名の capture group は戻した)。
- 実装(2 回目の変更):
  - `internal/slack/api.go`: `Message` に `MCPApp`(`*MCPApp`)と `Blocks`(`[]Block`、element は `json.RawMessage`)を足し、`MCPAttribution()` で attribution block の mrkdwn を返す。button の `text` のように element の形が block ごとに異なるため、element は attribution block のものだけを decode する。
  - `internal/export/message_view.go`: `splitSentUsingFooter(text, attribution)` が `(body, footer)` を返す。`mcp_app` があれば `addSentWith` が `SentWith`(app 名)と `SentWithIcon` を埋め、無ければ `Footer` を埋める。
  - `internal/render/html.go`: `Footer`(template.HTML)、`SentWith`(string)、`SentWithIcon`(string)。
  - test: `internal/slack/api_test.go`(decode と `MCPAttribution`)、`TestSplitSentUsingFooter` に attribution block の case、integration の case 6b を main の footer 版に戻し、case 6c(`TestRunIntegrationSentWithChip`)を追加、CSS の test は footer と chip の両方。fake server の base URL 置換に `mcp_app.icons` を足した。
- 仕様: `doc/design/html-rendering.md` の「app 経由の投稿の表示」を出し分けの仕様にした。`doc/design/slack-api-usage.md` に「MCP server 経由の投稿」(文書に無い field)を足した。decision log 0072 を (B)(b)(iii) に書き直し、0070 は `decided` に戻して 0072 への参照を足した。`index.md` も合わせた。
- `progress.md`: #310 は索引に無い単発 Issue のため更新しない。
- 出力生成系 3 skill の適用判断(2 回目の変更でも同じ):
  - `update-sample-exports`: 適用条件(`internal/render/**` の HTML / CSS)に当たるため実行した。`style.css` は template と同じ内容に更新された。`index.html` の差分は ja / en とも日時だけ(日時を伏せて比べると一致)で、skill の規定どおり commit しない。sample の fixture に app 経由の投稿は無い。
  - `update-readme-preview-screenshots`: 適用しない。sample export の `index.html` は変わらず、追加した selector に当たる要素が sample に無いため、screenshot の見た目は変わらない。
  - `update-readme-demo-gif`: 適用しない。CLI 出力と demo fixture が変わらない。

## 次にやること

- PR を作り、note を採番する。(完了)
- P1 の記録を note に残して push し、CI の完了を確かめる。(完了。`2624eb3` で 5 件すべて success)
- review(P2)を subagent に委譲する。(完了)
- P4: 指摘 2 件へ処置を返信し、CI の完了を確かめる。(完了。`ccebdf5` で 5 件すべて success)
- 再確認(P5)を subagent に委譲する。(完了)
- (人間)1 回目の cycle で resolve 可とした 2 thread を、resolve 可の返信を確かめて GitHub UI で resolve する。
- 2 回目の変更を push し、CI の完了を確かめる。(完了。`3cf0ec8` で 5 件すべて success)
- 新しい review cycle を P2 から回す。(完了)
- 2 回目の cycle の P4: 指摘 4 件へ処置を返信し、CI の完了を確かめる。(完了。`568808d` で 5 件すべて success)
- 2 回目の cycle の再確認(P5)を subagent に委譲する。(完了)
- (人間)2 回目の cycle で resolve 可とした 4 thread を、resolve 可の返信を確かめて GitHub UI で resolve する。
- (人間)branch の build で実データを再 export し、新旧の投稿の見た目を確かめる(agent は token を扱わない)。
- (人間)PR を merge する。

## 検証

2026-12-16、ローカル(macOS)で実行。開発コマンドはすべて Docker Compose(`docker compose run --rm dev ...`)経由。test は架空 fixture だけを使った。

| 項目 | 結果 |
|---|---|
| `gofmt -l .` | 出力なし |
| `go vet ./...` | pass |
| `go build ./...` | pass |
| `go test -count=1 ./...` | pass |
| `git diff --check` | 出力なし |
| 新しい test が旧実装で失敗すること | 実装 4 ファイル(`message_view.go`、`html.go`、template、`style.css`)を main に戻すと、`TestSplitSentUsingFooter`、`TestRunIntegrationSentUsingFooter`、`TestWriteStyleCSSKeepsTimestampsFromWrapping` が失敗した |
| `update-sample-exports`(`go run ./tools/gensample`、`TZ=Asia/Tokyo`) | `style.css` だけ commit。`index.html` は日時だけの差分のため戻した |
| P4 の修正後の `gofmt -l .`、`go vet ./...`、`go build ./...`、`go test -count=1 ./...`、`git diff --check` | pass。gofmt と diff の check は出力なし。追加した `flex: 1 1 0` / `max-width: max-content` の assertion は旧い `style.css` で失敗した |
| P4 の修正後の `update-sample-exports` | `style.css` は template と一致(commit する)。`index.html` は日時だけの差分のため戻した |
| P4 の修正の目視(参考) | 架空の markup(投稿者名と app 名の組 2 つ、chip の無い長い投稿者名、APP chip と chip の並び)を in-app browser に描画して測った。修正前は幅 420px / 375px で chip を持つ 2 件の投稿者名が 2 行に折り返した(review の指摘を再現)。修正後は 1 行に収まり、chip が省略記号で縮んだ。幅 800px では chip を省略せず、chip の無い投稿の表示は変わらなかった。preview は確認後に削除した |
| 2 回目の変更後の `gofmt -l .`、`go vet ./...`、`go build ./...`、`go test -count=1 ./...`、`git diff --check` | pass。gofmt と diff の check は出力なし |
| 2 回目の変更の test が効くこと | `splitSentUsingFooter` の attribution block の分岐と `messageView` の `mcp_app` の分岐を一時的に無効にすると、`TestSplitSentUsingFooter` と `TestRunIntegrationSentWithChip` が失敗した(確認後に戻した) |
| 2 回目の変更後の `update-sample-exports` | `style.css` は template と一致(commit する)。`index.html` は日時だけの差分のため戻した |
| 2 回目の変更の目視(参考) | 架空の markup(icon 付きの chip、icon の無い chip、長い投稿者名と icon 付きの chip、`mcp_app` の無い footer)を in-app browser に描画した。幅 900px と 375px で chip は 1 行・高さ 18px、icon は 14px 四方。375px で長い投稿者名は折り返すが、chip を外しても高さは同じで、chip が原因ではない。preview は gitignore 済み directory に作り、確認後に削除した |
| 2 回目の cycle の P4 の修正後の `gofmt -l .`、`go vet ./...`、`go test -count=1 ./...`、`git diff --check` | pass。gofmt と diff の check は出力なし |
| 2 回目の cycle の P4 の test が効くこと | `mcp_app.name` の条件を外すと `TestRunIntegrationSentWithChip` が、`addSentWith` を本文の変換の後に戻すと `TestRunIntegrationAssetPlanMatchesRender` と `TestRunIntegrationAssetPlanWithReuseCache` が失敗した(確認後に戻した) |
| 2 回目の cycle の P4 の `update-sample-exports` | `style.css` は template と一致(commit する)。`index.html` は日時だけの差分のため戻した |
| 2 回目の cycle の P4 の目視(参考) | 架空の markup を in-app browser に描画した。幅 375px で、長い投稿者名と中くらいの投稿者名の chip は 22px に縮み、icon(14px)が残った。この 2 件の投稿者名は chip を外しても同じ行数だった。幅 900px では chip は `Sent with` と icon を省略せずに出した。preview は gitignore 済み directory に作り、確認後に削除した |
| 目視(参考) | ユーザーの実 export の該当投稿の markup を新しい構造に置き換え、新しい `style.css` で in-app browser に描画した。chip は投稿者名と時刻の間に灰色の小さい chip として出て、Issue のスクリーンショットに近い。幅 420px で長い app 名を入れると chip が省略記号で縮み、時刻は行内に残った。preview は repo 内の gitignore 済み directory に作り、確認後に削除した(実在の名前を含むため commit しない) |

## リスク・ブロッカー

- 生の response で比べたのは 1 件ずつで、投稿日と送信元の app の両方が異なる。`mcp_app` の有無が投稿日ではなく app によるものなら、出し分けがずれる(decision log 0072 の見直し条件)。
- 比べた 2026-11 の投稿が今の Slack で本文の下に表示されることは、ユーザーに確かめていない(以前の投稿一般についてのユーザーの説明による)。
- `mcp_app.icons` が送信元の app の icon か、Slack の MCP server の icon かは確かめていない。Issue のスクリーンショットの icon と見比べれば分かる。
- branch の build による実データの再 export はしていない(token を agent が扱わないため、ユーザーに依頼する)。
- attribution block が無い場合の判別は ja / en の 2 つの label に限る(0070 のまま)。

## セッションログ

- 2026-12-16: P1。実データと Slack の文書を確かめ、chip の表示に切り替えた。
- 2026-12-16: P1 の記録。PR #311(head `cb93543` で採番)。検証は「検証」の表のとおりすべて pass。出力生成系 skill は `update-sample-exports` だけ適用(`style.css` のみ commit)、screenshot と demo GIF は適用しない。`run-issue-task` から引き上げた項目:
  - `number-working-branch-note`(採番 commit `cb93543`、push 成功。rename は `draft_issue-310-sent-with-chip.md` → `311_issue-310-sent-with-chip.md`)。書き換えた行(確認経路): note の `- PR: (未作成)` → `- PR: #311`(PR: 欄)、note の「次にやること」の `- PR を作り、note を採番する。` → 末尾に `(完了)`(完了タスク行)、PR description の note のファイル名参照を `311_...` に置換。触らずに残した行(残された事項): PR description の補足の `(採番後に rename する)`(定型に当てはまらない)。採番の後に orchestrator が PR description から削除した。途中停止は無し。
  - 出力生成系 3 skill: `update-sample-exports` の未確認事項は 0 件、途中停止は無し。`update-readme-preview-screenshots` と `update-readme-demo-gif` は呼ばなかった(「いつ使うか」に当たらない)。
- 2026-12-16: P2 / P3。review cycle `claude-code-2624eb3-20261216022339`、Reviewed head `2624eb3`。指摘 2 件(inline 2 / top-level 0。`[must]` 1、`[nits]` 1)。0 件でないため P4 へ。
- 2026-12-16: P4。処置の内訳は「採用し修正した」2 件。
  - `[must]` 長い投稿者名と app 名で投稿者名が 2 行に折り返す: 架空の markup で再現を確かめた。`.badge-sent-with` を `flex: 1 1 0` + `max-width: max-content` にし、投稿者名より先に chip が縮むようにした。test、仕様、0072 にも反映した。
  - `[nits]` 0070 の本文が旧い節名を指す: decision log の本文は当時の記録として書き換えない(`decision-log-guidelines.md` の「正本と参照の関係」)ため、0070 の冒頭の `関連` に新しい節名と改名の旨を書いた。
  - スコープ外とした指摘は無く、follow-up の候補は無い。
  - 出力生成系 skill の再判断: `update-sample-exports` を再実行した(`style.css` だけ commit)。screenshot と demo GIF は引き続き適用しない(sample に chip の要素が無く、CLI 出力も変わらない)。
- 2026-12-16: P5。再確認の結果は修正確認済み 2、スコープ外として確認済み 0、対応不要として確認済み 0、未対応 0。2 thread とも resolve 可。完了要約は Reviewed head `ccebdf5`。
- 2026-12-16: P6。再確認の参考の指摘(PR description の「レビューしてほしい点」と本 note の「決定事項」に修正前の `flex: 0 1 auto` が残る)を受けて両方を直した。この note の更新は `ccebdf5` より後の note だけの commit である。
- 2026-12-16: 2 回目の変更。ユーザーが follow-up として生の JSON を取得し、`mcp_app` と attribution block が見つかった。ユーザーの判断で PR #311 のまま、`mcp_app` の有無による chip / footer の出し分け、icon の保存、attribution block を優先する判別に作り直した。1 回目の review cycle の後の変更のため、新しい review cycle を P2 から回す。
- 2026-12-16: 2 回目の変更の P2 / P3。review cycle `claude-code-3cf0ec8-20261216061138`、Reviewed head `3cf0ec8`。指摘 4 件(inline 4 / top-level 0。`[must]` 1、`[imo]` 2、`[nits]` 1)。0 件でないため P4 へ。
- 2026-12-16: 2 回目の cycle の P4。処置の内訳は「採用し修正した」4 件。
  - `[must]` `mcp_app` の icon が `output-format.md` の保存 asset と `cache.md` の manifest の順の列挙に無い: 両方に加えた。順は、表示と同じく本文の emoji より前に揃えた(実装も変えた)。
  - `[nits]` `mcp_app.name` が空の分岐の test が無い: case 6c に name の無い `mcp_app` の投稿を足し、footer になり icon を求めないことを固定した(icon の path を fake server に登録し、request 数 0 を確かめる)。
  - `[imo]` planner が icon を求めることを test で固定していない: `allAssetPathsScenario` に `mcp_app` と本文の emoji を持つ投稿を足し、計画の順を固定した。
  - `[imo]` 狭い幅で chip が余白だけの帯になり icon が消える: 提案の `flex: none` は投稿者名の折り返しを増やすため、代わりに `Sent with` の文字から縮めて icon を残す形にした(`min-width: 22px`)。
  - スコープ外とした指摘は無く、follow-up の候補は無い。
  - 出力生成系 skill の再判断: `update-sample-exports` を再実行した(`style.css` だけ commit)。screenshot と demo GIF は引き続き適用しない。
- 2026-12-16: 2 回目の cycle の P5。再確認の結果は修正確認済み 4、スコープ外として確認済み 0、対応不要として確認済み 0、未対応 0。4 thread とも resolve 可。完了要約は Reviewed head `568808d`。参考(件数に数えない): chip が 22px まで縮むと `gap: 3px` が残り、icon が中央から少しずれる。
- 2026-12-16: P6。2 回目の変更の review cycle も収束した。この note の更新は `568808d` より後の note だけの commit である。
