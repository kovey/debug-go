package async

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kovey/debug-go/debug"
)

func readLogDir(t *testing.T, dir string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.log"))
	if err != nil {
		t.Fatalf("filepath.Glob() error: %v", err)
	}
	var sb strings.Builder
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("os.ReadFile(%q) error: %v", name, err)
		}
		sb.Write(data)
	}
	return sb.String()
}

func captureOutput(t *testing.T, fn func()) (string, string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error: %v", err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error: %v", err)
	}
	os.Stdout, os.Stderr = wOut, wErr
	defer func() {
		os.Stdout, os.Stderr = oldOut, oldErr
	}()

	fn()

	wOut.Close()
	wErr.Close()
	out, _ := io.ReadAll(rOut)
	errOut, _ := io.ReadAll(rErr)
	rOut.Close()
	rErr.Close()
	return string(out), string(errOut)
}

func TestAsyncStartValidation(t *testing.T) {
	Close()
	debug.SetWriter(io.Discard)
	defer debug.SetWriter(os.Stdout)

	cases := []struct {
		name   string
		dir    string
		length int
	}{
		{name: "empty dir", dir: "", length: 10},
		{name: "blank dir", dir: "   ", length: 10},
		{name: "zero length", dir: filepath.Join(t.TempDir(), "logs"), length: 0},
		{name: "negative length", dir: t.TempDir(), length: -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := Start(tc.dir, tc.length); err == nil {
				t.Fatalf("Start(%q, %d) should return error", tc.dir, tc.length)
			}
			if lf != nil {
				t.Fatalf("global lf should stay nil after failed Start")
			}
		})
	}

	debug.Info("no async logger should not panic")
}

func TestBadPathTwice(t *testing.T) {
	Close()
	debug.SetWriter(io.Discard)
	defer debug.SetWriter(os.Stdout)

	blockDir := t.TempDir()
	blockFile := filepath.Join(blockDir, "notadir")
	if err := os.WriteFile(blockFile, []byte("x"), 0644); err != nil {
		t.Fatalf("os.WriteFile() error: %v", err)
	}

	for i := 0; i < 2; i++ {
		if err := Start("/nonexistent/path/that/should/fail", 100); err == nil {
			t.Fatalf("Start with invalid path should fail")
		}
		if lf != nil {
			t.Fatalf("global lf should stay nil after failed Start")
		}
		if err := Start(filepath.Join(blockFile, "sub"), 100); err == nil {
			t.Fatalf("Start under regular file should fail")
		}
		if lf != nil {
			t.Fatalf("global lf should stay nil after failed Start")
		}
	}
}

