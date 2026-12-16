# 作業ブランチメモ

- ブランチ: `issue-310-sent-with-chip`(Issue に推奨ブランチ名の記載は無い)
- PR: #311
- 最終更新: 2026-12-16

## 目的

Issue #310。#303(PR #304、decision log 0070)で、app 経由の投稿の `*Sent using* <app 名>` footer を本文の下に控えめな 1 行として表示した。その後 Slack は表示を変え、投稿者名の右に `Sent with` と app icon の chip を出すようになった。slapex もこれに追従する。

本 Issue は `drive-issue-to-reviewed-pr` skill で、review と再確認を済ませた PR まで進める。

## 現在の状況

- P6(終了)。review cycle `claude-code-2624eb3-20261216022339` は 1 周で収束した。指摘 2 件はどちらも採用して修正し、再確認で未対応は 0 件だった。人間の手番だけが残る。

## 決定事項

- 実データの確認経路:
  - Issue のスクリーンショット(公開の attachment URL を認証なしで取得)では、投稿者名の右に `Sent with` と app icon の chip が出て、本文の下には何も出ていない。
  - スクリーンショットだけでは API の `text` に footer が残るかが分からないため、ユーザーに確かめた。ユーザーが 2026-12-16 に slapex で export した実データ(repo 内の gitignore 済みの出力 directory。commit しない)では、新しい表示の投稿も `text` の末尾に `*使用して送信されました* <app 名>` を持ち、0070 の判別で本文の下に出ていた。データは変わらず、Slack の client の描画だけが変わったと読める。
  - ユーザーによれば、Slack では以前の投稿(footer を `text` に持つもの)は今も本文の下の 1 行のまま表示される。
  - Slack の文書(docs.slack.dev の changelog、Slack MCP server の概要、`conversations.history`、`message` event)を確かめたが、この表示と、user が投稿した message で送信元 app の名前・icon を持つ field の記述は無かった。Help Center の MCP の guide は HTTP 429 で読めなかった。第三者の GitHub Issue / PR にも field の記述は無い。
- ユーザーの判断(2026-12-16):
  - 「なるべく Slack のデザインに合わせる。必要な情報が API から取得できるかをドキュメントで確認したうえで判断。app の icon が取れないなら app 名だけ」。
  - 新旧の扱いは「Slack の API 仕様を最新ドキュメントで確認してほしい」。確認の結果、新旧を見分ける根拠が無いため、footer を判別した投稿はすべて chip にする(agent の判断。decision log 0072 に記録)。
- 表示:
  - chip は投稿者名の右(`APP` chip の右)、時刻の左に `Sent with <app 名>`。`Sent with` は固定の英語(出力は言語を持たず、`APP` chip も英語のため)。app icon の位置に app 名を置き、太字にする。
  - 灰色の背景、12px の muted color、1 行。長い app 名は省略記号で切る(`.badge-sent-with` は `flex: 1 1 0`、`max-width: max-content`、`min-width: 0`。投稿者名より先に chip が縮む。P4 で review の指摘を受けて `flex: 0 1 auto` から変えた)。
  - chip 内の mention はハイライトしない。footer だけの `text` は本文を出さず chip だけを出す。
  - 本文の下の `message-footer` は廃止した。
- 判別は 0070 の規則のまま(`splitSentUsingFooter` の正規表現に app 名の capture group を足し、本文と app 名を返す)。
- 実装:
  - `internal/export/message_view.go`: `splitSentUsingFooter` が `(body, app)` を返し、`render.MessageView.SentWith` に app 名を mrkdwn 変換して渡す。
  - `internal/render/html.go`: `Footer` を `SentWith` に置き換えた。
  - template: `message-head` の `APP` chip の後に `badge-sent-with` を出す。
  - `style.css`: `.message-footer` と `.message-footer .mention` を消し、`.badge-sent-with`、`.sent-with-app`、`.badge-sent-with .mention`(`.mention` より後)を足した。
- 仕様: `doc/design/html-rendering.md` の節を「app 経由の投稿の表示」に改め、chip の仕様にした。decision log 0072 を作り、0070 を `superseded`(表示だけ上書き、判別は維持)にして `index.md` を更新した。
- `progress.md`: #310 は索引に無い単発 Issue のため更新しない。
- 出力生成系 3 skill の適用判断:
  - `update-sample-exports`: 適用条件(`internal/render/**` の HTML / CSS)に当たるため実行した。`style.css` は template と同じ内容に更新された。`index.html` の差分は ja / en とも日時だけ(日時を伏せて比べると一致)で、skill の規定どおり commit しない。sample の fixture に footer を持つ投稿は無い。sample が参照する asset はすべて存在する。
  - `update-readme-preview-screenshots`: 適用しない。sample export の `index.html` は変わらず、追加した selector に当たる要素が sample に無いため、screenshot の見た目は変わらない。
  - `update-readme-demo-gif`: 適用しない。CLI 出力と demo fixture が変わらない。

## 次にやること

- PR を作り、note を採番する。(完了)
- P1 の記録を note に残して push し、CI の完了を確かめる。(完了。`2624eb3` で 5 件すべて success)
- review(P2)を subagent に委譲する。(完了)
- P4: 指摘 2 件へ処置を返信し、CI の完了を確かめる。(完了。`ccebdf5` で 5 件すべて success)
- 再確認(P5)を subagent に委譲する。(完了)
- (人間)resolve 可の 2 thread を、resolve 可の返信を確かめて GitHub UI で resolve する。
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
| 目視(参考) | ユーザーの実 export の該当投稿の markup を新しい構造に置き換え、新しい `style.css` で in-app browser に描画した。chip は投稿者名と時刻の間に灰色の小さい chip として出て、Issue のスクリーンショットに近い。幅 420px で長い app 名を入れると chip が省略記号で縮み、時刻は行内に残った。preview は repo 内の gitignore 済み directory に作り、確認後に削除した(実在の名前を含むため commit しない) |

## リスク・ブロッカー

- Slack では以前の投稿は本文の下のままだが、slapex は新旧を区別せずすべて chip にする。生の API response で新旧を見分ける field が確かめられれば見直す(decision log 0072)。
- app icon は出さない(取得手段を確かめられない)。
- 判別は ja / en の 2 つの label に限る(0070 のまま)。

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
