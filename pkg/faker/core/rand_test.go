package core_test

import (
	"bytes"
	"log"
	"math/rand"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
	"github.com/ensoria/gofake/pkg/faker/core"
)

var _ = Describe("Core generator logging", func() {
	It("captures the default for aggregate and standalone constructors", func() {
		DeferCleanup(fakerlog.SetLogger, fakerlog.DefaultLogger())
		var first, second bytes.Buffer
		fakerlog.SetLogger(log.New(&first, "", 0))
		source := rand.New(rand.NewSource(42))
		coreRand := core.NewRand(source)
		boolRand := core.NewRandBool(source)
		numRand := core.NewRandNum(source)
		sliceRand := core.NewRandSlice(source)
		strRand := core.NewRandStr(source)
		timeRand := core.NewRandTime(source)
		fakerlog.SetLogger(log.New(&second, "", 0))

		coreRand.Bool.WeightedToTrue(-1)
		boolRand.WeightedToTrue(-2)
		numRand.IntBt(2, 1)
		sliceRand.StrElem(nil)
		strRand.AlphaFixedLength(-1)
		timeRand.TimeRange(time.Unix(10, 0), time.Unix(0, 0))
		Expect(bytes.Count(first.Bytes(), []byte("might-be-wrong-usage"))).To(Equal(6))
		Expect(second.String()).To(BeEmpty())
	})
})
