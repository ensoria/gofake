package core_test

import (
	"bytes"
	"log"
	"math"
	"math/rand"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/common/util"
	"github.com/ensoria/gofake/pkg/faker/core"
	"github.com/ensoria/gofake/pkg/faker/testutil"
)

var _ = Describe("Tests for random time functions", func() {
	randTime := core.NewRandTime(util.RandSeed())

	past30Years := time.Now().Add(-30 * 365 * 24 * time.Hour)
	future30Years := time.Now().Add(30 * 365 * 24 * time.Hour)

	Describe("PastFuture", func() {
		It("should return any random past/future time", func() {
			r := randTime.PastFuture()

			Expect(r).To(BeTemporally(">=", past30Years))
			Expect(r).To(BeTemporally("<=", future30Years))
		})
	})

	Describe("PastFrom", func() {
		It("should return any random past time from the given time", func() {
			r := randTime.PastFrom(past30Years)

			Expect(r).To(BeTemporally(">=", past30Years))
			Expect(r).To(BeTemporally("<=", time.Now()))
		})
	})

	Describe("Past", func() {
		It("should return any random past time", func() {
			r := randTime.Past()

			Expect(r).To(BeTemporally(">=", past30Years))
		})
	})

	Describe("FutureTo", func() {
		It("should return any random future time to the given time", func() {
			r := randTime.FutureTo(future30Years)

			Expect(r).To(BeTemporally(">=", time.Now()))
			Expect(r).To(BeTemporally("<=", future30Years))
		})
	})

	Describe("Future", func() {
		It("should return any random future time", func() {
			r := randTime.Future()

			Expect(r).To(BeTemporally("<=", future30Years))
		})
	})

	Describe("TimeRange", func() {
		It("should return any random time in the given range", func() {
			r := randTime.TimeRange(past30Years, future30Years)

			Expect(r).To(BeTemporally(">=", past30Years))
			Expect(r).To(BeTemporally("<=", future30Years))
		})

		from := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
		const jstOffsetSeconds = 9 * 60 * 60
		DescribeTable("returns the starting time when both bounds represent the same instant",
			func(to time.Time) {
				const seed = 42
				var output bytes.Buffer
				source := util.SeededRand(seed)
				control := util.SeededRand(seed)
				reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
				generator := core.NewRandWithReporter(source, reporter).Time

				Expect(generator.TimeRange(from, to)).To(Equal(from))
				Expect(source.Int63()).To(Equal(control.Int63()))
				Expect(output.String()).To(BeEmpty())
			},
			Entry("the same time value", from),
			Entry("an equivalent time in another zone", from.In(time.FixedZone("JST", jstOffsetSeconds))),
		)
	})

	Describe("Duration", func() {
		It("should return any random duration", func() {
			r := randTime.Duration()

			testutil.Output("RandTime.Duration", r)
		})
	})

	Describe("DurationMilliSec", func() {
		It("should return any random duration in milliseconds", func() {
			r := randTime.DurationMilliSec()

			testutil.Output("RandTime.DurationMilliSec", r)
		})
	})

	Describe("DurationSec", func() {
		It("should return any random duration in seconds", func() {
			r := randTime.DurationSec()

			testutil.Output("RandTime.DurationSec", r)
		})
	})

	Describe("DurationMin", func() {
		It("should return any random duration in minutes", func() {
			r := randTime.DurationMin()

			testutil.Output("RandTime.DurationMin", r)
		})
	})

	Describe("DurationHour", func() {
		It("should return any random duration in hours", func() {
			r := randTime.DurationHour()

			testutil.Output("RandTime.DurationHour", r)
		})
	})

	Describe("DurationTo", func() {
		It("should return any random duration to the given time", func() {
			r := randTime.DurationTo(1 * time.Second)

			Expect(r).To(BeNumerically("<=", 1*time.Second))
		})

		It("includes both endpoints when the upper bound is the maximum duration", func() {
			const limit = time.Duration(math.MaxInt64)
			generator := core.NewRandTime(rand.New(&maxInt63OnceSource{}))

			Expect(generator.DurationTo(limit)).To(Equal(limit))
			Expect(generator.DurationTo(limit)).To(BeZero())
		})
	})

	Describe("DurationRange", func() {
		It("should return any random duration in the given range", func() {
			r := randTime.DurationRange(1*time.Second, 2*time.Second)

			Expect(r).To(BeNumerically(">=", 1*time.Second))
			Expect(r).To(BeNumerically("<=", 2*time.Second))
		})

		DescribeTable("includes both bounds in wide ranges",
			func(from, to time.Duration) {
				generator := core.NewRandTime(rangeEndpointRand(int64(from), int64(to)))
				Expect(generator.DurationRange(from, to)).To(Equal(from))
				Expect(generator.DurationRange(from, to)).To(Equal(to))
			},
			Entry("zero to max", time.Duration(0), time.Duration(math.MaxInt64)),
			Entry("min to a positive bound", time.Duration(math.MinInt64), time.Duration(1)),
			Entry("full range", time.Duration(math.MinInt64), time.Duration(math.MaxInt64)),
		)

		DescribeTable("preserves seeded draws for ordinary ranges",
			func(from, to time.Duration) {
				const seed = 42
				source := util.SeededRand(seed)
				control := util.SeededRand(seed)
				generator := core.NewRandTime(source)

				Expect(generator.DurationRange(from, to)).To(Equal(from + time.Duration(control.Int63n(int64(to-from)+1))))
				Expect(source.Int63()).To(Equal(control.Int63()))
			},
			Entry("crosses zero", -time.Second, 2*time.Second),
			Entry("equal bounds", time.Second, time.Second),
		)

		It("warns about reversed bounds without drawing", func() {
			const seed = 42
			var output bytes.Buffer
			source := util.SeededRand(seed)
			reporter := fakerlog.NewReporter(log.New(&output, "", 0), nil)
			generator := core.NewRandWithReporter(source, reporter).Time

			Expect(generator.DurationRange(2*time.Second, time.Second)).To(BeZero())
			Expect(output.String()).To(ContainSubstring("Invalid range"))
			Expect(source.Int63()).To(Equal(util.SeededRand(seed).Int63()))
		})
	})
})

type maxInt63OnceSource struct {
	drawn bool
}

func (s *maxInt63OnceSource) Int63() int64 {
	if s.drawn {
		return 0
	}
	s.drawn = true
	return math.MaxInt64
}

func (s *maxInt63OnceSource) Seed(_ int64) {
	s.drawn = false
}
