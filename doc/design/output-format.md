# 出力形式

このファイルには、`slapex` が生成する出力の構造、保存対象 assets、取得範囲、サイズ制限の仕様をまとめる。

想定読者は、このツールを利用する人間と、出力を実装・検証する担当者である。

本ファイルの出力ディレクトリ構造、option 名、制限値は確定仕様として扱う。実装アーキテクチャは `architecture.md` を参照する。

利用者の操作の流れは `usage-flow.md`、CLI option と exit code の一覧は `cli-interface.md`、生成する `index.html` の表示仕様(見た目)は `html-rendering.md`、中間ファイル `.cache/` の扱いは `cache.md`、Slack API の取得方法は `slack-api-usage.md` を参照する。

## 取得範囲

初期出力は channel 単位の `index.html` とする。日付単位や thread 単位の HTML 分割は初期対象外とする。

歴史の長い channel を指定した場合に無制限取得にならないよう、取得範囲は post 件数と時間範囲で制限する。2 つの制限は AND で結合し、両方を満たす投稿だけを取得対象にする。

option:

| option | default | max | 目的 |
|---|---:|---:|---|
| `--max-posts <count>` | `1000` | `10000` | channel timeline 上の親投稿の最大取得件数 |
| `--date <date-time>` | なし | - | 入力が属する local timezone の 1 日だけを取得する |
| `--from <date-time>` / `--to <date-time>` | なし | - | 開始を含み終了を含まない任意期間を取得する |
| `--days <days>` | `30` | `90` | 現在時刻から何日前までの投稿を取得するか |

取得範囲の指定は `--date`、`--from` / `--to`、`--days` の順に優先して案内する。特定日を再現可能に指定する場合は `--date`、任意期間は `--from` / `--to`、実行時刻基準の相対範囲は `--days` を使う。

`--date` は `2026-07-03` / `2026/07/03`、時刻の一部を含む local datetime、RFC3339 / RFC3339Nano を受け入れる。offset 付き入力は絶対時刻として parse して local timezone へ変換し、offset なし入力は local timezone として parse する。入力が属する local calendar date を対象とし、時刻部分は対象日の決定にだけ使う。

たとえば `--date 2026-07-03T09:30` は local timezone の半開区間 `[2026-07-03 00:00:00, 2026-07-04 00:00:00)` を表す。開始時刻ちょうどの timeline 投稿は含み、終了時刻ちょうどの投稿は含まない。`--date` と明示した `--days` は排他とする。日時入力の全形式と受け入れない形式は `cli-interface.md` を正本とする。

`--from` / `--to` は必ずペアで指定し、開始が終了より前の半開区間 `[from, to)` とする。日付だけの場合は local timezone の 00:00 として解釈するため、`--from 2026/07/03 --to 2026/07/04` で local timezone の 2026-07-03 全体を取得できる。offset 付き入力は絶対時刻として扱う。秒未満を含む入力は、秒未満まで境界に使う(精度と丸めは `cli-interface.md` を正本とする)。`--date` および明示した `--days` とは排他にする。

`--days` は、実行時刻の秒未満を切り捨てた時刻を終了境界とし、その `--days` × 24 時間前を開始境界とする。取得範囲の境界の秒未満の扱い(`--from` / `--to`、`--days`、footer の `Range`)の決定経緯は `decision-log/0065-subsecond-range-boundaries.md` を参照する。

`--max-posts` は時間範囲と emoji 除外条件を適用した後に残る親投稿数だけを数え、thread replies は含めない。対象になった親投稿に thread replies がある場合、replies は投稿時刻で切り詰めず一緒に取得する。ここでの「親投稿」は channel timeline 上に現れるメッセージを指し、thread への返信のうち channel にも送信されたもの(thread_broadcast)は timeline 上に現れるため数える。取得 API と pagination の詳細は `slack-api-usage.md` を参照する。

`--exclude-body-emoji <emoji-list>` は本文 shortcode、`--exclude-reaction-emoji <emoji-list>` は `reactions[].name` を判定する。両 option は併用でき、いずれかの条件に一致すれば除外する。timeline 親投稿が一致した場合は親投稿と thread 全体を除外し、可能な場合はその thread の replies を取得しない。thread reply だけが一致した場合はその reply だけを除外する。除外後に reply が 0 件なら thread UI を表示しない。除外された message の本文、投稿者、file / asset URL は HTML、cache、進捗・エラー出力へ残さず、除外後の message だけから user、emoji、asset を解決する。

