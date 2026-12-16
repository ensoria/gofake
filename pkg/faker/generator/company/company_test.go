package company_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/generator/company"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_US"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

var _ = Describe("Company", func() {

	localized := en_US.New()
	coreRand := core.NewRand(util.RandSeed())
	comp := company.New(coreRand, localized)

	Describe("Company", func() {
		It("CompanyName should return a company name", func() {
			r := comp.CompanyName()
			Expect(r).To(BeElementOf(en_US.CompanyNames))
		})

		It("CompanySuffix should return a company suffix", func() {
			r := comp.CompanySuffix()
			Expect(r).To(BeElementOf(en_US.CompanySuffixes))
		})

		It("Name should return a company name", func() {
			r := comp.Name()
			Expect(r).NotTo(BeEmpty())
		})
	})

	Describe("JobTitle", func() {
		It("jobTitleName should return a job title name", func() {
			r := comp.JobTitleName()
			Expect(r).To(BeElementOf(en_US.JobTitleNames))
		})

		It("JobTitle should return a job title", func() {
			r := comp.JobTitle()
			testutil.Output("Company.JobTitle", r)
		})
	})

	Describe("EIN", func() {
		It("generates an EIN prefix from the US data", func() {
			Expect(company.NewUS(comp).EINPrefix()).To(BeElementOf(en_US.EINPrefixes))
		})

		It("generates a complete U.S. EIN", func() {
			Expect(company.NewUS(comp).EIN()).To(MatchRegexp(`^[0-9]{2}-[0-9]{7}$`))
		})

		It("uses the EIN prefixes supplied by a custom locale", func() {
			custom := &provider.Localized{Companies: &provider.Companies{EINPrefixes: []string{"42"}}}
			eins, available := company.New(coreRand, custom).EINs()
			Expect(available).To(BeTrue())
			Expect(eins.EIN()).To(MatchRegexp(`^42-[0-9]{7}$`))
		})
	})

	It("gives custom company callbacks both common and locale-specific methods", func() {
		locale := &provider.Localized{Companies: &provider.Companies{
			CompanyNames: []string{"Acme"}, CompanyPrefixes: []string{"GmbH"},
			CompanyFormats: []string{"{{.Name}} {{.Prefix}}"},
			CreateCompany: func(generator any) any {
				names := generator.(interface {
					CompanyName() string
					CompanyPrefix() string
				})
				return &struct{ Name, Prefix string }{names.CompanyName(), names.CompanyPrefix()}
			},
		}}
		Expect(company.New(coreRand, locale).Name()).To(Equal("Acme GmbH"))
	})

	jaJP := ja_JP.New()
	compJaJP := company.NewJapanese(company.New(coreRand, jaJP))
	Describe("ja_JP Company", func() {
		It("CompanyPrefix should return a company prefix", func() {
			r := compJaJP.CompanyPrefix()
			Expect(r).To(BeElementOf(ja_JP.CompanyPrefixes))
		})

		It("Name should return a company name", func() {
			r := compJaJP.Name()
			Expect(r).NotTo(BeEmpty())
		})
	})
})
