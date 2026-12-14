package faker_test

import (
	"bytes"
	"log"
	"reflect"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ensoria/gofake/pkg/faker"
	"github.com/ensoria/gofake/pkg/faker/generator/address"
	"github.com/ensoria/gofake/pkg/faker/generator/company"
	"github.com/ensoria/gofake/pkg/faker/generator/person"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/de_DE"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_CA"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_GB"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_IN"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_US"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/fr_FR"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
)

type localeFeature struct {
	name     string
	category string
	locale   string
	required []string
	get      func(*faker.Faker) (any, bool)
}

func featureGetter[G, F any](generator func(*faker.Faker) *G, accessor func(*G) (*F, bool)) func(*faker.Faker) (any, bool) {
	return func(f *faker.Faker) (any, bool) {
		return accessor(generator(f))
	}
}

func expectFeature(f *faker.Faker, feature *localeFeature, available bool) {
	GinkgoHelper()
	value, ok := feature.get(f)
	Expect(ok).To(Equal(available), feature.name)
	if !available {
		Expect(value).To(BeNil(), feature.name)
		return
	}
	Expect(value).NotTo(BeNil(), feature.name)
	repeated, ok := feature.get(f)
	Expect(ok).To(BeTrue(), feature.name)
	Expect(repeated).To(BeIdenticalTo(value), feature.name)
}

func mixedFeatureLocale() *provider.Localized {
	japanese, us := ja_JP.New(), en_US.New()
	japanese.People.TitleMales = us.People.TitleMales
	japanese.People.TitleFemales = us.People.TitleFemales
	japanese.People.Suffixes = us.People.Suffixes
	japanese.Addresses.CityPrefixes = us.Addresses.CityPrefixes
	japanese.Addresses.StreetSuffixes = us.Addresses.StreetSuffixes
	japanese.Companies.EINPrefixes = us.Companies.EINPrefixes
	return japanese
}

