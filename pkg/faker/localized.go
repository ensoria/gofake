package faker

import (
	"github.com/ensoria/gofake/pkg/faker/generator/address"
	"github.com/ensoria/gofake/pkg/faker/generator/company"
	"github.com/ensoria/gofake/pkg/faker/generator/person"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/en_US"
	"github.com/ensoria/gofake/pkg/faker/provider/locale/ja_JP"
)

// JapaneseFaker exposes the common generators and features provided by ja_JP.
type JapaneseFaker struct {
	*Faker
	person  *person.JapanesePerson
	address *address.JapaneseAddress
	company *company.JapaneseCompany
}

// CreateJapanese creates a Faker with Japanese locale data.
func CreateJapanese(opts ...Option) *JapaneseFaker {
	return japaneseFaker(CreateWithLocale(ja_JP.New(), opts...))
}

// CreateJapaneseWithSeed creates a Japanese Faker with a fixed seed.
func CreateJapaneseWithSeed(seed int64, opts ...Option) *JapaneseFaker {
	return japaneseFaker(CreateWithLocaleAndSeed(ja_JP.New(), seed, opts...))
}

func japaneseFaker(f *Faker) *JapaneseFaker {
	return &JapaneseFaker{
		Faker:   f,
		person:  person.NewJapanese(f.Person()),
		address: address.NewJapanese(f.Address()),
		company: company.NewJapanese(f.Company()),
	}
}

// Person returns the Japanese person generator.
func (f *JapaneseFaker) Person() *person.JapanesePerson {
	return f.person
}

// Address returns the Japanese address generator.
func (f *JapaneseFaker) Address() *address.JapaneseAddress {
	return f.address
}

// Company returns the Japanese company generator.
func (f *JapaneseFaker) Company() *company.JapaneseCompany {
	return f.company
}

// USFaker exposes the common generators and features provided by en_US.
type USFaker struct {
	*Faker
	person  *person.USPerson
	address *address.USAddress
	company *company.USCompany
}

// CreateUS creates a Faker with US locale data.
func CreateUS(opts ...Option) *USFaker {
	return usFaker(CreateWithLocale(en_US.New(), opts...))
}

// CreateUSWithSeed creates a US Faker with a fixed seed.
func CreateUSWithSeed(seed int64, opts ...Option) *USFaker {
	return usFaker(CreateWithLocaleAndSeed(en_US.New(), seed, opts...))
}

func usFaker(f *Faker) *USFaker {
	return &USFaker{
		Faker:   f,
		person:  person.NewUS(f.Person()),
		address: address.NewUS(f.Address()),
		company: company.NewUS(f.Company()),
	}
}

// Person returns the US person generator.
func (f *USFaker) Person() *person.USPerson {
	return f.person
}

// Address returns the US address generator.
func (f *USFaker) Address() *address.USAddress {
	return f.address
}

// Company returns the US company generator.
func (f *USFaker) Company() *company.USCompany {
	return f.company
}
