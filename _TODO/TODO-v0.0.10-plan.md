# gofake v0.0.10 実装計画

**目的**　ロケール固有の機能を対応する型から使えるようにする。Faker ごとにログ出力先を指定できるようにし、文字列を返す生成 API を保ったままテンプレート失敗を通知できるようにする。

**構成**　共通 Faker とロケール専用の型は生成器と乱数源を共有する。ロケールを実行時に選ぶ利用者は共通 Faker から対応機能を取得する。ログとテンプレート失敗の通知先は Faker の構築時に決定する。encli のシードランナーは、既定の Faker のレンダー失敗と、追加の Faker の失敗を含む Seeder の返却エラーを DB 更新前に確認する。

**技術**　Go 1.26.4、Ginkgo v2 / Gomega、`text/template`。結合検証には一時 SQLite DB と一時 Go ワークスペースを使う。下記のチェック項目を上から進め、テストコマンドは指定のモジュールルートで実行する。

## 全体の制約とレビュー項目

- `encli seed --locale` は各 Seeder に渡す既定 Faker のロケールを選ぶ。省略時は `en_US` とし、既存の全 7 ロケールを扱う。Seeder 内で別のロケールが必要な場合は追加の Faker を構築し、既定の Faker と併用できる。ensoria-template の組み込み Seeder では共通 API を使う。ロケール固有 API の利用例は gofake の examples とテストに置く。
- 現在の組み込み 7 ロケールのうち、必要なデータを 1 ロケールだけが提供する生成メソッド 25 個を専用型へ移す。カスタムプロバイダーも必要なデータを提供すれば同じ専用機能を取得できる。組み込みのロケールデータと成功時の生成順序を維持する。
- `UnavailableLocale()` の全廃は完了条件に含めない。対象メソッドの利用可否を型とアクセサで表現し、既存の共通生成器に残る有効な警告経路は維持する。`GeneralError` と `WrongUsage` は引き続き利用する。
- 重点検証は、非対応ロケールのメソッドセット、部分的なカスタムデータ、`ja_JP` の通常名と完全住所、固定シードの呼び出し列、ログの分離、テンプレート失敗時の既存 DB 行の保持とする。
- Ginkgo のテストは実装ファイルに対応させ、パッケージの既存 suite を再利用する。suite がなければパッケージに 1 つ追加する。Go のコードコメントは英語で書く。ソース、コメント、公開文書は開発用の計画書を参照しない。Git は読み取り専用とする。
- 第 1 節のあとに、第 1a 節から第 1f 節までの境界値修正を Phase ごとにレビューし、第 2 節の API 移行に進む。第 3 節のランナーと第 4 節の文書・例を公開前に仕上げる。公開前の実装確認と、公開された依存を使う最終確認は第 5 節の別々の完了条件で扱う。

## 1. Faker 単位のロガーとテンプレートの失敗通知

対象は `gofake/pkg/faker/faker.go`、新規の `options.go`、`common/log/log.go`、`common/util/util.go`、`core/{rand,bool,number,slice,string,time}.go`、`generator/{person,address,company,internet,image}` の実装と対応テスト。

```go
func WithLogger(logger *stdlog.Logger) Option
func WithRenderErrorHandler(handler func(error)) Option

func Create(opts ...Option) *Faker
func CreateWithLocale(localized *provider.Localized, opts ...Option) *Faker
func CreateWithSeed(seed int64, opts ...Option) *Faker
func CreateWithLocaleAndSeed(localized *provider.Localized, seed int64, opts ...Option) *Faker
```

### ログと通知の契約

- `SetLogger` は構築の既定値を指定する。Faker と単体のコア生成器は構築時点で既定ロガーを取り込む。`common/log` のパッケージ関数と単体の `util.RenderTemplate` は呼び出し時点で既定ロガーを読む。
- 同じ種類のオプションを複数指定した場合は最後の指定を採用する。`WithLogger(nil)` はログを無効にし、`WithRenderErrorHandler(nil)` は失敗通知を無効にする。2 つは独立して設定できる。
- 1 回のパースまたは実行が失敗したとき、そのレンダリングは部分出力を破棄して `""` を返す。失敗段階を含むエラーで原因を `%w` によりラップし、設定されたロガーとハンドラーへ各 1 回伝える。ハンドラーは生成の呼び出し内で同期的に実行する。入れ子の生成では、子のレンダリングの失敗をその時点で通知する。親のテンプレートが実行できれば、その結果は従来どおり返す。
- 候補やコールバックの欠落に由来する利用不可の警告、コアと画像の警告、正常なレンダー結果の空文字は失敗通知の対象外とする。レンダリングは `text/template` の既定の実行規則に従う。同じ Faker を複数の goroutine で使う場合は、呼び出し側が共有乱数源を使う処理を直列化する。

