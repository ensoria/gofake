package faker

import (
	"log"

	fakerlog "github.com/ensoria/gofake/pkg/faker/common/log"
)

type options struct {
	logger             *log.Logger
	renderErrorHandler func(error)
}

// Option configures a Faker at construction time.
type Option func(*options)

// WithLogger overrides the default logger for this Faker. Pass nil to disable logging.
func WithLogger(logger *log.Logger) Option {
	return func(opts *options) {
		opts.logger = logger
	}
}

// WithRenderErrorHandler sets a synchronous callback for template parse and
// execution failures. Pass nil to disable the callback.
func WithRenderErrorHandler(handler func(error)) Option {
	return func(opts *options) {
		opts.renderErrorHandler = handler
	}
}

func newReporter(opts []Option) *fakerlog.Reporter {
	settings := &options{logger: fakerlog.DefaultLogger()}
	for _, opt := range opts {
		opt(settings)
	}
	return fakerlog.NewReporter(settings.logger, settings.renderErrorHandler)
}