HTML footer の `Range` は、取得対象の境界を RFC3339 絶対時刻(境界が秒未満を持つ場合は秒未満まで)で表示し、開始を含むことを `included`、終了を含まないことを `not included` と平易に明記する。利用者向け表示では `[start, end)` の記号や `inclusive` / `exclusive` の用語だけに依存しない。`date` mode と `days` mode は実行環境の local timezone、`datetime-range` mode は両端で一貫する明示 offset または片側だけの明示 offset を優先して使う。両端の明示 offset が異なる場合と、両端とも offset を持たない場合は実行環境の local timezone、local timezone を利用できない場合は UTC へ fallback する。固定 offset は地域名へ推測せず `UTC±HH:MM`、named timezone は名前を表示し、各境界の RFC3339 offset へ DST を反映する。実行時に指定した `--date`、`--from` / `--to`、`--days` と件数・asset 上限、正規化済みの `--exclude-body-emoji` / `--exclude-reaction-emoji` は、意味の異なる情報として `Options` 行へ分けて表示する。

ただし、1 thread の replies が `1000` 件を超える場合は、それ以上の取得を取りやめ、HTML 上では残りの replies を次のようなメッセージに置き換える。

```text
取り扱える件数の上限に達しました。
```

親投稿数とは別に、thread replies を含めた全体取得量が大きくなり得る。取得前の見込み表示や、thread replies を含めた全体上限を設けるかどうかは未決事項として扱う。

## 保存する assets

ローカル HTML から外部 URL へ依存せず閲覧できるように、次の assets を保存対象とする。

| 種別 | 取得元 | 保存時の扱い |
|---|---|---|
| 標準絵文字 | Slack message text / Unicode emoji mapping | 原則として Unicode に戻して HTML に直接表示する。Unicode fallback できない場合だけ画像 asset として扱う |
| カスタム絵文字 | Slack API `emoji.list` | workspace 固有の絵文字画像として保存する |
| workspace icon | Slack API `team.info` の icon URL | HTML header の workspace 名の横に小さく表示する。取得できない場合は icon なしで表示する |
| URL preview 画像 | Slack message の unfurl / attachment 情報 | Slack 上で preview として表示されていた画像を保存する。ツール自身による Open Graph fetch は行わない |
| URL preview service icon | Slack message の unfurl / attachment 情報 | `service_icon` など Slack API が返す service icon 相当 URL がある場合だけ保存し、service 名の横に表示する。ツール自身による favicon / Open Graph fetch は行わない |
| ユーザーがアップロードした画像 | Slack message の `files` 情報、画像 thumbnail / original URL | thumbnail と original の両方を保存し、HTML では thumbnail を表示してクリックで original を開けるようにする |
| 画像以外の添付ファイル | Slack message の `files` 情報、download URL | サイズ上限以下の添付ファイルを保存し、HTML から相対リンクで参照する |
| 投稿者の avatar 画像 | Slack API `users.info` の profile image URL。bot 投稿では message の `bot_profile.icons` または `bots.info` の `icons` | Slack default 風表示(`html-rendering.md`)の avatar として、登場する投稿者ごとに 1 画像を保存する。bot / app の icon も同じ `assets/avatars/` に保存する。取得できない場合はイニシャル表示に fallback する。app 経由の投稿の `Sent with` chip に出す `mcp_app.icons` の icon も同じ `assets/avatars/` に保存し、取得できない場合は chip に app 名を出す(`decision-log/0035-avatar-assets.md`、`decision-log/0054-bot-author-resolution.md`、`decision-log/0072-sent-with-chip.md`) |

ユーザーがアップロードした画像と画像以外の添付ファイルの情報は、message の `files` 配列の file object だけから得て、`files.info` では補わない(`slack-api-usage.md` の「使用する API」)。決定経緯は `decision-log/0066-no-files-info-fallback.md` を参照する(開発者向け)。

標準絵文字とカスタム絵文字については、関連評価実装である `slack_posts_dumper` に PoC 実装がある。PoC では `AssetManager` が `output/assets/<url-md5>.<ext>` のような URL hash ベースのファイル名を生成し、`output/assets_manifest.json` に元 URL、ローカルパス、metadata を記録する。`EmojiResolver` は `emoji.list` でカスタム絵文字を解決し、標準絵文字は Slack の標準絵文字 URL を組み立てている。

