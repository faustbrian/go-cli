package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	cli "github.com/faustbrian/go-cli/v2"
)

func TestHumanOutputSeparatesSuccessAndErrors(t *testing.T) {
	t.Parallel()

	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			if err := invocation.Output().Info("starting"); err != nil {
				return err
			}
			return invocation.Output().SetData("complete")
		}),
	))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}

	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	result := application.Run(context.Background(), cli.Request{Stdout: stdout, Stderr: stderr})
	if result.Err != nil {
		t.Fatalf("Run() error = %v", result.Err)
	}
	if got, want := stdout.String(), "starting\ncomplete\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}

	failing, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(context.Context, cli.Invocation) error {
			return errors.New("failed\x1b[31m\rnow")
		}),
	))
	if err != nil {
		t.Fatalf("compile failing command: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	result = failing.Run(context.Background(), cli.Request{Stdout: stdout, Stderr: stderr})
	if result.Err == nil {
		t.Fatal("Run() error = nil, want handler error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("error stdout = %q, want empty", stdout.String())
	}
	if got, want := stderr.String(), "Error: command execution failed: failed[31mnow\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestJSONOutputUsesVersionedDeterministicEnvelopes(t *testing.T) {
	t.Parallel()

	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			if err := invocation.Output().Info("not in JSON"); err != nil {
				return err
			}
			return invocation.Output().SetData(map[string]int{"z": 2, "a": 1})
		}),
	))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}

	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	result := application.Run(context.Background(), cli.Request{
		Stdout: stdout,
		Stderr: stderr,
		Output: cli.OutputPolicy{Mode: cli.OutputJSON},
	})
	if result.Err != nil {
		t.Fatalf("Run() error = %v", result.Err)
	}
	if got, want := stdout.String(), "{\"schema\":\"go-cli/v1\",\"ok\":true,\"data\":{\"a\":1,\"z\":2}}\n"; got != want {
		t.Fatalf("JSON stdout = %q, want %q", got, want)
	}
	if stderr.Len() != 0 || strings.Contains(stdout.String(), "\x1b") {
		t.Fatalf("JSON streams = stdout %q, stderr %q", stdout.String(), stderr.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("decode JSON output: %v", err)
	}

	failing, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(context.Context, cli.Invocation) error { return errors.New("boom") }),
	))
	if err != nil {
		t.Fatalf("compile failing command: %v", err)
	}
	stdout.Reset()
	result = failing.Run(context.Background(), cli.Request{
		Stdout: stdout,
		Stderr: stderr,
		Output: cli.OutputPolicy{Mode: cli.OutputJSON},
	})
	if result.Err == nil {
		t.Fatal("Run() error = nil, want command failure")
	}
	if got, want := stdout.String(), "{\"schema\":\"go-cli/v1\",\"ok\":false,\"error\":{\"kind\":\"command\",\"message\":\"command execution failed: boom\"}}\n"; got != want {
		t.Fatalf("JSON error = %q, want %q", got, want)
	}
}

func TestMachineAndQuietModesIsolateDirectHandlerWrites(t *testing.T) {
	t.Parallel()

	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			_, _ = io.WriteString(invocation.IO().Stdout, "direct stdout\n")
			_, _ = io.WriteString(invocation.IO().Stderr, "direct stderr\n")
			return invocation.Output().SetData(map[string]string{"status": "ok"})
		}),
	))
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	result := application.Run(context.Background(), cli.Request{
		Stdout: &stdout, Stderr: &stderr,
		Output: cli.OutputPolicy{Mode: cli.OutputJSON},
	})
	if result.Err != nil || stderr.Len() != 0 {
		t.Fatalf("JSON result = %v, stderr = %q", result.Err, stderr.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("JSON stdout = %q: %v", stdout.String(), err)
	}

	stdout.Reset()
	stderr.Reset()
	result = application.Run(context.Background(), cli.Request{
		Stdout: &stdout, Stderr: &stderr,
		Output: cli.OutputPolicy{Mode: cli.OutputQuiet},
	})
	if result.Err != nil || stdout.Len() != 0 || stderr.String() != "direct stderr\n" {
		t.Fatalf(
			"quiet result = %v, stdout = %q, stderr = %q",
			result.Err, stdout.String(), stderr.String(),
		)
	}
}

func TestQuietSuppressesSuccessButStillRendersErrors(t *testing.T) {
	t.Parallel()

	success, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			_ = invocation.Output().Info("hidden")
			return invocation.Output().SetData("hidden")
		}),
	))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}
	stdout := new(bytes.Buffer)
	stderr := new(bytes.Buffer)
	result := success.Run(context.Background(), cli.Request{
		Stdout: stdout,
		Stderr: stderr,
		Output: cli.OutputPolicy{Mode: cli.OutputQuiet},
	})
	if result.Err != nil || stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("quiet success = (%v, %q, %q)", result.Err, stdout.String(), stderr.String())
	}
}

