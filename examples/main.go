package main

import (
	"log"
	"os"
	"time"

	"github.com/ensoria/gofake/pkg/faker"
	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
)

func main() {
	// Set the default logger before creating the Faker instances.
	fakerlog.SetLogger(log.New(os.Stderr, "[faker] ", log.LstdFlags))

	f := faker.Create()
	jf := faker.CreateJapanese()
	// Override the default logger for this instance.
	us := faker.CreateUS(faker.WithLogger(log.New(os.Stderr, "[us faker] ", log.LstdFlags)))

	// bool
	f.Bool().Evenly()
	f.Bool().WeightedToTrue(0.8)

	// int
	f.Num().IntBt(1, 10)
	f.Num().Int32Bt(1, 10)
	f.Num().Int64Bt(1, 10)
	f.Num().Float32Bt(1.0, 10.0)
	f.Num().Float64Bt(1.0, 10.0)
	f.Num().Int()
	f.Num().Intn(10)

	// string
	f.Str().Char()
	f.Str().Letter()
	f.Str().Digit()
	f.Str().NonZeroDigit()
	f.Str().SpecialChar()
	f.Str().RandomASCII(10)
	f.Str().AlphaRange(5, 10)
	f.Str().AlphaFixedLength(10)
	f.Str().AlphaDigitsLike("###-???-***-!!!-%%%")

	// time
	past30Years := time.Now().Add(-30 * 365 * 24 * time.Hour)
	future30Years := time.Now().Add(30 * 365 * 24 * time.Hour)
	f.Time().PastFuture()
	f.Time().PastFrom(past30Years)
	f.Time().Past()
	f.Time().FutureTo(future30Years)
	f.Time().Future()
	f.Time().TimeRange(past30Years, future30Years)
	f.Time().Duration()
	f.Time().DurationMilliSec()
	f.Time().DurationMin()
	f.Time().DurationHour()
	f.Time().DurationTo(1 * time.Second)
	f.Time().DurationRange(1*time.Second, 2*time.Second)

	// slice
	f.Slice().IntElem([]int{1, 2, 3})
	f.Slice().StrElem([]string{"foo", "bar", "bazz"})

	// map
	simpleValues := map[any]any{
		"key1": "value1",
		"key2": "value2",
		"key3": "value3",
		"key4": "value4",
	}
	f.Map().KeyValue(simpleValues)

	sliceValues := map[any][]any{
		1: {"value11", "value12"},
		2: {"value21", "value22"},
	}
	f.Map().KeySliceValue(sliceValues)

	// barcode
	f.Barcode().EAN8()
	f.Barcode().EAN13()
	f.Barcode().ISBN10()
	f.Barcode().ISBN13()

	// color
	f.Color().SafeName()
	f.Color().Name()
	f.Color().Hex()
	f.Color().SafeHex()
	f.Color().RGBAsNum()
	f.Color().RGBAsStr()
	f.Color().RGBAsArr()
	f.Color().RGBCSS()
	f.Color().RGBACSS()
	f.Color().HSLAsNum()
	f.Color().HSLAsStr()
	f.Color().HSLAsArr()

	//  file
	f.File().MIMEType()
	f.File().Extension()

	// destDir := "./tmp"
	// content := "Hello, World!"
	// returnFullPath := false
	// f.File().WriteWithText(destDir, content, "txt", returnFullPath)

	// srcFilePath := "./file/sample.txt"
	// f.File().CopyFrom(destDir, srcFilePath, "txt", returnFullPath)

	// internet
	f.Internet().UserName()
	f.Internet().DomainWord()
	f.Internet().TLD()
	f.Internet().DomainName()
	f.Internet().Email()
	f.Internet().Password(false)
	f.Internet().Password(true)
	f.Internet().IPv4()
	f.Internet().IPv6()
	f.Internet().LocalIPv4()
	f.Internet().MACAddress()
	f.Internet().Slug(6, false)
	f.Internet().URL()

	// lorem
	f.Lorem().Word()
	f.Lorem().WordSliceFixedLength(5)
	f.Lorem().WordSlice(5)
	f.Lorem().Words(5)
	f.Lorem().SentenceFixedLength(5)
	f.Lorem().Sentence(5)
	f.Lorem().SentenceSliceFixedLength(5, 5)
	f.Lorem().SentenceSlice(5, 5)
	f.Lorem().Sentences(5, 5)
	f.Lorem().ParagraphSliceFixedLength(5, 5)
	f.Lorem().ParagraphSlice(5, 5)
	f.Lorem().Paragraphs(5, 5)

	// medical
	f.Medical().BloodType()
	f.Medical().BloodRhFactor()
	f.Medical().BloodGroup()

	// payment
	f.Payment().CreditCardType()
	f.Payment().CreditCardNumber("")
	f.Payment().CreditCardNumber("Visa")
	f.Payment().CreditCardNumberFormatted("Visa", "-")
	f.Payment().CreditCardExpirationDate(true)
	f.Payment().CreditCardExpirationDateString(true, "")
	f.Payment().CreditCardDetailsResult(true, f.Person().Name())
	f.Payment().IBAN("", "")
	f.Payment().IBAN("DE", "")
	f.Payment().SWIFTBICNumber()

	// phone number
	f.PhoneNumber().PhoneNumber()
	f.PhoneNumber().E164PhoneNumber()
	f.PhoneNumber().IMEI()

	// user agent
	f.UserAgent().RandomUserAgent()
	f.UserAgent().Chrome()
	f.UserAgent().MSEdge()
	f.UserAgent().Firefox()
	f.UserAgent().Safari()
	f.UserAgent().Opera()
	f.UserAgent().InternetExplorer()
	f.UserAgent().WindowsPlatformToken()
	f.UserAgent().MacPlatformToken()
	f.UserAgent().IOSMobileToken()
	f.UserAgent().LinuxPlatformToken()
	f.UserAgent().MacProcessor()
	f.UserAgent().LinuxProcessor()

	// address
	f.Address().CitySuffix()
	f.Address().CityName()
	f.Address().City()
	f.Address().StreetName()
	f.Address().Street()
	f.Address().BuildingNumber()
	f.Address().SecondaryAddress()
	f.Address().StreetAddress()
	f.Address().Postcode()
	f.Address().StateAbbr()
	f.Address().State()
	f.Address().Address()
	f.Address().Country()

	f.Address().Latitude()
	f.Address().Longitude()
	f.Address().LocalCoordinates()

	// company
	f.Company().CompanyName()
	f.Company().CompanySuffix()
	f.Company().Name()
	f.Company().JobTitleName()
	f.Company().JobTitle()

	// person
	f.Person().FirstNameMale()
	f.Person().FirstNameFemale()
	f.Person().FirstName()
	f.Person().LastName()
	f.Person().MaleName()
	f.Person().FemaleName()
	f.Person().Name()
	f.Person().SSN()

	// ja_JP features
	jf.Address().Prefecture()
	jf.Address().WardSuffix()
	jf.Address().WardName()
	jf.Address().Ward()
	jf.Address().AreaName()
	jf.Address().AreaNumber()
	jf.Address().Area()
	jf.Address().BuildingName()
	jf.Address().RoomNumber()
	jf.Company().CompanyPrefix()
	jf.Person().FirstKanaNameMale()
	jf.Person().FirstKanaNameFemale()
	jf.Person().FirstKanaName()
	jf.Person().LastKanaName()
	jf.Person().MaleKanaName()
	jf.Person().FemaleKanaName()
	jf.Person().KanaName()

	// en_US features
	us.Address().CityPrefix()
	us.Address().StreetSuffix()
	us.Company().EINPrefix()
	us.Company().EIN()
	us.Person().TitleMale()
	us.Person().TitleFemale()
	us.Person().Title()
	us.Person().Suffix()

	// Check for kana support when using a provider chosen at runtime.
	locale := ja_JP.New()
	localized := faker.CreateWithLocale(locale)
	if kana, ok := localized.Person().Kana(); ok {
		kana.KanaName()
	}
}
