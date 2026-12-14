package faker_test

import (
	"bytes"
	"log"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ensoria/gofake/pkg/faker"
	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/generator/image"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_US"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
)

var _ = Describe("Faker options", func() {
	BeforeEach(func() {
		DeferCleanup(fakerlog.SetLogger, fakerlog.DefaultLogger())
		fakerlog.SetLogger(nil)
	})

	It("captures the default logger when constructed", func() {
		var firstLog, secondLog bytes.Buffer
		first := log.New(&firstLog, "", 0)
		second := log.New(&secondLog, "", 0)
		silent := faker.Create()
		Expect(fakerlog.DefaultLogger()).To(BeNil())

		fakerlog.SetLogger(first)
		before := faker.CreateWithSeed(testSeed)
		fakerlog.SetLogger(second)
		after := faker.CreateWithLocale(en_US.New())

		silent.Bool().WeightedToTrue(-3)
		before.Bool().WeightedToTrue(-1)
		after.Bool().WeightedToTrue(-2)
		Expect(firstLog.String()).To(ContainSubstring("Invalid weight: -1.000000"))
		Expect(firstLog.String()).NotTo(ContainSubstring("Invalid weight: -2.000000"))
		Expect(secondLog.String()).To(ContainSubstring("Invalid weight: -2.000000"))
		Expect(secondLog.String()).NotTo(ContainSubstring("Invalid weight: -1.000000"))
		Expect(secondLog.String()).NotTo(ContainSubstring("Invalid weight: -3.000000"))
	})

	DescribeTable("accepts a per-instance logger in every constructor",
		func(create func(...faker.Option) *faker.Faker) {
			var output bytes.Buffer
			f := create(faker.WithLogger(log.New(&output, "", 0)))
			f.Num().IntBt(2, 1)
			Expect(output.String()).To(ContainSubstring("Invalid range: min=2, max=1"))
			Expect(output.String()).To(ContainSubstring("(*RandNum).IntBt]"))
		},
		Entry("Create", faker.Create),
		Entry("CreateWithLocale", func(opts ...faker.Option) *faker.Faker {
			return faker.CreateWithLocale(en_US.New(), opts...)
		}),
		Entry("CreateWithSeed", func(opts ...faker.Option) *faker.Faker {
			return faker.CreateWithSeed(testSeed, opts...)
		}),
		Entry("CreateWithLocaleAndSeed", func(opts ...faker.Option) *faker.Faker {
			return faker.CreateWithLocaleAndSeed(en_US.New(), testSeed, opts...)
		}),
	)

	It("keeps loggers and render notifications independent across instances", func() {
		var defaultLog, instanceLog bytes.Buffer
		fakerlog.SetLogger(log.New(&defaultLog, "", 0))
		var notified []error
		first := faker.CreateWithLocaleAndSeed(ja_JP.New(), testSeed)
		locale := localeWithNameFormat("{{")
		locale.Addresses.CityNames = nil
		second := faker.CreateWithLocaleAndSeed(locale, testSeed,
			faker.WithLogger(log.New(&instanceLog, "", 0)),
			faker.WithRenderErrorHandler(func(err error) { notified = append(notified, err) }),
		)

		first.Bool().WeightedToTrue(-1)
		Expect(first.Address().State()).To(BeEmpty())
		Expect(second.Address().CityName()).To(BeEmpty())
		_, err := second.Image().Object(image.MaxHeightWidth+1, 1, image.PNG)
		Expect(err).NotTo(HaveOccurred())
		Expect(second.Person().MaleName()).To(BeEmpty())
		Expect(notified).To(HaveLen(1))
		Expect(notified[0]).To(MatchError(ContainSubstring("parse")))

		Expect(defaultLog.String()).To(ContainSubstring("(*RandBool).WeightedToTrue]"))
		Expect(defaultLog.String()).To(ContainSubstring("(*Address).State]"))
		Expect(defaultLog.String()).NotTo(ContainSubstring("Image width"))
		Expect(defaultLog.String()).NotTo(ContainSubstring("parse"))
		Expect(instanceLog.String()).To(ContainSubstring("Image width"))
		Expect(instanceLog.String()).To(ContainSubstring("(*Image).Object]"))
		Expect(instanceLog.String()).To(ContainSubstring("(*Person).MaleName]"))
		Expect(instanceLog.String()).To(ContainSubstring("(*Address).CityName]"))
		Expect(instanceLog.String()).NotTo(ContainSubstring("Invalid weight"))
		Expect(instanceLog.String()).NotTo(ContainSubstring("(*Address).State]"))
	})

	It("uses the last option, including explicit nil", func() {
		var defaultLog, overrideLog bytes.Buffer
		fakerlog.SetLogger(log.New(&defaultLog, "", 0))
		override := log.New(&overrideLog, "", 0)
		var firstNotifications, lastNotifications []error
		first := faker.WithRenderErrorHandler(func(err error) { firstNotifications = append(firstNotifications, err) })
		last := faker.WithRenderErrorHandler(func(err error) { lastNotifications = append(lastNotifications, err) })
		silent := faker.CreateWithLocale(localeWithNameFormat("{{"),
			faker.WithLogger(override), faker.WithLogger(nil), first, last,
		)
		withoutHandler := faker.CreateWithLocale(localeWithNameFormat("{{"),
			faker.WithLogger(nil), faker.WithLogger(override), last, faker.WithRenderErrorHandler(nil),
		)

		Expect(silent.Person().MaleName()).To(BeEmpty())
		Expect(overrideLog.String()).To(BeEmpty())
		Expect(lastNotifications).To(HaveLen(1))
		Expect(withoutHandler.Person().MaleName()).To(BeEmpty())
		Expect(lastNotifications).To(HaveLen(1))
		Expect(firstNotifications).To(BeEmpty())
		Expect(defaultLog.String()).To(BeEmpty())
		Expect(overrideLog.String()).To(ContainSubstring("parse"))
	})

	It("notifies a nested render failure while returning the parent result", func() {
		locale := en_US.New()
		locale.Addresses.CityFormats = []string{"{{"}
		locale.Addresses.AddressFormats = []string{"city={{.City}}"}
		var notified []error
		f := faker.CreateWithLocaleAndSeed(locale, testSeed,
			faker.WithRenderErrorHandler(func(err error) { notified = append(notified, err) }),
		)

		Expect(f.Address().Address()).To(Equal("city="))
		Expect(notified).To(HaveLen(1))
		Expect(notified[0]).To(MatchError(ContainSubstring("parse")))
	})
})

func localeWithNameFormat(format string) *provider.Localized {
	locale := en_US.New()
	locale.People.MaleNameFormats = []string{format}
	return locale
}