var _ = Describe("Locale-specific Faker methods", func() {
	features := []*localeFeature{
		{"Kana", "People", "ja_JP",
			[]string{"FirstKanaNameMales", "FirstKanaNameFemales", "LastKanaNames", "MaleNameFormats", "FemaleNameFormats", "CreateKanaNameMale", "CreateKanaNameFemale"},
			featureGetter((*faker.Faker).Person, (*person.Person).Kana)},
		{"Prefectures", "Addresses", "ja_JP", []string{"Prefectures"}, featureGetter((*faker.Faker).Address, (*address.Address).Prefectures)},
		{"Wards", "Addresses", "ja_JP", []string{"WardNames", "WardSuffixes", "WardFormats", "CreateWard"}, featureGetter((*faker.Faker).Address, (*address.Address).Wards)},
		{"Areas", "Addresses", "ja_JP", []string{"AreaNames", "AreaNumbers", "AreaFormats", "CreateArea"}, featureGetter((*faker.Faker).Address, (*address.Address).Areas)},
		{"BuildingNames", "Addresses", "ja_JP", []string{"BuildingNames"}, featureGetter((*faker.Faker).Address, (*address.Address).BuildingNames)},
		{"RoomNumbers", "Addresses", "ja_JP", []string{"RoomNumbers"}, featureGetter((*faker.Faker).Address, (*address.Address).RoomNumbers)},
		{"Prefixes", "Companies", "ja_JP", []string{"CompanyPrefixes"}, featureGetter((*faker.Faker).Company, (*company.Company).Prefixes)},
		{"Titles", "People", "en_US", []string{"TitleMales", "TitleFemales"}, featureGetter((*faker.Faker).Person, (*person.Person).Titles)},
		{"NameSuffixes", "People", "en_US", []string{"Suffixes"}, featureGetter((*faker.Faker).Person, (*person.Person).NameSuffixes)},
		{"CityPrefixes", "Addresses", "en_US", []string{"CityPrefixes"}, featureGetter((*faker.Faker).Address, (*address.Address).CityPrefixes)},
		{"StreetSuffixes", "Addresses", "en_US", []string{"StreetSuffixes"}, featureGetter((*faker.Faker).Address, (*address.Address).StreetSuffixes)},
		{"EINs", "Companies", "en_US", []string{"EINPrefixes"}, featureGetter((*faker.Faker).Company, (*company.Company).EINs)},
	}

	DescribeTable("exposes only features provided by the built-in locale",
		func(code string, makeLocale func() *provider.Localized) {
			f := faker.CreateWithLocaleAndSeed(makeLocale(), testSeed)
			for _, feature := range features {
				expectFeature(f, feature, code == feature.locale)
			}
			Expect(f.Person().Name()).NotTo(BeEmpty())
			Expect(f.Address().Address()).NotTo(BeEmpty())
		},
		Entry("en_US", "en_US", en_US.New),
		Entry("ja_JP", "ja_JP", ja_JP.New),
		Entry("de_DE", "de_DE", de_DE.New),
		Entry("en_GB", "en_GB", en_GB.New),
		Entry("fr_FR", "fr_FR", fr_FR.New),
		Entry("en_CA", "en_CA", en_CA.New),
		Entry("en_IN", "en_IN", en_IN.New),
	)

	DescribeTable("removes locale-specific methods from common generators",
		func(generator any, names []string) {
			methodSet := reflect.TypeOf(generator)
			for _, name := range names {
				_, found := methodSet.MethodByName(name)
				Expect(found).To(BeFalse(), name)
			}
		},
		Entry("person", (*person.Person)(nil), []string{
			"FirstKanaNameMale", "FirstKanaNameFemale", "FirstKanaName", "LastKanaName", "MaleKanaName", "FemaleKanaName", "KanaName",
			"TitleMale", "TitleFemale", "Title", "Suffix",
		}),
		Entry("address", (*address.Address)(nil), []string{
			"Prefecture", "WardSuffix", "WardName", "Ward", "AreaName", "AreaNumber", "Area", "BuildingName", "RoomNumber",
			"CityPrefix", "StreetSuffix",
		}),
		Entry("company", (*company.Company)(nil), []string{"CompanyPrefix", "EINPrefix", "EIN"}),
	)

	for _, missing := range features {
		for _, field := range missing.required {
			It("requires "+missing.category+"."+field+" for "+missing.name, func() {
				locale := mixedFeatureLocale()
				reflect.ValueOf(locale).Elem().FieldByName(missing.category).Elem().FieldByName(field).SetZero()
				f := faker.CreateWithLocaleAndSeed(locale, testSeed)
				for _, feature := range features {
					expectFeature(f, feature, feature != missing)
				}
			})
		}
	}

	DescribeTable("keeps independent features available when a category is absent",
		func(category string) {
			locale := mixedFeatureLocale()
			reflect.ValueOf(locale).Elem().FieldByName(category).SetZero()
			f := faker.CreateWithLocaleAndSeed(locale, testSeed)
			for _, feature := range features {
				expectFeature(f, feature, feature.category != category)
			}
		},
		Entry("no people data", "People"),
		Entry("no address data", "Addresses"),
		Entry("no company data", "Companies"),
	)

	It("looks up features without drawing, logging, or invoking callbacks", func() {
		locale := mixedFeatureLocale()
		callbacks := 0
		callback := func(any) any {
			callbacks++
			return nil
		}
		locale.People.CreateKanaNameMale = callback
		locale.People.CreateKanaNameFemale = callback
		locale.Addresses.CreateWard = callback
		locale.Addresses.CreateArea = callback
		locale.Addresses.CityPrefixes = nil
		var logs bytes.Buffer
		notifications := 0
		f := faker.CreateWithLocaleAndSeed(locale, testSeed,
			faker.WithLogger(log.New(&logs, "", 0)),
			faker.WithRenderErrorHandler(func(error) { notifications++ }),
		)
		for _, feature := range features {
			expectFeature(f, feature, feature.name != "CityPrefixes")
		}
		Expect(f.Num().Int()).To(Equal(faker.CreateWithSeed(testSeed).Num().Int()))
		Expect(callbacks).To(BeZero())
		Expect(notifications).To(BeZero())
		Expect(logs.String()).To(BeEmpty())
	})

	It("exposes the same generators through the Japanese Faker and its common Faker", func() {
		f := faker.CreateJapanese()
		Expect(f.Person()).To(BeIdenticalTo(f.Person()))
		Expect(f.Address()).To(BeIdenticalTo(f.Address()))
		Expect(f.Company()).To(BeIdenticalTo(f.Company()))
		kana, ok := f.Faker.Person().Kana()
		Expect(ok).To(BeTrue())
		Expect(f.Person().KanaPerson).To(BeIdenticalTo(kana))
		kana, ok = f.Person().Kana()
		Expect(ok).To(BeTrue())
		Expect(kana).To(BeIdenticalTo(f.Person().KanaPerson))
		wards, ok := f.Address().Wards()
		Expect(ok).To(BeTrue())
		commonWards, ok := f.Faker.Address().Wards()
		Expect(ok).To(BeTrue())
		Expect(wards).To(BeIdenticalTo(commonWards))
		Expect(f.Num()).To(BeIdenticalTo(f.Faker.Num()))
	})

	It("exposes the same generators through the US Faker and its common Faker", func() {
		f := faker.CreateUS()
		Expect(f.Person()).To(BeIdenticalTo(f.Person()))
		Expect(f.Address()).To(BeIdenticalTo(f.Address()))
		Expect(f.Company()).To(BeIdenticalTo(f.Company()))
		titles, ok := f.Person().Titles()
		Expect(ok).To(BeTrue())
		commonTitles, ok := f.Faker.Person().Titles()
		Expect(ok).To(BeTrue())
		Expect(titles).To(BeIdenticalTo(commonTitles))
		eins, ok := f.Faker.Company().EINs()
		Expect(ok).To(BeTrue())
		Expect(f.Company().EINGenerator).To(BeIdenticalTo(eins))
		Expect(f.Num()).To(BeIdenticalTo(f.Faker.Num()))
	})

	It("preserves the seeded Japanese sequence through typed and common entry points", func() {
		want := []any{71504, "廣川 幹", 900523, "839-7582  奈良県栗原村小松町9-697-92", 631963, "山田 有限会社"}
		typed := faker.CreateJapaneseWithSeed(testSeed)
		common := faker.CreateWithLocaleAndSeed(ja_JP.New(), testSeed)

		Expect(sampleLocalized(typed.Faker, typed.Person().Name, typed.Address().Address, typed.Company().Name)).To(Equal(want))
		Expect(sampleLocalized(common, common.Person().Name, common.Address().Address, common.Company().Name)).To(Equal(want))
	})

	It("draws kana names and common numbers from the same stream through either Japanese API", func() {
		typed := faker.CreateJapaneseWithSeed(testSeed)
		common := faker.CreateWithLocaleAndSeed(ja_JP.New(), testSeed)
		kana, ok := common.Person().Kana()
		Expect(ok).To(BeTrue())
		for range 3 {
			Expect(typed.Num().Int()).To(Equal(common.Num().Int()))
			Expect(typed.Person().KanaName()).To(Equal(kana.KanaName()))
		}
	})

	It("preserves the seeded US sequence through typed and common entry points", func() {
		want := []any{71504, "Ms. Idell Price", 590351, "758 Becker Suite 15\nLake Croninhaven, ME 12979", 867194, "03-7042889"}
		typed := faker.CreateUSWithSeed(testSeed)
		common := faker.CreateWithLocaleAndSeed(en_US.New(), testSeed)
		eins, ok := common.Company().EINs()
		Expect(ok).To(BeTrue())

		Expect(sampleLocalized(typed.Faker, typed.Person().Name, typed.Address().Address, typed.Company().EIN)).To(Equal(want))
		Expect(sampleLocalized(common, common.Person().Name, common.Address().Address, eins.EIN)).To(Equal(want))
	})
})

func sampleLocalized(f *faker.Faker, name, address, company func() string) []any {
	return []any{
		f.Num().IntBt(0, numberLimit), name(),
		f.Num().IntBt(0, numberLimit), address(),
		f.Num().IntBt(0, numberLimit), company(),
	}
}
