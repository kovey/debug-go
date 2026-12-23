package async

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/kovey/debug-go/debug"
)

var (
	lfMu sync.Mutex
	lf   *logFile
)

func Start(logDir string, length int) error {
	lfMu.Lock()
	defer lfMu.Unlock()

	if lf != nil {
		return errors.New("async logger already started")
	}
	if strings.TrimSpace(logDir) == "" {
		return errors.New("logDir is empty")
	}
	if length <= 0 {
		return fmt.Errorf("log length[%d] must be positive", length)
	}

	inst := newLogFile(logDir, length)
	if err := inst.Start(); err != nil {
		return err
	}

	lf = inst
	debug.SetWriter(inst)
	return nil
}

func Listen(ctx context.Context) {
	lfMu.Lock()
	inst := lf
	lfMu.Unlock()

	if inst == nil {
		return
	}
	inst.Listen(ctx)
}

func Close() {
	lfMu.Lock()
	defer lfMu.Unlock()

	inst := lf
	if inst == nil {
		return
	}
	lf = nil
	inst.Close()
}
