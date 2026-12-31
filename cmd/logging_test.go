package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestParseLogLevel(t *testing.T) {
	for in, want := range map[string]log.Level{"": log.WarnLevel, "info": log.InfoLevel, " Debug ": log.DebugLevel} {
		if got, err := parseLogLevel(in, log.WarnLevel); err != nil || got != want {
			t.Errorf("%q: got %v, %v", in, got, err)
		}
	}
	if _, err := parseLogLevel("verbose", log.InfoLevel); err == nil {
		t.Error("invalid level accepted")
	}
}

func TestEventHook(t *testing.T) {
	var events []string
	l := log.New()
	l.SetOutput(&strings.Builder{})
	l.SetLevel(log.DebugLevel)
	l.AddHook(eventHook{func(level log.Level, text string) error {
		events = append(events, text)
		return nil
	}})
	l.Debug("SQL: select 1")
	l.WithField("ms", 5200).WithError(errors.New("line1\nline2 şifre\x00")).Error("SQL: select 2")
	l.Warn(strings.Repeat("ş", maxEventText))
	if len(events) != 2 {
		t.Fatalf("got %d events: debug must not reach the event log", len(events))
	}
	if want := `level=error msg="SQL: select 2" error="line1\nline2 şifre\x00" ms=5200`; events[0] != want {
		t.Errorf("got %s", events[0])
	}
	if len(events[1]) > maxEventText || strings.ContainsRune(events[1], '\uFFFD') {
		t.Errorf("long event not cut correctly: %d bytes", len(events[1]))
	}
}

func TestRotatingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "a.log")
	r, err := openRotatingFile(path, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"111111\n", "222222\n", "333333\n"} {
		if _, err := r.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	r.file.Close()
	cur, _ := os.ReadFile(path)
	old, _ := os.ReadFile(path + ".old")
	if string(cur) != "333333\n" || string(old) != "222222\n" {
		t.Errorf("current %q, old %q", cur, old)
	}
}
