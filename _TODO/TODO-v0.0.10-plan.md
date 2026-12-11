# gofake v0.0.10 実装計画

**目的**　ロケール固有の機能を対応する型から使えるようにする。Faker ごとにログ出力先を指定できるようにし、文字列を返す生成 API を保ったままテンプレート失敗を通知できるようにする。

**構成**　共通 Faker とロケール専用の型は生成器と乱数源を共有する。ロケールを実行時に選ぶ利用者は共通 Faker から対応機能を取得する。ログとテンプレート失敗の通知先は生成時に決定し、encli のシードランナーは DB 更新前に生成失敗を確認する。

**技術**　Go 1.26.4、Ginkgo v2 / Gomega、`text/template`。結合検証には一時 SQLite DB と一時 Go ワークスペースを使う。下記のチェック項目を上から進め、テストコマンドは指定のモジュールルートで実行する。

## 全体の制約とレビュー項目

- `encli seed --locale` は既定の `en_US` と既存の全 7 ロケールを扱う。ensoria-template の Seeder では共通 API を使う。ロケール固有 API の利用例は gofake の examples とテストに置く。
- 現在の組み込み 7 ロケールのうち、必要なデータを 1 ロケールだけが提供する生成メソッドをすべて専用型へ移す。カスタムプロバイダーも必要なデータを提供すれば同じ専用機能を取得できる。
- `UnavailableLocale()` の全廃は完了条件に含めない。対象メソッドの利用可否を型とアクセサで表現し、既存の共通生成器に残る有効な警告経路は維持する。`GeneralError` と `WrongUsage` は引き続き利用する。
- 重点検証は、非対応ロケールのメソッドセット、部分的なカスタムデータ、`ja_JP` の通常名と完全住所、固定シードの呼び出し列、ログの分離、テンプレート失敗時の既存 DB 行の保持とする。
- Ginkgo のテストは実装ファイルに対応させ、パッケージの既存 suite を再利用する。suite がなければパッケージに 1 つ追加する。Go のコードコメントは英語で書く。ソース、コメント、公開文書は開発用の計画書を参照しない。Git は読み取り専用とする。

## 1. Faker 単位のロガーとテンプレートの失敗通知

対象は `gofake/pkg/faker/faker.go`、新規の `options.go`、`common/log/log.go`、`common/util/util.go`、`core/rand.go` と警告を出すコア生成器、`generator/{person,address,company,internet,image}`。

```go
func WithLogger(logger *stdlog.Logger) Option
func WithRenderErrorHandler(handler func(error)) Option

func Create(opts ...Option) *Faker
func CreateWithLocale(localized *provider.Localized, opts ...Option) *Faker
func CreateWithSeed(seed int64, opts ...Option) *Faker
func CreateWithLocaleAndSeed(localized *provider.Localized, seed int64, opts ...Option) *Faker
```

- [ ] `options_test.go` で既定の無出力、`SetLogger(A)` から生成すると A、`WithLogger(B)` は B、`WithLogger(nil)` は無出力を検証する。既定を B に変えた後に作る Faker には B が使われ、先に作った Faker のログは A に届くことも検証する。異なるインスタンスのコア警告、画像の補正警告、テンプレート失敗をそれぞれ発生させ、インスタンス間でログが混ざらないことを確認する。テストの終了時に既定値を復元する。
- [ ] `common/util/util_test.go` で、正常な `{{.Name}}` は値を返して通知 0 回、構文エラーの `{{` と構造体にないフィールドを参照する `prefix {{.Missing}}` はそれぞれ `""` を返して通知 1 回とする。通知にはパースと実行のどちらで失敗したかを含め、元のエラーをラップする。`WithLogger(nil)` 相当でもハンドラーが呼ばれ、画像の補正警告や利用不可の警告はこのハンドラーに届かないことを確認する。
- [ ] `gofake` で `go test ./pkg/faker ./pkg/faker/common/...` を実行し、新 API の未実装または新ケースの失敗を確認する。
- [ ] `SetLogger` の既定ポインタを `atomic.Pointer` で同期する。`common/log` に `DefaultLogger() *stdlog.Logger` と `NewReporter(logger *stdlog.Logger, handler func(error)) *Reporter` を置く。Faker の生成時に既定ロガーを一度読み、オプションを適用して 1 個の `Reporter` を構築する。明示的な `nil` を含め後のオプションを優先する。パッケージ関数として直接使うログ API は呼び出し時の既定ロガーを使う。
- [ ] 既存の `*core.Rand` を経由して同じ `Reporter` を Faker 配下に渡す。構成用の `core.NewRandWithReporter(*rand.Rand, *fakerlog.Reporter) *Rand` と `(*Rand).Reporter() *fakerlog.Reporter` を用意する。コアの警告を出す子生成器にも同じものを設定する。従来の単体コンストラクタは既定ロガーを使えるようにする。警告のファイル・行とメソッド名の取得は共通ロジックで行い、取得情報が欠ける場合もログ処理が継続するようにする。
- [ ] `util.RenderTemplate(format string, data any) string` は単体利用の入口として提供し、生成器は `RenderTemplateWithReporter(format string, data any, reporter *fakerlog.Reporter) string` を使う。パース、バッファへの実行、失敗時のログと通知をここで一元化し、失敗時は部分出力を破棄して `""` を返す。全呼び出し元を移行し、呼び出し側の文字列 API と乱数を消費する順序を保つ。
- [ ] `common/log/log_test.go` の外部テストパッケージで、既定ロガーの変更と個別の Faker の構築・ログ出力が並行するケースを検証する。それぞれ独立した乱数源とログ出力先を使い、`gofake` で `go test -race ./pkg/faker/...` が通ることを確認する。

