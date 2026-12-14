# gofake v0.0.11 修正候補

## LocalIPv4 のカスタム範囲に IPv6 を指定するとパニックする

- [ ] `LocalIPBlocks` に `[][]string{{"::1", "127.0.0.1"}}` を設定して `LocalIPv4()` を呼ぶと、`index out of range [3] with length 0` でパニックする。下限の `::1` は `net.ParseIP` を通るが、`ipToUint32` が `To4()` の `nil` を `binary.BigEndian.Uint32` に渡している。
- [ ] IPv4 に変換できない端点を検出し、`LocalIPv4` で変換エラーを処理する。IPv6 を下限と上限に指定した場合の Ginkgo 回帰テストを追加する。

## Slug と ConvertToAnySlice がランタイムの割り当て上限でパニックする

- [ ] `Slug(math.MaxInt/32, false)` と `ConvertToAnySlice(make([]struct{}, math.MaxInt/32))` は、Go 1.26.4 の darwin/arm64 で `makeslice: len out of range` を起こす。出力に必要なバイト数は `int` に収まるため、v0.0.10 の算術オーバーフロー検査を通過する。
- [ ] Go ランタイムが割り当てを拒否するサイズの扱いを決め、両 API に回帰テストを追加する。変換元の `[]struct{}` はゼロサイズの要素で、再現時に大量のメモリを確保せずに済む。