本リポジトリでは、asset ファイル名は download した内容の hash(sha256)ベースにする。内容が同じ asset は同じファイル名へ解決されるため重複保存を避けやすく、元 URL が実行ごとに変わっても(署名付き query や、同梱サンプル生成時に実行ごとに変わる base URL など)、内容が変わらない限りファイル名は変わらない。asset 種別、元 URL、Slack file ID、emoji 名、元の表示ファイル名、content type、取得成否などの人間が読むための情報は `.cache/assets_manifest.json` と HTML 側の表示に保持する。当初の URL hash 方針から内容 hash 方針へ変更した決定経緯は `decision-log/0016-asset-filenames.md` と `decision-log/0052-content-hash-asset-filenames.md` を参照する(開発者向け)。

ファイル名の extension は、download した内容の先頭から判別した形式(PNG / JPEG / GIF / WebP / BMP / ICO / PDF)を最優先で使う。gravatar の avatar のように、URL の path が `.jpg` でも実体が PNG である asset があるため、URL や Content-Type の申告より実体を優先する。内容から判別できない形式(SVG など magic bytes を持たない形式)では、元の表示ファイル名 → URL の拡張子 → Content-Type → `.bin` の順で決める(`decision-log/0055-asset-extension-from-content.md`)。

標準絵文字は原則として Unicode に戻して HTML に直接表示する。カスタム絵文字や Unicode fallback できない絵文字は画像 asset として保存するが、利用者にとって custom かどうかは重要な分類ではないため、保存先は `assets/emoji/` に集約する。

利用者が出力内容を把握しやすいように、ファイル名は内容 hash ベースとしつつ、保存先は asset 種別ごとの分類ディレクトリに分ける。同一内容・同一 extension の asset は同一 kind ディレクトリ内で同じファイルへ集約され、複数の元 URL が同じローカル path を指すことがある(manifest は元 URL 単位で記録する)。

URL preview 画像、URL preview service icon、workspace icon は第三者 host 由来の public asset URL になり得るため、`--max-attachment-size` とは別に 1 件あたり 5MiB の guard limit を設ける。上限を超える場合は保存せず、`.cache/assets_manifest.json` に `skipped_size` として記録し、HTML では該当する preview 画像、service icon、workspace icon を表示しない。guard limit は download 中に判定するため、上限を超えた asset には「添付ファイルのサイズ制限」の download 中の上限超過と同じ文言の警告行を出す。

## 添付ファイルのサイズ制限

画像以外の添付ファイルも可能な限り保存対象に含める。また、ユーザーがアップロードした画像の original も保存対象に含める。ただし、巨大な添付ファイルや original 画像による実行時間、出力サイズ、CI artifact サイズの肥大化を避けるため、保存にはサイズ上限を設ける。

option:

| option | default | 目的 |
|---|---:|---|
| `--max-attachment-size <size>` | `10MB` | 添付ファイルまたは original 画像 1 件あたりの保存上限を指定する |

サイズ上限は 2 段階で判定する。Slack の file object の `size` が上限を超える添付ファイルまたは original 画像は download しない。`size` が無い、または実際より小さい場合はこの判定を通過するため、download 中に上限を超えた時点で中断し、保存しない。どちらもサイズ上限超過として同じに扱い、`.cache/assets_manifest.json` の status(`skipped_size`)、Assets phase と完了時の summary の件数(`skipped by size limit`)、HTML の置換表示を揃える。

画像以外の添付ファイルは、HTML 上では添付表示を次のようなメッセージに置き換える。original 画像が上限を超えた場合は、thumbnail 表示を残しつつ original が保存されなかったことを表示する。thumbnail も取得できない場合は、画像以外の添付ファイルと同じメッセージに置き換える(表示仕様と文言の一覧は `html-rendering.md` の「画像と添付ファイルの表示」を参照)。

```text
サイズオーバーのため保存されませんでした。
```

置換表示には、可能であればファイル名、Slack file ID、元の file size、設定された size limit を含める。download 中に上限を超えた場合は元の file size が分からないため、元の file size だけを省く。サイズ上限超過を、取得失敗(manifest の `failed`)の文言で表示しない。`.cache/assets_manifest.json` には、保存した添付ファイルだけでなく、サイズ上限超過で保存しなかった添付ファイルの状態も記録する。

警告行(`cli-interface.md` の「出力制御」の `!` / `WARN:` の行)は、download 中に上限を超えた場合だけ、1 ファイルにつき 1 行出す。Slack の `size` が無い、または実際より小さいという想定外の状態を知らせるためである。文言は次のとおりサイズ上限超過と読めるものにし、取得失敗の警告行(`asset failed (<kind>): <理由>`)の文言で示さない。`<kind>` は manifest の `kind` である。

```text
asset skipped by size limit (<kind>): <理由>
```

