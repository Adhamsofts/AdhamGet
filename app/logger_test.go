package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func readLog(t *testing.T, dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, logName))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestLoggerLevels(t *testing.T) {
	dir := t.TempDir()
	l, err := NewLogger(dir, LevelWarn, 1<<20, 3)
	if err != nil {
		t.Fatal(err)
	}
	l.log(LevelDebug, "no-debug")
	l.log(LevelInfo, "no-info")
	l.log(LevelWarn, "yes-warn %d", 1)
	l.log(LevelError, "yes-error")
	l.Close()
	out := readLog(t, dir)
	if strings.Contains(out, "no-") || !strings.Contains(out, "WARN  yes-warn 1") || !strings.Contains(out, "ERROR yes-error") {
		t.Fatalf("unexpected log:\n%s", out)
	}
	if ParseLevel("DEBUG") != LevelDebug || ParseLevel("nonsense") != LevelInfo || ParseLevel("warning") != LevelWarn {
		t.Fatal("ParseLevel")
	}
}

func TestLoggerRotation(t *testing.T) {
	dir := t.TempDir()
	l, _ := NewLogger(dir, LevelInfo, 500, 3)
	for i := 0; i < 200; i++ {
		l.log(LevelInfo, "line number %03d padding padding padding", i)
	}
	l.Close()
	entries, _ := os.ReadDir(dir)
	if len(entries) != 4 { // active file + 3 old ones, never more
		t.Fatalf("expected 4 files, got %d", len(entries))
	}
	for _, e := range entries {
		st, _ := e.Info()
		if st.Size() > 600 {
			t.Fatalf("%s grew past the limit: %d", e.Name(), st.Size())
		}
	}
	if !strings.Contains(readLog(t, dir), "line number 199") {
		t.Fatal("newest line missing from the active file")
	}
	old, _ := os.ReadFile(filepath.Join(dir, logName+".3"))
	if strings.Contains(string(old), "line number 000") {
		t.Fatal("oldest file should have been dropped")
	}
}

func TestLoggerConcurrent(t *testing.T) {
	dir := t.TempDir()
	l, _ := NewLogger(dir, LevelInfo, 4000, 2)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				l.log(LevelInfo, "worker message %d", i)
			}
		}()
	}
	wg.Wait()
	l.Close()
}

func TestSanitizeURL(t *testing.T) {
	got := sanitizeURL("https://user:pass@example.com/path/file.zip?token=SECRET&x=1#frag")
	if got != "https://example.com/path/file.zip" || strings.Contains(got, "SECRET") {
		t.Fatalf("got %q", got)
	}
	if sanitizeURL("::bad") != "(invalid url)" {
		t.Fatal("invalid url")
	}
}

// Download events and errors end up in the log file, without URL secrets.
func TestEngineWritesLog(t *testing.T) {
	dir := t.TempDir()
	l, _ := NewLogger(dir, LevelInfo, 1<<20, 3)
	old := std
	std = l
	defer func() { std = old; l.Close() }()

	data := mkData(2 << 20)
	var hits, ranged int32
	srv := rangeServer(data, 0, 0, 0, &hits, &ranged)
	defer srv.Close()
	m := newMgr(t)
	d, _ := m.Add(srv.URL+"/log-test.bin?token=SECRETVALUE", "", 3)
	m.Wait(d)
	bad, _ := m.Add(srv.URL+"/x", "", 1)
	_ = bad
	time.Sleep(50 * time.Millisecond)
	out := readLog(t, dir)
	for _, want := range []string{"queued id=" + d.ID, "probe id=" + d.ID, "done id=" + d.ID, "log-test.bin"} {
		if !strings.Contains(out, want) {
			t.Fatalf("log is missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "SECRETVALUE") {
		t.Fatal("URL token leaked into the log")
	}
}
