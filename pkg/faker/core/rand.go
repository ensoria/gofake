package core

import (
	"math/rand"

	"github.com/ensoria/gofake/pkg/faker/common/log"
)

// Rand aggregates all random value generators.
// すべてのランダム値ジェネレーターを集約する構造体。
type Rand struct {
	Str   *RandStr
	Num   *RandNum
	Bool  *RandBool
	Slice *RandSlice
	Map   *RandMap
	Time  *RandTime

	reporter *log.Reporter
}

// NewRand creates a new Rand instance with the given random source.
// 指定されたランダムソースで新しいRandインスタンスを作成する。
func NewRand(rand *rand.Rand) *Rand {
	return NewRandWithReporter(rand, defaultReporter())
}

// NewRandWithReporter creates a set of generators sharing a random source and reporter.
func NewRandWithReporter(rand *rand.Rand, reporter *log.Reporter) *Rand {
	return &Rand{
		Str:      &RandStr{rand: rand, reporter: reporter},
		Num:      &RandNum{rand: rand, reporter: reporter},
		Bool:     &RandBool{rand: rand, reporter: reporter},
		Slice:    &RandSlice{rand: rand, reporter: reporter},
		Map:      NewRandMap(rand),
		Time:     &RandTime{rand: rand, reporter: reporter},
		reporter: reporter,
	}
}

// Reporter returns the reporter shared by these generators.
func (r *Rand) Reporter() *log.Reporter {
	return r.reporter
}

func defaultReporter() *log.Reporter {
	return log.NewReporter(log.DefaultLogger(), nil)
}
