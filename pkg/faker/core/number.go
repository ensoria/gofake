package core

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/ensoria/gofake/pkg/faker/common/log"
)

// RandNum provides methods for generating random numeric values.
// ランダムな数値を生成するメソッドを提供する構造体。
type RandNum struct {
	rand     *rand.Rand
	reporter *log.Reporter
}

type rangeNumber interface {
	int | int32 | int64 | float32 | float64
}

// NewRandNum creates a new RandNum instance with the given random source.
// 指定されたランダムソースで新しいRandNumインスタンスを作成する。
func NewRandNum(rand *rand.Rand) *RandNum {
	return &RandNum{
		rand:     rand,
		reporter: defaultReporter(),
	}
}

// IntBt returns a random integer between min and max (inclusive).
// It supports the full int range and returns 0 if min >= max.
// min以上max以下のランダムな整数を返す。maxは含まれる。
func (r *RandNum) IntBt(min int, max int) int {
	if !validNumericRange(min, max, r.reporter) {
		return 0
	}
	span := uint64(max) - uint64(min)
	if span < math.MaxInt {
		return min + r.rand.Intn(int(span)+1)
	}
	return int(uint64(min) + randomRangeOffset(r.rand, span))
}

// Int32Bt returns a random int32 between min and max (inclusive).
// It supports the full int32 range and returns 0 if min >= max.
// min以上max以下のランダムなint32を返す。maxは含まれる。
func (r *RandNum) Int32Bt(min int32, max int32) int32 {
	if !validNumericRange(min, max, r.reporter) {
		return 0
	}
	span := uint64(max) - uint64(min)
	if span < math.MaxInt32 {
		return min + r.rand.Int31n(int32(span)+1)
	}
	return int32(uint64(min) + randomRangeOffset(r.rand, span))
}

// Int64Bt returns a random int64 between min and max (inclusive).
// It supports the full int64 range and returns 0 if min >= max.
// min以上max以下のランダムなint64を返す。maxは含まれる。
func (r *RandNum) Int64Bt(min int64, max int64) int64 {
	if !validNumericRange(min, max, r.reporter) {
		return 0
	}
	span := uint64(max) - uint64(min)
	return int64(uint64(min) + randomRangeOffset(r.rand, span))
}

// Float32Bt returns a random float32 between min (inclusive) and max (exclusive).
// The result may approximate max but will never equal it.
// min以上max未満のランダムなfloat32を返す。maxの近似値になることはあるが、maxを返すことはない。
func (r *RandNum) Float32Bt(min float32, max float32) float32 {
	if !validNumericRange(min, max, r.reporter) {
		return 0
	}
	span := max - min
	return r.rand.Float32()*span + min
}

// Float64Bt returns a random float64 between min (inclusive) and max (exclusive).
// The result may approximate max but will never equal it.
// min以上max未満のランダムなfloat64を返す。maxの近似値になることはあるが、maxを返すことはない。
func (r *RandNum) Float64Bt(min float64, max float64) float64 {
	if !validNumericRange(min, max, r.reporter) {
		return 0
	}
	span := max - min
	return r.rand.Float64()*span + min
}

func validNumericRange[N rangeNumber](min, max N, reporter *log.Reporter) bool {
	if min >= max {
		reporter.WrongUsage(fmt.Sprintf("Invalid range: min=%v, max=%v", min, max), 2)
		return false
	}
	return true
}

// randomRangeOffset samples uniformly from 0 through maxOffset for integer
// and duration ranges.
func randomRangeOffset(source *rand.Rand, maxOffset uint64) uint64 {
	if maxOffset < math.MaxInt64 {
		return uint64(source.Int63n(int64(maxOffset) + 1))
	}
	// Wider ranges cover at least half the uint64 domain. Comparing the
	// draw to the upper bound also works when the count is 2^64.
	for {
		offset := source.Uint64()
		if offset <= maxOffset {
			return offset
		}
	}
}

// Int returns a non-negative pseudo-random int.
// 非負の疑似乱数intを返す。rand.Rand.Intのエイリアス。
func (r *RandNum) Int() int {
	return r.rand.Int()
}

// Intn returns a non-negative pseudo-random int in the half-open interval [0,n).
// [0,n)の範囲の非負の疑似乱数intを返す。rand.Rand.Intnのエイリアス。
func (r *RandNum) Intn(n int) int {
	return r.rand.Intn(n)
}

// Float64 returns a pseudo-random float64 in the half-open interval [0.0,1.0).
// [0.0,1.0)の範囲の疑似乱数float64を返す。rand.Rand.Float64のエイリアス。
func (r *RandNum) Float64() float64 {
	return r.rand.Float64()
}

// Float32 returns a pseudo-random float32 in the half-open interval [0.0,1.0).
// [0.0,1.0)の範囲の疑似乱数float32を返す。rand.Rand.Float32のエイリアス。
func (r *RandNum) Float32() float32 {
	return r.rand.Float32()
}
