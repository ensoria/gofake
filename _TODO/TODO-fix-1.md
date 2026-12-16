# gofake v0.0.11 修正候補

## LocalIPv4 のカスタム範囲に IPv6 を指定するとパニックする

- [ ] `LocalIPBlocks` に `[][]string{{"::1", "127.0.0.1"}}` を設定して `LocalIPv4()` を呼ぶと、`index out of range [3] with length 0` でパニックする。下限の `::1` は `net.ParseIP` を通るが、`ipToUint32` が `To4()` の `nil` を `binary.BigEndian.Uint32` に渡している。
- [ ] IPv4 に変換できない端点を検出し、`LocalIPv4` で変換エラーを処理する。IPv6 を下限と上限に指定した場合の Ginkgo 回帰テストを追加する。

## Slug と ConvertToAnySlice がランタイムの割り当て上限でパニックする

- [ ] `Slug(math.MaxInt/32, false)` と `ConvertToAnySlice(make([]struct{}, math.MaxInt/32))` は、Go 1.26.4 の darwin/arm64 で `makeslice: len out of range` を起こす。出力に必要なバイト数は `int` に収まるため、v0.0.10 の算術オーバーフロー検査を通過する。
- [ ] Go ランタイムが割り当てを拒否するサイズの扱いを決め、両 API に回帰テストを追加する。変換元の `[]struct{}` はゼロサイズの要素で、再現時に大量のメモリを確保せずに済む。

## ゼロ寸法の画像を生成したときの結果が形式で異なる

- [ ] `Binary(0, 1, format)` と `Object(0, 1, format)` で、JPEG と GIF は成功し、PNG は `invalid image size: 0x1` を返すことを確認した。現在はゼロ寸法を各形式のエンコーダーまで渡している。
- [ ] ゼロ寸法を受理するかを決め、`Binary`、`Object`、`Base64` の共通経路に反映する。幅と高さがそれぞれ 0 の場合を各形式の Ginkgo テストで確認する。

## IBAN の接頭辞が書式より長いとパニックする

- [ ] `IBAN("DE", strings.Repeat("0", 19))` を呼ぶと `slice bounds out of range [19:18]` でパニックする。ドイツの BBAN 書式は 18 文字だが、`IBAN` が接頭辞の長さを検証する前に展開済み書式のスライス位置として使っている。
- [ ] 接頭辞が展開済み書式より長い場合の戻り値と警告を定め、長さが上限を超える場合とちょうど一致する場合の Ginkgo 回帰テストを追加する。

## カスタムロケールに電話番号データがないとパニックする

- [ ] `faker.CreateWithLocaleAndSeed(&provider.Localized{}, 42).PhoneNumber().PhoneNumber()` は nil 参照でパニックする。ロケールに `PhoneNumbers` がない場合、`phonenumber.New` が `localData` に nil を保持し、国内電話番号の生成時に `localData.Formats` を参照している。
- [ ] 国内電話番号データが欠落した場合の戻り値と警告を定め、`PhoneNumbers` が nil のカスタムロケールで Ginkgo 回帰テストを追加する。グローバルデータを使う `E164PhoneNumber()` と `IMEI()` も同じ構成で確認する。

## encli seed の書き込み失敗で既存行が失われる

- [ ] 生成が成功した後、SQLite の `INSERT` をトリガーで拒否すると、コマンドは非ゼロ終了するが、対象テーブルにあった既存 2 行は削除されたままになる。生成ランナーがテーブルの `DELETE` と後続の `INSERT` を個別に実行している。
- [ ] DB ドライバーごとに、投入に失敗したときのロールバックの単位と対応方法を決める。SQLite では、既存行があるテーブルに対して `INSERT` が失敗した場合の回帰テストを追加する。

## DurationTo に負の上限を渡すとパニックする

- [ ] `DurationTo(-time.Nanosecond)` は `to + 1` が 0 になり、`Int63n` が `invalid argument to Int63n` でパニックする。
- [ ] 負の上限を拒否したときの戻り値と警告を決め、負の入力と有効な上限 0 を確認する回帰テストを追加する。

## TimeRange で time.Duration の最大幅を超える範囲の一部が選ばれない

- [ ] 開始を 2000 年、終了を 2600 年にすると、`to.Sub(from)` は `time.Duration(math.MaxInt64)` に丸められ、最大のオフセットを返す乱数源でも生成結果は 2292 年にとどまる。
- [ ] `time.Duration` で差を表現できない時刻範囲の扱いを決め、最大幅の前後で結果を確認する回帰テストを追加する。
