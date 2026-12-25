# 進捗管理表

このファイルには、設計および実装作業の進捗を記録していく。

想定読者は、実装作業を行う人間、および AI agent である。

横断的な作業状況(作業項目、状態、次にやること、検証状況、未解決のリスクやブロッカー)を一覧で把握するための管理表として使う。詳細な検討経緯は `doc/design/decision-log/` に置き、このファイルでは現在の作業状況を把握しやすく保つ。

## 運用メモ

- このファイルは、プロダクト全体の進捗を見渡すための一覧として使う。仕様設計や decision log ではなく、横断的な作業状況の管理表として扱う。
- リリース台帳と、進行中タスクの索引を兼ねる。`release` skill はリリースごとに「リリース履歴」へ行を追加し、Issue 駆動タスクは依存確認と状態更新にこの表を使う(`doc/guidelines/issue-driven-task-execution.md`)。
- `working-branch-notes/` はブランチ単位の作業目的・状況・判断・引き継ぎメモを扱う。このファイルの 1 アイテムが必ずしも 1 ブランチに対応するとは限らない。
- 完了タスクが溜まる、リリース後、まとまった Issue 群を消化し終えた区切りなどで、`maintain-progress` skill を使って定期的に整理する。整理の観点(完了表の圧縮・現況/リリース履歴の更新・参照整合性と境界の維持)はこの skill が正本。
- この運用は暫定であり、実際の作業に合わせて軽く更新していく。

## 現況

v1.0.0 / v1.0.1 / v1.1.0 / v1.1.1 / v1.1.2 / v1.2.0 / v1.2.1 / v1.3.0 / v1.4.0 / v1.4.1 を GitHub Releases で公開済み。配布経路は単一バイナリ(GitHub Releases)、install script(`scripts/install.sh`)、Homebrew cask(`kiyohara/homebrew-tap`)の 3 つ。