- [x] `options_test.go` で既定の無出力、構築時に取り込んだ既定値 A、変更後の既定値 B、個別上書き、明示的な `nil`、同じオプションの反復を検証する。コア警告、利用不可の警告、画像の補正警告、レンダー失敗を、出力先が異なる Faker で発生させる。ログの混線がなく、レンダー失敗だけが個別ハンドラーに届くことを確認する。既定値はテスト終了時に元に戻す。ログを出す既存テストのうち共有生成器を使う箇所は、既定を設定してから生成器を作る。住所生成で子テンプレートだけが壊れた場合は、親の処理が完了し、子の失敗通知が 1 回届くことを確認する。
- [x] `common/util/util_test.go` で、正常な `{{.Name}}` と正常な空テンプレートは通知 0 回、構文エラーの `{{` と構造体にないフィールドを参照する `prefix {{.Missing}}` はそれぞれ `""` を返して通知 1 回とする。パース・実行ごとの文脈と元のエラーのラップを確認する。ロガー・ハンドラーの片方だけを設定した場合も、設定した通知先まで届くことを確認する。
- [x] `gofake` で `go test ./pkg/faker ./pkg/faker/common/...` を実行し、新 API の未実装または新ケースの失敗を確認する。
- [x] `SetLogger` の既定ポインタを `atomic.Pointer` で同期する。`common/log` に `DefaultLogger() *stdlog.Logger` と `NewReporter(logger *stdlog.Logger, handler func(error)) *Reporter` を置く。Faker の生成時に既定ロガーを一度読み、オプションを適用して 1 個の `Reporter` を構築する。明示的な `nil` を含め後のオプションを優先する。パッケージ関数として直接使うログ API は呼び出し時の既定ロガーを使う。
- [x] 既存の `*core.Rand` を経由して同じ `Reporter` を Faker 配下に渡す。構成用の `core.NewRandWithReporter(*rand.Rand, *fakerlog.Reporter) *Rand` と `(*Rand).Reporter() *fakerlog.Reporter` を用意する。警告を出すコア子生成器にも同じものを設定する。ログのファイル・行とメソッド名の取得は一元化し、追加したラッパーの深さを補正する。呼び出し元を取得できない場合もメッセージを残す。
- [x] `util.RenderTemplate(format string, data any) string` は単体利用の入口として提供し、生成器は `RenderTemplateWithReporter(format string, data any, reporter *fakerlog.Reporter) string` を使う。パース、バッファへの実行、失敗時のログと通知を一元化する。全呼び出し元を移行し、文字列 API と乱数の消費順を保つ。
- [x] `common/log/log_suite_test.go` を追加し、`log_test.go` は外部テストパッケージに置く。既定ロガーの変更と個別 Faker の構築・出力を並行させる。乱数源とログ出力先は各 Faker で独立させる。代表的な警告で呼び出し元とメソッド名を検証し、情報を取得できない場合もメッセージを確認する。gofake で `go test -race ./pkg/faker/...` が通ることを確認する。

## 1a. TimeRange の同一時刻境界

対象は `gofake/pkg/faker/core/time.go` と `time_test.go`。開始と終了が同じ瞬間の場合は、選べる時刻が 1 つなので `from` をそのまま返す。タイムゾーン表現が異なる同一時刻も含む。この場合は乱数を消費せず、警告も出さない。

- [x] `time_test.go` の既存 Ginkgo suite に、上下限が同じ時刻の場合と、同じ瞬間を別のタイムゾーンで表した場合の回帰テストを追加する。結果が `from` と一致し、呼び出し後の乱数が同じシードの対照と一致し、警告ログが空であることを確認する。gofake で `go test -count=1 ./pkg/faker/core -ginkgo.focus=TimeRange` を実行し、修正前に `Int63n(0)` のパニックで失敗することを確認する。
- [x] `(*RandTime).TimeRange` は `from.Equal(to)` の場合に乱数を呼ぶ前に `from` を返す。幅が正の範囲では既存の生成経路を使い、開始が終了より後の場合は従来どおり警告してゼロ値を返す。
- [x] 回帰テストのコマンドを再実行し、`go test -count=1 ./pkg/faker/...` でコアと Faker 全体を確認する。

## 1b. DurationTo の最大値

対象は `gofake/pkg/faker/core/time.go` と `time_test.go`。`DurationTo(time.Duration(math.MaxInt64))` は `to + 1` のオーバーフローでパニックする。最大値を指定した場合も、0 から指定値までを両端を含めて生成できるようにする。

- [x] `time_test.go` の既存 Ginkgo suite に、最初の `Int63()` で `math.MaxInt64`、以降は 0 を返すテスト用の `rand.Source` を使った回帰テストを追加する。上限を `time.Duration(math.MaxInt64)` にした最初の呼び出しが最大値、次の呼び出しが 0 を返すことを確認する。gofake で `go test -count=1 ./pkg/faker/core -ginkgo.focus=DurationTo` を実行し、修正前に `Int63n` のパニックで失敗することを確認する。
- [x] `(*RandTime).DurationTo` は `to == math.MaxInt64` の場合に `Int63()` の結果を `time.Duration` にして返す。0 以上で最大値より小さい上限には従来の `Int63n(int64(to + 1))` を使う。
- [x] 回帰テストのコマンドを再実行し、`go test -count=1 ./pkg/faker/...` でコアと Faker 全体を確認する。

