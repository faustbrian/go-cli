package cli_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	cli "github.com/faustbrian/go-cli/v2"
)

func TestExecutableBoundaryMapsOutputStatusAndTermination(t *testing.T) {
	t.Parallel()

	binary := filepath.Join(t.TempDir(), "process-fixture")
	// #nosec G204 -- the command and output path are fixed test inputs.
	build := exec.CommandContext(
		t.Context(), "go", "build", "-trimpath", "-o", binary, "./cmd/process-fixture",
	)
	build.Env = append(os.Environ(), "GOWORK=off")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build process fixture: %v\n%s", err, output)
	}

	t.Run("success", func(t *testing.T) {
		stdout, stderr, status := runProcessFixture(t, binary)
		if status != 0 || stderr != "" {
			t.Fatalf("status = %d, stderr = %q", status, stderr)
		}
		assertProcessEnvelope(t, stdout, true, "")
	})

	t.Run("usage failure", func(t *testing.T) {
		stdout, stderr, status := runProcessFixture(t, binary, "--unknown")
		if status != 2 || stderr != "" {
			t.Fatalf("status = %d, stderr = %q", status, stderr)
		}
		assertProcessEnvelope(t, stdout, false, "unknown_option")
	})

	t.Run("SIGTERM", func(t *testing.T) {
		// #nosec G204 -- binary is built into this test's private temporary directory.
		command := exec.CommandContext(t.Context(), binary, "--await-signal")
		var stdout bytes.Buffer
		command.Stdout = &stdout
		stderr, err := command.StderrPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := command.Start(); err != nil {
			t.Fatal(err)
		}
		ready := make(chan string, 1)
		go func() {
			line, _ := bufio.NewReader(stderr).ReadString('\n')
			ready <- line
		}()
		select {
		case line := <-ready:
			if line != "ready\n" {
				t.Fatalf("readiness = %q", line)
			}
		case <-time.After(5 * time.Second):
			_ = command.Process.Kill()
			t.Fatal("process fixture did not become ready")
		}
		if err := command.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		err = command.Wait()
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || exitError.ExitCode() != 130 {
			t.Fatalf("SIGTERM wait error = %v", err)
		}
		assertProcessEnvelope(t, stdout.String(), false, "canceled")
	})
}

func runProcessFixture(t *testing.T, binary string, args ...string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// #nosec G204 -- binary is built into the caller's private temporary directory.
	command := exec.CommandContext(ctx, binary, args...)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		return stdout.String(), stderr.String(), 0
	}
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) {
		t.Fatalf("run fixture: %v", err)
	}
	return stdout.String(), stderr.String(), exitError.ExitCode()
}

