package debug

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"

	"github.com/kovey/debug-go/color"
	"github.com/kovey/debug-go/util/now"
)

type Log struct {
	traceId string
	spanId  string
	caller  int
}

func (l *Log) echo(format string, level DebugType, args ...any) {
	if !maps.CanShow(level) {
		return
	}

	switch level {
	case Debug_Warn:
		l._echo(format, level, args, color.Yellow)
	case Debug_Erro:
		l._echo(format, level, args, color.Red)
	case Debug_Dbug:
		l._echo(format, level, args, color.Magenta)
	case Debug_Test:
		l._echo(format, level, args, color.Green)
	default:
		l._echo(format, level, args, l._info)
	}
}

func (l *Log) _info(content string) string {
	return content
}

func (l *Log) _echo(format string, level DebugType, args []any, colorFn func(string) string) {
	msg := fmt.Sprintf(format, args...)
	var file string
	var line int
	if fileLineIsShow() {
		_, file, line, _ = runtime.Caller(l.caller)
	}
	if FormatIsJson() {
		l.echoJson(level, msg, file, line)
		return
	}
	l.echoNormal(level, msg, colorFn, file, line)
}

func (l *Log) echoJson(level DebugType, msg, file string, line int) {
	entry := _json{
		Level:   level,
		LogMsg:  msg,
		TraceId: l.traceId,
		SpanId:  l.spanId,
		Time:    now.DateTime(),
	}
	if file != "" {
		entry.File = file
		entry.Line = fmt.Sprintf("%d", line)
	}
	l.Json(entry)
}

func (l *Log) echoNormal(level DebugType, msg string, colorFn func(string) string, file string, line int) {
	if file != "" {
		l.writeWithFileLine(level, msg, colorFn, file, line)
		return
	}
	l.writePlain(level, msg, colorFn)
}

func (l *Log) writeWithFileLine(level DebugType, msg string, colorFn func(string) string, file string, line int) {
	var str string
	if l.traceId == "" {
		str = fmt.Sprintf(echoFormatFileLine, now.DateTime(), level, file, line, msg)
	} else {
		str = fmt.Sprintf(echoFormatFileLineTrace, now.DateTime(), level, l.traceId, l.spanId, file, line, msg)
	}
	writeLog([]byte(colorFn(str)))
}

func (l *Log) writePlain(level DebugType, msg string, colorFn func(string) string) {
	var str string
	if l.traceId == "" {
		str = fmt.Sprintf(echoFormat, now.DateTime(), level, msg)
	} else {
		str = fmt.Sprintf(echoFormatTrace, now.DateTime(), level, l.traceId, l.spanId, msg)
	}
	writeLog([]byte(colorFn(str)))
}

func (l *Log) WithTraceId(traceId string) *Log {
	cp := *l
	cp.traceId = traceId
	return &cp
}

func (l *Log) WithSpanId(spanId string) *Log {
	cp := *l
	cp.spanId = spanId
	return &cp
}

func (l *Log) Info(format string, args ...any) {
	l.echo(format, Debug_Info, args...)
}

func (l *Log) Erro(format string, args ...any) {
	l.echo(format, Debug_Erro, args...)
}

func (l *Log) Warn(format string, args ...any) {
	l.echo(format, Debug_Warn, args...)
}

func (l *Log) Dbug(format string, args ...any) {
	l.echo(format, Debug_Dbug, args...)
}

func (l *Log) Test(format string, args ...any) {
	l.echo(format, Debug_Test, args...)
}

func (l *Log) Json(data any) {
	buff, err := json.Marshal(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[%s][erro] json marshal failure: %s\r\n", now.DateTime(), err)
		return
	}
	buff = append(buff, '\r', '\n')
	writeLog(buff)
}
