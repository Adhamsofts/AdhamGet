package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Level is a log severity.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

var levelNames = [...]string{"DEBUG", "INFO ", "WARN ", "ERROR"}

// ParseLevel turns "debug", "info", "warn" or "error" into a Level (default info).
func ParseLevel(s string) Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	}
	return LevelInfo
}

// Logger writes timestamped lines to a size-rotated file:
// adhamget.log, adhamget.log.1 ... adhamget.log.<keep>.
type Logger struct {
	mu      sync.Mutex
	dir     string
	f       *os.File
	size    int64
	level   Level
	maxSize int64
	keep    int
	mirror  io.Writer // optional extra sink, e.g. stderr
}

const logName = "adhamget.log"

// NewLogger opens (or creates) dir/adhamget.log. maxSize is in bytes.
func NewLogger(dir string, level Level, maxSize int64, keep int) (*Logger, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	l := &Logger{dir: dir, level: level, maxSize: maxSize, keep: keep}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Logger) path(i int) string {
	p := filepath.Join(l.dir, logName)
	if i > 0 {
		p += fmt.Sprintf(".%d", i)
	}
	return p
}

func (l *Logger) open() error {
	f, err := os.OpenFile(l.path(0), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.f, l.size = f, st.Size()
	return nil
}

// rotate shifts adhamget.log -> .1 -> .2 ... and drops the oldest. Caller holds mu.
func (l *Logger) rotate() {
	l.f.Close()
	os.Remove(l.path(l.keep))
	for i := l.keep - 1; i >= 0; i-- {
		os.Rename(l.path(i), l.path(i+1))
	}
	if err := l.open(); err != nil {
		l.f = nil
	}
}

func (l *Logger) log(lv Level, format string, args ...any) {
	if l == nil || lv < l.level {
		return
	}
	line := fmt.Sprintf("%s %s %s\n", time.Now().Format("2006-01-02T15:04:05.000Z07:00"), levelNames[lv], fmt.Sprintf(format, args...))
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.mirror != nil {
		io.WriteString(l.mirror, line)
	}
	if l.f == nil {
		return
	}
	if l.maxSize > 0 && l.size+int64(len(line)) > l.maxSize && l.size > 0 {
		l.rotate()
		if l.f == nil {
			return
		}
	}
	n, _ := l.f.WriteString(line)
	l.size += int64(n)
}

// Close flushes and closes the log file.
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f != nil {
		l.f.Close()
		l.f = nil
	}
}

// std is the process-wide logger. Before InitLogger it discards everything.
var std = &Logger{level: LevelInfo}

func logDebug(format string, args ...any) { std.log(LevelDebug, format, args...) }
func logInfo(format string, args ...any)  { std.log(LevelInfo, format, args...) }
func logWarn(format string, args ...any)  { std.log(LevelWarn, format, args...) }
func logError(format string, args ...any) { std.log(LevelError, format, args...) }

// InitLogger starts the process-wide log: 1 MiB per file, 5 old files kept.
// ADHAMGET_LOG_LEVEL (debug, info, warn, error) overrides the default info level.
func InitLogger(dir string) {
	lv := ParseLevel(os.Getenv("ADHAMGET_LOG_LEVEL"))
	l, err := NewLogger(dir, lv, 1<<20, 5)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot open log file:", err)
		return
	}
	std = l
}

// sanitizeURL keeps scheme, host and path only: query strings and user info often
// carry one-time tokens and must not end up in a log file.
func sanitizeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(invalid url)"
	}
	return u.Scheme + "://" + u.Host + u.Path
}
