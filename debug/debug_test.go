package debug

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestDebug(t *testing.T) {
	SetFileLine(File_Line_Show)
	Info("test [%s] ...", Debug_Info)
	Dbug("test [%s] ...", Debug_Dbug)
	Warn("test [%s] ...", Debug_Warn)
	Erro("test [%s] ...", Debug_Erro)
	Test("test [%s] ...", Debug_Test)
	SetFileLine(File_Line_Off)
	Info("test [%s] ...", Debug_Info)
	Dbug("test [%s] ...", Debug_Dbug)
	Warn("test [%s] ...", Debug_Warn)
	Erro("test [%s] ...", Debug_Erro)
	Test("test [%s] ...", Debug_Test)
}

type syncBuffer struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	writes int
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func (s *syncBuffer) WriteCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writes
}

func resetDebugState() {
	SetWriter(os.Stdout)
	setFormat(Format_Normal)
	SetLevel(Debug_Info)
	SetFileLine(File_Line_Off)
}

func TestConcurrentLoggingAndConfig(t *testing.T) {
	defer resetDebugState()
	bufA := &syncBuffer{}
	bufB := &syncBuffer{}
	SetWriter(bufA)
	SetLevel(Debug_Info)

	const workers = 8
	const perWorker = 50
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				switch (id + j) % 5 {
				case 0:
					Info("concurrent info %d-%d", id, j)
				case 1:
					Dbug("concurrent dbug %d-%d", id, j)
				case 2:
					Warn("concurrent warn %d-%d", id, j)
				case 3:
					Erro("concurrent erro %d-%d", id, j)
				default:
					Test("concurrent test %d-%d", id, j)
				}
			}
		}(i)
	}

	stop := make(chan struct{})
	var cfgWG sync.WaitGroup
	cfgWG.Add(1)
	go func() {
		defer cfgWG.Done()
		for n := 0; ; n++ {
			select {
			case <-stop:
				return
			default:
			}
			switch n % 8 {
			case 0:
				SetFileLine(File_Line_Show)
			case 1:
				SetFileLine(File_Line_Off)
			case 2:
				setFormat(Format_Json)
			case 3:
				setFormat(Format_Normal)
			case 4:
				SetLevel(Debug_Warn)
			case 5:
				SetLevel(Debug_Info)
			case 6:
				SetWriter(bufA)
			case 7:
				SetWriter(bufB)
			}
			runtime.Gosched()
		}
	}()

	wg.Wait()
	close(stop)
	cfgWG.Wait()

	timeRe := regexp.MustCompile(`\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\]`)
	normalRe := regexp.MustCompile(`^(?:\x1b\[\d+m)?\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\]\[(?:info|dbug|warn|erro|test)\]`)
	validate := func(name string, buf *syncBuffer) int {
		output := buf.String()
		if output == "" {
			return 0
		}
		// Color wrappers append the reset code after CRLF, so strip resets
		// before splitting into lines.
		cleaned := strings.ReplaceAll(output, "\x1b[0m", "")
		lines := strings.Split(cleaned, "\r\n")
		if lines[len(lines)-1] != "" {
			t.Fatalf("%s output is not terminated by CRLF", name)
		}
		lines = lines[:len(lines)-1]
		if len(lines) != buf.WriteCount() {
			t.Fatalf("%s write calls = %d, lines = %d; one write must produce one complete line", name, buf.WriteCount(), len(lines))
		}
		for i, line := range lines {
			if strings.HasPrefix(line, "{") {
				var m map[string]any
				if err := json.Unmarshal([]byte(line), &m); err != nil {
					t.Errorf("%s line %d is not valid JSON (%v): %q", name, i, err, line)
				}
				continue
			}
			if !normalRe.MatchString(line) {
				t.Errorf("%s line %d is not a complete formatted log line: %q", name, i, line)
			}
			if got := len(timeRe.FindAllString(line, -1)); got != 1 {
				t.Errorf("%s line %d contains %d timestamps (interleaved output?): %q", name, i, got, line)
			}
		}
		return len(lines)
	}

	totalLines := validate("A", bufA) + validate("B", bufB)
	if totalLines == 0 {
		t.Fatal("expected concurrent log output")
	}
}

func TestSetWriterNilFallback(t *testing.T) {
	defer resetDebugState()
	SetWriter(nil)
	if got := currentWriter(); got != os.Stdout {
		t.Fatalf("SetWriter(nil) writer = %v, want os.Stdout", got)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error: %v", err)
	}
	oldStdout := os.Stdout
	os.Stdout = w
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Errorf("Info after SetWriter(nil) panicked: %v", rec)
			}
		}()
		SetWriter(nil)
		Info("nil writer fallback %s", "ok")
	}()
	w.Close()
	os.Stdout = oldStdout

	data, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatalf("io.ReadAll() error: %v", err)
	}
	if !strings.Contains(string(data), "nil writer fallback ok") {
		t.Errorf("SetWriter(nil) output = %q, want fallback to os.Stdout", string(data))
	}
}