## 1c. DurationRange と整数範囲のオーバーフロー

Go 1.26.4 の arm64 環境で、公開 API の引数やカスタムプロバイダーから乱数の上限や出力サイズに至る演算を確認した。以下の入力パターンでパニックを再現した。

| API | 再現した入力 | 原因 | 修正する節 |
| --- | --- | --- | --- |
| `DurationRange`、`IntBt`、`Int32Bt`、`Int64Bt` | 各型の `[0, Max]`、`[Min, 1]`、`[Min, Max]` | `max - min` または両端を含めるための `+ 1` で符号付き乱数上限がオーバーフローする | 1c |
| `LocalIPv4` | カスタム範囲 `0.0.0.0`〜`127.255.255.255` | 内部で `Int32Bt(0, math.MaxInt32)` を呼ぶ | 1c |
| `AlphaRange` | `min = 0`、`max = math.MaxInt` | 両端を含む候補数が `int` を超える | 1d |
| `Slug` | 固定語数で `math.MaxInt`、可変語数で `math.MaxInt/60 + 1` かつ倍率 60 | 固定語数ではスライスの必要バイト数、可変語数では倍率を掛ける中間値がオーバーフローする | 1d |
| `ConvertToAnySlice` | 長さ `math.MaxInt` の `[]struct{}` | 入力の要素はゼロサイズだが、変換先の `[]any` の必要バイト数がオーバーフローする | 1d |
| `Image.Binary`、`Object`、`Base64` | 幅または高さに `math.MinInt`、あるいは幅に `-math.MaxInt`、高さに 2 | 負の寸法が補正を通過し、矩形の辺の長さまたはピクセルバッファのサイズがオーバーフローする | 1e |
| `Payment.IBAN` | カスタム定義 `{"nn", math.MaxInt}` または `{"n", math.MaxInt}` | 繰り返し文字列の積、または展開先の割り当て長が上限を超える | 1f |

対象は `pkg/faker/core/{time,number}.go` と対応する Ginkgo テスト、`pkg/faker/generator/internet/internet_test.go`。数値と期間の両端を含む範囲を、一様な分布でサンプリングする。

- [x] `time_test.go` と `number_test.go` で表の境界値を回帰テストにする。固定乱数源で上下限がともに生成されること、広い範囲で範囲外の乱数を引き直すこと、通常の範囲では同じシードから従来と同じ値と後続の乱数が得られることを確認する。`DurationRange` の上下限が等しい場合も現行の乱数消費を維持する。既存の逆転した範囲の入力チェックを確認する。
- [x] 範囲の差を符号なし演算で求める。候補数を既存の乱数関数の符号付き引数で表現できる場合は、`Intn`、`Int31n`、`Int63n` の既存経路を使う。それより広い範囲は共有の内部処理で扱う。64 ビット全域は `Uint64()` の全出力を使い、その他の広い範囲は候補数未満の値を得るまで引き直して偏りを避ける。開始値の加算も符号なしで行い、最後に戻り値の型へ変換する。
- [x] カスタム `LocalIPBlocks` の再現範囲で `LocalIPv4()` が範囲内の IPv4 アドレスを返すことを確認する。gofake で `go test -count=1 ./pkg/faker/core ./pkg/faker/generator/internet` を実行する。ネイティブの `int` の幅の違いも確認するため、core のテストを Linux/386 向けにコンパイルする。

## 1c-1. LocalIPv4 のカスタム範囲が符号境界をまたぐ場合

対象は `pkg/faker/generator/internet/internet.go` と `internet_test.go`。カスタム `LocalIPBlocks` に `127.255.255.255`〜`128.0.0.0` を指定すると、現状は両端を `int32` に変換した時点で順序が逆転し、範囲外の `0.0.0.0` が返る。IPv4 の範囲を符号なしのアドレス順で扱い、両端を含めて生成する。

- [x] 既存の Ginkgo suite に回帰テストを追加する。固定乱数源でブロックとオフセットを選ばせ、`127.255.255.255`〜`128.0.0.0` と `0.0.0.0`〜`255.255.255.255` のそれぞれで両端が返ることを確認する。境界の下側と上側に収まる通常範囲では、同じシードから従来と同じアドレスと後続の乱数が得られることを確認する。逆転した範囲と等しい上下限についても、警告と返り値を確認する。`go test -count=1 ./pkg/faker/generator/internet -ginkgo.focus=LocalIPv4` で修正前の失敗を確認する。
- [x] `LocalIPv4` は上下限を `uint32` のまま比較し、昇順なら差を求めて 0 から差までのオフセットを生成する。差が `math.MaxInt32` 以下なら `Int32Bt`、それを超えるなら `Int64Bt` を使い、下限にオフセットを加える。等しい下限と上限、または逆転した範囲は、既存の無効範囲と同様に警告して `0.0.0.0` を返す。
- [x] 対象テストを再実行し、gofake で `go test -count=1 ./pkg/faker/...` を通す。

