package log_test

import (
	"bytes"
	"io"
	"log"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/ensoria/gofake/pkg/faker"
	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
)

var _ = Describe("Faker logging", func() {
	BeforeEach(func() {
		DeferCleanup(fakerlog.SetLogger, fakerlog.DefaultLogger())
	})

	It("uses the current default logger for package functions", func() {
		var first, second bytes.Buffer
		fakerlog.SetLogger(log.New(&first, "", 0))
		logWarning()
		fakerlog.SetLogger(log.New(&second, "", 0))
		fakerlog.GeneralError("second message", 1)

		Expect(first.String()).To(MatchRegexp(`first message.* at \[.*log_test.go\]: line \[[1-9][0-9]*\]: called: \[.*\.logWarning\]`))
		Expect(first.String()).NotTo(ContainSubstring("second message"))
		Expect(second.String()).To(ContainSubstring("second message"))
		Expect(second.String()).NotTo(ContainSubstring("first message"))
	})

	It("logs a message even when caller information is unavailable", func() {
		var output bytes.Buffer
		fakerlog.SetLogger(log.New(&output, "", 0))
		fakerlog.GeneralError("missing caller", 10_000)
		Expect(output.String()).To(ContainSubstring("missing caller"))
	})

	It("can change the default while creating and using independent Fakers", func() {
		const (
			workers    = 6
			iterations = 30
		)
		defaultLogger := log.New(io.Discard, "", 0)
		var outputs [workers]bytes.Buffer
		var wg sync.WaitGroup
		start := make(chan struct{})

		wg.Go(func() {
			<-start
			for range iterations * workers {
				fakerlog.SetLogger(defaultLogger)
				fakerlog.SetLogger(nil)
			}
		})
		for worker := range outputs {
			wg.Go(func() {
				<-start
				logger := log.New(&outputs[worker], "", 0)
				for range iterations {
					faker.CreateWithSeed(int64(worker)).Bool().WeightedToTrue(-1)
					f := faker.CreateWithSeed(int64(worker), faker.WithLogger(logger))
					f.Bool().WeightedToTrue(-1)
				}
			})
		}
		close(start)
		wg.Wait()

		for _, output := range outputs {
			Expect(bytes.Count(output.Bytes(), []byte("Invalid weight"))).To(Equal(iterations))
		}
	})
})

func logWarning() {
	fakerlog.WrongUsage("first message", 1)
}
