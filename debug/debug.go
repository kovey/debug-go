package debug

import (
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"

	"github.com/kovey/debug-go/util/now"
)

type DebugType string

type DebugValue int32

type DebugLevels map[DebugType]DebugValue

type FormatType byte

type _json struct {
	Level   DebugType `json:"level"`
	LogMsg  string    `json:"log_msg"`
	TraceId string    `json:"trace_id"`
	SpanId  string    `json:"span_id"`
	File    string    `json:"file"`
	Line    string    `json:"line"`
	Time    string    `json:"time"`
}

type writerBox struct {
	w io.Writer
}

const (
	Format_Normal FormatType = 1
	Format_Json   FormatType = 2
)

const (
	echoFormat              = "[%s][%s] %s\r\n"
	echoFormatFileLine      = "[%s][%s] %s(%d): %s\r\n"
	echoFormatTrace         = "[%s][%s][%s][%s] %s\r\n"
	echoFormatFileLineTrace = "[%s][%s][%s][%s] %s(%d): %s\r\n"
)

var (
	formatType atomic.Uint32
	writer     atomic.Value
	writeMu    sync.Mutex
)

func init() {
	formatType.Store(uint32(Format_Normal))
	writer.Store(writerBox{w: os.Stdout})
}

func SetWriter(w io.Writer) {
	if w == nil {
		w = os.Stdout
	}
	writer.Store(writerBox{w: w})
}

func currentWriter() io.Writer {
	box, ok := writer.Load().(writerBox)
	if !ok || box.w == nil {
		return os.Stdout
	}
	return box.w
}

func UseJsonFormat() {
	formatType.Store(uint32(Format_Json))
}

func FormatIsJson() bool {
	return FormatType(formatType.Load()) == Format_Json
}

func setFormat(f FormatType) {
	formatType.Store(uint32(f))
}

func writeLog(p []byte) {
	writeMu.Lock()
	defer writeMu.Unlock()
	if _, err := currentWriter().Write(p); err != nil {
		fmt.Fprintf(os.Stderr, "[%s][erro] write log failure: %s\r\n", now.DateTime(), err)
	}
}