## 2. ロケール別の公開メソッド

対象は `gofake/pkg/faker/localized.go`（新規）、`generator/{person,address,company}`、`provider/locale/{ja_JP,en_US}` の合成コールバックと各パッケージのテスト。組み込みロケールが固定の呼び出しには専用型を提供し、設定やフラグで選ぶ呼び出しには共通 Faker の取得 API を使う。カスタムロケールの取得可否は提供されたデータから判定する。

実行時の取得 API は機能名を使い、個々の機能の提供条件をロケール名や対応ロケールの数から独立させる。たとえば、敬称と氏名の接尾辞は別々に取得する。新しいロケールが同じ機能に必要なデータを供給すれば、同じ型と取得 API が使える。`CreateJapanese` と `CreateUS` は組み込みプロバイダーとその専用機能を組み合わせた型付きの入口とする。

現行の 7 プロバイダーのデータと、ロケールデータを受け取る 4 カテゴリの公開文字列生成メソッド 54 個の実行結果を照合した。提供元が 1 ロケールだけのメソッドは、次の 25 個。

| 現在の提供元 | 機能 | 実行時の取得 | 移動する公開メソッド |
| --- | --- | --- | --- |
| `ja_JP` | カナ名 | `(*person.Person).Kana() (*person.KanaPerson, bool)` | `FirstKanaNameMale`、`FirstKanaNameFemale`、`FirstKanaName`、`LastKanaName`、`MaleKanaName`、`FemaleKanaName`、`KanaName` |
| `ja_JP` | 都道府県 | `(*address.Address).Prefectures() (*address.Prefectures, bool)` | `Prefecture` |
| `ja_JP` | 区 | `(*address.Address).Wards() (*address.Wards, bool)` | `WardSuffix`、`WardName`、`Ward` |
| `ja_JP` | 町域 | `(*address.Address).Areas() (*address.Areas, bool)` | `AreaName`、`AreaNumber`、`Area` |
| `ja_JP` | 建物名 | `(*address.Address).BuildingNames() (*address.BuildingNames, bool)` | `BuildingName` |
| `ja_JP` | 部屋番号 | `(*address.Address).RoomNumbers() (*address.RoomNumbers, bool)` | `RoomNumber` |
| `ja_JP` | 会社名の接頭辞 | `(*company.Company).Prefixes() (*company.CompanyPrefixes, bool)` | `CompanyPrefix` |
| `en_US` | 氏名の敬称 | `(*person.Person).Titles() (*person.Titles, bool)` | `TitleMale`、`TitleFemale`、`Title` |
| `en_US` | 氏名の接尾辞 | `(*person.Person).NameSuffixes() (*person.NameSuffixes, bool)` | `Suffix` |
| `en_US` | 都市名の接頭辞 | `(*address.Address).CityPrefixes() (*address.CityPrefixes, bool)` | `CityPrefix` |
| `en_US` | 通り名の接尾辞 | `(*address.Address).StreetSuffixes() (*address.StreetSuffixes, bool)` | `StreetSuffix` |
| `en_US` | EIN | `(*company.Company).EINs() (*company.EINGenerator, bool)` | `EINPrefix`、`EIN` |

