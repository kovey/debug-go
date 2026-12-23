package async

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/kovey/debug-go/util/now"
)

type logFile struct {
	logDir    string
	length    int
	data      chan []byte
	date      string
	ticker    *time.Ticker
	file      *file
	mu        sync.RWMutex
	closed    bool
	closeDone chan struct{}
	wg        sync.WaitGroup
}

func newLogFile(logDir string, length int) *logFile {
	size := length
	if size < 0 {
		size = 0
	}
	return &logFile{
		logDir:    logDir,
		length:    length,
		data:      make(chan []byte, size),
		date:      time.Now().Format(time.DateOnly),
		file:      &file{},
		closeDone: make(chan struct{}),
	}
}

func (l *logFile) Write(p []byte) (n int, err error) {
	buf := make([]byte, len(p))
	copy(buf, p)

	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.closed {
		return 0, fmt.Errorf("log is closed")
	}

	select {
	case l.data <- buf:
		return len(p), nil
	default:
		return 0, fmt.Errorf("log is full")
	}
}

func (l *logFile) currentDate() string {
	l.file.mu.Lock()
	defer l.file.mu.Unlock()
	return l.date
}

func (l *logFile) reopen(date string) {
	l.file.mu.Lock()
	defer l.file.mu.Unlock()

	newPath := fmt.Sprintf("%s/%s.log", l.logDir, date)
	if err := l.file.openLocked(newPath); err != nil {
		fmt.Fprintf(os.Stderr, "[%s][erro] open new log file[%s] failure: %s\r\n", now.DateTime(), newPath, err)
		return
	}

	l.date = date
}

func (l *logFile) Start() error {
	if strings.TrimSpace(l.logDir) == "" {
		return fmt.Errorf("logDir is empty")
	}
	if l.length <= 0 {
		return fmt.Errorf("log length[%d] must be positive", l.length)
	}

	stat, err := os.Stat(l.logDir)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}

		if err := os.MkdirAll(l.logDir, 0o755); err != nil && !os.IsExist(err) {
			return err
		}

		stat, err = os.Stat(l.logDir)
		if err != nil {
			return err
		}
	}

	if !stat.IsDir() {
		return fmt.Errorf("logDir[%s] is file", l.logDir)
	}

	if err := l.file.open(fmt.Sprintf("%s/%s.log", l.logDir, l.date)); err != nil {
		return err
	}

	l.mu.Lock()
	l.ticker = time.NewTicker(time.Second)
	l.mu.Unlock()
	return nil
}

func (l *logFile) Listen(ctx context.Context) {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}
	l.wg.Add(1)
	ticker := l.ticker
	l.mu.Unlock()
	defer l.wg.Done()

	var tick <-chan time.Time
	if ticker != nil {
		defer ticker.Stop()
		tick = ticker.C
	}

	for {
		select {
		case <-ctx.Done():
			return
		case current, ok := <-tick:
			if !ok {
				tick = nil
				continue
			}
			date := current.Format(time.DateOnly)
			if date != l.currentDate() {
				l.reopen(date)
			}
		case logData, ok := <-l.data:
			if !ok {
				return
			}
			if err := l.file.write(logData); err != nil {
				fmt.Fprintf(os.Stderr, "[%s][erro] write log file failure: %s\r\n", now.DateTime(), err)
			}
		}
	}
}

func (l *logFile) Close() {
	l.mu.Lock()
	if l.closed {
		done := l.closeDone
		l.mu.Unlock()
		if done != nil {
			<-done
		}
		return
	}
	l.closed = true
	ticker := l.ticker
	close(l.data)
	l.mu.Unlock()

	if ticker != nil {
		ticker.Stop()
	}
	l.wg.Wait()
	l.drain()
	l.file.close()
	if l.closeDone != nil {
		close(l.closeDone)
	}
}

func (l *logFile) drain() {
	l.file.mu.Lock()
	defer l.file.mu.Unlock()

	for logData := range l.data {
		if err := l.file.writeLocked(logData); err != nil {
			fmt.Fprintf(os.Stderr, "[%s][erro] write log file failure: %s\r\n", now.DateTime(), err)
		}
	}
}