func TestAsyncStartDuplicateAndRestart(t *testing.T) {
	Close()
	defer Close()

	dir1 := t.TempDir()
	dir2 := t.TempDir()
	if err := Start(dir1, 10); err != nil {
		t.Fatalf("first Start() error: %v", err)
	}
	first := lf

	if err := Start(dir2, 10); err == nil {
		t.Fatalf("duplicate Start() should return error")
	}
	if lf != first {
		t.Fatalf("duplicate Start() replaced the running logger")
	}
	entries, err := os.ReadDir(dir2)
	if err != nil {
		t.Fatalf("os.ReadDir() error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("duplicate Start() created files in %s: %v", dir2, entries)
	}

	debug.Info("hello duplicate start")
	Close()

	content := readLogDir(t, dir1)
	if !strings.Contains(content, "hello duplicate start") {
		t.Fatalf("dir1 log = %q, want hello duplicate start", content)
	}

	if err := Start(dir1, 10); err != nil {
		t.Fatalf("Start() after Close error: %v", err)
	}
	debug.Info("after restart")
	debug.SetWriter(os.Stdout)
	Close()

	content = readLogDir(t, dir1)
	if !strings.Contains(content, "after restart") {
		t.Fatalf("dir1 log after restart = %q, want after restart", content)
	}
}

func TestLogFileWriteCopiesSlice(t *testing.T) {
	dir := t.TempDir()
	logger := newLogFile(dir, 10)
	if err := logger.Start(); err != nil {
		t.Fatalf("logFile.Start() error: %v", err)
	}

	buf := []byte("origin\n")
	if _, err := logger.Write(buf); err != nil {
		t.Fatalf("logFile.Write() error: %v", err)
	}
	buf[0] = 'X'
	logger.Close()

	content := readLogDir(t, dir)
	if !strings.Contains(content, "origin") {
		t.Fatalf("log content = %q, want original bytes", content)
	}
	if strings.Contains(content, "Xrigin") {
		t.Fatalf("log content = %q, caller slice mutation leaked into log", content)
	}
}

func TestCloseDrain(t *testing.T) {
	dir := t.TempDir()
	logger := newLogFile(dir, 10)
	if err := logger.Start(); err != nil {
		t.Fatalf("logFile.Start() error: %v", err)
	}
	if _, err := logger.Write([]byte("line1\n")); err != nil {
		t.Fatalf("Write() error: %v", err)
	}
	if _, err := logger.Write([]byte("line2\n")); err != nil {
		t.Fatalf("Write() error: %v", err)
	}

	logger.Close()
	logger.Close()

	if _, err := logger.Write([]byte("late\n")); err == nil || err.Error() != "log is closed" {
		t.Fatalf("Write() after Close error = %v, want log is closed", err)
	}

	done := make(chan struct{})
	go func() {
		logger.Listen(context.Background())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Listen() after Close should return immediately")
	}

	content := readLogDir(t, dir)
	for _, want := range []string{"line1", "line2"} {
		if !strings.Contains(content, want) {
			t.Errorf("log content = %q, want %q", content, want)
		}
	}
}

func TestLogFileConcurrentCloseAndWrite(t *testing.T) {
	dir := t.TempDir()
	logger := newLogFile(dir, 1000)
	if err := logger.Start(); err != nil {
		t.Fatalf("logFile.Start() error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go logger.Listen(ctx)

	var accepted atomic.Int32
	var writers sync.WaitGroup
	for i := 0; i < 10; i++ {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for j := 0; j < 50; j++ {
				if _, err := logger.Write([]byte("concurrent\n")); err == nil {
					accepted.Add(1)
				}
			}
		}()
	}

	deadline := time.Now().Add(2 * time.Second)
	for accepted.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	var closers sync.WaitGroup
	for i := 0; i < 4; i++ {
		closers.Add(1)
		go func() {
			defer closers.Done()
			logger.Close()
		}()
	}
	closers.Wait()
	writers.Wait()

	content := readLogDir(t, dir)
	if len(content) == 0 {
		t.Fatal("Close() should flush queued log data")
	}
	if _, err := logger.Write([]byte("after\n")); err == nil || err.Error() != "log is closed" {
		t.Fatalf("Write() after Close error = %v, want log is closed", err)
	}
}

func TestLogFileReopenFailureKeepsOldFile(t *testing.T) {
	dir := t.TempDir()
	logger := newLogFile(dir, 10)
	if err := logger.Start(); err != nil {
		t.Fatalf("logFile.Start() error: %v", err)
	}
	defer logger.Close()

	oldDate := logger.date
	if err := logger.file.write([]byte("before\n")); err != nil {
		t.Fatalf("file.write() error: %v", err)
	}

	logger.logDir = "/nonexistent/path/that/should/fail"
	stdout, stderr := captureOutput(t, func() {
		logger.reopen("2099-01-01")
	})
	logger.logDir = dir

	if logger.date != oldDate {
		t.Fatalf("reopen() failure changed date: got %q, want %q", logger.date, oldDate)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty; internal errors must go to stderr", stdout)
	}
	if !strings.Contains(stderr, "open new log file") {
		t.Errorf("stderr = %q, want open new log file error", stderr)
	}
	if err := logger.file.write([]byte("after\n")); err != nil {
		t.Fatalf("old file should stay writable after failed reopen: %v", err)
	}

	content := readLogDir(t, dir)
	if !strings.Contains(content, "before") || !strings.Contains(content, "after") {
		t.Fatalf("old log content = %q, want before and after", content)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("os.ReadDir() error: %v", err)
	}
	for _, entry := range entries {
		if entry.Name() == "2099-01-01.log" {
			t.Fatalf("failed reopen should not create %s", entry.Name())
		}
	}
}

func TestLogFileReopenSuccessRotatesFile(t *testing.T) {
	dir := t.TempDir()
	logger := newLogFile(dir, 10)
	if err := logger.Start(); err != nil {
		t.Fatalf("logFile.Start() error: %v", err)
	}

	oldDate := logger.date
	if err := logger.file.write([]byte("old\n")); err != nil {
		t.Fatalf("file.write() error: %v", err)
	}

	newDate := "2099-02-02"
	logger.reopen(newDate)
	if logger.date != newDate {
		t.Fatalf("reopen() date = %q, want %q", logger.date, newDate)
	}
	if err := logger.file.write([]byte("new\n")); err != nil {
		t.Fatalf("file.write() after reopen error: %v", err)
	}
	logger.Close()

	oldData, err := os.ReadFile(filepath.Join(dir, oldDate+".log"))
	if err != nil {
		t.Fatalf("os.ReadFile(old) error: %v", err)
	}
	if !strings.Contains(string(oldData), "old") || strings.Contains(string(oldData), "new") {
		t.Fatalf("old file content = %q, want only old content", string(oldData))
	}
	newData, err := os.ReadFile(filepath.Join(dir, newDate+".log"))
	if err != nil {
		t.Fatalf("os.ReadFile(new) error: %v", err)
	}
	if !strings.Contains(string(newData), "new") {
		t.Fatalf("new file content = %q, want new content", string(newData))
	}
}

func TestLogFileCloseDrainsAfterListenerCancel(t *testing.T) {
	dir := t.TempDir()
	logger := newLogFile(dir, 10)
	if err := logger.Start(); err != nil {
		t.Fatalf("logFile.Start() error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		logger.Listen(ctx)
		close(done)
	}()

	for i := 0; i < 3; i++ {
		if _, err := logger.Write([]byte(fmt.Sprintf("line%d\n", i))); err != nil {
			t.Fatalf("Write() error: %v", err)
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Listen() did not exit after cancel")
	}

	if _, err := logger.Write([]byte("line3\n")); err != nil {
		t.Fatalf("Write() after cancel should still enqueue: %v", err)
	}

	closeDone := make(chan struct{})
	go func() {
		logger.Close()
		close(closeDone)
	}()
	select {
	case <-closeDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Close() did not return after listener cancelled")
	}

	content := readLogDir(t, dir)
	for i := 0; i < 4; i++ {
		want := fmt.Sprintf("line%d", i)
		if !strings.Contains(content, want) {
			t.Errorf("log content = %q, want %q", content, want)
		}
	}
	if _, err := logger.Write([]byte("late\n")); err == nil || err.Error() != "log is closed" {
		t.Fatalf("Write() after Close error = %v, want log is closed", err)
	}
}

func TestNewLogFileNegativeLengthDoesNotPanic(t *testing.T) {
	logger := newLogFile(t.TempDir(), -1)
	if cap(logger.data) != 0 {
		t.Fatalf("cap(data) = %d, want 0 for negative length", cap(logger.data))
	}
	if err := logger.Start(); err == nil {
		t.Fatalf("logFile.Start() with negative length should return error")
	}
}
