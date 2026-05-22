package debug

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

var (
	logger  *log.Logger
	enabled bool
	mu      sync.Mutex
)

func Init(path string) error {
	if path == "" {
		return nil
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	logger = log.New(f, "", 0)
	enabled = true
	Log("debug log started at %s", time.Now().Format(time.RFC3339))
	return nil
}

func Enabled() bool {
	return enabled
}

func Log(format string, args ...any) {
	if !enabled {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	logger.Printf("[%s] %s", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
}

func Timer(label string) func() {
	if !enabled {
		return func() {}
	}
	start := time.Now()
	Log("%s started", label)
	return func() {
		Log("%s completed in %v", label, time.Since(start))
	}
}