事前判定で上限を超えた場合は、警告行を出さない。`--max-attachment-size` の指定どおりの結果であり、件数は Assets phase と完了時の summary に出るためである。上限を小さくした実行で、警告行が大量に並ぶことも避ける。

## 出力イメージ

出力ディレクトリ構造の素案:

```text
slapex-<yyyymmdd>-<hhmm>/
└── <workspace-label>/
    └── <channel-label>/
        ├── index.html
        ├── style.css
        ├── assets/
        │   ├── slapex-logo.svg
        │   ├── workspace-icons/
        │   │   └── <content-hash>.png
        │   ├── avatars/
        │   │   └── <content-hash>.jpg
        │   ├── emoji/
        │   │   └── <content-hash>.gif
        │   ├── og-images/
        │   │   └── <content-hash>.jpg
        │   ├── service-icons/
        │   │   └── <content-hash>.png
        │   ├── uploads/
        │   │   ├── thumbs/
        │   │   │   └── <content-hash>.jpg
        │   │   └── originals/
        │   │       └── <content-hash>.<ext>
        │   └── attachments/
        │       └── <content-hash>.<ext>
        └── .cache/
            ├── assets_manifest.json
            ├── metadata.json
            └── slack_api_cache.json
```

`index.html` はローカルブラウザで開ける HTML とする。画像や添付ファイルへの参照は、可能な限り出力ディレクトリ内の相対パスにする。表示仕様は `html-rendering.md` を参照する。

`style.css` は `index.html` から相対 path で参照する。style は HTML 内に固定的に埋め込まず、将来的に theme 切り替えや style 差し替えをしやすいように分離する(見た目の詳細は `html-rendering.md`)。

`--output` が指定された場合、その値を出力 root とする。`--output` が指定されていない場合は、カレントディレクトリ配下に `slapex-<yyyymmdd>-<hhmm>` 形式の出力 root を作成する。この日時はコマンド実行時刻を表し、取得対象となる投稿の日時ではない。`<workspace-label>/<channel-label>/` は token と channel 解決結果からツールが作成する。

`<workspace-label>` と `<channel-label>` は、Slack API 上の ID そのものではなく、人間が読みやすい workspace 名、workspace domain、channel 名などを filesystem-safe に正規化した label とする。label が取得できない場合や、正規化後に衝突する場合は、短い `team_id` / channel ID などを suffix または fallback として使う。元の ID、表示名、実際に使った label は metadata / cache に記録する。

### directory label の正規化規則

`<workspace-label>` は次の優先順で決める。

1. workspace domain の subdomain 部(例: `example.slack.com` → `example`)。
2. domain が取得できない場合は、workspace 名を下記の正規化にかけた結果。
3. 正規化の結果が空になる場合は `team_id`。

`<channel-label>` は channel 名から次の正規化で作る。

1. Unicode を NFC 正規化する。
2. `/` `\` `:` `*` `?` `"` `<` `>` `|`、空白、制御文字を `-` に置換する。
3. 連続する `-` を 1 つにまとめ、先頭・末尾の `-` を除去する。
4. 64 文字を超える場合は 64 文字で切り詰める。
5. 結果が空になる場合は channel ID を使う。

- 日本語などの Unicode 文字はそのまま保持する。「filesystem-safe」は、対象プラットフォーム(`cli-interface.md`)で予約・禁止される文字を含まないことを指す。
- 正規化の結果、同一出力 root 内で label が衝突する場合は、`-` + ID 末尾 6 文字を suffix として付ける。
- 決定経緯は `decision-log/0029-directory-label-rules.md` を参照する。

この directory 用 label は、画面表示用の workspace / channel label と同一である必要はない。画面表示では対象確認のために Slack 上の表示名、domain、短い ID、channel 種別などを含める(画面表示の方針は `usage-flow.md` の「処理対象の表示」を参照)。一方、directory 名では filesystem-safe な slug と衝突回避を優先する。

同じ分に複数回実行され、出力 root が既に存在する場合は、`slapex-<yyyymmdd>-<hhmm>-2` のように suffix を付けて衝突を避ける。

`.cache/` は最終成果物ではなく、HTML と assets を生成するための中間ファイル置き場である。各ファイルの内容、削除、再利用の方針は `cache.md` を参照する。利用者が成果物として扱うのは `index.html` と `assets/` だけにする。

## 未決事項

- 差分取得、再実行、既存出力への上書き方針。
- thread replies を含めた全体取得量の見込み表示、または全体上限を設けるかどうか。

これらを含む全体の未決事項一覧は `decision-log/index.md` を参照する。
