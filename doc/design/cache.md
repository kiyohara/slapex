# cache の扱い

このファイルには、中間ファイル `.cache/` の役割、保持・削除・再利用の方針をまとめる。

想定読者は、このツールを利用する人間と、cache 周りを実装・検証する担当者である。

本ファイルの cache の位置づけ、各ファイルの schema、再利用時の検証規則は確定仕様として扱う。実装アーキテクチャは `architecture.md` を参照する。

`.cache/` を含む出力ディレクトリ構造は `output-format.md`、利用者の操作の流れは `usage-flow.md`、決定経緯は `decision-log/0005-cache-handling.md` と `decision-log/0030-cache-schema-and-reuse-validation.md` を参照する。

## 位置づけ

`.cache/` は最終成果物ではなく、HTML と assets を作成するための中間状態として扱う。

採用理由:

- 良い点: 最終成果物と中間ファイルを分離できるため、利用者が保存・共有すべきファイルが明確になる。
- 良い点: Slack API response、emoji list、asset download manifest、user 解決結果などを再帰的に参照しやすくなり、同じ実行内での重複 API call や重複 download を減らせる。
- 良い点: `--keep-cache` を指定すれば、どこまで取得できたか、どの asset が失敗したかを調査しやすい。
- 注意点: `.cache/` には channel 名、user ID、message ID、file ID、元 URL などが入り得るため、成果物として不用意に共有しない前提にする。
- 注意点: 古い `.cache/` を再利用すると、Slack 側の更新や権限変更を反映しない stale data になる可能性がある。

## `.cache/` に置くファイル

- `.cache/assets_manifest.json`: 元 URL、ローカルパス、asset 種別、Slack file ID、emoji 名、取得成否などを保持する。
- `.cache/metadata.json`: 取得対象 workspace、channel、取得時刻、Slack API 上の ID、取得件数などを保持する。
- `.cache/slack_api_cache.json`: 同じ export 中に何度も参照する解決済み user / emoji / workspace / channel 情報を保持する。

いずれの `.cache/` ファイルにも Slack token や secret は保存しない。

## `.cache/` ファイルの schema

各ファイルは JSON とし、共通 field として `schema_version`(整数、初期値 `1`)と `generated_at`(ISO 8601 UTC)を持つ。schema を後方互換のない形で変更するときは `schema_version` を上げる。

### `metadata.json`

| field | 内容 |
|---|---|
| `tool_version` | slapex の version |
| `workspace` | `team_id`、workspace 名、domain、URL |
| `channel` | channel ID、channel 名、public/private、archived 状態、bot membership |
| `fetch` | 取得対象の絶対時刻境界、実行時 option、実行時刻。下記の object に分けて記録する |
| `labels` | 実際に使った `<workspace-label>` / `<channel-label>` と元の表示名 |
| `counts` | 除外後の timeline メッセージ数、thread 数、replies 数、除外した一意 message 数、assets の保存・上限超過・失敗件数 |

`fetch.target_range` は option の表現から独立した取得対象そのものを記録する。`start` / `end` は ISO 8601 UTC(境界が秒未満を持つ場合は秒未満まで)、`start_slack_ts` / `end_slack_ts` は Slack API へ渡す境界値(小数 6 桁の ts)とする。境界の秒未満の扱いの決定経緯は `decision-log/0065-subsecond-range-boundaries.md` を参照する。`--date`、`--from` / `--to`、`--days` はいずれも開始・終了を持つ半開区間として記録する。将来 open-ended range を導入する場合は、上限が無い側を `null` とする。

`fetch.options` は export 実行時に指定・適用された option を記録する。`range_mode` は `date` / `datetime-range` / `days` とし、range option の raw input である `date`、`from` / `to`、`days` のうち有効なものだけを入れる。`max_posts` と `max_attachment_size_bytes` もここへ置く。`--exclude-body-emoji` が有効な場合は正規化済みの名前を `exclude_body_emoji`、`--exclude-reaction-emoji` が有効な場合は `exclude_reaction_emoji` に記録する。schema version 1 の既存 reader との互換性のため、従来からある flat な `days` / `max_posts` / `max_attachment_size_bytes` / `oldest_ts` / `executed_at` は当面残す。`latest_ts` は `oldest_ts` と対になる終了境界として flat 欄にも記録する。新しい reader は `target_range` と `options` を優先する。

