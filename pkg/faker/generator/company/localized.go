package company

import "fmt"

// CompanyPrefixes generates company name prefixes.
type CompanyPrefixes struct {
	company *Company
}

// EINGenerator generates synthetic US Employer Identification Numbers and their prefixes.
type EINGenerator struct {
	company *Company
}

// companyCallback combines common and locale-specific methods for provider callbacks.
type companyCallback struct {
	*Company
	*CompanyPrefixes
	*EINGenerator
}

// JapaneseCompany combines the common company generator and company prefixes.
type JapaneseCompany struct {
	*Company
	*CompanyPrefixes
}

// NewJapanese wraps a company generator configured with Japanese locale data.
func NewJapanese(c *Company) *JapaneseCompany {
	return &JapaneseCompany{Company: c, CompanyPrefixes: c.callback.CompanyPrefixes}
}

// USCompany combines the common company generator and EIN generation.
type USCompany struct {
	*Company
	*EINGenerator
}

// NewUS wraps a company generator configured with US locale data.
func NewUS(c *Company) *USCompany {
	return &USCompany{Company: c, EINGenerator: c.callback.EINGenerator}
}

// Prefixes returns the company prefix generator if prefixes are present.
func (c *Company) Prefixes() (*CompanyPrefixes, bool) {
	if len(c.data.CompanyPrefixes) == 0 {
		return nil, false
	}
	return c.callback.CompanyPrefixes, true
}

// EINs returns the EIN generator if EIN prefixes are present.
func (c *Company) EINs() (*EINGenerator, bool) {
	if len(c.data.EINPrefixes) == 0 {
		return nil, false
	}
	return c.callback.EINGenerator, true
}

// CompanyPrefix returns a random company name prefix.
func (c *CompanyPrefixes) CompanyPrefix() string {
	if len(c.company.data.CompanyPrefixes) == 0 {
		c.company.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return c.company.rand.Slice.StrElem(c.company.data.CompanyPrefixes)
}

// EINPrefix returns a random EIN (Employer Identification Number) prefix.
func (c *EINGenerator) EINPrefix() string {
	if len(c.company.data.EINPrefixes) == 0 {
		c.company.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	return c.company.rand.Slice.StrElem(c.company.data.EINPrefixes)
}

// EIN returns a synthetic U.S. Employer Identification Number in XX-XXXXXXX format.
// If the locale has no EIN prefixes, it returns an empty string and logs a warning
// when a logger is configured.
func (c *EINGenerator) EIN() string {
	if c.company.data == nil || len(c.company.data.EINPrefixes) == 0 {
		c.company.rand.Reporter().UnavailableLocale(1)
		return ""
	}
	prefix := c.EINPrefix()
	suffixNum := c.company.rand.Num.Int64Bt(0, 9999999)
	return prefix + "-" + fmt.Sprintf("%07d", suffixNum)
}