## 1d. 文字列とスライスの生成サイズ

- [x] `core/string_test.go` で `AlphaRange(0, math.MaxInt)` を再現する。有効な上下限を確認した上で、候補数が `int` に収まらない場合は `WrongUsage` で警告し、乱数を消費せず空文字を返す。通常範囲のシード付き出力と後続の乱数を確認する。
- [x] `generator/internet/internet_test.go` で `Slug` の固定語数と可変語数それぞれの再現入力を検証する。可変語数では倍率を選んだ後、`nbWords > math.MaxInt / 倍率` を乗算前に確認する。固定・可変の両方で、文字列スライスの要素サイズを使って必要バイト数が `int` に収まるかを割り当て前に確認する。表現できない場合は警告して空文字を返す。0 以下を指定したときの既定語数、通常の倍率計算、`Slug` と `URL` の固定シード出力を確認する。
- [x] `common/util/util_test.go` で、長さ `math.MaxInt` の `[]struct{}` を実メモリの大量確保なしに作って `ConvertToAnySlice` のパニックを再現する。変換先のインターフェース値 1 個の実際のサイズを使い、長さと掛ける前に、必要バイト数が `int` で表現できるかを除算で判定する。表現できない場合は `nil` を返す。通常入力の値と順序、および空入力の非 `nil` の空スライスを確認する。
- [x] gofake で `go test -count=1 ./pkg/faker/core ./pkg/faker/common/util ./pkg/faker/generator/internet` を実行する。

## 1e. 画像の寸法検証

- [x] `generator/image/image_test.go` に、幅と高さそれぞれが負の場合と、表の極値を使う回帰テストを追加する。`Binary`、`Object`、`Base64` すべてから、負の寸法を示すエラーとゼロ値が返ることを確認する。
- [x] 画像生成の共通経路で、矩形を作る前に負の寸法をエラーとして返す。正の寸法は既存の上限補正を適用し、既存のエンコード経路を使う。`go test -count=1 ./pkg/faker/generator/image` で回帰テストと既存の形式・寸法テストを確認する。

## 1f. カスタム IBAN の定義サイズ