func TestWriterFailureIsAStableOutputError(t *testing.T) {
	t.Parallel()

	writeFailure := errors.New("writer failed")
	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().SetData("result")
		}),
	))
	if err != nil {
		t.Fatalf("compile command: %v", err)
	}

	result := application.Run(context.Background(), cli.Request{Stdout: failingWriter{err: writeFailure}})
	if !errors.Is(result.Err, cli.ErrOutput) || !errors.Is(result.Err, writeFailure) {
		t.Fatalf("Run() error = %v, want output and writer causes", result.Err)
	}
	var classified *cli.Error
	if !errors.As(result.Err, &classified) || classified.Kind() != cli.ErrorKindOutput {
		t.Fatalf("Run() error = %v, want output kind", result.Err)
	}

	result = application.Run(context.Background(), cli.Request{Stdout: shortWriter{}})
	if !errors.Is(result.Err, io.ErrShortWrite) {
		t.Fatalf("short-write error = %v, want io.ErrShortWrite", result.Err)
	}
}

func TestStatusLinesRenderPerOutputMode(t *testing.T) {
	t.Parallel()

	failure := errors.New("boom")
	compile := func(t *testing.T, fail bool) *cli.Application {
		t.Helper()
		application, err := cli.Compile(cli.NewCommand(
			"tool",
			cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
				output := invocation.Output()
				for _, record := range []func() error{
					func() error { return output.Info("info") },
					func() error { return output.Warn("first\x07 warning") },
					func() error { return output.Success("done\x1b") },
					func() error { return output.Warn("second") },
					func() error { return output.SetData("data") },
				} {
					if err := record(); err != nil {
						return err
					}
				}
				if fail {
					return failure
				}
				return nil
			}),
		))
		if err != nil {
			t.Fatalf("Compile() error = %v", err)
		}
		return application
	}
	cases := []struct {
		name       string
		fail       bool
		mode       cli.OutputMode
		wantStdout string
		wantStderr string
	}{
		{
			name: "human success", mode: cli.OutputHuman,
			wantStdout: "info\ndata\n",
			wantStderr: "Warning: first warning\nSuccess: done\nWarning: second\n",
		},
		{
			name: "json success", mode: cli.OutputJSON,
			wantStdout: `{"schema":"go-cli/v1","ok":true,"data":"data","warnings":["first warning","second"]}` + "\n",
		},
		{
			name: "quiet success", mode: cli.OutputQuiet,
			wantStderr: "Warning: first warning\nWarning: second\n",
		},
		{
			name: "human failure", fail: true, mode: cli.OutputHuman,
			wantStderr: "Warning: first warning\nSuccess: done\nWarning: second\n" +
				"Error: command execution failed: boom\n",
		},
		{
			name: "json failure", fail: true, mode: cli.OutputJSON,
			wantStdout: `{"schema":"go-cli/v1","ok":false,"error":{"kind":"command",` +
				`"message":"command execution failed: boom"},"warnings":["first warning","second"]}` + "\n",
		},
		{
			name: "quiet failure", fail: true, mode: cli.OutputQuiet,
			wantStderr: "Warning: first warning\nWarning: second\nError: command execution failed: boom\n",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var stdout, stderr bytes.Buffer
			result := compile(t, testCase.fail).Run(context.Background(), cli.Request{
				Stdout: &stdout, Stderr: &stderr, Output: cli.OutputPolicy{Mode: testCase.mode},
			})
			if testCase.fail != errors.Is(result.Err, failure) {
				t.Fatalf("Run() error = %v, fail = %v", result.Err, testCase.fail)
			}
			if stdout.String() != testCase.wantStdout || stderr.String() != testCase.wantStderr {
				t.Fatalf("stdout = %q, stderr = %q; want %q, %q",
					stdout.String(), stderr.String(), testCase.wantStdout, testCase.wantStderr)
			}
		})
	}
}

