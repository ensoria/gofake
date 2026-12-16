package util_test

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"math"
	"text/template"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

var _ = Describe("ConvertToAnySlice", func() {
	It("returns nil when the output size overflows", func() {
		items := make([]struct{}, math.MaxInt)
		Expect(util.ConvertToAnySlice(items)).To(BeNil())
	})

	It("preserves the input order and values", func() {
		type labels []string
		Expect(util.ConvertToAnySlice(labels{"second", "first"})).To(Equal([]any{"second", "first"}))
	})

	It("returns a non-nil empty slice for empty input", func() {
		Expect(util.ConvertToAnySlice([]int(nil))).To(Equal([]any{}))
		Expect(util.ConvertToAnySlice([]int{})).To(Equal([]any{}))
	})
})

var _ = Describe("RenderTemplate", func() {
	data := &struct{ Name string }{Name: "Taylor"}

	DescribeTable("returns successful output without notifying",
		func(format, expected string) {
			var output bytes.Buffer
			var notified []error
			reporter := fakerlog.NewReporter(log.New(&output, "", 0),
				func(err error) { notified = append(notified, err) })

			Expect(util.RenderTemplateWithReporter(format, data, reporter)).To(Equal(expected))
			Expect(notified).To(BeEmpty())
			Expect(output.String()).To(BeEmpty())
		},
		Entry("named field", "{{.Name}}", "Taylor"),
		Entry("empty template", "", ""),
	)

	DescribeTable("returns no partial output and wraps the render failure",
		func(format, stage string, cause func() error) {
			var output bytes.Buffer
			var notified []error
			reporter := fakerlog.NewReporter(log.New(&output, "", 0),
				func(err error) { notified = append(notified, err) })

			Expect(util.RenderTemplateWithReporter(format, data, reporter)).To(BeEmpty())
			Expect(notified).To(HaveLen(1))
			Expect(notified[0].Error()).To(ContainSubstring(stage))
			Expect(errors.Unwrap(notified[0])).To(MatchError(cause().Error()))
			Expect(output.String()).To(ContainSubstring(notified[0].Error()))
			Expect(bytes.Count(output.Bytes(), []byte(stage))).To(Equal(1))
		},
		Entry("parse failure", "{{", "parse", func() error {
			_, err := template.New("{{").Parse("{{")
			return err
		}),
		Entry("execution failure", "prefix {{.Missing}}", "execute", func() error {
			const format = "prefix {{.Missing}}"
			return template.Must(template.New(format).Parse(format)).Execute(new(bytes.Buffer), data)
		}),
	)

	It("uses the current default logger for standalone calls", func() {
		DeferCleanup(fakerlog.SetLogger, fakerlog.DefaultLogger())
		var first, second bytes.Buffer
		fakerlog.SetLogger(log.New(&first, "", 0))
		Expect(util.RenderTemplate("{{", data)).To(BeEmpty())
		fakerlog.SetLogger(log.New(&second, "", 0))
		Expect(util.RenderTemplate("prefix {{.Missing}}", data)).To(BeEmpty())
		Expect(first.String()).To(ContainSubstring("parse"))
		Expect(first.String()).NotTo(ContainSubstring("execute"))
		Expect(second.String()).To(ContainSubstring("execute"))
		Expect(second.String()).NotTo(ContainSubstring("parse"))
	})
})

var _ = Describe("TruncateToPrecision", func() {
	rand := util.RandSeed()
	It("should truncate to precision", func() {
		precision := rand.Intn(8)
		r := util.TruncateToPrecision(1.23456789123456, precision)
		fmt.Println(r)
		decimalLength := testutil.VisibleDecimalPlaces(r)
		fmt.Println(decimalLength)

		Expect(decimalLength).To(Equal(precision))
	})
})

var _ = Describe("CapFirstLetter", func() {
	It("should capitalize the first letter", func() {
		r := util.CapFirstLetter("hello")
		Expect(r).To(Equal("Hello"))

		r2 := util.CapFirstLetter("world")
		Expect(r2).To(Equal("World"))
	})
})
