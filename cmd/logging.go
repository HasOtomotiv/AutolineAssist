package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
)

const (
	// logFile is written by the service only.
	logFile        = "logs/autolineassist.log"
	logFileMaxSize = 20 << 20
	// The Windows event log accepts 31839 characters per event.
	maxEventText = 30000
)

// parseLogLevel reads log_level from the config file. An empty value returns def.
func parseLogLevel(value string, def log.Level) (log.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "":
		return def, nil
	case "info":
		return log.InfoLevel, nil
	case "debug":
		return log.DebugLevel, nil
	}
	return def, fmt.Errorf(`invalid log_level %q, use "info" or "debug"`, value)
}

// eventHook sends entries of level info and above to write, normally the
// Windows event log. Debug entries never go there.
type eventHook struct {
	write func(level log.Level, text string) error
}

func (h eventHook) Levels() []log.Level {
	return []log.Level{log.PanicLevel, log.FatalLevel, log.ErrorLevel, log.WarnLevel, log.InfoLevel}
}

func (h eventHook) Fire(entry *log.Entry) error {
	text, err := eventText(entry)
	if err != nil {
		return err
	}
	return h.write(entry.Level, text)
}

var eventFormatter = &log.TextFormatter{DisableColors: true, DisableTimestamp: true}

// eventText formats an entry as logfmt, which Loki parses with "| logfmt".
func eventText(entry *log.Entry) (string, error) {
	b, err := eventFormatter.Format(entry)
	if err != nil {
		return "", err
	}
	text := strings.ReplaceAll(strings.TrimSpace(string(b)), "\x00", "")
	if len(text) > maxEventText {
		text = strings.ToValidUTF8(text[:maxEventText], "")
	}
	return text, nil
}

// rotatingFile is a log file that is renamed to *.old when it reaches max bytes,
// so it uses at most twice that size. Logrus serializes the writes.
type rotatingFile struct {
	path string
	max  int64
	file *os.File
	size int64
}

func openRotatingFile(path string, max int64) (*rotatingFile, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	r := &rotatingFile{path: path, max: max}
	return r, r.open()
}

func (r *rotatingFile) open() error {
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	r.file, r.size = f, info.Size()
	return nil
}

func (r *rotatingFile) Write(p []byte) (int, error) {
	if r.size > 0 && r.size+int64(len(p)) > r.max {
		r.file.Close()
		// If the rename fails, for example because the old file is open in
		// another program, logging continues in the same file.
		_ = os.Rename(r.path, r.path+".old")
		if err := r.open(); err != nil {
			return 0, err
		}
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}
