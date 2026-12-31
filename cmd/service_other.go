//go:build !windows

package main

import "errors"

func isService() bool { return false }

func runService() {}

func serviceCommand(string) error { return errors.New("service commands work on Windows only") }