func TestJSONSingleWrite(t *testing.T) {
	defer resetDebugState()
	buf := &syncBuffer{}
	SetWriter(buf)
	UseJsonFormat()

	Info("a %d", 1)

	if got := buf.WriteCount(); got != 1 {
		t.Fatalf("Writer.Write calls = %d, want 1", got)
	}
	out := buf.String()
	if !strings.HasSuffix(out, "\r\n") {
		t.Fatalf("JSON output must end with CRLF: %q", out)
	}
	if strings.Count(out, "\r\n") != 1 {
		t.Fatalf("JSON output must be a single line: %q", out)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSuffix(out, "\r\n")), &m); err != nil {
		t.Fatalf("JSON output invalid (%v): %q", err, out)
	}
	if m["level"] != "info" {
		t.Errorf("level = %v, want info", m["level"])
	}
	if m["log_msg"] != "a 1" {
		t.Errorf("log_msg = %v, want 'a 1'", m["log_msg"])
	}
	if _, ok := m["time"]; !ok {
		t.Errorf("JSON output missing time field: %q", out)
	}
}

func TestConcurrentJson(t *testing.T) {
	defer resetDebugState()
	buf := &syncBuffer{}
	SetWriter(buf)

	const workers = 8
	const perWorker = 25
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				Json(map[string]any{"k": "v", "worker": id, "seq": j})
			}
		}(i)
	}
	wg.Wait()

	total := workers * perWorker
	if got := buf.WriteCount(); got != total {
		t.Fatalf("Writer.Write calls = %d, want %d", got, total)
	}
	out := buf.String()
	if !strings.HasSuffix(out, "\r\n") {
		t.Fatalf("JSON output must end with CRLF")
	}
	lines := strings.Split(strings.TrimSuffix(out, "\r\n"), "\r\n")
	if len(lines) != total {
		t.Fatalf("JSON lines = %d, want %d", len(lines), total)
	}
	for i, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d invalid JSON (%v): %q", i, err, line)
			continue
		}
		if m["k"] != "v" {
			t.Errorf("line %d k = %v, want v", i, m["k"])
		}
	}
}

func TestWithTraceIDCopy(t *testing.T) {
	defer resetDebugState()
	buf := &syncBuffer{}
	SetWriter(buf)

	logger := LogWith("t", "s")
	l2 := logger.WithTraceId("t2").WithSpanId("s2")
	logger.Info("origin")
	l2.Info("changed")

	if logger.traceId != "t" || logger.spanId != "s" {
		t.Fatalf("original logger mutated: traceId=%q spanId=%q", logger.traceId, logger.spanId)
	}
	if l2.traceId != "t2" || l2.spanId != "s2" {
		t.Fatalf("derived logger fields = %q/%q, want t2/s2", l2.traceId, l2.spanId)
	}
	out := buf.String()
	lines := strings.Split(strings.TrimSuffix(out, "\r\n"), "\r\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 log lines, got %d: %q", len(lines), out)
	}
	if !strings.Contains(lines[0], "[t][s] origin") || strings.Contains(lines[0], "t2") {
		t.Errorf("original logger line = %q, want [t][s] origin", lines[0])
	}
	if !strings.Contains(lines[1], "[t2][s2] changed") {
		t.Errorf("derived logger line = %q, want [t2][s2] changed", lines[1])
	}
}

func TestFileLineCaller(t *testing.T) {
	defer resetDebugState()
	buf := &syncBuffer{}
	SetWriter(buf)
	SetFileLine(File_Line_Show)

	_, _, infoLine, _ := runtime.Caller(0)
	Info("trace line")

	logger := LogWith("tr", "sp")
	_, _, logLine, _ := runtime.Caller(0)
	logger.Info("trace logwith")

	SetFileLine(File_Line_Off)
	out := buf.String()
	wantInfo := fmt.Sprintf("debug_test.go(%d): trace line", infoLine+1)
	if !strings.Contains(out, wantInfo) {
		t.Errorf("output missing caller location %q: %q", wantInfo, out)
	}
	wantLog := fmt.Sprintf("debug_test.go(%d): trace logwith", logLine+1)
	if !strings.Contains(out, wantLog) {
		t.Errorf("output missing LogWith caller location %q: %q", wantLog, out)
	}
	if strings.Contains(out, "log.go(") || strings.Contains(out, "debug.go(") {
		t.Errorf("output points at implementation instead of caller: %q", out)
	}
	if !strings.Contains(out, "[tr][sp]") {
		t.Errorf("output missing trace info: %q", out)
	}
}

func TestDebugNoneMute(t *testing.T) {
	defer resetDebugState()
	buf := &syncBuffer{}
	SetWriter(buf)
	SetLevel(Debug_None)

	Info("muted info")
	Dbug("muted dbug")
	Warn("muted warn")
	Erro("muted erro")
	Test("muted test")

	if buf.WriteCount() != 0 || buf.String() != "" {
		t.Fatalf("Debug_None should suppress all output, got %d writes: %q", buf.WriteCount(), buf.String())
	}

	SetLevel(Debug_Info)
	Info("visible info")
	if !strings.Contains(buf.String(), "visible info") {
		t.Errorf("info was not restored after leaving Debug_None: %q", buf.String())
	}
}

func TestJsonMarshalFailure(t *testing.T) {
	defer resetDebugState()
	buf := &syncBuffer{}
	SetWriter(buf)

	oldStderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error: %v", err)
	}
	os.Stderr = w
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Errorf("Json marshal failure panicked: %v", rec)
			}
		}()
		Json(make(chan int))
	}()
	w.Close()
	os.Stderr = oldStderr

	data, err := io.ReadAll(r)
	r.Close()
	if err != nil {
		t.Fatalf("io.ReadAll() error: %v", err)
	}
	if !strings.Contains(string(data), "json marshal failure") {
		t.Errorf("stderr = %q, want json marshal failure message", string(data))
	}
	if buf.WriteCount() != 0 {
		t.Errorf("writer received %d writes for invalid JSON, want 0", buf.WriteCount())
	}
}
