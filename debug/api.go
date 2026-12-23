package debug

const (
	caller = 3
)

var log = &Log{caller: 4}

func Info(format string, args ...any) {
	log.Info(format, args...)
}

func Erro(format string, args ...any) {
	log.Erro(format, args...)
}

func Warn(format string, args ...any) {
	log.Warn(format, args...)
}

func Dbug(format string, args ...any) {
	log.Dbug(format, args...)
}

func Test(format string, args ...any) {
	log.Test(format, args...)
}

func Json(data any) {
	log.Json(data)
}

func LogWith(traceId, spandId string) *Log {
	return &Log{traceId: traceId, spanId: spandId, caller: caller}
}