func assertProcessEnvelope(t *testing.T, raw string, ok bool, kind string) {
	t.Helper()
	var envelope struct {
		Schema string `json:"schema"`
		OK     bool   `json:"ok"`
		Error  struct {
			Kind string `json:"kind"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &envelope); err != nil {
		t.Fatalf("decode process output %q: %v", raw, err)
	}
	if envelope.Schema != "go-cli/v1" || envelope.OK != ok || envelope.Error.Kind != kind {
		t.Fatalf("process envelope = %#v", envelope)
	}
}

const processHelperEnvironment = "GO_CLI_PROCESS_HELPER"

// TestProcessHelper is the child side of the NotifyContext and Exit process
// tests; it does nothing unless a parent test re-executes this test binary.
func TestProcessHelper(t *testing.T) {
	switch os.Getenv(processHelperEnvironment) {
	case "":
		t.Skip("runs only as a re-executed child process")
	case "exit":
		cli.Exit(cli.Result{ExitCode: 7})
	case "notify":
		application, err := cli.Compile(cli.NewCommand(
			"worker",
			cli.WithHandler(func(ctx context.Context, _ cli.Invocation) error {
				_, _ = fmt.Fprintln(os.Stderr, "ready")
				<-ctx.Done()
				return ctx.Err()
			}),
		))
		if err != nil {
			cli.Exit(cli.Result{ExitCode: 70})
		}
		ctx, stop := cli.NotifyContext(context.Background())
		result := application.Run(ctx, cli.Request{Stdout: os.Stdout, Stderr: io.Discard})
		stop()
		cli.Exit(result)
	case "stuck-cleanup":
		application, err := cli.Compile(cli.NewCommand(
			"worker",
			cli.WithHandler(func(ctx context.Context, _ cli.Invocation) error {
				_, _ = fmt.Fprintln(os.Stderr, "ready")
				<-ctx.Done()
				return ctx.Err()
			}),
			cli.WithCleanup(func(context.Context, cli.Invocation) error {
				_, _ = fmt.Fprintln(os.Stderr, "cleanup")
				<-make(chan struct{}) // A cleanup hook that ignores its deadline.
				return nil
			}),
		))
		if err != nil {
			cli.Exit(cli.Result{ExitCode: 70})
		}
		ctx, stop := cli.NotifyContext(context.Background())
		result := application.Run(ctx, cli.Request{Stdout: os.Stdout, Stderr: io.Discard})
		stop()
		cli.Exit(result)
	}
	t.Fatalf("unknown helper mode %q", os.Getenv(processHelperEnvironment))
}

func processHelper(t *testing.T, mode string) *exec.Cmd {
	t.Helper()
	// #nosec G204,G702 -- re-executes this test binary with a fixed test selector.
	command := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestProcessHelper$", "-test.count=1")
	command.Env = append(os.Environ(), processHelperEnvironment+"="+mode)

	return command
}

func TestExitEndsTheProcessWithTheResultStatus(t *testing.T) {
	t.Parallel()

	err := processHelper(t, "exit").Run()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() != 7 {
		t.Fatalf("helper wait error = %v, want exit status 7", err)
	}
}

func TestNotifyContextCancelsRunOnInterruptAndTerminate(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal delivery")
	}

	for _, delivered := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(delivered.String(), func(t *testing.T) {
			t.Parallel()
			command := processHelper(t, "notify")
			var stdout bytes.Buffer
			command.Stdout = &stdout
			stderr, err := command.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := command.Start(); err != nil {
				t.Fatal(err)
			}
			ready := make(chan string, 1)
			go func() {
				line, _ := bufio.NewReader(stderr).ReadString('\n')
				ready <- line
			}()
			select {
			case line := <-ready:
				if line != "ready\n" {
					_ = command.Process.Kill()
					t.Fatalf("readiness = %q", line)
				}
			case <-time.After(10 * time.Second):
				_ = command.Process.Kill()
				t.Fatal("helper did not become ready")
			}
			if err := command.Process.Signal(delivered); err != nil {
				t.Fatal(err)
			}
			err = command.Wait()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) || exitError.ExitCode() != 130 {
				t.Fatalf("helper wait error = %v, stdout = %q; want exit status 130", err, stdout.String())
			}
			if stdout.String() != "" {
				t.Fatalf("stdout = %q, want no success output", stdout.String())
			}
		})
	}
}

func TestNotifyContextSecondSignalTerminatesStuckCleanup(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX signal delivery")
	}

	for _, delivered := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(delivered.String(), func(t *testing.T) {
			t.Parallel()
			command := processHelper(t, "stuck-cleanup")
			stderr, err := command.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := command.Start(); err != nil {
				t.Fatal(err)
			}
			lines := make(chan string, 2)
			go func() {
				reader := bufio.NewReader(stderr)
				for range 2 {
					line, _ := reader.ReadString('\n')
					lines <- line
				}
			}()
			expectLine := func(want string) {
				t.Helper()
				select {
				case line := <-lines:
					if line != want {
						_ = command.Process.Kill()
						t.Fatalf("helper wrote %q, want %q", line, want)
					}
				case <-time.After(10 * time.Second):
					_ = command.Process.Kill()
					t.Fatalf("helper did not write %q", want)
				}
			}
			expectLine("ready\n")
			if err := command.Process.Signal(delivered); err != nil {
				t.Fatal(err)
			}
			expectLine("cleanup\n")
			waited := make(chan error, 1)
			go func() { waited <- command.Wait() }()
			// Repeat the second signal: one sent before the registration is
			// released is absorbed, and the next must take the default action.
			ticker := time.NewTicker(50 * time.Millisecond)
			defer ticker.Stop()
			deadline := time.After(10 * time.Second)
			for {
				select {
				case err := <-waited:
					var exitError *exec.ExitError
					if !errors.As(err, &exitError) {
						t.Fatalf("helper wait error = %v", err)
					}
					status, ok := exitError.Sys().(syscall.WaitStatus)
					if !ok || !status.Signaled() || status.Signal() != delivered {
						t.Fatalf("helper ended with %v, want termination by %v", err, delivered)
					}
					return
				case <-ticker.C:
					_ = command.Process.Signal(delivered)
				case <-deadline:
					_ = command.Process.Kill()
					<-waited
					t.Fatal("second signal did not terminate the process stuck in cleanup")
				}
			}
		})
	}
}
