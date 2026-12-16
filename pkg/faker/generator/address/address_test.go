package address_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/generator/address"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_US"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

var _ = Describe("Address", func() {
	localized := en_US.New()
	coreRand := core.NewRand(util.RandSeed())
	addressUs := address.NewUS(address.New(coreRand, localized))

	Describe("Country", func() {
		It("should return a country", func() {
			r := addressUs.Country()
			Expect(r).To(BeElementOf(en_US.Countries))
		})
	})

	Describe("Postcode", func() {
		It("should return a postcode", func() {
			r := addressUs.Postcode()
			testutil.Output("Address.Postcode", r)
		})
	})

	Describe("StateAbbr", func() {
		It("should return a state abbreviation", func() {
			r := addressUs.StateAbbr()
			Expect(r).To(BeElementOf(en_US.StateAbbrs))
		})
	})

	Describe("State", func() {
		It("should return a state", func() {
			r := addressUs.State()
			Expect(r).To(BeElementOf(en_US.States))
		})
	})

	Describe("City", func() {
		It("CityName should return a city name", func() {
			r := addressUs.CityName()
			Expect(r).To(BeElementOf(en_US.CityNames))
		})

		It("CitySuffix should return a city suffix", func() {
			r := addressUs.CitySuffix()
			Expect(r).To(BeElementOf(en_US.CitySuffixes))
		})

		It("CityPrefix should return a city prefix", func() {
			r := addressUs.CityPrefix()
			Expect(r).To(BeElementOf(en_US.CityPrefixes))
		})

		It("City should return a city", func() {
			r := addressUs.City()
			Expect(r).NotTo(BeEmpty())
		})
	})

	Describe("Street", func() {
		It("StreetName should return a street name", func() {
			r := addressUs.StreetName()
			Expect(r).To(BeElementOf(en_US.StreetNames))
		})

		It("StreetSuffix should return a street suffix", func() {
			r := addressUs.StreetSuffix()
			Expect(r).To(BeElementOf(en_US.StreetSuffixes))
		})

		It("Street should return a street name", func() {
			r := addressUs.Street()
			Expect(r).NotTo(BeEmpty())
		})
	})

	Describe("SecondaryAddress", func() {
		It("BuildingNumber should return a building number", func() {
			r := addressUs.BuildingNumber()
			testutil.Output("Address.BuildingNumber", r)
		})

		It("SecondaryAddress should return a secondary address", func() {
			r := addressUs.SecondaryAddress()
			Expect(r).NotTo(BeEmpty())
		})
	})

	Describe("StreetAddress", func() {
		It("should return a street address", func() {
			r := addressUs.StreetAddress()
			testutil.Output("Address.StreetAddress", r)
		})
	})

	Describe("Address", func() {
		It("should return an address", func() {
			r := addressUs.Address()
			Expect(r).NotTo(BeEmpty())
		})
	})

	Describe("Latitude", func() {
		It("should return a latitude", func() {
			r := addressUs.Latitude()
			Expect(r).To(BeNumerically(">=", -90.0))
			Expect(r).To(BeNumerically("<=", 90.0))

			length := testutil.VisibleDecimalPlaces(r)
			// when the end of the number is 0, float64 may have less than 5 digits instead of 6
			Expect(length).To(BeNumerically("<=", 6))
			testutil.Output("Address.Latitude", r)
		})
	})

	Describe("Longitude", func() {
		It("should return a longitude", func() {
			r := addressUs.Longitude()
			Expect(r).To(BeNumerically(">=", -180.0))
			Expect(r).To(BeNumerically("<=", 180.0))

			length := testutil.VisibleDecimalPlaces(r)
			// when the end of the number is 0, float64 may have less than 5 digits instead of 6
			Expect(length).To(BeNumerically("<=", 6))
			testutil.Output("Address.Longitude", r)
		})
	})

	Describe("LocalCoordinates", func() {
		It("should return a coordinate", func() {
			lat, lon := addressUs.LocalCoordinates()
			Expect(lat).To(BeNumerically(">=", -90.0))
			Expect(lat).To(BeNumerically("<=", 90.0))
			latLength := testutil.VisibleDecimalPlaces(lat)
			Expect(latLength).To(BeNumerically("<=", 6))

			Expect(lon).To(BeNumerically(">=", -180.0))
			Expect(lon).To(BeNumerically("<=", 180.0))
			lonLength := testutil.VisibleDecimalPlaces(lon)
			Expect(lonLength).To(BeNumerically("<=", 6))
		})
	})

	localizedJaJP := ja_JP.New()
	addressJaJP := address.NewJapanese(address.New(coreRand, localizedJaJP))

	Describe("Prefecture", func() {
		It("should return a prefecture", func() {
			r := addressJaJP.Prefecture()
			Expect(r).To(BeElementOf(ja_JP.Prefectures))
		})
	})

	Describe("Ward", func() {
		It("WardSuffix should return a ward suffix", func() {
			r := addressJaJP.WardSuffix()
			Expect(r).To(BeElementOf(ja_JP.WardSuffixes))
		})

		It("WardName should return a ward name", func() {
			r := addressJaJP.WardName()
			Expect(r).To(BeElementOf(ja_JP.WardNames))
		})

		It("Ward should return a ward", func() {
			r := addressJaJP.Ward()
			Expect(r).To(HaveSuffix("区"))
		})

		It("lets custom ward callbacks use both common and locale-specific methods", func() {
			locale := &provider.Localized{Addresses: &provider.Addresses{
				CityNames: []string{"札幌"}, WardNames: []string{"中央"}, WardSuffixes: []string{"区"},
				WardFormats: []string{"{{.City}}{{.Ward}}"},
				CreateWard: func(generator any) any {
					names := generator.(interface {
						CityName() string
						WardName() string
					})
					return &struct{ City, Ward string }{names.CityName(), names.WardName()}
				},
			}}
			wards, available := address.New(coreRand, locale).Wards()
			Expect(available).To(BeTrue())
			Expect(wards.Ward()).To(Equal("札幌中央"))
		})
	})

	Describe("Area", func() {
		It("AreaNumber should return an area number", func() {
			r := addressJaJP.AreaNumber()
			Expect(r).To(MatchRegexp(`^[1-9][0-9]*(丁目[1-9][0-9]*番地[1-9][0-9]*|-[1-9][0-9]*-[0-9]+)$`))
		})

		It("AreaNumber should not start with 0 in any numeric segment", func() {
			for i := 0; i < 100; i++ {
				r := addressJaJP.AreaNumber()
				// 丁目・番地の数値が0始まりにならないこと (例: "0丁目", "0番地")
				// "10番地" や "20丁目" は正常なので、先頭または区切り直後の0のみ検出
				Expect(r).NotTo(MatchRegexp(`(^|[^0-9])0丁目`))
				Expect(r).NotTo(MatchRegexp(`(^|[^0-9])0番地`))
				Expect(r).NotTo(HavePrefix("0"))
			}
		})

		It("AreaName should return an area name", func() {
			r := addressJaJP.AreaName()
			Expect(r).To(BeElementOf(ja_JP.AreaNames))
		})

		It("Area should return an area", func() {
			r := addressJaJP.Area()
			Expect(r).To(MatchRegexp(`^\D+[1-9][0-9]*(丁目[1-9][0-9]*番地[1-9][0-9]*|-[1-9][0-9]*-[0-9]+)$`))
		})
	})

	Describe("SecondaryAddress for ja_JP", func() {
		It("BuildingName should return a building name", func() {
			r := addressJaJP.BuildingName()
			Expect(r).To(BeElementOf(ja_JP.BuildingNames))
		})

		It("RoomNumber should return a room number", func() {
			r := addressJaJP.RoomNumber()
			Expect(r).To(MatchRegexp(`^([0-9]{3,4}|[0-9]{1,3}[a-zA-Z])$`))
		})

		It("SecondaryAddress for ja_JP should return a secondary address", func() {
			r := addressJaJP.SecondaryAddress()
			Expect(r).NotTo(BeEmpty())
		})
	})

	Describe("Address for ja_JP", func() {
		It("should return an address", func() {
			r := addressJaJP.Address()
			Expect(r).NotTo(BeEmpty())
		})
	})

})
