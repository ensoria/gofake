package internet_test

import (
	"bytes"
	"encoding/binary"
	"log"
	"math"
	"math/rand"
	"net"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/generator/internet"
	"github.com/ensoria/gofake/pkg/faker/provider"
	"github.com/ensoria/gofake/pkg/faker/provider/global"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

var _ = Describe("Internet", func() {
	coreRand := core.NewRand(util.RandSeed())
	g := &provider.Global{
		Internets: global.CreateInternets(),
		Lorems:    global.CreateLorems(),
	}

	inet := internet.New(coreRand, g)

	It("samples LocalIPv4 from a custom range with 2³¹ addresses", func() {
		const seed = 42
		generator := internetWithLocalIPv4Range(core.NewRand(util.SeededRand(seed)), "0.0.0.0", "127.255.255.255")

		address := generator.LocalIPv4().To4()
		Expect(address).To(HaveLen(4))
		Expect(address[0]).To(BeNumerically("<=", 127))
	})

	DescribeTable("LocalIPv4 includes both ends of ranges crossing the signed boundary",
		func(from, to string, upperDraw int64) {
			source := rand.New(&scriptedRandSource{values: []int64{0, 0, 0, upperDraw}})
			generator := internetWithLocalIPv4Range(core.NewRand(source), from, to)

			Expect(generator.LocalIPv4().String()).To(Equal(from))
			Expect(generator.LocalIPv4().String()).To(Equal(to))
		},
		Entry("adjacent addresses", "127.255.255.255", "128.0.0.0", int64(1)<<32),
		Entry("full IPv4 range", "0.0.0.0", "255.255.255.255", int64(math.MaxUint32)),
	)

	DescribeTable("LocalIPv4 preserves seeded draws for ranges on one side of the signed boundary",
		func(from, to string) {
			const seed = 42
			source := util.SeededRand(seed)
			control := util.SeededRand(seed)
			generator := internetWithLocalIPv4Range(core.NewRand(source), from, to)
			lower := binary.BigEndian.Uint32(net.ParseIP(from).To4())
			upper := binary.BigEndian.Uint32(net.ParseIP(to).To4())

			control.Intn(1)
			expected := lower + uint32(control.Int31n(int32(upper-lower)+1))
			Expect(binary.BigEndian.Uint32(generator.LocalIPv4().To4())).To(Equal(expected))
			Expect(source.Int63()).To(Equal(control.Int63()))
		},
		Entry("below the boundary", "10.0.0.0", "10.255.255.255"),
		Entry("above the boundary", "192.168.0.0", "192.168.255.255"),
	)

	DescribeTable("LocalIPv4 warns about non-ascending ranges",
		func(from, to string) {
			const seed = 42
			var output bytes.Buffer
			reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
			source := util.SeededRand(seed)
			control := util.SeededRand(seed)
			generator := internetWithLocalIPv4Range(core.NewRandWithReporter(source, reporter), from, to)

			Expect(generator.LocalIPv4().String()).To(Equal("0.0.0.0"))
			Expect(output.String()).To(ContainSubstring("Invalid IPv4 range"))
			control.Intn(1)
			Expect(source.Int63()).To(Equal(control.Int63()))
		},
		Entry("descending across the boundary", "128.0.0.0", "127.255.255.255"),
		Entry("equal bounds", "192.168.1.1", "192.168.1.1"),
	)

	DescribeTable("derives hosts without apostrophes",
		func(lastName, expectedWord string) {
			const (
				domainSeed = 42
				tld        = "example"
			)
			data := global.New()
			data.Internets.LastNames = []string{lastName}
			data.Internets.TLD = []string{tld}
			data.Internets.UserNameFormats = []string{"alex"}
			data.Internets.URLFormats = []string{"https://{{.DomainName}}/"}
			generator := internet.New(core.NewRand(util.SeededRand(domainSeed)), data)
			host := expectedWord + "." + tld

			Expect(generator.DomainWord()).To(Equal(expectedWord))
			Expect(generator.DomainName()).To(Equal(host))
			Expect(generator.Email()).To(Equal("alex@" + host))
			Expect(generator.URL()).To(Equal("https://" + host + "/"))
		},
		Entry("straight apostrophe", "O'Reilly", "oreilly"),
		Entry("curly apostrophe", "D’Angelo", "dangelo"),
		Entry("plain surname", "Smith", "smith"),
	)

	Describe("Email", func() {

		It("UserName should return a user name", func() {
			r := inet.UserName()

			Expect(r).To(MatchRegexp(`^[a-z][a-z0-9._-]{2,}$`))

			testutil.Output("Internet.UserName", r)
		})

		It("DomainWord should return a domain word", func() {
			r := inet.DomainWord()

			Expect(r).To(MatchRegexp(`^[a-z]+$`))
			testutil.Output("Internet.DomainWord", r)
		})

		It("TLD should return a tld", func() {
			r := inet.TLD()

			testutil.Output("Internet.TLD", r)
		})

		It("DomainName should return a domain name", func() {
			r := inet.DomainName()
			Expect(r).To(MatchRegexp(`^[a-z][a-z0-9._-]*\.[a-z]+$`))
			testutil.Output("Internet.DomainName", r)
		})

		It("Email should return an email", func() {
			r := inet.Email()
			Expect(r).To(MatchRegexp(`^[a-z][a-z0-9._-]*@[a-z][a-z0-9._-]*\.[a-z]+$`))
			testutil.Output("Internet.Email", r)
		})

		It("Password without special chars should return alphanumeric string between 8 to 20 length", func() {
			r := inet.Password(false)
			Expect(r).To(MatchRegexp(`^[\d\w]{8,20}$`))
			testutil.Output("Internet.Password(false)", r)
		})

		It("Password with special chars should return a string between 8 to 20 length", func() {
			r := inet.Password(true)
			Expect(len(r)).To(BeNumerically(">=", 8))
			Expect(len(r)).To(BeNumerically("<=", 20))
			testutil.Output("Internet.Password(true)", r)
		})

		It("Password with special chars should contain at least one special char across multiple runs", func() {
			hasSpecial := false
			for i := 0; i < 50; i++ {
				r := inet.Password(true)
				if strings.ContainsAny(r, "!@#$%^&*()_+{}|:<>?-=[]\\;',./") {
					hasSpecial = true
					break
				}
			}
			Expect(hasSpecial).To(BeTrue())
		})
	})

	Describe("Slug", func() {
		const (
			slugSeed          = 42
			minimumVariance   = 60
			defaultSlug       = "at-illum-ut-est-sit-soluta"
			nextAfterDefault  = int64(7497468244883513247)
			nextAfterVariable = int64(3532963341805492868)
		)

		DescribeTable("rejects a size that would overflow",
			func(wordCount int, variable bool, expectedDraws int) {
				var output bytes.Buffer
				reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
				random := &scriptedRandSource{values: []int64{0}}
				generator := internet.New(core.NewRandWithReporter(rand.New(random), reporter), global.New())

				Expect(generator.Slug(wordCount, variable)).To(BeEmpty())
				Expect(output.String()).To(ContainSubstring("Slug word count is too large"))
				Expect(random.index).To(Equal(expectedDraws))
			},
			Entry("fixed word count overflows the allocation size", math.MaxInt, false, 0),
			Entry("variable word count overflows the multiplication", math.MaxInt/minimumVariance+1, true, 1),
		)

		DescribeTable("preserves seeded output and subsequent draws",
			func(wordCount int, variable bool, expected string, next int64) {
				source := util.SeededRand(slugSeed)
				generator := internet.New(core.NewRand(source), global.New())

				Expect(generator.Slug(wordCount, variable)).To(Equal(expected))
				Expect(source.Int63()).To(Equal(next))
			},
			Entry("zero word count uses the default", 0, false, defaultSlug, nextAfterDefault),
			Entry("negative word count uses the default", -1, false, defaultSlug, nextAfterDefault),
			Entry("ordinary variable word count", 6, true, "illum-ut-est-sit-soluta-nulla-numquam", nextAfterVariable),
		)

		It("should return hyphen-separated words", func() {
			r := inet.Slug(6, false)
			Expect(r).NotTo(BeEmpty())
			Expect(r).To(MatchRegexp(`^[a-z]+(-[a-z]+)*$`))
			testutil.Output("Internet.Slug", r)
		})

		It("should return the specified number of words when variableWordCount is false", func() {
			r := inet.Slug(3, false)
			parts := strings.Split(r, "-")
			Expect(parts).To(HaveLen(3))
		})

		It("should use default word count when nbWords is 0", func() {
			r := inet.Slug(0, false)
			parts := strings.Split(r, "-")
			Expect(parts).To(HaveLen(6))
		})

		It("should vary word count when variableWordCount is true", func() {
			// Run multiple times to verify it produces varying lengths
			counts := make(map[int]bool)
			for i := 0; i < 50; i++ {
				r := inet.Slug(6, true)
				parts := strings.Split(r, "-")
				counts[len(parts)] = true
			}
			// With variable word count, we should see more than one distinct length
			Expect(len(counts)).To(BeNumerically(">", 1))
		})
	})

	Describe("URL", func() {
		It("preserves seeded output and subsequent draws", func() {
			const seed = 42
			source := util.SeededRand(seed)
			generator := internet.New(core.NewRand(source), global.New())

			Expect(generator.URL()).To(Equal("http://www.collins.au/sit-soluta-nulla-numquam-nobis-sunt.html"))
			Expect(source.Int63()).To(Equal(int64(6784982874943501314)))
		})

		It("should return a valid URL", func() {
			r := inet.URL()
			Expect(r).To(MatchRegexp(`^https?://`))
			testutil.Output("Internet.URL", r)
		})

		It("should contain a domain name", func() {
			r := inet.URL()
			Expect(r).To(MatchRegexp(`https?://(www\.)?[a-z]+\.[a-z]+`))
		})
	})

	Describe("Network", func() {
		It("IPv4 should return a random ipv4 address", func() {
			r := inet.IPv4()
			Expect(r).To(MatchRegexp(`^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`))
		})

		It("LocalIPv4 should return a random local ipv4 address", func() {
			r := inet.LocalIPv4()
			Expect(r).To(MatchRegexp(`(^10\.)|(^172\.1[6-9]\.)|(^172\.2[0-9]\.)|(^172\.3[0-1]\.)|(^192\.168\.)`))
		})

		It("IPv6 should return a random ipv6 address", func() {
			r := inet.IPv6()
			Expect(r).To(MatchRegexp(`^([0-9a-fA-F]{0,4}:){7}[0-9a-fA-F]{0,4}$`))
		})

		It("MACAddress should return a random mac address", func() {
			r := inet.MACAddress()
			Expect(r).To(MatchRegexp(`^([0-9a-fA-F]{2}:){5}[0-9a-fA-F]{2}$`))
		})
	})
})

func internetWithLocalIPv4Range(source *core.Rand, from, to string) *internet.Internet {
	data := global.New()
	data.Internets.LocalIPBlocks = [][]string{{from, to}}
	return internet.New(source, data)
}

type scriptedRandSource struct {
	values []int64
	index  int
}

func (s *scriptedRandSource) Int63() int64 {
	value := s.values[s.index]
	s.index++
	return value
}

func (s *scriptedRandSource) Seed(_ int64) {
	s.index = 0
}
