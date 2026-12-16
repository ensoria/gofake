package core_test

import (
	"bytes"
	"log"
	"math"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/testutil"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Tests for random string functions", func() {
	randStr := core.NewRandStr(util.RandSeed())

	Describe("Char", func() {
		It("should return a single char includes alpha, num, special", func() {
			r := randStr.Char()

			Expect(r).ToNot(BeEmpty())
			Expect(len(r)).To(Equal(1))

			// check output
			testutil.Output("RandStr.Char", r)
		})
	})

	Describe("Letter", func() {
		It("should return a single letter", func() {
			r := randStr.Letter()

			Expect(r).ToNot(BeEmpty())
			Expect(len(r)).To(Equal(1))

			// check output
			testutil.Output("RandStr.Letter", r)
		})
	})

	Describe("Digit", func() {
		It("should return a single digit", func() {
			r := randStr.Digit()

			Expect(r).ToNot(BeEmpty())
			Expect(len(r)).To(Equal(1))

			// check output
			testutil.Output("RandStr.Digit", r)
		})
	})

	Describe("NonZeroDigit", func() {
		It("should return a single non-zero digit", func() {
			r := randStr.NonZeroDigit()

			Expect(r).ToNot(BeEmpty())
			Expect(len(r)).To(Equal(1))
			Expect(r).To(MatchRegexp(`^[1-9]$`))

			testutil.Output("RandStr.NonZeroDigit", r)
		})

		It("should never return 0", func() {
			for i := 0; i < 100; i++ {
				r := randStr.NonZeroDigit()
				Expect(r).NotTo(Equal("0"))
			}
		})
	})

	Describe("SpecialChar", func() {
		It("should return a single special character", func() {
			r := randStr.SpecialChar()

			Expect(r).ToNot(BeEmpty())
			Expect(len(r)).To(Equal(1))
			Expect(r).To(MatchRegexp(`[^a-zA-Z0-9]`))

			testutil.Output("RandStr.SpecialChar", r)
		})

		It("should only return special characters", func() {
			for i := 0; i < 100; i++ {
				r := randStr.SpecialChar()
				Expect(r).To(MatchRegexp(`[^a-zA-Z0-9]`))
			}
		})
	})

	Describe("RandomASCII", func() {
		It("should return a string of the specified length", func() {
			r := randStr.RandomASCII(10)
			Expect(len(r)).To(Equal(10))

			testutil.Output("RandStr.RandomASCII", r)
		})

		It("should return an empty string for length 0", func() {
			r := randStr.RandomASCII(0)
			Expect(r).To(BeEmpty())
		})

		It("should contain mixed character types across multiple runs", func() {
			hasLetter := false
			hasDigit := false
			hasSpecial := false
			for i := 0; i < 50; i++ {
				r := randStr.RandomASCII(20)
				for _, ch := range r {
					switch {
					case (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z'):
						hasLetter = true
					case ch >= '0' && ch <= '9':
						hasDigit = true
					default:
						hasSpecial = true
					}
				}
			}
			Expect(hasLetter).To(BeTrue())
			Expect(hasDigit).To(BeTrue())
			Expect(hasSpecial).To(BeTrue())
		})
	})

	Describe("AlphaRange", func() {
		It("should return a string with random length", func() {
			r := randStr.AlphaRange(1, 5)
			length := len(r)

			Expect(length).To(BeNumerically(">", 0))
			Expect(length).To(BeNumerically("<=", 5))

			// check output
			testutil.Output("RandStr.AlphaRange", r)
		})

		It("warns and returns an empty string when the inclusive range size overflows", func() {
			const seed = 42
			var output bytes.Buffer
			reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
			source := util.SeededRand(seed)
			generator := core.NewRandWithReporter(source, reporter).Str

			Expect(generator.AlphaRange(0, math.MaxInt)).To(BeEmpty())
			Expect(output.String()).To(ContainSubstring("Invalid range"))
			Expect(source.Int63()).To(Equal(util.SeededRand(seed).Int63()))
		})

		It("preserves the draw sequence for an ordinary range", func() {
			const (
				seed = 42
				min  = 2
				max  = 10
			)
			source := util.SeededRand(seed)
			control := util.SeededRand(seed)
			generator := core.NewRandStr(source)
			length := min + control.Intn(max-min+1)

			Expect(generator.AlphaRange(min, max)).To(Equal(core.NewRandStr(control).AlphaFixedLength(length)))
			Expect(source.Int63()).To(Equal(control.Int63()))
		})
	})

	Describe("AlphaFixedLength", func() {
		It("should return a string with fixed length", func() {
			r := randStr.AlphaFixedLength(5)
			length := len(r)

			Expect(length).To(Equal(5))

			// check output
			testutil.Output("RandStr.AlphaFixedLength", r)
		})
	})
	Describe("AlphaDigitsLike", func() {
		When("like is 'abc-###-???'", func() {
			It("should return a string with specified alpha and digits", func() {
				r := randStr.AlphaDigitsLike("abc-###-???")
				Expect(r).To(MatchRegexp("abc-[0-9]{3}-[a-zA-Z]{3}"))
			})
		})
		When("like is '***'", func() {
			It("should return a string with specified alpha and digits", func() {
				r := randStr.AlphaDigitsLike("***")
				Expect(r).To(MatchRegexp(`[\d\w]{3}`))

				testutil.Output("RandStr.AlphaDigitsLike", r)
			})
		})
		When("like contains '%' for non-zero digits", func() {
			It("should return non-zero digits for '%' positions", func() {
				for i := 0; i < 100; i++ {
					r := randStr.AlphaDigitsLike("%%%")
					Expect(r).To(MatchRegexp(`^[1-9]{3}$`))
				}
			})
		})
		When("like contains '!' for special characters", func() {
			It("should return special characters for '!' positions", func() {
				for i := 0; i < 100; i++ {
					r := randStr.AlphaDigitsLike("!!!")
					Expect(len(r)).To(Equal(3))
					for _, ch := range r {
						Expect(string(ch)).To(MatchRegexp(`[^a-zA-Z0-9]`))
					}
				}
			})
		})

	})
})
