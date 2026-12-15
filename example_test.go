package cli_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	cli "github.com/faustbrian/go-cli/v2"
)

func ExampleApplication_Run() {
	name := cli.StringArgument("name")
	application, err := cli.Compile(cli.NewCommand(
		"hello",
		cli.WithArguments(name),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().SetData("hello " + name.Get(invocation.Input()))
		}),
	))
	if err != nil {
		panic(err)
	}
	stdout := new(bytes.Buffer)
	result := application.Run(context.Background(), cli.Request{
		Args: []string{"Brian"}, Stdout: stdout,
	})
	fmt.Print(stdout.String())
	fmt.Println(result.ExitCode)
	// Output:
	// hello Brian
	// 0
}

func ExampleApplication_Run_json() {
	application, err := cli.Compile(cli.NewCommand(
		"status",
		cli.WithInteraction(cli.InteractionForbidden),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().SetData(map[string]string{"status": "ok"})
		}),
	))
	if err != nil {
		panic(err)
	}
	stdout := new(bytes.Buffer)
	application.Run(context.Background(), cli.Request{
		Stdout:         stdout,
		Output:         cli.OutputPolicy{Mode: cli.OutputJSON, NoColor: true},
		NonInteractive: true,
	})
	fmt.Print(stdout.String())
	// Output:
	// {"schema":"go-cli/v1","ok":true,"data":{"status":"ok"}}
}

// run prints one invocation's stdout, stderr and exit status for the examples.
func run(application *cli.Application, args ...string) {
	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	result := application.Run(context.Background(), cli.Request{
		Args: args, Stdout: stdout, Stderr: stderr,
	})
	fmt.Print(stdout.String(), stderr.String())
	fmt.Println("exit", result.ExitCode)
}

func ExampleWithOptions() {
	retries := cli.IntOption("retries").Default(3).Description("attempts before giving up")
	region := cli.StringOption("region").Short('r').Required()
	application, err := cli.Compile(cli.NewCommand(
		"deploy",
		cli.WithOptions(retries, region),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			input := invocation.Input()
			return invocation.Output().SetData(fmt.Sprintf(
				"region=%s retries=%d (%v)",
				region.Get(input), retries.Get(input), retries.State(input) == cli.ValueDefaulted,
			))
		}),
	))
	if err != nil {
		panic(err)
	}
	run(application, "--region", "eu")
	run(application, "-r", "us", "--retries=5")
	run(application)
	// Output:
	// region=eu retries=3 (true)
	// exit 0
	// region=us retries=5 (false)
	// exit 0
	// Error: required option --region is missing
	// exit 2
}

func Example_arguments() {
	source := cli.StringArgument("source")
	targets := cli.StringsArgument("targets")
	application, err := cli.Compile(cli.NewCommand(
		"copy",
		cli.WithArguments(source, targets),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			input := invocation.Input()
			return invocation.Output().SetData(fmt.Sprintf(
				"%s -> %s", source.Get(input), strings.Join(targets.Get(input), ", "),
			))
		}),
	))
	if err != nil {
		panic(err)
	}
	run(application, "a.txt", "b.txt", "c.txt")
	run(application)
	// Output:
	// a.txt -> b.txt, c.txt
	// exit 0
	// Error: missing required argument source
	// exit 2
}

func Example_subcommands() {
	name := cli.StringArgument("name")
	add := cli.NewCommand(
		"add",
		cli.WithSummary("add a user"),
		cli.WithArguments(name),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			return invocation.Output().Info("added " + name.Get(invocation.Input()))
		}),
	)
	application, err := cli.Compile(cli.NewCommand(
		"admin",
		cli.WithSubcommands(cli.NewCommand("user", cli.WithSubcommands(add))),
	))
	if err != nil {
		panic(err)
	}
	run(application, "user", "add", "ada")
	run(application, "user", "remove", "ada")
	// Output:
	// added ada
	// exit 0
	// Error: unknown command "remove"
	// exit 2
}

func Example_validation() {
	from := cli.IntOption("from").Default(1)
	to := cli.IntOption("to").Required()
	application, err := cli.Compile(cli.NewCommand(
		"range",
		cli.WithOptions(from, to),
		cli.WithValidation(func(_ context.Context, input cli.Input) error {
			if to.Get(input) < from.Get(input) {
				return errors.New("--to must not be before --from")
			}
			return nil
		}),
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			input := invocation.Input()
			return invocation.Output().SetData(to.Get(input) - from.Get(input) + 1)
		}),
	))
	if err != nil {
		panic(err)
	}
	run(application, "--to", "3")
	run(application, "--from", "5", "--to", "3")
	// Output:
	// 3
	// exit 0
	// Error: command validation failed: --to must not be before --from
	// exit 1
}

func ExampleWithExitCodePolicy() {
	fail := cli.BoolOption("fail")
	application, err := cli.Compile(
		cli.NewCommand(
			"sync",
			cli.WithOptions(fail),
			cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
				if fail.Get(invocation.Input()) {
					return errors.New("upstream unavailable")
				}
				return nil
			}),
		),
		cli.WithExitCodePolicy(cli.ExitCodePolicy{Command: 3}),
	)
	if err != nil {
		panic(err)
	}
	run(application)
	run(application, "--fail")
	run(application, "--unknown")
	// Output:
	// exit 0
	// Error: command execution failed: upstream unavailable
	// exit 3
	// Error: invalid command invocation: unknown option
	// exit 2
}

func ExampleOutput_Warn() {
	application, err := cli.Compile(cli.NewCommand(
		"migrate",
		cli.WithHandler(func(_ context.Context, invocation cli.Invocation) error {
			output := invocation.Output()
			if err := output.Warn("3 rows skipped"); err != nil {
				return err
			}
			if err := output.Success("migration applied"); err != nil {
				return err
			}
			return output.SetData("12 rows applied")
		}),
	))
	if err != nil {
		panic(err)
	}
	for _, mode := range []cli.OutputMode{cli.OutputHuman, cli.OutputJSON} {
		stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
		application.Run(context.Background(), cli.Request{
			Stdout: stdout, Stderr: stderr, Output: cli.OutputPolicy{Mode: mode},
		})
		fmt.Printf("stdout: %sstderr: %q\n", stdout.String(), stderr.String())
	}
	// Output:
	// stdout: 12 rows applied
	// stderr: "Warning: 3 rows skipped\nSuccess: migration applied\n"
	// stdout: {"schema":"go-cli/v1","ok":true,"data":"12 rows applied","warnings":["3 rows skipped"]}
	// stderr: ""
}

// ExampleExit shows the opt-in process boundary for main. It compiles but does
// not run, because Exit ends the process.
func ExampleExit() {
	application, err := cli.Compile(cli.NewCommand(
		"worker",
		cli.WithHandler(func(ctx context.Context, _ cli.Invocation) error {
			<-ctx.Done() // SIGINT or SIGTERM cancels the context.
			return ctx.Err()
		}),
	))
	if err != nil {
		cli.Exit(cli.Result{ExitCode: 70})
	}
	ctx, stop := cli.NotifyContext(context.Background())
	result := application.Run(ctx, cli.Request{
		Args: os.Args[1:], Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
	})
	stop()
	cli.Exit(result) // 130 after a signal; Exit skips deferred calls.
}