`counts.excluded_messages` は、本文または reaction の emoji filter で除外した message を timestamp 単位で一意に数える。両条件に一致した場合や、timeline と thread の両方に同じ message が現れた場合も二重計上しない。timeline に入らない親を持つ `thread_broadcast` について、`conversations.replies` でだけ見た親と、その thread の replies は数えない(`slack-api-usage.md`)。

### `assets_manifest.json`

`assets` 配列の各要素:

| field | 内容 |
|---|---|
| `kind` | `emoji` / `og_image` / `service_icon` / `workspace_icon` / `upload_thumb` / `upload_original` / `attachment` / `avatar` |
| `source_url` | 元 URL |
| `local_path` | 出力ディレクトリからの相対 path(未保存なら `null`)。保存名は download 内容の sha256 hash + extension(`output-format.md`) |
| `file_id` / `emoji_name` | Slack file ID または絵文字名(該当する場合のみ) |
| `original_name` / `mimetype` / `size_bytes` | 元の表示ファイル名と metadata。`mimetype` / `size_bytes` は Slack の file metadata があればそれを使う。Slack の file metadata を使うのは `upload_original` と `attachment` だけで、`upload_thumb` には使わない(Slack の `mimetype` / `size` は original のものであるため。`original_name` は original の表示ファイル名を記録する)。Slack の file metadata が無ければ、`mimetype` は download 内容から判別し、判別できなければ response の Content-Type を使い、`size_bytes` は保存した byte 数を使う。内容を判別できた asset では `local_path` の extension も同じ判別結果から決まるため両者は一致する。判別できない形式では extension が元の表示ファイル名や URL 由来になるため、一致は保証しない(`output-format.md`) |
| `status` | `saved` / `skipped_size` / `failed` |
| `error` | 失敗理由(失敗時のみ) |

