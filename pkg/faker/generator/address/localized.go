package address

import "github.com/ensoria/gofake/pkg/faker/common/util"

// Prefectures generates prefecture names.
type Prefectures struct {
	address *Address
}

// Wards generates ward names, suffixes, and formatted wards.
type Wards struct {
	address *Address
}

// Areas generates area names, numbers, and formatted areas.
type Areas struct {
	address *Address
}

// BuildingNames generates building names.
type BuildingNames struct {
	address *Address
}

// RoomNumbers generates room numbers.
type RoomNumbers struct {
	address *Address
}

// CityPrefixes generates city name prefixes.
type CityPrefixes struct {
	address *Address
}

// StreetSuffixes generates street name suffixes.
type StreetSuffixes struct {
	address *Address
}

// The aliases prevent embedded fields from hiding Address methods.
type commonAddress = Address
type prefectures = Prefectures
type wards = Wards
type areas = Areas
type buildingNames = BuildingNames
type roomNumbers = RoomNumbers
type cityPrefixes = CityPrefixes
type streetSuffixes = StreetSuffixes

// addressCallback exposes individual methods to provider callbacks even when
// only part of a feature's data is present.
type addressCallback struct {
	*commonAddress
	*prefectures
	*wards
	*areas
	*buildingNames
	*roomNumbers
	*cityPrefixes
	*streetSuffixes
}

// JapaneseAddress combines the common address generator with Japanese address features.
type JapaneseAddress struct {
	*commonAddress
	*prefectures
	*wards
	*areas
	*buildingNames
	*roomNumbers
}

// NewJapanese wraps an address generator configured with Japanese locale data.
func NewJapanese(a *Address) *JapaneseAddress {
	return &JapaneseAddress{
		commonAddress: a,
		prefectures:   a.callback.prefectures,
		wards:         a.callback.wards,
		areas:         a.callback.areas,
		buildingNames: a.callback.buildingNames,
		roomNumbers:   a.callback.roomNumbers,
	}
}

// USAddress combines the common address generator with city prefixes and street suffixes.
type USAddress struct {
	*commonAddress
	*cityPrefixes
	*streetSuffixes
}

// NewUS wraps an address generator configured with US locale data.
func NewUS(a *Address) *USAddress {
	return &USAddress{
		commonAddress:  a,
		cityPrefixes:   a.callback.cityPrefixes,
		streetSuffixes: a.callback.streetSuffixes,
	}
}

// Prefectures returns the prefecture generator if prefectures are present.
func (a *Address) Prefectures() (*Prefectures, bool) {
	if len(a.data.Prefectures) == 0 {
		return nil, false
	}
	return a.callback.prefectures, true
}

// Wards returns the ward generator if names, suffixes, formats, and the callback are present.
func (a *Address) Wards() (*Wards, bool) {
	if len(a.data.WardNames) == 0 || len(a.data.WardSuffixes) == 0 ||
		len(a.data.WardFormats) == 0 || a.data.CreateWard == nil {
		return nil, false
	}
	return a.callback.wards, true
}

// Areas returns the area generator if names, numbers, formats, and the callback are present.
func (a *Address) Areas() (*Areas, bool) {
	if len(a.data.AreaNames) == 0 || len(a.data.AreaNumbers) == 0 ||
		len(a.data.AreaFormats) == 0 || a.data.CreateArea == nil {
		return nil, false
	}
	return a.callback.areas, true
}

// BuildingNames returns the building name generator if building names are present.
func (a *Address) BuildingNames() (*BuildingNames, bool) {
	if len(a.data.BuildingNames) == 0 {
		return nil, false
	}
	return a.callback.buildingNames, true
}

// RoomNumbers returns the room number generator if room number formats are present.
func (a *Address) RoomNumbers() (*RoomNumbers, bool) {
	if len(a.data.RoomNumbers) == 0 {
		return nil, false
	}
	return a.callback.roomNumbers, true
}

// CityPrefixes returns the city prefix generator if city prefixes are present.
func (a *Address) CityPrefixes() (*CityPrefixes, bool) {
	if len(a.data.CityPrefixes) == 0 {
		return nil, false
	}
	return a.callback.cityPrefixes, true
}

// StreetSuffixes returns the street suffix generator if street suffixes are present.
func (a *Address) StreetSuffixes() (*StreetSuffixes, bool) {
	if len(a.data.StreetSuffixes) == 0 {
		return nil, false
	}
	return a.callback.streetSuffixes, true
}

// Prefecture returns a random prefecture name (for locales that have prefectures, e.g. ja_JP).
func (a *Prefectures) Prefecture() string {
	if len(a.address.data.Prefectures) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.Prefectures)
}

func (a *Wards) WardSuffix() string {
	if len(a.address.data.WardSuffixes) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.WardSuffixes)
}

// WardName returns a random ward name.
func (a *Wards) WardName() string {
	if len(a.address.data.WardNames) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.WardNames)
}

// Ward returns a randomly formatted ward name using locale-specific formats.
func (a *Wards) Ward() string {
	if len(a.address.data.WardFormats) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	format := a.address.rand.Slice.StrElem(a.address.data.WardFormats)
	wardData := a.address.data.CreateWard(a.address.callback)
	return util.RenderTemplateWithReporter(format, wardData, a.address.rand.Reporter())
}

// AreaName returns a random area/town name.
func (a *Areas) AreaName() string {
	if len(a.address.data.AreaNames) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.AreaNames)
}

func (a *Areas) AreaNumber() string {
	if len(a.address.data.AreaNumbers) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	format := a.address.rand.Slice.StrElem(a.address.data.AreaNumbers)
	return a.address.rand.Str.AlphaDigitsLike(format)
}

// Area returns a randomly formatted area name using locale-specific formats.
func (a *Areas) Area() string {
	if len(a.address.data.AreaFormats) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	format := a.address.rand.Slice.StrElem(a.address.data.AreaFormats)
	areaData := a.address.data.CreateArea(a.address.callback)
	return util.RenderTemplateWithReporter(format, areaData, a.address.rand.Reporter())

}

// BuildingName returns a random building name.
func (a *BuildingNames) BuildingName() string {
	if len(a.address.data.BuildingNames) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.BuildingNames)
}

// RoomNumber returns a random room number.
func (a *RoomNumbers) RoomNumber() string {
	if len(a.address.data.RoomNumbers) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	format := a.address.rand.Slice.StrElem(a.address.data.RoomNumbers)
	return a.address.rand.Str.AlphaDigitsLike(format)
}

// CityPrefix returns a random city prefix.
func (a *CityPrefixes) CityPrefix() string {
	if len(a.address.data.CityPrefixes) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.CityPrefixes)
}

// StreetSuffix returns a random street suffix.
// Example: "Avenue"
func (a *StreetSuffixes) StreetSuffix() string {
	if len(a.address.data.StreetSuffixes) == 0 {
		a.address.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return a.address.rand.Slice.StrElem(a.address.data.StreetSuffixes)
}
