package logger

import (
    "log"
    "strings"
    "sync"
    "testing"
)

type safeBuffer struct {
    mu sync.Mutex
    b  strings.Builder
}

func (s *safeBuffer) Write(p []byte) (int, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    return s.b.Write(p)
}
func (s *safeBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func TestInfoAndErrorLogging(t *testing.T) {
    var out safeBuffer
    var errOut safeBuffer
    InfoLog = log.New(&out, "[INFO] ", 0)
    ErrorLog = log.New(&errOut, "[ERROR] ", 0)

    Info("hello", "world")
    Infof("number=%d", 42)
    Error("something", "bad")
    Errorf("code=%d", 7)

    s := out.String()
    if !strings.Contains(s, "[INFO] ") || !strings.Contains(s, "hello world") || !strings.Contains(s, "number=42") {
        t.Fatalf("info output mismatch: %q", s)
    }
    e := errOut.String()
    if !strings.Contains(e, "[ERROR] ") || !strings.Contains(e, "something bad") || !strings.Contains(e, "code=7") {
        t.Fatalf("error output mismatch: %q", e)
    }
}

func TestConcurrentLogging(t *testing.T) {
    var buf safeBuffer
    InfoLog = log.New(&buf, "", 0)
    var wg sync.WaitGroup
    count := 200
    for i := 0; i < count; i++ {
        wg.Add(1)
        go func(i int) { defer wg.Done(); Infof("entry-%d", i) }(i)
    }
    wg.Wait()

    out := buf.String()
    found := strings.Count(out, "entry-")
    if found < count { t.Fatalf("expected at least %d entries, got %d", count, found) }
}