`assets` の各要素は元 URL 単位で記録する。要素は、ページの描画が asset を求めた順に並ぶ。workspace icon、user の avatar(user ID 順)、`bots.info` で解決した bot の icon(bot ID 順)の後に、各メッセージ(timeline の順。thread の返信は親の後)の asset が、描画が求めた順(投稿者の `bot_profile` の icon、`mcp_app` の icon、本文の emoji、`mcp_app` の無い投稿の本文の下の footer の emoji、`files` の順の画像(サムネイル、原本)と添付、URL preview ごとの本文の emoji・service icon・画像、reaction の emoji)に続く。この順は HTML での表示の順と一致するとは限らない(HTML は画像を添付の一覧より前に、URL preview の service icon を本文より前に出す)。同じ元 URL は最初に求められた位置にだけ記録する(決定経緯は `decision-log/0064-two-pass-asset-planning.md`)。ファイル名は内容 hash ベースのため、内容が同じ複数の `source_url` が同一 `local_path` を指すことがある(決定経緯は `decision-log/0052-content-hash-asset-filenames.md`)。`--reuse-cache` は保存済み asset の `local_path` をそのまま再利用してファイルをコピーする。内容が同じ asset は再取得しても同じ内容 hash に解決されるため、この verbatim 再利用は内部整合を保つ。Slack の file metadata が無い場合(`upload_thumb` は常にこれに当たる)の `mimetype` / `size_bytes` も、再利用元の manifest の値を引き継ぐ。このため、`upload_thumb` に original の値を記録していた版(Issue #208 の修正前)の cache を再利用すると、その値が残る。`--reuse-cache` を指定せずに export し直せば、保存した thumbnail の値になる。

### `slack_api_cache.json`

| field | 内容 |
|---|---|
| `users` | user ID → 解決済み display name / real name / avatar URL / `is_bot` |
| `bots` | bot ID → `bots.info` で解決した app 名と app icon URL(`slack-api-usage.md`) |
| `emoji` | 絵文字名 → 画像 URL または alias 先の名前 |
| `workspace` / `channel` | `auth.test` と channel 解決の結果 |

メッセージ本文の raw API response は保持しない。サイズが大きく、stale data になるリスクが高いためである(再検討の条件は決定経緯ログを参照)。

`bots` と `users` の `is_bot` は既存 key への追加であり、`schema_version` は据え置く。これらを持たない旧 cache も `--reuse-cache` の対象として読める。その場合 `bots.info` を通常どおり呼び直すため表示は変わらない。ただし `is_bot` は `users.info` からしか分からず、cache 済み user は再解決しないため、bot user が投稿した message の `APP` 表示だけは旧 cache では復元されない(`decision-log/0054-bot-author-resolution.md`)。

## option

| option | 目的 |
|---|---|
| `--keep-cache` | export の成否に関係なく `.cache/` を削除せず残す |
| `--reuse-cache <path>` | 以前に保存した出力ディレクトリまたは `.cache/` を読み込み、取得済み情報や asset manifest を再利用する |

通常動作では、export の成否に関係なく `.cache/` を削除する。原因調査や cache 再利用のために残したい場合は `--keep-cache` を指定する。process kill や OS 側の異常終了では、cleanup が実行されず `.cache/` が残る可能性がある。

`--no-cache` は初期 option としては採用しない。cache の影響を排除したい場合は `--reuse-cache` を指定せず通常実行すればよく、`--keep-cache` を指定しない限り `.cache/` は削除されるためである。

## `--reuse-cache` の整合性検証

`--reuse-cache <path>` は、`metadata.json` が指定先直下に見つからない場合、指定先直下の `.cache/` を自動的に cache directory として扱う。指定された cache は、次のすべてを満たす場合だけ再利用する。

1. `schema_version` が現在の実装の値と一致する。
2. `metadata.json` の `team_id` が、今回 `auth.test` で解決した workspace と一致する。
3. `metadata.json` の channel ID が、今回確定した channel と一致する。

いずれかが不一致、または検証不能(ファイル欠落、parse 不能)な場合は、その cache を使わず、警告を表示して通常の取得にフォールバックする(エラー終了にはしない)。

同じ `--output` と channel で再実行し、再利用元が今回の出力ディレクトリと一致した場合、保存済み asset のコピー元とコピー先は同一ファイルになる。この場合はコピーせず、既存ファイルをそのまま再利用済みとして扱う(内容は再取得しても変わらないため、コピーした結果と等しい)。

取得条件(`--date` / `--from`・`--to` / `--days` / `--max-posts`)の差異は再利用可否の判定に使わない。cache の主な再利用対象は assets manifest と user / emoji の解決結果であり、メッセージ本文は毎回取得し直すためである。token の scope 差異も事前検証しない。scope 不足による個別 asset の取得失敗は通常の失敗として manifest に記録され、HTML 上では置換表示になる。

## 確認済みの仕様と実装の差

未保存 asset の `local_path` は上記 schema では `null` とするが、現行の [ManifestEntry](../../internal/output/output.go) は `string` + `json:"local_path,omitempty"` であり、`skipped_size` / `failed` の保存先が空の場合に field を省略する。

仕様確定時(commit `21a360c`)から `null` と記載され、PoC 実装(commit `eb9da63`)から field 省略の実装である。[0030](decision-log/0030-cache-schema-and-reuse-validation.md) は schema を確定しているが、`null` から省略への変更判断は記録されていない。この差は単なる記述誤りとは断定せず、[Issue #195](https://github.com/kiyohara/slapex/issues/195) で確認した未解決の仕様差として扱う。

現行の [cache reader](../../internal/export/reuse.go) は `ManifestEntry` に decode し、`status == "saved"` かつ空でない `local_path` / `source_url` を持つ entry のみを再利用対象にする。未保存 entry の `null` / 省略の違いはこの再利用条件に影響しないが、外部 reader に対する互換性まで保証するものではない。仕様と実装のどちらを変更するかは別途判断し、本整理では schema version と出力を変更しない。

## 未決事項

上記 `local_path` の表現差を統一する方針は未決である。以前未決だった「`.cache/` 再利用時の整合性検証」は [0030](decision-log/0030-cache-schema-and-reuse-validation.md) で確定した。

全体の未決事項一覧は `decision-log/index.md` を参照する。
