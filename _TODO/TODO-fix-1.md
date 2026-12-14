# gofake v0.0.11 修正候補

## LocalIPv4 のカスタム範囲に IPv6 を指定するとパニックする

- [ ] `LocalIPBlocks` に `[][]string{{"::1", "127.0.0.1"}}` を設定して `LocalIPv4()` を呼ぶと、`index out of range [3] with length 0` でパニックする。下限の `::1` は `net.ParseIP` を通るが、`ipToUint32` が `To4()` の `nil` を `binary.BigEndian.Uint32` に渡している。
- [ ] IPv4 に変換できない端点を検出し、`LocalIPv4` で変換エラーを処理する。IPv6 を下限と上限に指定した場合の Ginkgo 回帰テストを追加する。