v0.0.10 では提供元が複数ある `CitySuffix()`、`Country()`、`SecondaryAddress()`、`State()`、`StateAbbr()` などを従来の共通型で扱う。`SSN()` は現行の全 7 ロケールで同じ書式を生成する。25 メソッドという範囲は今回の移行対象を定めるものであり、移行済み機能の対応ロケールが増えても取得 API は同じものを使う。表の一つの機能内で将来部分対応が必要になった場合は、既存アクセサの提供条件を保ち、部分機能を独立した取得 API で公開できる。

```go
func CreateJapanese(opts ...Option) *JapaneseFaker
func CreateJapaneseWithSeed(seed int64, opts ...Option) *JapaneseFaker
func CreateUS(opts ...Option) *USFaker
func CreateUSWithSeed(seed int64, opts ...Option) *USFaker

func (f *JapaneseFaker) Person() *person.JapanesePerson
func (f *JapaneseFaker) Address() *address.JapaneseAddress
func (f *JapaneseFaker) Company() *company.JapaneseCompany
func (f *USFaker) Person() *person.USPerson
func (f *USFaker) Address() *address.USAddress
func (f *USFaker) Company() *company.USCompany
```

- [ ] `localized_test.go` と各生成器のテストに、全 7 ロケールと表の 12 機能の取得結果を表形式で追加する。共通型から表の 25 メソッドすべてが外れたことを `reflect.Type.MethodByName` で検証し、対応する専用型で各メソッドが生成値を返すことを確認する。対応する取得結果は同一ポインタ、非対応は `(nil, false)` とし、取得だけでは乱数を消費せず、警告を出さない。`en_US`、敬称と接尾辞を持つカスタムロケール、敬称だけを持つカスタムロケールの 3 ケースで `Titles()` が 3 件、`NameSuffixes()` が 2 件提供されることも確認する。新規テストの失敗を `go test ./pkg/faker/...` で確認する。
- [ ] `Person.Kana()` は男女のカナ名候補と姓候補、男女の通常名フォーマット、男女のカナ名用コールバックがそろう場合に提供する。`Titles()` は `TitleMales` と `TitleFemales`、`NameSuffixes()` は `Suffixes` をそれぞれ確認する。`Wards()` と `Areas()` は各候補・フォーマット・コールバックを確認する。残りの住所取得 API は同名の候補、`Company.Prefixes()` は `CompanyPrefixes`、`Company.EINs()` は `EINPrefixes` を確認する。欠落したカテゴリや各機能の必須項目を 1 つずつ抜いたデータで、ほかの独立した機能が引き続き取得できることをテストする。カナ名など一つの機能内で部分設定を使っていたカスタム利用者には、一式を設定する移行方法を案内する。
- [ ] 表のメソッドを機能別の型に移し、ロケール専用型は共通生成器を 1 つと、そのロケールで利用できる機能を組み合わせる。専用コンストラクタは組み込みプロバイダーを選び、共通 Faker と同じオプション、乱数源、生成器の組み立てを使う。別インスタンスを内部で再生成せず、専用型からも共通の生成機能を呼び出せるようにする。
- [ ] `ja_JP` の通常名コールバックの要求からカナ名メソッドを外し、カナ用コールバックには専用型を渡す。`ja_JP` の完全住所・補助住所・区・町域、`en_US` の通常名・都市・通り、および `ja_JP` の会社名に対して、共通の合成メソッドからコールバックが参照する移動先の生成器を渡す。公開アクセサによるグループ全体の可否判定にかかわらず、各内蔵コールバックには必要なメソッドを持つ受け手を渡す。移行ガイドで、生成器の具体型をアサートするカスタムコールバックの確認箇所を示す。
- [ ] 既存のシード `42` のカナ名テストを新 API に移し、同一の生成順序で値が一致することを確認する。専用 Faker と取得 API で、共通の `Num()` と専用生成器を交互に呼んだときの出力順が一致することも確認する。移動後も共通 API から `ja_JP` の完全住所・補助住所・会社名と `en_US` の通常名・都市・通り・完全住所を生成できることを検証する。組み込みの EIN は `^[0-9]{2}-[0-9]{7}$`、カスタムデータでは設定した EIN 接頭辞を使うことを確認する。全ロケールの共通人名・住所と既存の固定シードテストを `go test -count=1 ./pkg/faker/...` で確認する。

## 3. encli のシードランナーと ensoria-template の確認

対象は `encli/internal/seed/generator/generator.go` と `generator_test.go`、`encli/go.mod` と `ensoria-template/go.mod`。連携は `Seeder[T].Seed(faker.Faker) []T` と `RunAll(faker.Faker) []SeedResult` を使う。選択ロケール固有のメソッドを呼ぶサンプルは gofake 側に置く。

