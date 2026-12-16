package core_test

import (
	"bytes"
	"log"
	"math"
	"math/rand"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
)

var _ = Describe("Tests for random number functions", func() {
	randNum := core.NewRandNum(util.RandSeed())
	Describe("IntBt", func() {
		It("should return int value in given range", func() {
			r := randNum.IntBt(1, 10)
			Expect(r).To(BeNumerically(">=", 1))
			Expect(r).To(BeNumerically("<=", 10))
		})
	})

	Describe("Float32Bt", func() {
		It("should return float value in given range", func() {
			r := randNum.Float32Bt(1.0, 2.0)
			Expect(r).To(BeNumerically(">", 1.0))
			Expect(r).To(BeNumerically("<", 2.0))
		})
	})

	DescribeTable("IntBt includes both bounds in wide ranges",
		func(min, max int) {
			expectIntegerBounds(min, max, (*core.RandNum).IntBt)
		},
		Entry("zero to max", 0, math.MaxInt),
		Entry("min to a positive bound", math.MinInt, 1),
		Entry("full range", math.MinInt, math.MaxInt),
	)

	DescribeTable("Int32Bt includes both bounds in wide ranges",
		func(min, max int32) {
			expectIntegerBounds(min, max, (*core.RandNum).Int32Bt)
		},
		Entry("zero to max", int32(0), int32(math.MaxInt32)),
		Entry("min to a positive bound", int32(math.MinInt32), int32(1)),
		Entry("full range", int32(math.MinInt32), int32(math.MaxInt32)),
	)

	DescribeTable("Int64Bt includes both bounds in wide ranges",
		func(min, max int64) {
			expectIntegerBounds(min, max, (*core.RandNum).Int64Bt)
		},
		Entry("zero to max", int64(0), int64(math.MaxInt64)),
		Entry("min to a positive bound", int64(math.MinInt64), int64(1)),
		Entry("full range", int64(math.MinInt64), int64(math.MaxInt64)),
	)

	It("preserves seeded draws for ordinary integer ranges", func() {
		const (
			seed = 42
			min  = -12
			max  = 34
			size = max - min + 1
		)
		source := util.SeededRand(seed)
		control := util.SeededRand(seed)
		generator := core.NewRandNum(source)

		Expect(generator.IntBt(min, max)).To(Equal(min + control.Intn(size)))
		Expect(generator.Int64Bt(min, max)).To(Equal(int64(min) + control.Int63n(size)))
		Expect(generator.Int32Bt(min, max)).To(Equal(int32(min) + control.Int31n(size)))
		Expect(source.Int63()).To(Equal(control.Int63()))
	})

	It("warns about reversed and equal integer bounds without drawing", func() {
		const seed = 42
		var output bytes.Buffer
		source := util.SeededRand(seed)
		reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
		generator := core.NewRandWithReporter(source, reporter).Num

		Expect(generator.IntBt(2, 1)).To(BeZero())
		Expect(generator.Int32Bt(3, 2)).To(BeZero())
		Expect(generator.Int64Bt(4, 3)).To(BeZero())
		Expect(generator.Int64Bt(4, 4)).To(BeZero())
		Expect(output.String()).To(ContainSubstring("Invalid range: min=2, max=1"))
		Expect(output.String()).To(ContainSubstring("Invalid range: min=3, max=2"))
		Expect(output.String()).To(ContainSubstring("Invalid range: min=4, max=3"))
		Expect(output.String()).To(ContainSubstring("Invalid range: min=4, max=4"))
		Expect(source.Int63()).To(Equal(util.SeededRand(seed).Int63()))
	})
})

func expectIntegerBounds[N int | int32 | int64](min, max N, sample func(*core.RandNum, N, N) N) {
	GinkgoHelper()
	generator := core.NewRandNum(rangeEndpointRand(int64(min), int64(max)))
	Expect(sample(generator, min, max)).To(Equal(min))
	Expect(sample(generator, min, max)).To(Equal(max))
}

func rangeEndpointRand(min, max int64) *rand.Rand {
	span := uint64(max) - uint64(min)
	values := []uint64{0, span}
	if span >= math.MaxInt64 && span < math.MaxUint64 {
		// A wide range that is smaller than the full domain must reject this first draw.
		values = []uint64{span + 1, 0, span}
	}
	return rand.New(&rangeEndpointSource{values: values})
}

type rangeEndpointSource struct {
	values []uint64
	index  int
}

func (s *rangeEndpointSource) Int63() int64 {
	return int64(s.Uint64() & math.MaxInt64)
}

func (s *rangeEndpointSource) Uint64() uint64 {
	value := s.values[s.index]
	s.index++
	return value
}

func (s *rangeEndpointSource) Seed(_ int64) {
	s.index = 0
}
