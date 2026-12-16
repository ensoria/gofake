package log

import (
	"log"
	"runtime"
	"sync/atomic"
)

const (
	unavailableLocaleMsg = "This method is not available for the current locale."
	wrongUsageMsgFormat  = `faker might-be-wrong-usage warning. Empty value of the type returned: "%s" at [%s]: line [%d]: called: [%s]`
	generalErrorFormat   = "%s at [%s]: line [%d]: called: [%s]"
	unknownCaller        = "unknown"
)

var defaultLogger atomic.Pointer[log.Logger]

// SetLogger sets the default logger for new Faker and core generators and for
// direct calls to the package logging functions. Pass nil to disable default logging.
func SetLogger(l *log.Logger) {
	defaultLogger.Store(l)
}

// DefaultLogger returns the current default logger, which may be nil.
func DefaultLogger() *log.Logger {
	return defaultLogger.Load()
}

// Reporter routes diagnostics and render failures for a set of generators.
type Reporter struct {
	logger             *log.Logger
	renderErrorHandler func(error)
}

// NewReporter configures a logger and a synchronous render failure handler.
// A nil logger or handler disables that destination.
func NewReporter(logger *log.Logger, handler func(error)) *Reporter {
	return &Reporter{logger: logger, renderErrorHandler: handler}
}

// GetCallerInfo returns the function, file path, and line number of the caller at the given skip level.
//
// 指定されたスキップレベルの呼び出し元の関数、ファイルパス、行番号を返す。
func GetCallerInfo(skip int) (*runtime.Func, string, int) {
	_, file, line, _ := runtime.Caller(skip + 1)
	pc, _, _, ok := runtime.Caller(skip)
	if !ok {
		return nil, file, line
	}
	return runtime.FuncForPC(pc), file, line
}

// UnavailableLocale logs a warning that the called method is not available for the current locale.
//
// 呼び出されたメソッドが現在のロケールで利用できないことを警告としてログに出力する。
func UnavailableLocale(skip int) {
	NewReporter(DefaultLogger(), nil).UnavailableLocale(skip + 1)
}

// WrongUsage logs a warning about potentially incorrect usage of the faker library,
// including caller information.
//
// fakerライブラリの不正な使用の可能性について、呼び出し元の情報を含めて警告をログに出力する。
func WrongUsage(msg string, skip int) {
	NewReporter(DefaultLogger(), nil).WrongUsage(msg, skip+1)
}

// GeneralError logs a general error message with caller information.
//
// 呼び出し元の情報を含めて一般的なエラーメッセージをログに出力する。
func GeneralError(msg string, skip int) {
	NewReporter(DefaultLogger(), nil).GeneralError(msg, skip+1)
}

// UnavailableLocale logs a warning about a method unavailable for the locale.
func (r *Reporter) UnavailableLocale(skip int) {
	r.WrongUsage(unavailableLocaleMsg, skip+1)
}

// WrongUsage logs a usage warning. A skip of 1 attributes it to the calling method.
func (r *Reporter) WrongUsage(msg string, skip int) {
	r.output(wrongUsageMsgFormat, msg, skip+1)
}

// GeneralError logs a diagnostic without notifying the render failure handler.
func (r *Reporter) GeneralError(msg string, skip int) {
	r.output(generalErrorFormat, msg, skip+1)
}

// RenderError logs a template failure and synchronously notifies the handler.
func (r *Reporter) RenderError(err error, skip int) {
	if r == nil || err == nil {
		return
	}
	r.GeneralError(err.Error(), skip+1)
	if r.renderErrorHandler != nil {
		r.renderErrorHandler(err)
	}
}

func (r *Reporter) output(format string, msg string, skip int) {
	if r == nil || r.logger == nil {
		return
	}
	caller, file, line := GetCallerInfo(skip + 1)
	name := unknownCaller
	if caller != nil {
		name = caller.Name()
	}
	if file == "" {
		file = unknownCaller
	}
	r.logger.Printf(format, msg, file, line, name)
}