IBAN の口座番号部分（BBAN）は最大 30 文字。国コードと検査数字を含む全体は最大 34 文字。 [SWIFT IBAN Registry](https://www.swift.com/sites/default/files/files/iban-registry-v101.pdf#page=7)

- [x] `generator/payment/payment_test.go` でカスタム定義の表の再現入力に加え、各要素は上限内でも合計が 31 になる場合を検証する。不正定義では空文字と警告が返ることを確認する。有効な合計 30 のカスタム定義では、34 文字でチェックサムの合う結果を確認する。
- [x] `Payment.IBAN` の書式展開前に、各要素の文字クラス（`a`、`n`、`c`）、正の繰り返し数、合計 30 文字以内を検証する。繰り返し数を残りの許容文字数と比較してから加算する。有効な定義の生成順と、書式が未登録の場合の既定書式を維持する。
- [x] gofake で `go test -count=1 ./pkg/faker/generator/payment` と `go test -count=1 ./pkg/faker/...` を通す。

## 2. ロケール別の公開メソッド

対象は `gofake/pkg/faker/localized.go`（新規）、`generator/{person,address,company}`、`provider/locale/{ja_JP,en_US}` の合成コールバックと各パッケージのテスト。組み込みロケールが固定の呼び出しには専用型を提供し、設定やフラグで選ぶ呼び出しには共通 Faker の取得 API を使う。カスタムロケールの取得可否は提供されたデータから判定する。

実行時の取得 API は機能名を使い、個々の機能の提供条件をロケール名や対応ロケールの数から独立させる。たとえば、敬称と氏名の接尾辞は別々に取得する。新しいロケールが同じ機能に必要なデータを供給すれば、同じ型と取得 API が使える。`CreateJapanese` と `CreateUS` は組み込みプロバイダーとその専用機能を組み合わせた型付きの入口とする。

現行の 7 プロバイダーのデータと、ロケールデータを受け取る 4 カテゴリの公開文字列生成メソッド 54 個の実行結果を照合した。提供元が 1 ロケールだけのメソッドは、次の 25 個。

| 現在の提供元 | 実行時の取得 | 移動する公開メソッド | 必須フィールド |
| --- | --- | --- | --- |
| `ja_JP` | `(*person.Person).Kana() (*person.KanaPerson, bool)` | `FirstKanaNameMale`、`FirstKanaNameFemale`、`FirstKanaName`、`LastKanaName`、`MaleKanaName`、`FemaleKanaName`、`KanaName` | `FirstKanaNameMales`、`FirstKanaNameFemales`、`LastKanaNames`、`MaleNameFormats`、`FemaleNameFormats`、`CreateKanaNameMale`、`CreateKanaNameFemale` |
| `ja_JP` | `(*address.Address).Prefectures() (*address.Prefectures, bool)` | `Prefecture` | `Prefectures` |
| `ja_JP` | `(*address.Address).Wards() (*address.Wards, bool)` | `WardSuffix`、`WardName`、`Ward` | `WardNames`、`WardSuffixes`、`WardFormats`、`CreateWard` |
| `ja_JP` | `(*address.Address).Areas() (*address.Areas, bool)` | `AreaName`、`AreaNumber`、`Area` | `AreaNames`、`AreaNumbers`、`AreaFormats`、`CreateArea` |
| `ja_JP` | `(*address.Address).BuildingNames() (*address.BuildingNames, bool)` | `BuildingName` | `BuildingNames` |
| `ja_JP` | `(*address.Address).RoomNumbers() (*address.RoomNumbers, bool)` | `RoomNumber` | `RoomNumbers` |
| `ja_JP` | `(*company.Company).Prefixes() (*company.CompanyPrefixes, bool)` | `CompanyPrefix` | `CompanyPrefixes` |
| `en_US` | `(*person.Person).Titles() (*person.Titles, bool)` | `TitleMale`、`TitleFemale`、`Title` | `TitleMales`、`TitleFemales` |
| `en_US` | `(*person.Person).NameSuffixes() (*person.NameSuffixes, bool)` | `Suffix` | `Suffixes` |
| `en_US` | `(*address.Address).CityPrefixes() (*address.CityPrefixes, bool)` | `CityPrefix` | `CityPrefixes` |
| `en_US` | `(*address.Address).StreetSuffixes() (*address.StreetSuffixes, bool)` | `StreetSuffix` | `StreetSuffixes` |
| `en_US` | `(*company.Company).EINs() (*company.EINGenerator, bool)` | `EINPrefix`、`EIN` | `EINPrefixes` |

取得時は所属カテゴリが存在し、表の必須スライスがすべて非空、必須コールバックがすべて非 `nil` なら同一インスタンス内で同じ生成器のポインタと `true` を返す。条件を満たさない場合は `(nil, false)` を返す。取得はテンプレートの内容を検査せず、乱数の消費、コールバックの実行、ログや失敗通知を伴わない。カナ氏名のフォーマットには現行どおり通常名と同じフィールドを使う。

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

### 専用型の構成とプロバイダーのコールバック

- `JapaneseFaker` と `USFaker` は各 1 つの `*Faker` を埋め込む。共通型を要求する呼び出しには `f.Faker` を使う。専用の `Person()`、`Address()`、`Company()` は構築済みの同じラッパーを返す。オプション、乱数源、共通生成器、各機能の生成器を新しく作り直さずに共有する。
- 専用のカテゴリ型は共通生成器と対応機能を組み合わせる。生成メソッド `Address()` と機能アクセサ `Wards()`、`Titles()` などが埋め込みフィールド名で隠れないよう、同名の型は非公開の型エイリアスを埋め込むか、該当メソッドを明示的に委譲する。`CreateJapanese().Address().Address()` と `CreateUS().Address().Address()` をコンパイルするテストを置く。
- `provider.People`、`Addresses`、`Companies` の合成コールバックは `func(any) any` を維持する。各カテゴリはコールバック用の非公開の受け手を組み立て、共通メソッドと移動した生成メソッドを渡す。受け手は同じ生成器と乱数源へ委譲する。これにより、必要なメソッドだけを宣言するインターフェースにアサートするカスタムコールバックも引き続き書ける。具体型をアサートしている場合は、必要なメソッドを持つインターフェースに移行する。
- 公開アクセサの取得条件と、コールバック内で個々のメソッドを呼べる条件を分ける。たとえば `en_US` の通常名用データから `TitleFemales` と `Suffixes` を外しても、男性名では残っている `TitleMales` を使う。欠落した個別の候補、フォーマット、コールバックに達した生成メソッドは、乱数の消費やコールバック実行の前に利用不可を警告し、空文字を返す。呼び出せる部分は従来の順序で実行する。`ja_JP` の通常名用インターフェースの要求からカナ名のメソッドを外す。

### 実装と検証

- [x] `localized_test.go` と各生成器の Ginkgo テストで、表の 25 メソッドすべてを対応ロケールの専用型から個別に呼び出し、生成値が候補データまたは期待する書式と一致することを検証する。`reflect.Type.MethodByName` で共通型から全 25 メソッドが外れていることを確認する。
- [x] 表の 12 機能について全 7 ロケールの取得可否をテストする。専用側と共通側から同じ機能を取得してポインタの一致を確認する。`en_US`、敬称と接尾辞を持つカスタムデータ、敬称だけを持つカスタムデータで、`Titles()` は全ケース、`NameSuffixes()` は前二者で取得できることを確認する。
- [x] 必須項目を 1 つずつ欠いたデータと、カテゴリ全体が `nil` のデータで、対象の取得結果が `(nil, false)` であり、独立した機能は取得できることを検証する。片方の性別だけのカナ氏名を扱っていた既存テストは、新しい取得条件のテストに置き換える。取得だけを挟んだ乱数列を対照と比較し、警告・通知も発生しないことを確認する。新規テストの失敗を `go test ./pkg/faker/...` で確認する。
- [x] コールバックの回帰テストとして `ja_JP` の通常名・完全住所・補助住所・区・町域・会社名、`en_US` の通常名・都市・通り・完全住所を確認する。共通 API と専用型の両方から合成メソッドを呼ぶ。通常名の部分設定では `TitleFemales` と `Suffixes` を外し、男性敬称の候補を `"Dr."` のみに、男性名フォーマットを `"{{.Title}}|{{.Suffix}}"` のみにする。`MaleName()` が `"Dr.|"` を返すことを確認する。移動したメソッドと共通メソッドを併用するカスタムコールバックも検証する。
- [x] 既存のシード `42` のカナ氏名テストを新 API に移す。両ロケールで、シード `42` から `Num().IntBt(0, 1_000_000)`、`Person().Name()`、同じ数値生成、`Address().Address()`、同じ数値生成、会社の生成メソッドの順に呼ぶ。専用 Faker と共通 Faker の取得経由の両方が、下記の移行前の実測値と一致することを検証する。組み込み EIN は `^[0-9]{2}-[0-9]{7}$`、カスタムの接頭辞 `42` の EIN は `^42-[0-9]{7}$` を満たすことを確認する。
- [x] 表の生成メソッドを機能別の型に移し、`localized.go` から両ロケールの専用 Faker を組み立てる。各カテゴリの機能型・専用型の組み立て、コールバックの受け手を実装し、対象メソッドの旧呼び出しをテストと examples で更新する。全ロケールの共通人名・住所と固定シードのテストを `go test -count=1 ./pkg/faker/...` で確認する。

移行前に確認した固定シードの出力

| ロケール | 数値 1 | 氏名 | 数値 2 | 完全住所（改行は `\n`） | 数値 3 | 会社の生成メソッドと出力 |
| --- | --- | --- | --- | --- | --- | --- |
| `ja_JP` | `71504` | `廣川 幹` | `900523` | `839-7582  奈良県栗原村小松町9-697-92` | `631963` | `Name()` で `山田 有限会社` |
| `en_US` | `71504` | `Ms. Idell Price` | `590351` | `758 Becker Suite 15\nLake Croninhaven, ME 12979` | `867194` | `EIN()` で `03-7042889` |

## 3. encli のシードランナーと利用側の結合検証

対象は `encli/pkg/seeder/{seeder.go,seeder_test.go}`、`encli/internal/seed/generator/{generator.go,generator_test.go}`、テンプレートの `internal/module/{user,post,tea,order}/db/seeder/seeder.go`。公開依存と `go.sum` の更新は第 5 節で行う。

### Seeder の契約と DB 更新の中止条件

```go
type Seeder[T any] interface {
    TableName() string
    Seed(f faker.Faker) ([]T, error)
}

func RunAll(f faker.Faker, renderError func() error) ([]SeedResult, error)
```

- `f` は `--locale` で選んだ既定の Faker として使う。Seeder は必要なロケールごとに追加の Faker を作り、`WithRenderErrorHandler` で受け取った失敗を `Seed` の返却エラーに含める。Seeder 自身の生成・検証エラーも同じ返却値で伝える。Seeder は生成処理を完了してから戻る。
- ランナーは `createFaker(func(error)) faker.Faker` で既定の Faker にハンドラーを設定する。`RunAll` は各 Seeder を登録順に同期実行し、`Seed` が戻るたびに、その返却エラーと `renderError()` で取得した既定 Faker のエラーを `errors.Join` でまとめる。`renderError` に `nil` を渡した場合は `Seed` の返却エラーを判定する。失敗時はモジュール名とテーブル名を付けて原因をラップし、レコードを返さずに後続の Seeder の実行を中止する。
- ランナーは `RunAll` がエラーを返したら標準エラーに原因を出し、非ゼロ終了する。全 Seeder の成功後に DB ワーカーを起動するため、失敗した Seeder より先に生成を終えたテーブルにも `TRUNCATE`、SQLite の `DELETE`、`INSERT` は行われない。成功時は従来の生成順と投入経路を使う。

### 実装と検証

- [x] `seeder_test.go` に、成功、`Seed` の返却エラー、既定 Faker の通知、両方が発生するケースを追加する。失敗する Seeder を成功した Seeder と後続の Seeder の間に置き、返却結果が `nil`、後続が未実行、エラーがモジュール名・テーブル名と元の各原因を含むことを確認する。失敗時に Seeder 自身が返したレコードも破棄する。
- [x] `generator_test.go` で空入力と明示した `en_US` はロケールパッケージの import が 0 件、他の 6 コードは選んだプロバイダーだけを import することを確認する。全ケースで `createFaker` が Faker のコンストラクタに `WithRenderErrorHandler` を渡すことと、生成された `main` が `RunAll` の返却エラーを判定してから DB ワーカーを起動することを確認する。encli で `go test ./pkg/seeder ./internal/seed/generator` を実行して変更前の失敗を確認する。
- [x] `Seeder`、`typedSeeder`、`RunAll` と公開サンプルを更新し、生成ランナーに新しいエラー経路を接続する。テンプレートの `user`、`post`、`tea`、`OrderSeeder`、`OrderDetailSeeder` の署名を更新し、成功時は既存のレコードと `nil` を返す。変更後に encli の対象テストを再実行する。
- [x] 一時ディレクトリで `go work init <gofake> <encli> <ensoria-template>` を実行する。パスは絶対パスで指定し、`GOWORK` を実行コマンドと子プロセスに引き継ぐ。encli で `go test -count=1 ./...`、テンプレートで `go test ./internal/plamo/apidoc ./internal/module/...` を実行する。
- [x] 固有のモジュールパスを持つ一時利用プロジェクトに、`internal/module/localecheck/db/seeder` と SQLite 用の `internal/config/local.yml` を用意する。`var_locations: [dotenv]` とし、同階層の `.env` に `DB_DRIVER=sqlite`、`DB_HOST=<一時 DB の絶対パス>` と必須設定のテスト値を入れる。1 つの Seeder で既定 Faker の氏名・完全住所・郵便番号と、追加の `ja_JP` Faker の氏名・郵便番号を同じレコードに入れる。追加 Faker のレンダー失敗はハンドラーで収集して `Seed` のエラーとして返す。作業用の `go.work` には実物のテンプレートに代えて一時利用プロジェクトを含める。一時ディレクトリがシンボリックリンク配下にある場合は、ワークスペースに実パスを登録する。
- [x] encli の候補を dev タグを付けずに `go build -o <一時バイナリ>` でビルドする。一時利用プロジェクトのルートから同じ `GOWORK` で `seed --env local --module localecheck` を実行する。ロケール省略、`--locale ja_JP`、`--locale de_DE` の各実行後に 1 行であることを確認する。既定 Faker の完全住所・郵便番号は選択ロケールの形式、追加 Faker の郵便番号は `ja_JP` の形式と照合する。両方の氏名が空でないことを確認する。
- [x] 失敗ケースでは、一時利用プロジェクトの Seeder パッケージの `init` で、テスト用環境変数を指定したときだけ、男女の氏名フォーマットに使われる `ja_JP.NameFormats` を `[]string{"{{"}` に差し替える。住所だけを使う成功 Seeder を氏名を生成する Seeder より先に登録し、両テーブルに検証用の既存行を入れる。既定側の検証は `--locale ja_JP` と追加の `en_US` Faker を使い、既定 Faker の通知だけで中止することを確認する。追加側の検証は `--locale de_DE` と追加の `ja_JP` Faker を使い、追加 Faker の失敗を `Seed` が返して中止することを確認する。各ケースで標準エラーのパース失敗、非ゼロ終了、両テーブルの行数と全列の一致を確認する。成功・失敗とも利用プロジェクトに `.encli-seed-*` が残らないことを確認し、一時リソースを片付ける。

encli の全テストとテンプレートの対象テストが通過した。テンプレートの WebSocket テストはサンドボックス内でループバックへの bind が拒否されたため、該当パッケージをサンドボックス外で再実行して通過を確認した。SQLite では成功 3 ケースと生成失敗 2 ケースを確認した。

## 4. examples と公開文書

- [x] `gofake/examples/main.go` では、第 2 節の表の 25 メソッドすべてに 1 つずつ実行できる呼び出し例を用意する。既存の呼び出し例を `ja_JP` の `CreateJapanese()` と `en_US` の `CreateUS()` を使う新 API に移し、ロケール別にまとめる。実行時に `Kana()` の `bool` を確認する例と `WithLogger` の例も示す。`go run ./examples` で動作を確認する。
- [x] `gofake/README.md` と `README.ja.md` の `Locale` 配下に、それぞれ `Locale-specific methods` と `ロケール固有メソッド` の節を追加する。第 2 節の表の 25 メソッドを、組み込みの `ja_JP` または `en_US` のどちらで使えるか分かる一覧にし、対応する取得 API も示す。ロケールを固定して `CreateJapanese()` または `CreateUS()` を使う Go コード例と、実行時に取得 API の `bool` を確認する Go コード例を載せる。組み込みロケールでの対応範囲を示し、必要なデータを持つカスタムプロバイダーでも取得できることを説明する。
- [x] `gofake/README.md` と `README.ja.md` のロケール、ロギング、該当生成器の記述を更新する。既定と個別のロガーの優先順位、テンプレート失敗時の空文字と通知の契約を記載する。`README.md` の追加・改訂文は英語で書き、作業前からある README の差分を保ちながら該当箇所を更新する。
- [x] `gofake/docs/migration/v0.0.9-to-v0.0.10.md` と `v0.0.9-to-v0.0.10.ja.md` を作る。表の旧メソッドを専用型・取得 API に対応付ける。部分的なカナ氏名や住所データで必要になる追加項目、コールバックを具体型からインターフェースへ移す例、`SetLogger` の適用時点、シードランナーの扱いを含める。コンストラクタを旧シグネチャの関数値として代入している場合は、クロージャで呼び出す例を示す。
- [x] `gofake/CHANGELOG.md` に v0.0.10 を追加し、移動したメソッドを破壊的変更として記載する。ロガーとレンダーエラー通知の追加、および `LocalIPv4` のカスタム範囲を含む第 1a〜1f 節の境界値修正を記録し、日英の移行ガイドにリンクする。該当する Go API コメントと日英の README で、範囲の端点、生成サイズの制約、負の画像寸法や不正な IBAN 定義を渡したときの結果を説明する。
- [x] `encli/README.md` の seed 節に、CLI バイナリと利用プロジェクトの encli・gofake 依存の更新手順を英語で記載する。利用プロジェクトは新しい Seeder 契約を含む encli と gofake v0.0.10 を使い、既存の `Seed` を `([]T, error)` の戻り値に移行することを示す。
- [x] `ensoria-template/README.md` に、`--locale` が `Seed` に渡す既定の Faker `f` のロケールを選ぶことを英語で記載する。複数のロケールを併用する場合や、Seeder 内の途中から別のロケールが必要になった場合は、`f` を既定の Faker として維持し、`faker.CreateWithLocale` で目的のロケールの Faker を追加する。短い例で既定の `f` と追加の Faker を併用し、追加の Faker に `WithRenderErrorHandler` を設定して、受け取った失敗を `Seed` の `error` として返す手順を示す。
- [x] 3 モジュールのソース・コメント・公開文書を検索し、共通型を通した旧呼び出しと開発用計画書への参照が残っていないこと、日英の移行ガイドへのリンクが解決することを確認する。専用型の現行コード、移行ガイドの移行前コード、過去の変更履歴にあるメソッド名は有効な記載として扱う。

gofake の全テストと examples の実行が通過した。25 メソッドの一覧と呼び出し例を突き合わせ、新しい日英のコード例と移行ガイドへのリンクを確認した。ensoria-template の Seeder は公開 encli v0.0.13 でコンパイルした。README の複数ロケールの Seeder 例も、同版の encli とローカルの gofake 候補を使って SQLite に投入できた。

## 5. 完了条件と公開順序

encli v0.0.13 に新しい Seeder 契約が含まれ、ensoria-template は同版へ更新済み。両モジュールの gofake 依存は v0.0.9 のため、生成ランナーは `WithRenderErrorHandler` が未定義でコンパイルに失敗する。gofake v0.0.10 の公開後に下記の手順で依存を更新し、encli が必要な gofake バージョンを宣言した状態で公開依存の動作を確認する。

### 公開前

- [x] gofake で `GOWORK=off go build ./...`、`GOWORK=off go test -count=1 ./...`、`GOWORK=off go test -race ./pkg/faker/...`、`GOWORK=off go run ./examples` を通す。
- [x] 第 3 節の作業用ワークスペースで encli・ensoria-template の対象テストと、SQLite の成功・失敗ケースを通す。公開タグ待ちの依存更新を記録する。一時の `go.work` やローカル `replace` は成果物に含めない。

2026-12-15 に gofake 候補 `c45561f` で公開前の確認を完了した。encli の全テストと ensoria-template の対象テストが通過した。SQLite ではロケール省略、`ja_JP`、`de_DE` で投入でき、既定 Faker と追加 Faker の個別の生成失敗では、いずれも非ゼロ終了して両テーブルの既存行が全列一致した。5 回すべてで一時ランナーの削除を確認した。

### 公開依存での最終確認

Go のモジュールプロキシは `v0.0.10` に対して `unknown revision` を返した。encli と ensoria-template の依存更新は gofake の公開待ち。

1. 公開前の確認が済んだら、ユーザーに gofake `v0.0.10` の公開を依頼する。利用可能になった公開版を一時モジュールから `GOWORK=off go mod download -json github.com/ensoria/gofake@v0.0.10` で取得する。
2. encli の `go.mod` と `go.sum` を公開 gofake `v0.0.10` に更新し、`GOWORK=off go list -m github.com/ensoria/gofake` と `GOWORK=off go test -count=1 ./...` で確認する。確認後、ユーザーにこの依存更新を含む encli の公開を依頼する。
3. gofake 依存を更新した encli の公開版が利用可能になったら、ensoria-template の `go.mod` と `go.sum` をその encli と gofake `v0.0.10` に更新する。テンプレートのルートで `GOWORK=off go list -m github.com/ensoria/gofake github.com/ensoria/encli` と第 3 節の対象テストを実行する。一時利用プロジェクトから、公開版の encli と依存を使って SQLite の成功・失敗ケースを再実行する。

公開版の番号は各リポジトリの公開状況に従う。タグ公開はユーザー側で行い、公開待ちの項目はローカルで確認済みの項目と区別して記録する。