- [ ] `generator_test.go` の 7 ロケールと既定値のケースを更新し、選択したプロバイダーへの import と、既定・明示ロケールの両方で `WithRenderErrorHandler` が設定されることを検証する。生成された `main` で、`RunAll`、失敗の判定、DB 更新処理の順に現れることを確認する。`encli` で `go test ./internal/seed/generator` を実行し、現行テンプレートとの差を確認する。
- [ ] `createFaker` に `func(error)` を受け取らせ、メインで 1 回のシード実行分のレンダー失敗を集約する。全 Seeder の `RunAll` が終わった時点で `errors.Join` した失敗を出力し、`TRUNCATE` / SQLite の `DELETE` へ進む前に非ゼロ終了する。成功時のロケール選択、実行順、既存テーブルへの投入は従来の経路を使う。
- [ ] 一時ディレクトリで `go work init <gofake> <encli> <ensoria-template>` を実行する。各パスは絶対パスで指定し、`GOWORK` を実行コマンドと子プロセスに引き継ぐ。`encli` で `go test -count=1 ./...`、テンプレートで `go test ./internal/plamo/apidoc ./internal/module/...` を実行する。`user`、`post`、`tea`、`order` の Seeder と Faker を使うテンプレートの呼び出し元を確認し、実際に影響を受けた箇所を更新する。
- [ ] 一時利用プロジェクトと使い捨て SQLite DB で `encli seed --env local --module localecheck` および `--locale ja_JP`、`--locale de_DE` を実行する。共通の氏名・住所を生成する同じ Seeder で、毎回 1 行かつロケールに合った値が入ることを確認する。失敗ケースでは、一時コピーの gofake プロバイダーだけに壊れた氏名テンプレート `{{` を与える。事前投入した行を持つ DB で `--locale ja_JP` がレンダーエラーを出して非ゼロ終了し、行数と既存行の値が保たれることを確認する。一時利用プロジェクトと gofake のコピーにはそれぞれ元モジュールの代わりに一時ワークスペースから接続し、後片付けを行う。
- [ ] gofake v0.0.10 の公開タグが利用可能になった段階で、encli と ensoria-template の gofake 依存を v0.0.10 に更新する。テンプレートは新しいランナーを含む encli の公開バージョンに合わせる。`GOWORK=off go list -m github.com/ensoria/gofake github.com/ensoria/encli` と対象テストで公開依存を確認する。公開前の検証には一時ワークスペースを使う。

## 4. examples、公開文書、最終確認

- [ ] `gofake/examples/main.go` に、専用型を使う `CreateJapanese().Person().FirstKanaNameMale()`、`CreateJapanese().Company().CompanyPrefix()`、`CreateUS().Company().EIN()`、実行時に `Kana()` の `bool` を確認する例、`WithLogger` の例を入れる。敬称や住所要素などの従来の直接呼び出しも新 API に移行する。`go run ./examples` で動作を確認する。
- [ ] `gofake/README.md` と `README.ja.md` のロケール、ロギング、該当生成器の記述を更新する。既定と個別のロガーの優先順位、テンプレート失敗時の空文字と通知の契約を記載する。`README.md` の追加・改訂文は英語で書き、作業前からある README の差分を保ちながら該当箇所を更新する。
- [ ] `gofake/docs/migration/v0.0.9-to-v0.0.10.md` と `v0.0.9-to-v0.0.10.ja.md` を作る。表の旧メソッドを専用型・取得 API に対応付ける。カスタムプロバイダーの必要データとコールバック、変更後の `SetLogger` の適用時点、ランダム生成 API とシードランナーの扱い、公開依存の更新手順を含める。
- [ ] `gofake/CHANGELOG.md` に v0.0.10 を追加し、移動したメソッドを破壊的変更として記載する。ロガーとレンダーエラー通知の追加を記録し、日英の移行ガイドにリンクする。encli 側で依存の下限が上がる場合は `encli/README.md` に新ランナーが必要とする gofake の版を記載する。
- [ ] `gofake` で `GOWORK=off go build ./...`、`GOWORK=off go test -count=1 ./...`、`GOWORK=off go test -race ./pkg/faker/...`、`GOWORK=off go run ./examples` を通す。3 モジュールのソース・コメント・公開文書を検索し、旧 API の利用と開発用計画書への参照が残っていないこと、日英の移行ガイドへのリンクが解決することを確認する。公開文書の移行前コードと過去の変更履歴にある旧 API 表記は記録として扱う。
