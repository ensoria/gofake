package company

import (
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/provider"
)

// Company provides methods for generating random company data.
//
// ランダムな会社データを生成するメソッドを提供する構造体。
type Company struct {
	rand     *core.Rand
	data     *provider.Companies
	callback *companyCallback
}

// New creates a new Company instance with the given random source and locale data.
//
// 指定されたランダムソースとロケールデータで新しいCompanyインスタンスを作成する。
func New(rand *core.Rand, localized *provider.Localized) *Company {
	c := &Company{rand: rand, data: localized.Companies}
	if c.data == nil {
		c.data = &provider.Companies{}
	}
	c.callback = &companyCallback{
		Company:         c,
		CompanyPrefixes: &CompanyPrefixes{company: c},
		EINGenerator:    &EINGenerator{company: c},
	}
	return c
}

// CompanyName returns a random company name from the locale data.
//
// ロケールデータからランダムな会社名を返す。
func (c *Company) CompanyName() string {
	if len(c.data.CompanyNames) == 0 {
		c.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return c.rand.Slice.StrElem(c.data.CompanyNames)

}

// CompanySuffix returns a random company name suffix.
//
// ランダムな会社名の接尾辞を返す。
func (c *Company) CompanySuffix() string {
	if len(c.data.CompanySuffixes) == 0 {
		c.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return c.rand.Slice.StrElem(c.data.CompanySuffixes)
}

// Name returns a randomly formatted company name using locale-specific formats.
//
// ロケール固有のフォーマットを使ってランダムにフォーマットされた会社名を返す。
func (c *Company) Name() string {
	if len(c.data.CompanyFormats) == 0 || c.data.CreateCompany == nil {
		c.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	format := c.rand.Slice.StrElem(c.data.CompanyFormats)
	nameData := c.data.CreateCompany(c.callback)
	return util.RenderTemplateWithReporter(format, nameData, c.rand.Reporter())

}

// JobTitleName returns a random job title name.
//
// ランダムな役職名を返す。
func (c *Company) JobTitleName() string {
	if len(c.data.JobTitleNames) == 0 {
		c.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return c.rand.Slice.StrElem(c.data.JobTitleNames)
}

// JobTitle returns a randomly formatted job title using locale-specific formats.
//
// ロケール固有のフォーマットを使ってランダムにフォーマットされた役職を返す。
func (c *Company) JobTitle() string {
	if len(c.data.JobTitleFormats) == 0 || c.data.CreateJobTitle == nil {
		c.rand.Reporter().UnavailableLocale(1)
		return ""
	}

	format := c.rand.Slice.StrElem(c.data.JobTitleFormats)
	nameData := c.data.CreateJobTitle(c.callback)
	return util.RenderTemplateWithReporter(format, nameData, c.rand.Reporter())
}