func TestStatusLinesShareTheOutputRecordLimit(t *testing.T) {
	t.Parallel()

	for name, record := range map[string]func(*cli.Output) error{
		"warn":    func(output *cli.Output) error { return output.Warn("") },
		"success": func(output *cli.Output) error { return output.Success("") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			application, err := cli.Compile(cli.NewCommand(
				"tool",
				cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
					for range 999 {
						if err := invocation.Output().Info(""); err != nil {
							return err
						}
					}
					if err := record(invocation.Output()); err != nil {
						return fmt.Errorf("record at limit: %w", err)
					}
					return invocation.Output().Info("")
				}),
			))
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}
			result := application.Run(context.Background(), cli.Request{})
			if !errors.Is(result.Err, cli.ErrOutput) || strings.Contains(result.Err.Error(), "record at limit") {
				t.Fatalf("Run() error = %v, want the record after the status line rejected", result.Err)
			}
			var nilOutput *cli.Output
			if err := record(nilOutput); !errors.Is(err, cli.ErrInternal) {
				t.Fatalf("nil output error = %v, want ErrInternal", err)
			}
			oversized := &cli.Output{}
			if err := oversized.Warn(strings.Repeat("<", 1<<18)); !errors.Is(err, cli.ErrOutput) {
				t.Fatalf("escaped JSON size error = %v, want ErrOutput", err)
			}
		})
	}
}

func TestOutputLimitsAreCumulativeAndRemainClassified(t *testing.T) {
	t.Parallel()

	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			if infoErr := invocation.Output().Info(strings.Repeat("x", (1<<20)-1)); infoErr != nil {
				return infoErr
			}

			return invocation.Output().SetData("overflow")
		}),
	))
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	result := application.Run(context.Background(), cli.Request{})
	if !errors.Is(result.Err, cli.ErrOutput) {
		t.Fatalf("Run() error = %v, want cumulative output limit", result.Err)
	}
	var classified *cli.Error
	if !errors.As(result.Err, &classified) || classified.Kind() != cli.ErrorKindOutput {
		t.Fatalf("Run() error = %v, want output classification", result.Err)
	}

	application, err = cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			for range 1001 {
				if infoErr := invocation.Output().Info(""); infoErr != nil {
					return infoErr
				}
			}

			return nil
		}),
	))
	if err != nil {
		t.Fatalf("Compile() classification command error = %v", err)
	}
	result = application.Run(context.Background(), cli.Request{})
	classified = nil
	if !errors.As(result.Err, &classified) || classified.Kind() != cli.ErrorKindOutput {
		t.Fatalf("record-limit error = %v, want output classification", result.Err)
	}
}

func TestSetDataRejectsCustomSerializationBeforeCallingIt(t *testing.T) {
	t.Parallel()

	marshaled := false
	stringified := false
	application, err := cli.Compile(cli.NewCommand(
		"tool",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().SetData(customOutputValue{
				marshaled:   &marshaled,
				stringified: &stringified,
			})
		}),
	))
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	result := application.Run(context.Background(), cli.Request{})
	if !errors.Is(result.Err, cli.ErrOutput) {
		t.Fatalf("Run() error = %v, want output classification", result.Err)
	}
	if marshaled || stringified {
		t.Fatalf("custom serializers called = (JSON %t, human %t), want neither", marshaled, stringified)
	}
}

func TestSetDataRejectsOmitZeroCallbacksBeforeCallingThem(t *testing.T) {
	t.Parallel()

	for name, makeValue := range map[string]func(*bool) any{
		"value method": func(called *bool) any {
			return struct {
				Value customZeroValue `json:",omitzero"`
			}{Value: customZeroValue{called: called}}
		},
		"pointer field": func(called *bool) any {
			return struct {
				Value *customZeroValue `json:",omitzero"`
			}{Value: &customZeroValue{called: called}}
		},
		"pointer method": func(called *bool) any {
			return struct {
				Value customPointerZeroValue `json:",omitzero"`
			}{Value: customPointerZeroValue{called: called}}
		},
		"interface field": func(called *bool) any {
			return struct {
				Value customZero `json:",omitzero"`
			}{Value: customZeroValue{called: called}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			called := false
			if err := (&cli.Output{}).SetData(makeValue(&called)); !errors.Is(err, cli.ErrOutput) {
				t.Fatalf("SetData() error = %v, want output classification", err)
			}
			if called {
				t.Fatal("SetData() invoked application IsZero callback")
			}
		})
	}
}

type customOutputValue struct {
	marshaled   *bool
	stringified *bool
}

type customZero interface {
	IsZero() bool
}

type customZeroValue struct{ called *bool }

func (value customZeroValue) IsZero() bool {
	*value.called = true

	return true
}

type customPointerZeroValue struct{ called *bool }

func (value *customPointerZeroValue) IsZero() bool {
	*value.called = true

	return true
}

func (value customOutputValue) MarshalJSON() ([]byte, error) {
	*value.marshaled = true
	return []byte(`"custom"`), nil
}

func (value customOutputValue) String() string {
	*value.stringified = true
	return "custom"
}

type failingWriter struct{ err error }

func (writer failingWriter) Write([]byte) (int, error) { return 0, writer.err }

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }
