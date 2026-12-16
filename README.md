# gofake

[日本語](README.ja.md)

A Go library for generating random fake data. Create dummy data easily for testing and other purposes.

This library is a Go port of the PHP [Faker](https://github.com/FakerPHP/Faker), with modifications and changes.

---

## Table of Contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Upgrading](#upgrading)
- [Creating a faker Instance](#creating-a-faker-instance)
- [Logging](#logging)
- [Methods](#methods)
  - [Primitive generators](#primitive-generators)
  - [Global](#global)
  - [Locale](#locale)
    - [Locale-specific methods](#locale-specific-methods)
  - [Global/Locale](#globallocale)

---

## Requirements

```
Go >= 1.26.4
```

## Installation

```
go get github.com/ensoria/gofake/pkg/faker
```

## Upgrading

[Migrating from v0.0.9 to v0.0.10](docs/migration/v0.0.9-to-v0.0.10.md)

[Migrating from v0.0.8 to v0.0.9](docs/migration/v0.0.8-to-v0.0.9.md)

## Creating a faker Instance

The default locale is `en_US`. To select another locale, pass its provider to `CreateWithLocale`.

For a fixed `ja_JP` or `en_US` locale, use `CreateJapanese` or `CreateUS` to call locale-specific methods directly. Use `CreateJapaneseWithSeed` or `CreateUSWithSeed` for reproducible output.

```go
package main

import (
	"fmt"

	"github.com/ensoria/gofake/pkg/faker"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
)

func main() {
	f := faker.Create()
	jp := faker.CreateWithLocale(ja_JP.New())
	fmt.Println(f.Person().Name())
	fmt.Println(jp.Person().Name())
}
```

## Logging

Logging is disabled by default. `fakerlog.SetLogger` supplies the default logger for subsequently created Faker instances and standalone core generators. Each instance keeps the logger chosen at construction. The `common/log` package functions and standalone `util.RenderTemplate` read the current default when called.

`faker.WithLogger` overrides the default for one Faker. Pass `WithLogger(nil)` to silence that instance. When the same option is supplied multiple times, the last value takes effect.

```go
import (
	"log"
	"os"

	"github.com/ensoria/gofake/pkg/faker"
	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
)

// Example: output logs to stderr
fakerlog.SetLogger(log.New(os.Stderr, "[faker] ", log.LstdFlags))

f := faker.Create(faker.WithLogger(log.New(os.Stderr, "[fixture] ", log.LstdFlags)))
f.Person().Name()
```

### Template errors

`faker.WithRenderErrorHandler(func(error))` synchronously receives errors that wrap the underlying template parse or execution failure. Each failed render discards its partial output, returns `""`, and reports the error once to each configured destination.

A nested render reports its own failure when it occurs. If the outer template succeeds, it still returns its result. The handler is independent of logging. Pass `WithRenderErrorHandler(nil)` to disable it. Invalid arguments, missing locale data, and successful empty renders do not trigger the handler.

```go
f := faker.Create(faker.WithRenderErrorHandler(func(err error) {
	log.Printf("fake data generation failed: %v", err)
}))
f.Person().Name()
```

## Methods


### Primitive generators

#### Bool

```go
f := faker.Create()

// 50% chance of true/false
f.Bool().Evenly() // example: true

// 80% chance of true, 20% chance of false
f.Bool().WeightedToTrue(0.8) // example: true
```

#### Num

`IntBt`, `Int32Bt`, and `Int64Bt` include both endpoints and support the full range of their respective types. The lower bound must be less than the upper bound.

```go
// Returns a random Int between 1 and 10 (inclusive)
f.Num().IntBt(1, 10) // example: 5

f.Num().Int32Bt(1, 10) // example: 4

f.Num().Int64Bt(1, 10) // example: 3

f.Num().Float32Bt(1.0, 10.0) // example: +2.056392e+000

f.Num().Float64Bt(1.0, 10.0) // example: +3.627652e+000

// Aliases for rand.Rand methods
f.Num().Int()
f.Num().Intn(10)
```

#### Str

`AlphaRange(min, max)` selects a length from the inclusive range with `0 <= min < max`. It warns and returns an empty string if the number of possible lengths exceeds what an `int` can hold.

```go
// Random character including alphabets, digits, and special characters
f.Str().Char() // example: "y"
// Single alphabet letter
f.Str().Letter() // example: "a"
// Single digit (0-9)
f.Str().Digit() // example: "1"
// Single non-zero digit (1-9)
f.Str().NonZeroDigit() // example: "5"
// Single special character
f.Str().SpecialChar() // example: "$"
// Random ASCII string of specified length (alphanumeric + special characters)
f.Str().RandomASCII(10) // example: "hS3Y.wnGtu"

f.Str().AlphaRange(5, 10) // example: "VLkwXtKTJ"
f.Str().AlphaFixedLength(10) // example: "PQRpBVWHow"
// # → digit (0-9), ? → letter, % → non-zero digit (1-9),
// ! → special character, * → letter or digit
f.Str().AlphaDigitsLike("###-???-***-!!!-%%%") // example: "391-lwe-11u-$&(-457"

```

#### Time

- `TimeRange(from, to)` samples from `[from, to)`. If the bounds represent the same instant, it returns `from` without drawing a random value. For spans wider than a `time.Duration`, the sampled offset is limited to that type's maximum.
- `DurationTo(to)` includes both 0 and the non-negative upper bound. It accepts `time.Duration(math.MaxInt64)` as the upper bound.
- `DurationRange(from, to)` includes both endpoints, including signed ranges that span zero and ranges with equal bounds.

```go
past30Years := time.Now().Add(-30 * 365 * 24 * time.Hour)
future30Years := time.Now().Add(30 * 365 * 24 * time.Hour)

f.Time().PastFuture() // example: 2022-01-08 12:24:06.622832978 +0900 JST

f.Time().PastFrom(past30Years) // example: 1995-05-25 20:49:02.288568665 +0900 JST m=-912941844.443213042

f.Time().Past() // example: 2002-10-09 19:18:57.246421312 +0900 JST m=-680185687.650174271

f.Time().FutureTo(future30Years) // example: 2045-03-13 10:18:07.04601675 +0900 JST m=+658635502.851367918

f.Time().Future() // example: 2041-07-25 21:11:12.119502619 +0900 JST m=+544021834.272691954

f.Time().TimeRange(past30Years, future30Years) // example: 2016-02-24 08:21:32.32422701 +0900 JST m=-258075587.937158531

f.Time().Duration() // example: 309679h21m56.609248762s

f.Time().DurationMilliSec() // example: 875.892572ms

f.Time().DurationMin() // example: 46m29.429733821s

f.Time().DurationHour() // example: 8h19m52.645864323s

f.Time().DurationTo(1 * time.Second) // example: 798.391093ms

f.Time().DurationRange(1*time.Second, 2*time.Second) // example: 1.818209421s


```

#### Slice

`ConvertToAnySlice` in `pkg/faker/common/util` returns `nil` if the size in bytes of the resulting `[]any` exceeds what an `int` can hold.

```go

f.Slice().IntElem([]int{1, 2, 3}) // example: 2

f.Slice().StrElem([]string{"foo", "bar", "bazz"}) // example: "foo"

```

#### Map

```go
simpleValues := map[any]any{
  "key1": "value1",
  "key2": "value2",
  "key3": "value3",
  "key4": "value4",
}

f.Map().KeyValue(simpleValues) // example: key4, value4

sliceValues := map[any][]any{
  1: {"value11", "value12"},
  2: {"value21", "value22"},
}

f.Map().KeySliceValue(sliceValues) // example: 1, [value11 value12]

```


## Global

Data generated regardless of locale.


### Barcode

```go
f.Barcode().EAN8() // example: "58594605"

f.Barcode().EAN13() // example: 5945059001019

f.Barcode().ISBN10() // example: 4509472889

f.Barcode().ISBN13() // example: 9787672549372

```

### Color

```go
f.Color().SafeName() // example: "silver"

f.Color().Name() // example: "Gainsboro"

f.Color().Hex() // example: "#0e457a"

f.Color().SafeHex() // example: "#ff3300"

f.Color().RGBAsNum() // example: 15, 247, 177

f.Color().RGBAsStr() // example: "161,181,228"

f.Color().RGBAsArr() // example: [98 35 65]

f.Color().RGBCSS() // example: "rgb(223,67,224)"

f.Color().RGBACSS() // example: "rgba(66,112,144,0.3)"

f.Color().HSLAsNum() // example: 153, 97, 56

f.Color().HSLAsStr() // example: "149,85,59"

f.Color().HSLAsArr() // example: [31 69 46]
```

### File

```go
f.File().MIMEType() // example: "application/widget"

f.File().Extension() // example: "tga"

destDir := "./tmp"
content := "Hello, World!"
returnFullPath := false
f.File().WriteWithText(destDir, content, "txt", returnFullPath)

srcFilePath := "./file/sample.txt"
f.File().CopyFrom(destDir, srcFilePath, "txt", returnFullPath)
```

### Image

`Binary`, `Base64`, and `Object` return an error for negative width or height. Their outputs in that case are `nil`, `""`, and `nil`, respectively.

```go
// Binary image data
binary, err := f.Image().Binary(100, 100, image.JPG)

// Base64-encoded image string
bs64Str, err := f.Image().Base64(100, 100, image.JPG)

// Returns an `image.Image` object usable directly in Go
obj, err := f.Image().Object(100, 100, image.JPG)

```

### Internet

`LocalIPv4()` includes both endpoints of an ascending IPv4 range configured in `LocalIPBlocks`. Equal or reversed endpoints produce a warning and return `0.0.0.0`.

`Slug` warns and returns an empty string if its variable word-count calculation or the size in bytes of its word slice exceeds what an `int` can hold.

```go
f.Internet().UserName() // example: ayla.prosacco

f.Internet().DomainWord() // example: klein

f.Internet().TLD() // example: com

f.Internet().DomainName() // example: gutkowski.info

f.Internet().Email() // example: charity.ziemann@mertz.net

f.Internet().Password(false) // example: XDb34186c6z76np12
f.Internet().Password(true) // example: 836a52'68?'S#12+5_31

f.Internet().IPv4() // example: 190.238.68.2

f.Internet().IPv6() // example: 112a:792e:884c:99e5:d7a0:2b2c:df2b:9c48

f.Internet().LocalIPv4() // example: 172.27.204.249

f.Internet().MACAddress() // example: 01:ED:77:9F:1C:E1

f.Internet().Slug(6, false) // example: voluptate-non-mollitia-sit-deleniti-vel

f.Internet().URL() // example: https://www.tremblay.info/deleniti-suscipit-corrupti-neque-ea-cum-odit

```

### Lorem

```go
f.Lorem().Word() // example: "qui"

// Returns a slice of strings with the specified count
f.Lorem().WordSliceFixedLength(5) // example: [consectetur quia reprehenderit est consectetur]

// Returns a random-length slice of strings up to the specified count
f.Lorem().WordSlice(5) // example: [nisi porro]

// Returns random words as a string up to the specified count
f.Lorem().Words(5) // example: "sint officia eveniet ut sint"

f.Lorem().SentenceFixedLength(5) // example: "Aut corrupti ullam delectus exercitationem."

f.Lorem().Sentence(5) // example: "Vel."

f.Lorem().SentenceSliceFixedLength(5, 5) // example: ["Quis." "Vitae et quisquam." "Earum." "Omnis." "Perferendis eius fugit voluptas qui."]

f.Lorem().SentenceSlice(5, 5) // example: ["Facilis." "Consequatur sed saepe necessitatibus et."]

f.Lorem().Sentences(5, 5) // example: "Voluptatem sed omnis vel repudiandae. Quo et. Sit optio ipsa beatae. Veritatis iusto."

f.Lorem().ParagraphSliceFixedLength(5, 5) // example:
// ["Et incidunt quia necessitatibus." "Porro ut ipsa nulla quos et dignissimos in." "Voluptas illo consectetur." "Illo." "Doloremque."" Eos placeat." "Nam nostrum sed necessitatibus voluptas provident est quibusdam saepe reprehenderit ut illum quae consequatur excepturi corporis illo voluptatum sint omnis magni qui adipisci voluptatem." "Sed vel veritatis dolores et voluptatum molestiae sequi aut." "Fugiat est ducimus et eos eligendi." "Omnis molestias dolorem animi sapiente voluptatem soluta nostrum qui reprehenderit." "Enim dolor aliquam mollitia beatae omnis autem sunt perspiciatis corrupti molestiae sunt sed qui id facilis laudantium ut eveniet." "Exercitationem quibusdam corporis alias porro vel." "Aut dolorum magni." "Voluptatem libero ipsa." "Eaque."]

f.Lorem().ParagraphSlice(5, 5) // example:
// ["Neque impedit inventore qui repellendus dolores nulla minima nulla ratione similique illum non asperiores error iusto." "Voluptatem soluta adipisci qui odio magnam fuga consequatur pariatur veniam aut quis ipsam quibusdam voluptatibus et sapiente." "Molestiae quaerat consectetur pariatur possimus." "Nisi et eum quia suscipit itaque magnam architecto porro ut earum vel possimus at commodi aliquid possimus est magni sit et molestias odit animi velit eos numquam animi voluptatum voluptatem." "Deserunt error id consequatur." "A quis." "Eius labore molestiae ut omnis." "Et nam." "Qui nobis aut. ""Consectetur eum aut non dolorem enim voluptas vitae." "Alias ullam voluptas est voluptatem dolore reprehenderit." "Voluptate qui possimus animi ut voluptatem quo asperiores." "Veritatis voluptatibus."]

f.Lorem().Paragraphs(5, 5) // example:
// "Veniam sed enim quidem blanditiis excepturi dicta molestias numquam enim. Nisi ipsum reiciendis vel voluptatum dolorum eum deleniti voluptas eum sed rem nulla."

```

### Medical

```go
f.Medical().BloodType() // example: "O"

f.Medical().BloodRhFactor() // example: "+"

f.Medical().BloodGroup() // example: "AB-"

```

### Payment

Each part of a custom IBAN format uses `a` for letters, `n` for digits, or `c` for alphanumeric characters, with a positive repeat count. The bank account portion (BBAN) must be 1 to 30 characters long. An invalid format produces a warning and returns an empty string. Keep the prefix within the length of the format.

```go
f.Payment().CreditCardType() // example: "Visa"

f.Payment().CreditCardNumber("") // example: "4024007142538"

f.Payment().CreditCardNumber("Visa") // example: "4532463395885642"

f.Payment().CreditCardNumberFormatted("Visa", "-") // example: "4597-9650-4195-3089"

f.Payment().CreditCardExpirationDate(true) // example: `time.Time`: 2026-05-31 17:44:02.496343249 +0900 JST m=+7520088.956891708

f.Payment().CreditCardExpirationDateString(true, "") // example: 04/27

f.Payment().CreditCardDetailsResult(true, f.Person().Name()) // example: `payment.CreditCardDetails`: &{MasterCard 2590375307974525 John Doe 05/28}

f.Payment().IBAN("", "") // example: "DO125R9578724012889910398673"

f.Payment().IBAN("DE", "") // example: "DE78970818524005997887"

f.Payment().SWIFTBICNumber() // example: "UBAIYK48"

```


### User Agent

```go
f.UserAgent().RandomUserAgent() // example: "Mozilla/5.0 (Windows NT 6.1) AppleWebKit/5342 (KHTML, like Gecko) Chrome/37.0.849.0 Mobile Safari/5342"

f.UserAgent().Chrome() // example: "Mozilla/5.0 (Macintosh; PPC Mac OS X 10_6_5) AppleWebKit/5312 (KHTML, like Gecko) Chrome/14.0.894.0 Mobile Safari/5312"

f.UserAgent().MSEdge() // example: "Mozilla/5.0 (Windows NT 6.0) AppleWebKit/535.2 (KHTML, like Gecko) Chrome/90.0.4664.61 Safari/535.2 Edg/90.01016.28"

f.UserAgent().Firefox() // example: "Mozilla/5.0 (X11; Linux i686; rv:7.0) Gecko/20101231 Firefox/36.0"

f.UserAgent().Safari() // example: "Mozilla/5.0 (Windows; U; Windows NT 5.1) AppleWebKit/534.12.5 (KHTML, like Gecko) Version/4.0 Safari/534.12.5"

f.UserAgent().Opera() // example: "Opera/8.25 (Windows NT 5.1; en-US) Presto/2.9.188 Version/10.00"

f.UserAgent().InternetExplorer() // example: "Mozilla/5.0 (compatible; MSIE 7.0; Windows 98; Win 9x 4.90; Trident/3.0)"

f.UserAgent().WindowsPlatformToken() // example: "Windows NT 6.1"

f.UserAgent().MacPlatformToken() // example: "Macintosh; Intel Mac OS X 10_7_3"

f.UserAgent().IOSMobileToken() // example: "iPhone; CPU iPhone OS 14_1 like Mac OS X"

f.UserAgent().LinuxPlatformToken() // example: "X11; Linux x86_64"

f.UserAgent().MacProcessor() // example: "Intel"

f.UserAgent().LinuxProcessor() // example: "x86_64"

```

## Locale

Data varies depending on the locale passed when creating the instance.

Supported locales are `en_US`, `ja_JP`, `de_DE`, `en_GB`, `fr_FR`, `en_CA`, `en_IN`.

### Locale-specific methods

The table lists the built-in provider for each group of methods and the accessor to use with a common `*faker.Faker`. A custom provider can expose the same methods by supplying the required data.

| Built-in locale | Common Faker accessor | Generation methods |
| --- | --- | --- |
| `ja_JP` | `Person().Kana()` | `FirstKanaNameMale()`, `FirstKanaNameFemale()`, `FirstKanaName()`, `LastKanaName()`, `MaleKanaName()`, `FemaleKanaName()`, `KanaName()` |
| `ja_JP` | `Address().Prefectures()` | `Prefecture()` |
| `ja_JP` | `Address().Wards()` | `WardSuffix()`, `WardName()`, `Ward()` |
| `ja_JP` | `Address().Areas()` | `AreaName()`, `AreaNumber()`, `Area()` |
| `ja_JP` | `Address().BuildingNames()` | `BuildingName()` |
| `ja_JP` | `Address().RoomNumbers()` | `RoomNumber()` |
| `ja_JP` | `Company().Prefixes()` | `CompanyPrefix()` |
| `en_US` | `Person().Titles()` | `TitleMale()`, `TitleFemale()`, `Title()` |
| `en_US` | `Person().NameSuffixes()` | `Suffix()` |
| `en_US` | `Address().CityPrefixes()` | `CityPrefix()` |
| `en_US` | `Address().StreetSuffixes()` | `StreetSuffix()` |
| `en_US` | `Company().EINs()` | `EINPrefix()`, `EIN()` |

When the locale is fixed, call the methods directly on the typed Faker.

```go
jp := faker.CreateJapanese()
fmt.Println(jp.Person().KanaName(), jp.Address().Prefecture())

us := faker.CreateUS()
fmt.Println(us.Company().EIN())
```

When configuration selects a provider at runtime, check for the feature on the common Faker. The accessor returns `(nil, false)` if the provider lacks any required data.

```go
locale := ja_JP.New()
f := faker.CreateWithLocale(locale)
if kana, ok := f.Person().Kana(); ok {
	fmt.Println(kana.KanaName())
}
```

`EIN()` generates a synthetic U.S. Employer Identification Number.

### Address

```go
f.Address().CitySuffix() // example: "land"
// example ja_JP: "村"

f.Address().CityName() // example: "Crona"
// example ja_JP: "日高"

f.Address().City() // example: "Fayside"
// example ja_JP: "天童市"

f.Address().StreetName() // example: "Mraz"

f.Address().Street() // example: "Considine Island"

f.Address().BuildingNumber() // example: "3114"

f.Address().SecondaryAddress() // example: "Suite 760"
// example ja_JP: "レジデンス加納8K号"

f.Address().StreetAddress() // example: "618 Lynch Apt. 42"

f.Address().Postcode() // example: "75602"
// example ja_JP: "6858030"

f.Address().StateAbbr() // example: "CA"

f.Address().State() // example: "Colorado"

f.Address().Address() // example:
// "0730 Gleason Apt. 34\n
// South West, NM 08956"
// example ja_JP: "334-7397  茨城県大仙町東区東夷川3-7-0"

f.Address().Country() // example: "United States Minor Outlying Islands"
// example ja_JP: "サウジアラビア"

f.Address().Latitude() // example: 54.617171

f.Address().Longitude() // example: 74.851822

f.Address().LocalCoordinates() // example: 82.130718, -121.140770

```

### Company

```go
f.Company().CompanyName() // example: "Reichel"
// example ja_JP: "山口"

f.Company().CompanySuffix() // example: "Group"
// example ja_JP: "有限会社"

f.Company().Name() // example: "Osinski-Schinner"
// example ja_JP: "株式会社 小林"
f.Company().JobTitleName() // example: "Telecommunications Equipment Installer"

f.Company().JobTitle() // example: "Airframe Mechanic"

```

### Person


```go
f.Person().FirstNameMale() // example: "Xzavier"
// example ja_JP: "直樹"

f.Person().FirstNameFemale() // example: "Stephany"
// example ja_JP: "真綾"

f.Person().FirstName() // example: "Ernesto"
// example ja_JP: "学"

f.Person().LastName() // example: "Hauck"
// example ja_JP: "桐山"

f.Person().MaleName() // example: "Charles Flatley"
// example ja_JP: "山口 康弘"

f.Person().FemaleName() // example: "Esther Rosenbaum"
// example ja_JP: "青山 あすか"

f.Person().Name() // example: "Gregory Braun III"
// example ja_JP: "佐藤 智也"

f.Person().SSN() // example: "733-20-4400"

```

## Global/Locale

### Phone Number

`PhoneNumber()` generates a domestic number for the selected locale. `E164PhoneNumber()` uses global data and can return a different country calling code.

```go
f.PhoneNumber().PhoneNumber() // example: "201-886-0269"
// example ja_JP: "090-1234-5678"

f.PhoneNumber().E164PhoneNumber() // example: "+27113456789"

f.PhoneNumber().IMEI() // example: "354809024498147"

```
