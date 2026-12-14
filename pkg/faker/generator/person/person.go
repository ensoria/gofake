package person

import (
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/provider"
)

// Person provides methods for generating random person data.
//
// ランダムな人物データを生成するメソッドを提供する構造体。
type Person struct {
	rand     *core.Rand
	data     *provider.People
	callback *personCallback
}

// New creates a new Person instance with the given random source and locale data.
//
// 指定されたランダムソースとロケールデータで新しいPersonインスタンスを作成する。
func New(rand *core.Rand, localized *provider.Localized) *Person {
	p := &Person{rand: rand, data: localized.People}
	if p.data == nil {
		p.data = &provider.People{}
	}
	p.callback = &personCallback{
		Person:       p,
		KanaPerson:   &KanaPerson{person: p},
		titles:       &Titles{person: p},
		nameSuffixes: &NameSuffixes{person: p},
	}
	return p
}

// FirstNameMale returns a random male first name.
//
// ランダムな男性のファーストネームを返す。
func (p *Person) FirstNameMale() string {
	if len(p.data.FirstNameMales) == 0 {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return p.rand.Slice.StrElem(p.data.FirstNameMales)
}

// FirstNameFemale returns a random female first name.
//
// ランダムな女性のファーストネームを返す。
func (p *Person) FirstNameFemale() string {
	if len(p.data.FirstNameFemales) == 0 {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return p.rand.Slice.StrElem(p.data.FirstNameFemales)
}

// FirstName returns a random first name (male or female with equal probability).
//
// ランダムなファーストネームを返す（男女等確率）。
func (p *Person) FirstName() string {
	if len(p.data.FirstNameFemales) == 0 || len(p.data.FirstNameMales) == 0 {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	if p.rand.Bool.Evenly() {
		return p.rand.Slice.StrElem(p.data.FirstNameMales)
	}
	return p.rand.Slice.StrElem(p.data.FirstNameFemales)
}

// LastName returns a random last name.
//
// ランダムなラストネームを返す。
func (p *Person) LastName() string {
	if len(p.data.LastNames) == 0 {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	return p.rand.Slice.StrElem(p.data.LastNames)
}

// MaleName returns a randomly formatted male full name using locale-specific formats.
//
// ロケール固有のフォーマットを使ってランダムにフォーマットされた男性のフルネームを返す。
func (p *Person) MaleName() string {
	if len(p.data.MaleNameFormats) == 0 || p.data.CreateNameMale == nil {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	format := p.rand.Slice.StrElem(p.data.MaleNameFormats)
	nameData := p.data.CreateNameMale(p.callback)
	return util.RenderTemplateWithReporter(format, nameData, p.rand.Reporter())
}

// FemaleName returns a randomly formatted female full name using locale-specific formats.
//
// ロケール固有のフォーマットを使ってランダムにフォーマットされた女性のフルネームを返す。
func (p *Person) FemaleName() string {
	if len(p.data.FemaleNameFormats) == 0 || p.data.CreateNameFemale == nil {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	format := p.rand.Slice.StrElem(p.data.FemaleNameFormats)
	nameData := p.data.CreateNameFemale(p.callback)
	return util.RenderTemplateWithReporter(format, nameData, p.rand.Reporter())
}

// Name returns a randomly formatted full name (male or female with equal probability).
//
// ランダムにフォーマットされたフルネームを返す（男女等確率）。
func (p *Person) Name() string {
	if len(p.data.MaleNameFormats) == 0 || len(p.data.FemaleNameFormats) == 0 ||
		p.data.CreateNameMale == nil || p.data.CreateNameFemale == nil {
		p.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	if p.rand.Bool.Evenly() {
		return p.MaleName()
	}
	return p.FemaleName()
}

// SSN returns a random Social Security Number.
//
// ランダムな社会保障番号を返す。
func (p *Person) SSN() string {
	return p.rand.Str.AlphaDigitsLike("###-##-####")
}
