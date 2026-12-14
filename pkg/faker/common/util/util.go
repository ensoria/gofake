package util

import (
	"bytes"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"text/template"
	"time"
	"unsafe"

	"github.com/ensoria/gofake/pkg/faker/common/log"
)

// ConvertToAnySlice converts a typed slice (e.g. []string, []int) to []any.
// It returns nil if the converted slice's size in bytes cannot fit in an int.
// Note: This is convenient but has a performance cost, so use it judiciously.
//
// 型付きスライス（例: []string, []int）を[]anyに変換する。
// 注: 便利だが、パフォーマンスコストがかかるので、使いどころに注意。
func ConvertToAnySlice[S ~[]E, E any](s S) []any {
	const maxAnySliceLength = math.MaxInt / int(unsafe.Sizeof(any(nil)))
	if len(s) > maxAnySliceLength {
		return nil
	}

	r := make([]any, len(s))
	for i, e := range s {
		r[i] = e
	}
	return r
}

// RenderTemplate renders a Go template and reports failures to the current default logger.
func RenderTemplate(format string, data any) string {
	return renderTemplate(format, data, log.NewReporter(log.DefaultLogger(), nil))
}

// RenderTemplateWithReporter renders a Go template. On failure it reports the
// cause through reporter and returns an empty string.
func RenderTemplateWithReporter(format string, data any, reporter *log.Reporter) string {
	return renderTemplate(format, data, reporter)
}

func renderTemplate(format string, data any, reporter *log.Reporter) string {
	// Attribute errors to the caller of the public rendering function.
	const callerSkip = 3
	tmpl, err := template.New(format).Parse(format)
	if err != nil {
		reporter.RenderError(fmt.Errorf("failed to parse template: %w", err), callerSkip)
		return ""
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		reporter.RenderError(fmt.Errorf("failed to execute template: %w", err), callerSkip)
		return ""
	}

	return buf.String()
}

// RandSeed creates a new rand.Rand instance seeded with the current time.
//
// 現在時刻をシードとして新しいrand.Randインスタンスを作成する。
func RandSeed() *rand.Rand {
	return rand.New(rand.NewSource(time.Now().UnixNano()))
}

// SeededRand creates a new rand.Rand instance with a fixed seed, for
// deterministic output (useful for tests and golden files).
//
// 固定シードで新しいrand.Randインスタンスを作成する（決定的な出力が必要な
// テストやゴールデンファイル向け）。
func SeededRand(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}

// TruncateToPrecision truncates a float64 value to the specified number of decimal places.
//
// float64の値を指定された小数桁数で切り捨てる。
func TruncateToPrecision(val float64, precision int) float64 {
	multiplier := math.Pow(10, float64(precision))
	return math.Trunc(val*multiplier) / multiplier
}

// CapFirstLetter capitalizes the first letter of the given string.
//
// 指定された文字列の最初の文字を大文字にする。
func CapFirstLetter(s string) string {
	if len(s) == 0 {
		return ""
	}
	return strings.ToUpper(string(s[0])) + s[1:]
}
