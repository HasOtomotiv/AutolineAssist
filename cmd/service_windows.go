package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName = "AutolineAssist"
	// A virtual account: no password, no administrator rights.
	serviceAccount = `NT SERVICE\` + serviceName

	eventInfo    = 1
	eventWarning = 2
	eventError   = 3

	// Longer than the 10 seconds Echo gives running requests to finish.
	stopTimeout = 20 * time.Second
)

func isService() bool {
	ok, err := svc.IsWindowsService()
	return err == nil && ok
}

// runService is called when the Windows service manager started the program.
func runService() {
	if elog, err := eventlog.Open(serviceName); err == nil {
		defer elog.Close()
		log.AddHook(eventHook{func(level log.Level, text string) error {
			switch {
			case level <= log.ErrorLevel:
				return elog.Error(eventError, text)
			case level == log.WarnLevel:
				return elog.Warning(eventWarning, text)
			}
			return elog.Info(eventInfo, text)
		}})
	}
	log.SetOutput(io.Discard) // a service has no console

	if err := svc.Run(serviceName, handler{}); err != nil {
		log.Errorf("service failed: %v", err)
	}
}

type handler struct{}

func (handler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending, WaitHint: 30000}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() { done <- serve(ctx, func() { ready <- struct{}{} }) }()

	stopping := false

	for {
		select {
		case <-ready:
			if !stopping {
				status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
			}
		case err := <-done:
			if err != nil {
				// A non-zero exit code makes Windows run the recovery actions.
				log.Errorf("service stopped: %v", err)
				return true, 1
			}
			log.Info("service stopped")
			return false, 0
		case r := <-requests:
			switch r.Cmd {
			case svc.Interrogate:
				status <- r.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending, WaitHint: uint32(stopTimeout.Milliseconds())}
				stopping = true
				cancel()
			}
		}
	}
}

// serve runs the server with the files next to the exe, because Windows starts
// services in System32.
func serve(ctx context.Context, ready func()) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.Chdir(filepath.Dir(exe)); err != nil {
		return err
	}
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	level, err := parseLogLevel(cfg.LogLevel, log.DebugLevel)
	if err != nil {
		return err
	}
	log.SetLevel(level)
	// The file has every query. Without it the service still works.
	if file, err := openRotatingFile(logFile, logFileMaxSize); err != nil {
		log.Warnf("log file could not be opened: %v", err)
	} else {
		log.SetFormatter(&log.TextFormatter{DisableColors: true, FullTimestamp: true})
		log.SetOutput(file)
	}
	return run(ctx, cfg, ready)
}

func serviceCommand(command string) error {
	var action func(*mgr.Mgr) error
	switch command {
	case "install":
		action = install
	case "uninstall":
		action = uninstall
	case "start":
		action = start
	case "stop":
		action = stop
	default:
		return fmt.Errorf("unknown command %q, use install, uninstall, start or stop", command)
	}

	m, err := mgr.Connect()
	if err == nil {
		defer m.Disconnect()
		err = action(m)
	}
	switch {
	case err == nil:
		fmt.Printf("%s: %s ok\n", serviceName, command)
		return nil
	case errors.Is(err, windows.ERROR_ACCESS_DENIED):
		return fmt.Errorf("%s: %w (run as administrator)", command, err)
	}
	return fmt.Errorf("%s: %w", command, err)
}

func install(m *mgr.Mgr) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), configFile)); err != nil {
		return fmt.Errorf("%s must be next to the exe: %w", configFile, err)
	}

	s, err := m.CreateService(serviceName, exe, mgr.Config{
		DisplayName:      "Autoline Assist",
		Description:      "Autoline invoice comparison and parts export web application",
		StartType:        mgr.StartAutomatic,
		DelayedAutoStart: true, // start after the network
		ErrorControl:     mgr.ErrorNormal,
		ServiceStartName: serviceAccount,
	})
	if err != nil {
		return err
	}
	defer s.Close()

	err = s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
		{Type: mgr.ServiceRestart, Delay: time.Minute},
		{Type: mgr.ServiceRestart, Delay: 5 * time.Minute}, // also for later failures
	}, 24*60*60)
	if err == nil {
		err = s.SetRecoveryActionsOnNonCrashFailures(true)
	}
	if err != nil {
		// The service works without it.
		fmt.Fprintf(os.Stderr, "warning: automatic restart after a failure is not set: %v\n", err)
	}

	_ = eventlog.Remove(serviceName) // left over from an earlier installation
	if err := eventlog.InstallAsEventCreate(serviceName, eventlog.Info|eventlog.Warning|eventlog.Error); err != nil {
		_ = s.Delete()
		return fmt.Errorf("event log source: %w", err)
	}
	return nil
}

func uninstall(m *mgr.Mgr) error {
	if err := stop(m); err != nil {
		return err
	}
	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.Delete(); err != nil {
		return err
	}
	return eventlog.Remove(serviceName)
}

func start(m *mgr.Mgr) error {
	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.Start(); err != nil {
		return err
	}
	if err := waitFor(s, svc.Running); err != nil {
		return fmt.Errorf("%w; see the Application event log, source %s", err, serviceName)
	}
	return nil
}

// stop does nothing when the service is already stopped.
func stop(m *mgr.Mgr) error {
	s, err := m.OpenService(serviceName)
	if err != nil {
		return err
	}
	defer s.Close()
	if _, err := s.Control(svc.Stop); err != nil {
		if errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
			return nil
		}
		return err
	}
	return waitFor(s, svc.Stopped)
}

func waitFor(s *mgr.Service, want svc.State) error {
	deadline := time.Now().Add(stopTimeout)
	for {
		status, err := s.Query()
		if err != nil {
			return err
		}
		if status.State == want {
			return nil
		}
		if status.State == svc.Stopped {
			return errors.New("the service stopped again")
		}
		if time.Now().After(deadline) {
			return errors.New("timeout waiting for the service")
		}
		time.Sleep(300 * time.Millisecond)
	}
}
