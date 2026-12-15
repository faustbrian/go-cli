package cli_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestRequiredDocumentationSetIsPresentAndSubstantive(t *testing.T) {
	t.Parallel()

	required := map[string][]string{
		"README.md": {
			"go get github.com/faustbrian/go-cli/v2@v2",
			"explicit, typed Go command framework",
			"ECS",
		},
		"docs/architecture.md":        {"Lifecycle", "errors.Join", "middleware"},
		"docs/commands.md":            {"ValueExplicit", "TypedOption", "Secret"},
		"docs/parsing.md":             {"--name=value", "Invalid UTF-8", "Windows"},
		"docs/output.md":              {"go-cli/v1", "short write", "stderr"},
		"docs/errors-and-shutdown.md": {"130", "ShutdownController", "signal.Stop"},
		"docs/generation.md":          {"PowerShell", "__complete", "never edits"},
		"docs/operations.md":          {"ECS one-off task", "CI job", "Backfill"},
		"docs/integrations.md":        {"config", "prompts", "telemetry"},
		"docs/migrations.md":          {"Cobra", "Symfony Console", "Laravel Artisan"},
		"docs/security.md":            {"process", "terminal controls", "unsafe"},
		"docs/threat-model.md":        {"Trust boundaries", "Accepted risk", "go-cli maintainers"},
		"docs/performance.md":         {"urfave/cli", "Kong", "standard `flag`"},
		"docs/mutation.md":            {"100% efficacy", "no survivors", "release blocker"},
		"docs/compatibility.md":       {"Semantic Versioning", "GOWORK=off", "SBOM"},
		"docs/troubleshooting.md":     {"FAQ", "NonInteractive", "global registry"},
		"docs/limitations.md":         {"prompts", "Cobra", "does not"},
		"SECURITY.md":                 {"Security Advisories", "os.Exit", "signal"},
		"CHANGELOG.md":                {"Unreleased"},
		"LICENSE":                     {"MIT License"},
	}
	for path, phrases := range required {
		path := path
		phrases := phrases
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			// #nosec G304 -- path comes from the fixed required-document map.
			contents, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			if len(contents) < 100 {
				t.Fatalf("%s is not substantive", path)
			}
			for _, phrase := range phrases {
				if !strings.Contains(string(contents), phrase) {
					t.Errorf("%s does not contain %q", path, phrase)
				}
			}
		})
	}
}

// The command guide's Go blocks are copied from executable Examples, so this
// test requires each block to equal one whole top-level function declaration
// in example_test.go, keeping every block compiled and output-checked.
func TestCommandGuideGoBlocksAreExamples(t *testing.T) {
	t.Parallel()

	guide, err := os.ReadFile("docs/commands.md")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "example_test.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	functions := make(map[string]bool)
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok {
			start := fileSet.Position(function.Pos()).Offset
			end := fileSet.Position(function.End()).Offset
			functions[string(source[start:end])] = true
		}
	}
	blocks := 0
	for _, section := range strings.Split(string(guide), "```go\n")[1:] {
		block, _, closed := strings.Cut(section, "```")
		if !closed {
			t.Fatalf("unterminated Go block: %.80q", section)
		}
		blocks++
		if !functions[strings.TrimSuffix(block, "\n")] {
			t.Errorf("docs/commands.md Go block is not a whole function in example_test.go:\n%s", block)
		}
	}
	if blocks < 6 {
		t.Fatalf("docs/commands.md has %d Go blocks, want the documented examples", blocks)
	}
}
