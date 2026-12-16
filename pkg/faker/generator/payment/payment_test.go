package payment_test

import (
	"bytes"
	"log"
	"math"
	"regexp"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/generator/payment"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/global"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

var _ = Describe("Payment", func() {
	coreRand := core.NewRand(util.RandSeed())
	g := &provider.Global{
		Payments: global.CreatePayments(),
	}
	p := payment.New(coreRand, g)

	Describe("CreditCardType", func() {
		It("should return a valid card vendor", func() {
			r := p.CreditCardType()
			Expect(r).To(BeElementOf(g.Payments.CardVendors))
			testutil.Output("Payment.CreditCardType", r)
		})
	})

	Describe("CreditCardNumber", func() {
		It("should return a Luhn-valid number when type is not specified", func() {
			r := p.CreditCardNumber("")
			Expect(r).To(MatchRegexp(`^\d+$`))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			testutil.Output("Payment.CreditCardNumber (random)", r)
		})

		It("should return a valid Visa number", func() {
			r := p.CreditCardNumber("Visa")
			Expect(r).To(HavePrefix("4"))
			Expect(r).To(HaveLen(16))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			testutil.Output("Payment.CreditCardNumber (Visa)", r)
		})

		It("should return a valid Visa Retired number", func() {
			r := p.CreditCardNumber("Visa Retired")
			Expect(r).To(HavePrefix("4"))
			Expect(r).To(HaveLen(13))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			testutil.Output("Payment.CreditCardNumber (Visa Retired)", r)
		})

		It("should return a valid MasterCard number", func() {
			r := p.CreditCardNumber("MasterCard")
			Expect(r).To(HaveLen(16))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			// MasterCard starts with 2221-2720 or 51-55
			first2 := r[:2]
			validStart := (first2 >= "22" && first2 <= "27") || (first2 >= "51" && first2 <= "55")
			Expect(validStart).To(BeTrue())
			testutil.Output("Payment.CreditCardNumber (MasterCard)", r)
		})

		It("should return a valid American Express number", func() {
			r := p.CreditCardNumber("American Express")
			Expect(r).To(HaveLen(15))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			Expect(r[:2]).To(SatisfyAny(Equal("34"), Equal("37")))
			testutil.Output("Payment.CreditCardNumber (Amex)", r)
		})

		It("should return a valid JCB number", func() {
			r := p.CreditCardNumber("JCB")
			Expect(r).To(HaveLen(16))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			Expect(r[:4]).To(SatisfyAny(Equal("3528"), Equal("3589")))
			testutil.Output("Payment.CreditCardNumber (JCB)", r)
		})

		It("should return a valid Discover Card number", func() {
			r := p.CreditCardNumber("Discover Card")
			Expect(r).To(HaveLen(16))
			Expect(payment.IsLuhnValid(r)).To(BeTrue())
			Expect(r[:4]).To(Equal("6011"))
			testutil.Output("Payment.CreditCardNumber (Discover)", r)
		})

		It("should return empty string for unknown type", func() {
			r := p.CreditCardNumber("Unknown")
			Expect(r).To(BeEmpty())
		})
	})

	Describe("CreditCardNumberFormatted", func() {
		It("should return a formatted card number with default separator", func() {
			r := p.CreditCardNumberFormatted("Visa", "")
			Expect(r).To(MatchRegexp(`^\d{4}-\d{4}-\d{4}-\d{4}$`))
			// Verify Luhn validity of the underlying number
			number := strings.ReplaceAll(r, "-", "")
			Expect(payment.IsLuhnValid(number)).To(BeTrue())
			testutil.Output("Payment.CreditCardNumberFormatted", r)
		})

		It("should return a formatted card number with custom separator", func() {
			r := p.CreditCardNumberFormatted("Visa", " ")
			Expect(r).To(MatchRegexp(`^\d{4} \d{4} \d{4} \d{4}$`))
			testutil.Output("Payment.CreditCardNumberFormatted (space)", r)
		})
	})

	Describe("CreditCardExpirationDate", func() {
		It("should return a future date when valid is true", func() {
			r := p.CreditCardExpirationDate(true)
			Expect(r).To(BeTemporally(">=", time.Now().Add(-1*time.Second)))
			Expect(r).To(BeTemporally("<=", time.Now().AddDate(0, 36, 0).Add(1*time.Second)))
		})

		It("should return a date within range when valid is false", func() {
			r := p.CreditCardExpirationDate(false)
			Expect(r).To(BeTemporally(">=", time.Now().AddDate(0, -36, 0).Add(-1*time.Second)))
			Expect(r).To(BeTemporally("<=", time.Now().AddDate(0, 36, 0).Add(1*time.Second)))
		})
	})

	Describe("CreditCardExpirationDateString", func() {
		It("should return date in default format (MM/YY)", func() {
			r := p.CreditCardExpirationDateString(true, "")
			Expect(r).To(MatchRegexp(`^\d{2}/\d{2}$`))
			testutil.Output("Payment.CreditCardExpirationDateString", r)
		})

		It("should return date in custom format", func() {
			r := p.CreditCardExpirationDateString(true, "2006-01")
			Expect(r).To(MatchRegexp(`^\d{4}-\d{2}$`))
			testutil.Output("Payment.CreditCardExpirationDateString (custom)", r)
		})
	})

	Describe("CreditCardDetailsResult", func() {
		It("should return complete credit card details", func() {
			r := p.CreditCardDetailsResult(true, "John Doe")
			Expect(r.Type).To(BeElementOf(g.Payments.CardVendors))
			Expect(r.Number).NotTo(BeEmpty())
			Expect(payment.IsLuhnValid(r.Number)).To(BeTrue())
			Expect(r.Name).To(Equal("John Doe"))
			Expect(r.ExpirationDate).To(MatchRegexp(`^\d{2}/\d{2}$`))
			testutil.Output("Payment.CreditCardDetailsResult", r)
		})
	})

	Describe("IBAN", func() {
		DescribeTable("rejects an invalid custom definition",
			func(format [][2]any) {
				const (
					seed    = 42
					country = "ZZ"
				)
				var output bytes.Buffer
				source := util.SeededRand(seed)
				reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
				data := global.New()
				data.Payments.IBANFormats = map[string][][2]any{country: format}
				generator := payment.New(core.NewRandWithReporter(source, reporter), data)

				Expect(generator.IBAN(country, "")).To(BeEmpty())
				Expect(output.String()).To(ContainSubstring("Invalid IBAN format"))
				Expect(source.Int63()).To(Equal(util.SeededRand(seed).Int63()))
			},
			Entry("multi-character class and largest repeat count", [][2]any{{"nn", math.MaxInt}}),
			Entry("largest repeat count", [][2]any{{"n", math.MaxInt}}),
			Entry("sum of repeat counts overflows int", [][2]any{{"n", 1}, {"n", math.MaxInt}}),
			Entry("31 total account characters", [][2]any{{"a", 15}, {"n", 16}}),
			Entry("unsupported class", [][2]any{{"x", 1}}),
			Entry("non-string class", [][2]any{{42, 1}}),
			Entry("zero repeat count", [][2]any{{"n", 0}}),
			Entry("negative repeat count", [][2]any{{"n", -1}}),
			Entry("non-integer repeat count", [][2]any{{"n", "1"}}),
			Entry("missing parts", [][2]any(nil)),
		)

		It("accepts a custom definition of 30 account characters", func() {
			const seed = 42
			data := global.New()
			data.Payments.IBANFormats = map[string][][2]any{"ZZ": {{"a", 3}, {"n", 12}, {"c", 15}}}
			generator := payment.New(core.NewRand(util.SeededRand(seed)), data)

			result := generator.IBAN("ZZ", "")
			Expect(result).To(HaveLen(34))
			Expect(result).To(MatchRegexp(`^ZZ[0-9]{2}[A-Z]{3}[0-9]{12}[A-Z0-9]{15}$`))
			Expect(payment.IsIBANValid(result)).To(BeTrue())
		})

		DescribeTable("preserves seeded output and subsequent draws",
			func(country, prefix, expected string, next int64) {
				const seed = 42
				source := util.SeededRand(seed)
				generator := payment.New(core.NewRand(source), global.New())

				Expect(generator.IBAN(country, prefix)).To(Equal(expected))
				Expect(source.Int63()).To(Equal(next))
			},
			Entry("registered country with an account prefix", "DE", "3704", "DE02370457803576839758", int64(6124420007038740542)),
			Entry("unregistered country uses the default definition", "ZZ", "", "ZZ04578035768397582321542445", int64(6018823476402388478)),
		)

		It("should generate a valid IBAN with random country code", func() {
			r := p.IBAN("", "")
			Expect(len(r)).To(BeNumerically(">=", 4))
			// First two chars should be uppercase letters (country code)
			Expect(r[:2]).To(MatchRegexp(`^[A-Z]{2}$`))
			// Next two chars should be digits (check digits)
			Expect(r[2:4]).To(MatchRegexp(`^\d{2}$`))
			Expect(payment.IsIBANValid(r)).To(BeTrue())
			testutil.Output("Payment.IBAN (random)", r)
		})

		It("should generate a valid German IBAN", func() {
			r := p.IBAN("DE", "")
			Expect(r).To(HavePrefix("DE"))
			// DE IBAN: DE + 2 check digits + 18 digits = 22 chars
			Expect(r).To(HaveLen(22))
			Expect(payment.IsIBANValid(r)).To(BeTrue())
			testutil.Output("Payment.IBAN (DE)", r)
		})

		It("should generate a valid British IBAN", func() {
			r := p.IBAN("GB", "")
			Expect(r).To(HavePrefix("GB"))
			// GB IBAN: GB + 2 check digits + 4 letters + 14 digits = 22 chars
			Expect(r).To(HaveLen(22))
			Expect(payment.IsIBANValid(r)).To(BeTrue())
			testutil.Output("Payment.IBAN (GB)", r)
		})

		It("should generate a valid IBAN with a prefix", func() {
			r := p.IBAN("DE", "3704")
			Expect(r).To(HavePrefix("DE"))
			// The BBAN should start with the prefix
			Expect(r[4:8]).To(Equal("3704"))
			Expect(payment.IsIBANValid(r)).To(BeTrue())
			testutil.Output("Payment.IBAN (DE, prefix)", r)
		})

		It("should handle lowercase country code", func() {
			r := p.IBAN("de", "")
			Expect(r).To(HavePrefix("DE"))
			Expect(payment.IsIBANValid(r)).To(BeTrue())
		})
	})

	Describe("SWIFTBICNumber", func() {
		It("should return a valid SWIFT/BIC number", func() {
			r := p.SWIFTBICNumber()
			// SWIFT format: 4 letters + 2 letters + 2 alphanumeric + optional 3 alphanumeric
			// Total: 8 or 11 characters
			validPattern := regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[0-9A-Z]{2}([0-9A-Z]{3})?$`)
			Expect(validPattern.MatchString(r)).To(BeTrue())
			Expect(len(r)).To(SatisfyAny(Equal(8), Equal(11)))
			testutil.Output("Payment.SWIFTBICNumber", r)
		})
	})
})