リファクタリングの調査・評価(#188)で採用した8施策のうち、未完了の施策を追跡する。実施方針は [decision log 0056](doc/design/decision-log/0056-incremental-refactoring-plan.md)、詳細な作業条件は各Issueを参照する。

PR #201(RF-02)の review などで見つかった既存挙動の修正・改善 Issue も追跡する。優先順位と、リファクタリング施策と合わせた全体の着手順は「進行中タスク: review で見つかった既存挙動の修正」を参照する。

review cycle の skill(`drive-issue-to-reviewed-pr` と `review-pull-request`)の改善 Issue も、「進行中タスク: review cycle の skill 改善」で追跡する。

export の所要時間を最小化する取り組み(#272)の Issue も、「進行中タスク: 所要時間の最小化」で追跡する。

## 進行中タスク: 段階的リファクタリング

表の順を推奨順として直列実行する。依存欄は必須条件のみとし、単なる推奨順は含めない。RF-03/RF-06は同じexportを触るため推奨順で直列実行するが、RF-06はRF-03なしでも着手可能。他の施策は技術的に分離可能だが、運用上は並行実行しない。完了した施策は「完了済みフェーズ(参考)」を参照する。

| ID | Issue | 状態 | 依存 | 次にやること | PR |
|---|---|---|---|---|---|
| RF-03 | [#191](https://github.com/kiyohara/slapex/issues/191) Run工程・状態整理 | done(PR merge後) | #188, #189, #190 | merge後は対応なし | [#262](https://github.com/kiyohara/slapex/pull/262) |
| RF-06 | [#194](https://github.com/kiyohara/slapex/issues/194) cache入力整理 | done(PR merge後) | #188 | merge後は対応なし | [#270](https://github.com/kiyohara/slapex/pull/270) |
| RF-04 | [#192](https://github.com/kiyohara/slapex/issues/192) retry共通化 | done(PR merge後) | #188 | merge後は対応なし | [#271](https://github.com/kiyohara/slapex/pull/271) |
| RF-05 | [#193](https://github.com/kiyohara/slapex/issues/193) CLI option集約 | done(PR merge後) | #188 | merge後は対応なし | [#282](https://github.com/kiyohara/slapex/pull/282) |

## 進行中タスク: review で見つかった既存挙動の修正

PR #201(RF-02)の review 補助分析で見つかった、リファクタリングのスコープ外にある既存挙動を Issue #202〜#211 として登録した。表の順を優先順とし、データ破壊 → 利用者に見える表示の誤り → 件数・cache の整合 → API 呼び出しの無駄と edge case → 後片付け、の順に並べる。各 Issue の確認状況(code 読解のみか、実行で再現済みか)と作業条件は Issue 本文を正本とする。その後 PR #221(FU-01)の review で見つかった Issue #222 も、発生経路と性質が同じ follow-up として同じ表で追跡する。PR #243(FU-03)の実装と review で見つかった Issue #245〜#247、PR #241(FU-04)と PR #242(FU-02)の実装と review で見つかった Issue #249〜#251、PR #238 の CI で見つかった flaky test の Issue #254 も同様に追跡する。完了した項目は「完了済みフェーズ(参考)」を参照する。

段階的リファクタリングと合わせた残りの着手順は次のとおり。Run の取得工程に関わる FU-05 は RF-03(#191)の直後に置く。FU-18 は RF-04 が検証に使う test を直すため、RF-04 より前に置く。FU-13 と FU-14(`addImage`)、FU-15 と FU-16(`output.Assets`)、FU-08 と FU-17(`collectUserIDs`)は、それぞれ同じ箇所を触るため直列に進める。それ以外は技術的に独立だが、運用上は並行実行しない。順序見直しの経緯は decision log 0056 の 2026-09-06 追記を参照する。

RF-03 → FU-05 → FU-13 → FU-14 → FU-18 → FU-15 → FU-16 → RF-06 → RF-04 → RF-05 → FU-08 → FU-17 → FU-09 → FU-10 → FU-12

| ID | Issue | 状態 | 依存 | 次にやること | PR |
|---|---|---|---|---|---|
| FU-05 | [#206](https://github.com/kiyohara/slapex/issues/206) filter 時の broadcast thread 件数不整合 | done(PR merge後) | #191 | merge後は対応なし | [#263](https://github.com/kiyohara/slapex/pull/263) |
| FU-13 | [#246](https://github.com/kiyohara/slapex/issues/246) 外部連携画像の url_private を original として保存 | done(PR merge後) | PR #243, PR #244 | merge後は対応なし | [#268](https://github.com/kiyohara/slapex/pull/268) |
| FU-14 | [#247](https://github.com/kiyohara/slapex/issues/247) URL 無し画像の size 超過で空の source_url を記録 | done(PR merge後) | PR #243, PR #244 | merge後は対応なし | [#269](https://github.com/kiyohara/slapex/pull/269) |
| FU-18 | [#254](https://github.com/kiyohara/slapex/issues/254) 429 retry test がまれに失敗 | done(PR merge後) | - | merge後は対応なし | [#264](https://github.com/kiyohara/slapex/pull/264) |
| FU-15 | [#249](https://github.com/kiyohara/slapex/issues/249) 同じファイルの size 超過を重複記録 | done(PR merge後) | - | merge後は対応なし | [#266](https://github.com/kiyohara/slapex/pull/266) |
| FU-16 | [#250](https://github.com/kiyohara/slapex/issues/250) download 中の size 超過を asset failed と警告 | done(PR merge後) | - | merge後は対応なし | [#267](https://github.com/kiyohara/slapex/pull/267) |
| FU-08 | [#209](https://github.com/kiyohara/slapex/issues/209) label 付き mention の users.info | done(PR merge後) | - | merge後は対応なし | [#283](https://github.com/kiyohara/slapex/pull/283) |
| FU-17 | [#251](https://github.com/kiyohara/slapex/issues/251) 表示しない投稿者の users.info | done(PR merge後) | - | merge後は対応なし | [#284](https://github.com/kiyohara/slapex/pull/284) |
| FU-09 | [#210](https://github.com/kiyohara/slapex/issues/210) 取得境界の秒未満切り捨て | done(PR merge後) | - | merge後は対応なし | [#288](https://github.com/kiyohara/slapex/pull/288) |
| FU-10 | [#211](https://github.com/kiyohara/slapex/issues/211) export 分割後の後片付け | done(PR merge後) | #190 | merge後は対応なし | [#285](https://github.com/kiyohara/slapex/pull/285) |
| FU-12 | [#245](https://github.com/kiyohara/slapex/issues/245) URL 無しファイルの設計文書の記述 | done(PR merge後) | PR #243 | merge後は対応なし | [#287](https://github.com/kiyohara/slapex/pull/287) |

## 進行中タスク: review cycle の skill 改善

PR #233、PR #235、PR #237、PR #242 の作業で見つかった、`drive-issue-to-reviewed-pr` と `review-pull-request` の review cycle に関わる Issue を追跡する。どれも `drive-issue-to-reviewed-pr` を触るため直列に進める。Issue の上では順序を問わないため、表は優先度の順に並べる。

| ID | Issue | 状態 | 依存 | 次にやること | PR |
|---|---|---|---|---|---|
| RV-02 | [#253](https://github.com/kiyohara/slapex/issues/253) スコープ外とした指摘の再確認 | done(PR merge後) | - | merge後は対応なし | [#256](https://github.com/kiyohara/slapex/pull/256) |
| RV-03 | [#255](https://github.com/kiyohara/slapex/issues/255) cloud session の subagent の tool 選択 | done(PR merge後) | - | merge後は対応なし | [#258](https://github.com/kiyohara/slapex/pull/258) |
| RV-01 | [#252](https://github.com/kiyohara/slapex/issues/252) review の prefix の統一への追従 | done(PR merge後) | - | merge後は対応なし | [#259](https://github.com/kiyohara/slapex/pull/259) |

## 進行中タスク: 所要時間の最小化

asset の並列取得と Slack API の並行化で、export の所要時間を最小化する Issue 群を追跡する。目的、測った事実、設計の骨子、Claude Projects での進め方は全体像の Issue [#272](https://github.com/kiyohara/slapex/issues/272) を、各タスクの作業条件は各 Issue を正本とする。#272 は PR を持たないため表に載せない。#272 は、PF-01〜PF-07 がすべて close され、手元の計測で前後の比較を #272 に記録したら close する(#272 の「完了の定義」)。

表の順を推奨順として直列実行する。依存欄は必須条件のみとし、単なる推奨順は含めない。PF-01 と PF-02 は触るファイルが分かれる見込みのため、ユーザーの判断で並行してよい。PF-01 は #192(PR #271)の merge を待つ。既存の着手順(「進行中タスク: review で見つかった既存挙動の修正」)の残りのうち、PF-02 は FU-10(#211)、PF-03 は FU-12(#245)、PF-06 は FU-08(#209)と FU-17(#251)の後を推奨する(同じ箇所を触るため)。既存の残りを先に済ませればこの推奨順はすべて満たされる。PF-01 と PF-02 をそれより先に進めるかはユーザーが決める。

PF-01 / PF-02 → PF-03 → PF-04 → PF-05 → PF-06 → PF-07

| ID | Issue | 状態 | 依存 | 次にやること | PR |
|---|---|---|---|---|---|
| PF-01 | [#273](https://github.com/kiyohara/slapex/issues/273) trace と benchmark | done(PR merge後) | #192 | merge 後にユーザーが手元で trace を取り、集計を #272 にコメント | [#281](https://github.com/kiyohara/slapex/pull/281) |
| PF-02 | [#274](https://github.com/kiyohara/slapex/issues/274) 取得リストの計画(描画 2 回) | done(PR merge後) | - | merge後は対応なし | [#286](https://github.com/kiyohara/slapex/pull/286) |
| PF-03 | [#275](https://github.com/kiyohara/slapex/issues/275) origin lane の並列取得と download の pacing 撤去 | done(PR merge後) | #273, #274 | merge 後にユーザーが手元で trace を取り直し、集計を #272 にコメント | [#291](https://github.com/kiyohara/slapex/pull/291) |
| PF-04 | [#276](https://github.com/kiyohara/slapex/issues/276) 429 を受けた origin 全体の待機 | done(PR merge後) | #275, #192 | merge後は対応なし | [#292](https://github.com/kiyohara/slapex/pull/292) |
| PF-05 | [#277](https://github.com/kiyohara/slapex/issues/277) method lane と先行取得の設計 | done(PR merge後) | #273, #275 | merge後は対応なし | [#293](https://github.com/kiyohara/slapex/pull/293) |
| PF-06 | [#278](https://github.com/kiyohara/slapex/issues/278) Web API の method lane | done(PR merge後) | #277 | merge後は対応なし | [#294](https://github.com/kiyohara/slapex/pull/294) |
| PF-07 | [#279](https://github.com/kiyohara/slapex/issues/279) API 待ちの裏での asset 取得 | done(PR merge後) | #276, #277, #278 | merge 後にユーザーが手元で trace を取り直して PF-03 の後との比較を #272 にコメントし、demo GIF を再録画 | [#295](https://github.com/kiyohara/slapex/pull/295) |

## リリース履歴

| バージョン | 状態 | メモ |
|---|---|---|
| v1.0.0 | released | 初版。スコープは decision log 0036、リリース実施は PR #76 |
| v1.0.1 | released | user token default への認証方針転換(Issue #81 / PR #84) |
| v1.1.0 | released | token prompt / interactive selection / CLI output UX / 開発ループ整備を含む minor release。Release assets / checksum / Linux `--version` / Homebrew cask 更新 / Homebrew 経由 upgrade を確認済み |
| v1.1.1 | released | `--reuse-cache` の出力ディレクトリ検出改善、exported HTML header / footer 調整、logo asset 追加を含む patch release。Release assets / checksum / Linux `--version` / Homebrew cask 更新 / Homebrew 経由 upgrade を確認済み |
| v1.1.2 | released | 出力プレビュー・匿名化サンプル、token 不要 `--demo`、Slack App セットアップ help スクリーンショット、export footer への tool version 追加を含む patch release。Release assets / checksum / Linux `--version` / Homebrew cask 更新 / Homebrew 経由 upgrade を確認済み |
| v1.2.0 | released | 取得範囲指定(`--date` / `--from` / `--to`)、emoji 除外(`--exclude-body-emoji` / `--exclude-reaction-emoji`)、footer timezone 改善、README / help 再構成を含む minor release。Release assets / checksum / Linux `--version` / Homebrew cask 更新 / Homebrew 経由 upgrade を確認済み |
| v1.2.1 | released | bot 投稿の投稿者名 / avatar を `bots.info` で解決し `APP` 表示を追加、asset の保存拡張子を download 内容から決定、PNG logo asset 追加を含む patch release。Release assets / checksum / Linux `--version` / Homebrew cask 更新 / Homebrew 経由 upgrade を確認済み |
| v1.3.0 | released | export の所要時間の最小化(#272、asset の origin ごとの並列取得と Web API の method ごとの lane)、秒未満を含む `--from` / `--to`、HTTP request の trace(`SLAPEX_HTTP_TRACE`)、`--reuse-cache` の自己コピーで asset が 0 byte になる問題(FU-01)ほか既存挙動の修正、Homebrew cask の `postflight_steps` への移行(decision log 0041)を含む minor release。Release assets / checksum / Linux `--version` / Homebrew cask 更新(`postflight_steps`)/ Homebrew 経由 upgrade と quarantine 属性の除去を確認済み |
| v1.4.0 | released | app 経由の投稿の footer(`Sent using` / `使用して送信されました`)を本文の下に控えめに表示(#303、decision log 0070)、一度も開いていない thread の chip に赤い丸印を表示(#305、decision log 0071)、Homebrew cask の `postflight_steps` を GoReleaser の `install_steps` で出力(#300、decision log 0041)を含む minor release。Release assets / checksum / Linux `--version` / Homebrew cask 更新(`install_steps` 由来の `postflight_steps`)/ Homebrew 経由 upgrade と quarantine 属性の除去を確認済み |
| v1.4.1 | released | app 経由の投稿のうち `mcp_app` を持つ新しい投稿を、投稿者名の右の `Sent with` chip(app icon 付き)で表示し、持たない以前の投稿は本文の下の footer のまま表示(#310、decision log 0072)を含む patch release。Release assets / checksum / Linux `--version` / Homebrew cask 更新 / Homebrew 経由 upgrade を確認済み |

## 完了済みフェーズ(参考)

詳細な経緯は decision log と各 Issue / PR を正本とする。ここでは到達点だけ残す。

- 設計基盤・AI agent 入口・ガイドライン整備 — done(PR #1 / #5 ほか)。
- 詳細仕様確定 / アーキテクチャ選定(Go + stdlib-first)/ PoC 実装による機能充足性確認 — done(decision log 0024〜0034)。
- v1.0 リリース実装プラン(v1-01〜v1-17: CI・テスト整備・`--reuse-cache`・コンテナ TZ・goreleaser・README/LICENSE・総合 E2E・リリース実施)— 全 done(Issue #15〜#31 / PR #33〜#76)。運用方式は decision log 0036 / 0037。
- post-v1 改善(配布・導入)— install script(#77 / PR #78)、Homebrew cask(#50 / PR #80)、cask 自動更新の release 検証(#79 / PR #85)、user token default 転換(#81 / PR #84)すべて done。経緯は decision log 0041。
- 1Password integration 整備 — token 注入 help と `op run` 経由の interactive selection を整備済み(Issue #53〜#54 / PR #96・#98)。
- 開発ループ整備 — 既存 Issue 登録 skill、Issue 駆動タスク実行 skill、開発ループ入口ドキュメントを追加済み(Issue #88〜#90 / PR #92〜#94)。
- CLI 出力 UX / 利用者向け help 基盤 / サンプル表示の初期整備 — styled/plain 出力(#100 / PR #102)、README 出力プレビューと同梱サンプル(#51 / PR #114)、Slack App セットアップ画像 help(#48 / PR #119)、FAQ(#52 / PR #128)、quickstart(#49 / PR #124)、README 再構成(#123 / PR #131)、文体・リンク方針(#125 / PR #127、#129 / PR #130)を整備済み。方針は decision log 0045 / 0048 / 0049。
- Agent / 開発環境整備 — worktree の project MCP local config セットアップ(#8 / PR #149、decision log 0051)。関連 follow-up として Cursor MCP command の相対 path 化(#151 / PR #152、decision log 0053)、GitHub MCP 優先規則・PR review skill・手動 resolve 運用(#161 / #162 / #165、PR #163 / #164 / #166)も完了。
- 利用者向け help / サンプル更新運用 — 文体一括修正(#126 / PR #143)、asset 内容 hash(#135 / PR #150、decision log 0052)、preview 枠線(#136 / PR #142)、sample / preview / demo 更新 skill(#137〜#139 / PR #158〜#160)、quickstart 全体フロー SVG(#140 / PR #157)を整備済み。
- 取得範囲指定 — 特定日の `--date`(#153 / PR #168)、任意期間の `--from` / `--to`(#154 / PR #169)、footer の timezone 表示改善(#170 / PR #177)を実装済み。
- emoji 除外(privacy signal) — 本文 shortcode の `--exclude-body-emoji`(#155 / PR #175)と、reaction の `--exclude-reaction-emoji`(#156 / PR #176)を実装済み。
- 段階的リファクタリング(完了分) — RF-00 調査・評価(#188 / PR #197)、RF-08 記録配置の整合(#196 / PR #198)、RF-07 現行設計文書(#195 / PR #199)、RF-01 test 準備集約(#189 / PR #200)、RF-02 export 分割・命名(#190 / PR #201)を完了。方針は decision log 0056。残りの施策は「進行中タスク: 段階的リファクタリング」で追跡する。
- review で見つかった既存挙動の修正(完了分) — FU-01 reuse-cache 自己コピーで asset が 0 byte(#202 / PR #221)、FU-02 download 時の size 超過が取得失敗表示(#203 / PR #242)、FU-03 URL 無し upload が外部連携表示(#204 / PR #243)、FU-04 unfurl text の mention 未解決(#205 / PR #241)、FU-06 Done 経過時間が Now 起点(#207 / PR #240)、FU-07 upload_thumb manifest の mimetype / size(#208 / PR #244)、FU-11 同一ファイル再利用時の summary 文言(#222 / PR #236)を修正済み。FU-02〜FU-04 / FU-06 / FU-07 / FU-11 はユーザー判断で推奨順より先に実施した(経緯は PR #236 / PR #240〜#244)。残りは「進行中タスク: review で見つかった既存挙動の修正」で追跡する。
