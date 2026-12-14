package person_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/generator/person"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_US"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

const kanaTestSeed = 42

var _ = Describe("Person", func() {
	localized := en_US.New()
	coreRand := core.NewRand(util.RandSeed())
	p := person.New(coreRand, localized)

	usPerson := person.NewUS(p)

	It("preserves the seeded ja_JP kana sequence", func() {
		names, ok := person.New(core.NewRand(util.SeededRand(kanaTestSeed)), ja_JP.New()).Kana()
		Expect(ok).To(BeTrue())
		Expect(names.MaleKanaName()).To(Equal("サカモト ヒデキ"))
		Expect(names.FemaleKanaName()).To(Equal("ヤマモト ヨウコ"))
		Expect(names.KanaName()).To(Equal("ヤマグチ ハルカ"))
	})

	DescribeTable("exposes titles independently of name suffixes",
		func(locale *provider.Localized, hasSuffixes bool) {
			person := person.New(coreRand, locale)
			titles, ok := person.Titles()
			Expect(ok).To(BeTrue())
			Expect(titles).NotTo(BeNil())
			suffixes, ok := person.NameSuffixes()
			Expect(ok).To(Equal(hasSuffixes))
			if hasSuffixes {
				Expect(suffixes).NotTo(BeNil())
			} else {
				Expect(suffixes).To(BeNil())
			}
		},
		Entry("built-in en_US", en_US.New(), true),
		Entry("custom titles and suffixes", &provider.Localized{People: &provider.People{
			TitleMales: []string{"Dr."}, TitleFemales: []string{"Prof."}, Suffixes: []string{"Jr."},
		}}, true),
		Entry("custom titles only", &provider.Localized{People: &provider.People{
			TitleMales: []string{"Dr."}, TitleFemales: []string{"Prof."},
		}}, false),
	)

	It("lets an ordinary US name callback use an available title even when the feature is incomplete", func() {
		locale := en_US.New()
		locale.People.TitleMales = []string{"Dr."}
		locale.People.TitleFemales = nil
		locale.People.Suffixes = nil
		locale.People.MaleNameFormats = []string{"{{.Title}}|{{.Suffix}}"}
		names := person.New(coreRand, locale)

		_, hasTitles := names.Titles()
		_, hasSuffixes := names.NameSuffixes()
		Expect(hasTitles).To(BeFalse())
		Expect(hasSuffixes).To(BeFalse())
		Expect(names.MaleName()).To(Equal("Dr.|"))
	})

	It("can compose ordinary Japanese names independently of kana data", func() {
		locale := ja_JP.New()
		locale.People.LastKanaNames = nil
		names := person.New(coreRand, locale)
		_, supported := names.Kana()
		Expect(supported).To(BeFalse())
		Expect(names.MaleName()).To(MatchRegexp(`^\S+ \S+$`))
		Expect(names.FemaleName()).To(MatchRegexp(`^\S+ \S+$`))
		Expect(locale.People.CreateNameMale(names)).To(BeAssignableToTypeOf(&ja_JP.JaJPPersonName{}))
		Expect(locale.People.CreateNameFemale(names)).To(BeAssignableToTypeOf(&ja_JP.JaJPPersonName{}))
	})

	Describe("FirstNameMale", func() {
		It("should return a male first name", func() {
			r := p.FirstNameMale()
			Expect(r).To(BeElementOf(en_US.FirstNameMales))
		})
	})

	Describe("FirstNameFemale", func() {
		It("should return a female first name", func() {
			r := p.FirstNameFemale()
			Expect(r).To(BeElementOf(en_US.FirstNameFemales))
		})
	})

	Describe("FirstName", func() {
		It("should return a first name", func() {
			r := p.FirstName()

			Expect(len(r)).To(BeNumerically(">", 0))
			testutil.Output("Person.FirstName", r)
		})
	})

	Describe("LastName", func() {
		It("should return a last name", func() {
			r := p.LastName()
			Expect(r).To(BeElementOf(en_US.LastNames))
		})
	})

	Describe("TitleMale", func() {
		It("should return a male title", func() {
			r := usPerson.TitleMale()
			Expect(r).To(BeElementOf(en_US.TitleMales))
		})
	})

	Describe("TitleFemale", func() {
		It("should return a female title", func() {
			r := usPerson.TitleFemale()
			Expect(r).To(BeElementOf(en_US.TitleFemales))
		})
	})

	Describe("Title", func() {
		It("should return a title", func() {
			r := usPerson.Title()

			Expect(r).To(Or(BeElementOf(en_US.TitleMales), BeElementOf(en_US.TitleFemales)))
		})
	})

	Describe("Suffix", func() {
		It("should return a suffix", func() {
			r := usPerson.Suffix()
			Expect(r).To(BeElementOf(en_US.Suffixes))
		})
	})

	Describe("MaleName", func() {
		It("should return a male name", func() {
			r := p.MaleName()
			Expect(len(r)).To(BeNumerically(">", 0))
			testutil.Output("Person.MaleName", r)
		})
	})

	Describe("FemaleName", func() {
		It("should return a female name", func() {
			r := p.FemaleName()

			Expect(len(r)).To(BeNumerically(">", 0))
			testutil.Output("Person.FemaleName", r)
		})
	})

	Describe("Name", func() {
		It("should return a person's full name", func() {
			r := p.Name()
			Expect(len(r)).To(BeNumerically(">", 0))
			testutil.Output("Person.Name", r)
		})
	})

	Describe("SSN", func() {
		It("should return a person's SSN", func() {
			r := p.SSN()
			Expect(r).To(MatchRegexp(`^\d{3}-\d{2}-\d{4}$`))
		})
	})

	jaJP := ja_JP.New()
	pJaJP := person.NewJapanese(person.New(coreRand, jaJP))
	Describe("FirstKanaNameMale", func() {
		It("should return a male first kana name", func() {
			r := pJaJP.FirstKanaNameMale()
			Expect(r).To(BeElementOf(ja_JP.FirstKanaNameMales))
		})
	})

	Describe("FirstKanaNameFemale", func() {
		It("should return a female first kana name", func() {
			r := pJaJP.FirstKanaNameFemale()
			Expect(r).To(BeElementOf(ja_JP.FirstKanaNameFemales))
		})
	})

	Describe("FirstKanaName", func() {
		It("should return a first kana name", func() {
			r := pJaJP.FirstKanaName()
			Expect(r).To(Or(BeElementOf(ja_JP.FirstKanaNameMales), BeElementOf(ja_JP.FirstKanaNameFemales)))
		})
	})

	Describe("LastKanaName", func() {
		It("should return a last kana name", func() {
			r := pJaJP.LastKanaName()
			Expect(r).To(BeElementOf(ja_JP.LastKanaNames))
		})
	})

	Describe("MaleKanaName", func() {
		It("should return a male kana name", func() {
			r := pJaJP.MaleKanaName()
			Expect(r).To(MatchRegexp(`^[\p{Katakana}ー]+ [\p{Katakana}ー]+$`))
		})
	})

	Describe("FemaleKanaName", func() {
		It("should return a female kana name", func() {
			r := pJaJP.FemaleKanaName()
			Expect(r).To(MatchRegexp(`^[\p{Katakana}ー]+ [\p{Katakana}ー]+$`))
		})
	})

	Describe("KanaName", func() {
		It("should return a kana name", func() {
			r := pJaJP.KanaName()
			Expect(r).To(MatchRegexp(`^[\p{Katakana}ー]+ [\p{Katakana}ー]+$`))
		})
	})
})
