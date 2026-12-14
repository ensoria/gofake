package person

import "github.com/ensoria/gofake/pkg/faker/common/util"

// KanaPerson generates given names and surnames in katakana.
type KanaPerson struct {
	person *Person
}

// Titles generates titles used with personal names.
type Titles struct {
	person *Person
}

// NameSuffixes generates suffixes used with personal names.
type NameSuffixes struct {
	person *Person
}

// The aliases keep the Person feature accessors available on the composed types.
type titles = Titles
type nameSuffixes = NameSuffixes

// personCallback exposes individual methods to provider callbacks even when
// only part of a feature's data is present.
type personCallback struct {
	*Person
	*KanaPerson
	*titles
	*nameSuffixes
}

// JapanesePerson combines the common person generator and kana names.
type JapanesePerson struct {
	*Person
	*KanaPerson
}

// NewJapanese wraps a person generator configured with Japanese locale data.
func NewJapanese(p *Person) *JapanesePerson {
	return &JapanesePerson{Person: p, KanaPerson: p.callback.KanaPerson}
}

// USPerson combines the common person generator, titles, and name suffixes.
type USPerson struct {
	*Person
	*titles
	*nameSuffixes
}

// NewUS wraps a person generator configured with US locale data.
func NewUS(p *Person) *USPerson {
	return &USPerson{Person: p, titles: p.callback.titles, nameSuffixes: p.callback.nameSuffixes}
}

// Kana returns the kana generator if data for all kana name methods is present.
func (p *Person) Kana() (*KanaPerson, bool) {
	kana := p.callback.KanaPerson
	if len(p.data.FirstKanaNameMales) == 0 || len(p.data.FirstKanaNameFemales) == 0 ||
		len(p.data.LastKanaNames) == 0 || !kana.supportsMaleKanaName() || !kana.supportsFemaleKanaName() {
		return nil, false
	}
	return kana, true
}

// Titles returns the title generator if both title lists are present.
func (p *Person) Titles() (*Titles, bool) {
	if len(p.data.TitleMales) == 0 || len(p.data.TitleFemales) == 0 {
		return nil, false
	}
	return p.callback.titles, true
}

// NameSuffixes returns the name suffix generator if suffixes are present.
func (p *Person) NameSuffixes() (*NameSuffixes, bool) {
	if len(p.data.Suffixes) == 0 {
		return nil, false
	}
	return p.callback.nameSuffixes, true
}

// FirstKanaNameMale returns a random male first name in katakana.
func (p *KanaPerson) FirstKanaNameMale() string {
	if len(p.person.data.FirstKanaNameMales) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return p.person.rand.Slice.StrElem(p.person.data.FirstKanaNameMales)
}

// FirstKanaNameFemale returns a random female first name in katakana.
func (p *KanaPerson) FirstKanaNameFemale() string {
	if len(p.person.data.FirstKanaNameFemales) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return p.person.rand.Slice.StrElem(p.person.data.FirstKanaNameFemales)
}

// FirstKanaName returns a random first name in katakana (male or female with equal probability).
func (p *KanaPerson) FirstKanaName() string {
	if len(p.person.data.FirstKanaNameFemales) == 0 || len(p.person.data.FirstKanaNameMales) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	if p.person.rand.Bool.Evenly() {
		return p.person.rand.Slice.StrElem(p.person.data.FirstKanaNameMales)
	}
	return p.person.rand.Slice.StrElem(p.person.data.FirstKanaNameFemales)
}

// LastKanaName returns a random last name in katakana.
func (p *KanaPerson) LastKanaName() string {
	if len(p.person.data.LastKanaNames) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	return p.person.rand.Slice.StrElem(p.person.data.LastKanaNames)
}

func (p *KanaPerson) supportsMaleKanaName() bool {
	return p.person.data != nil && len(p.person.data.MaleNameFormats) > 0 && p.person.data.CreateKanaNameMale != nil
}

func (p *KanaPerson) supportsFemaleKanaName() bool {
	return p.person.data != nil && len(p.person.data.FemaleNameFormats) > 0 && p.person.data.CreateKanaNameFemale != nil
}

// MaleKanaName returns a randomly formatted male full name in katakana.
// If the locale lacks a male name format or kana callback, it returns an empty
// string and logs a warning when a logger is configured.
func (p *KanaPerson) MaleKanaName() string {
	if !p.supportsMaleKanaName() {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	format := p.person.rand.Slice.StrElem(p.person.data.MaleNameFormats)
	nameData := p.person.data.CreateKanaNameMale(p)
	return util.RenderTemplateWithReporter(format, nameData, p.person.rand.Reporter())
}

// FemaleKanaName returns a randomly formatted female full name in katakana.
// If the locale lacks a female name format or kana callback, it returns an empty
// string and logs a warning when a logger is configured.
func (p *KanaPerson) FemaleKanaName() string {
	if !p.supportsFemaleKanaName() {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	format := p.person.rand.Slice.StrElem(p.person.data.FemaleNameFormats)
	nameData := p.person.data.CreateKanaNameFemale(p)
	return util.RenderTemplateWithReporter(format, nameData, p.person.rand.Reporter())
}

// KanaName returns a randomly formatted full name in katakana (male or female with equal probability).
// Both variants must have a name format and kana callback. Otherwise it returns an
// empty string and logs a warning when a logger is configured.
func (p *KanaPerson) KanaName() string {
	if !p.supportsMaleKanaName() || !p.supportsFemaleKanaName() {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	if p.person.rand.Bool.Evenly() {
		return p.MaleKanaName()
	}
	return p.FemaleKanaName()
}

// TitleMale returns a random male title.
func (p *Titles) TitleMale() string {
	if len(p.person.data.TitleMales) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return p.person.rand.Slice.StrElem(p.person.data.TitleMales)
}

// TitleFemale returns a random female title.
func (p *Titles) TitleFemale() string {
	if len(p.person.data.TitleFemales) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return p.person.rand.Slice.StrElem(p.person.data.TitleFemales)
}

// Title returns a random title (male or female with equal probability).
func (p *Titles) Title() string {
	if len(p.person.data.TitleFemales) == 0 || len(p.person.data.TitleMales) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	if p.person.rand.Bool.Evenly() {
		return p.person.rand.Slice.StrElem(p.person.data.TitleMales)
	}
	return p.person.rand.Slice.StrElem(p.person.data.TitleFemales)
}

// Suffix returns a random name suffix (e.g. Jr., PhD).
func (p *NameSuffixes) Suffix() string {
	if len(p.person.data.Suffixes) == 0 {
		p.person.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	return p.person.rand.Slice.StrElem(p.person.data.Suffixes)
}
