package clitest_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"

	cli "github.com/faustbrian/go-cli/v2"
	"github.com/faustbrian/go-cli/v2/clitest"
)

func TestHarnessExecutesWithoutProcessGlobalMutation(t *testing.T) {
	t.Parallel()

	stdinValue := make(chan string, 1)
	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithSubcommands(cli.NewCommand(
			"read",
			cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
				input, err := io.ReadAll(invocation.IO().Stdin)
				if err != nil {
					return err
				}
				stdinValue <- string(input)
				return invocation.Output().SetData("done")
			}),
		)),
	))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}

	execution := clitest.Run(t, application, []string{"read"}, clitest.WithStdin("payload"))
	execution.AssertSuccess(t)
	execution.AssertExitCode(t, 0)
	execution.AssertStdout(t, "done\n")
	execution.AssertStderr(t, "")
	execution.AssertCommand(t, "read")
	if got := <-stdinValue; got != "payload" {
		t.Fatalf("stdin = %q, want payload", got)
	}
}

func TestHarnessAssertsClassifiedFailures(t *testing.T) {
	t.Parallel()

	application, err := cli.Compile(cli.NewCommand("tool"))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}
	execution := clitest.Run(t, application, []string{"unexpected"})
	execution.AssertErrorIs(t, cli.ErrUsage)
	execution.AssertExitCode(t, 2)
	if !errors.Is(execution.Result.Err, cli.ErrUsage) {
		t.Fatalf("error = %v, want usage", execution.Result.Err)
	}
}

// recordingTB keeps assertion failures from stopping the enclosing test.
type recordingTB struct {
	testing.TB
	failures []string
}

func (recorder *recordingTB) Helper() {}

func (recorder *recordingTB) Fatalf(format string, arguments ...any) {
	recorder.failures = append(recorder.failures, fmt.Sprintf(format, arguments...))
}

func TestHarnessContainsAssertions(t *testing.T) {
	t.Parallel()

	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			if err := invocation.Output().Warn("disk nearly full"); err != nil {
				return err
			}
			return invocation.Output().SetData("backup complete in 3s")
		}),
	))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}
	execution := clitest.Run(t, application, nil)
	execution.AssertStdoutContains(t, "backup complete")
	execution.AssertStdoutNotContains(t, "disk")
	execution.AssertStderrContains(t, "Warning: disk nearly full")
	execution.AssertStderrNotContains(t, "backup")

	recorder := &recordingTB{TB: t}
	execution.AssertStdoutContains(recorder, "disk")
	execution.AssertStdoutNotContains(recorder, "backup")
	execution.AssertStderrContains(recorder, "backup")
	execution.AssertStderrNotContains(recorder, "disk")
	want := []string{
		`stdout = "backup complete in 3s\n", want it to contain "disk"`,
		`stdout = "backup complete in 3s\n", want it not to contain "backup"`,
		`stderr = "Warning: disk nearly full\n", want it to contain "backup"`,
		`stderr = "Warning: disk nearly full\n", want it not to contain "disk"`,
	}
	if !slices.Equal(recorder.failures, want) {
		t.Fatalf("failures = %q, want %q", recorder.failures, want)
	}
}
