package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const helpText = `Usage:
  gh artifact-doctor <GitHub Actions run URL> (--expect <name> | --shards <prefix:count>) [options]
  gh artifact-doctor --fixture <directory> (--expect <name> | --shards <prefix:count>) [options]

Options:
  --expect <name>         Check an exact artifact name (repeatable).
  --shards <prefix:count>  Check <prefix>-1 through <prefix>-<count> (repeatable, max 100).
  --baseline-run <URL>    Compare the specified run with an earlier or reference run.
  --format <format>      Report format: text (default), json, or markdown.
  --fixture <directory>   Read run.json and artifacts.json without contacting GitHub.
  -h, --help              Show this help.
  --version               Print the version.

Exit status:
  0  All expected artifacts are available
  1  At least one expected artifact is missing, expired, or duplicated
  2  Usage error or an inventory could not be verified
`

type options struct {
	runURL      string
	baselineURL string
	fixture     string
	format      string
	names       []string
	help        bool
	version     bool
}

func parseArgs(args []string) (options, error) {
	input := options{format: "text"}
	seenNames := make(map[string]bool)
	explicitNames := make(map[string]bool)
	addName := func(name string) {
		if !seenNames[name] {
			input.names = append(input.names, name)
			seenNames[name] = true
		}
	}
	var formatSet bool
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--help", "-h":
			input.help = true
			continue
		case "--version":
			input.version = true
			continue
		}

		if !strings.HasPrefix(arg, "-") {
			if input.runURL != "" {
				return input, errors.New("specify one Actions run URL")
			}
			input.runURL = arg
			continue
		}

		flag, value, hasValue := strings.Cut(arg, "=")
		switch flag {
		case "--expect", "--shards", "--format", "--fixture", "--baseline-run":
		default:
			return input, fmt.Errorf("unknown option %q", flag)
		}
		if !hasValue {
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				return input, fmt.Errorf("%s requires a value", flag)
			}
			i++
			value = args[i]
		}
		if strings.TrimSpace(value) == "" {
			return input, fmt.Errorf("%s requires a nonempty value", flag)
		}
		switch flag {
		case "--expect":
			if explicitNames[value] {
				return input, fmt.Errorf("artifact name %q was repeated", value)
			}
			explicitNames[value] = true
			addName(value)
		case "--shards":
			prefix, count, err := parseShards(value)
			if err != nil {
				return input, err
			}
			for i := 1; i <= count; i++ {
				addName(prefix + "-" + strconv.Itoa(i))
			}
		case "--fixture":
			if input.fixture != "" {
				return input, errors.New("specify one fixture directory")
			}
			input.fixture = value
		case "--baseline-run":
			if input.baselineURL != "" {
				return input, errors.New("specify --baseline-run once")
			}
			input.baselineURL = value
		case "--format":
			if formatSet || (value != "text" && value != "json" && value != "markdown") {
				return input, errors.New("specify --format once as text, json, or markdown")
			}
			input.format = value
			formatSet = true
		}
	}
	if input.help || input.version {
		return input, nil
	}
	if input.baselineURL != "" && input.fixture != "" {
		return input, errors.New("--baseline-run requires a live candidate run URL and cannot be used with --fixture")
	}
	if (input.runURL == "") == (input.fixture == "") {
		return input, errors.New("specify either one Actions run URL or --fixture")
	}
	if len(input.names) == 0 {
		return input, errors.New("specify at least one --expect or --shards")
	}
	return input, nil
}

func parseShards(value string) (string, int, error) {
	prefix, decimal, found := strings.Cut(value, ":")
	if !found || strings.TrimSpace(prefix) == "" {
		return "", 0, errors.New("--shards requires a nonempty prefix in PREFIX:COUNT")
	}
	count, err := strconv.Atoi(decimal)
	if err != nil || count < 1 || count > 100 || strings.Trim(decimal, "0123456789") != "" {
		return "", 0, errors.New("--shards count must be an ASCII decimal integer from 1 to 100")
	}
	return prefix, count, nil
}

func renderText(w io.Writer, result report) error {
	var text strings.Builder
	run := result.Run
	fmt.Fprintf(&text, "%s · run %d · %s", run.Repository, run.ID, run.Status)
	if run.Conclusion != nil {
		fmt.Fprintf(&text, " (%s)", *run.Conclusion)
	}
	fmt.Fprintf(&text, "\nReported run attempt: %d\n", run.ReportedAttempt)
	fmt.Fprintf(&text, "Run-level inventory: %d artifacts across %d page(s)\n", result.Inventory.TotalArtifacts, result.Inventory.Pages)
	if !run.Final {
		text.WriteString("The run is still in progress. These findings are provisional.\n")
	}
	for _, check := range result.Checks {
		fmt.Fprintf(&text, "\n%-10s %q (%d active, %d expired)\n", check.Status, check.Name, check.ActiveCount, check.ExpiredCount)
		for _, artifact := range check.Artifacts {
			state := "active"
			if artifact.Expired {
				state = "expired"
			}
			fmt.Fprintf(&text, "  #%d  %s", artifact.ID, state)
			if artifact.Digest != nil {
				fmt.Fprintf(&text, "  %q", *artifact.Digest)
			}
			text.WriteByte('\n')
		}
	}
	_, err := io.WriteString(w, text.String())
	return err
}

func render(w io.Writer, input options, candidate report, baseline *report) error {
	switch {
	case input.format == "json":
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		if baseline != nil {
			return encoder.Encode(comparisonReport{report: candidate, Baseline: *baseline})
		}
		return encoder.Encode(candidate)
	case baseline != nil:
		return renderComparison(w, *baseline, candidate, input.format == "markdown")
	case input.format == "markdown":
		return renderMarkdown(w, candidate, input.fixture != "")
	default:
		return renderText(w, candidate)
	}
}

// Run executes the CLI and returns its process exit status.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer, gh GHRunner, version string) int {
	input, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "artifact-doctor: %s\nUse --help for usage.\n", err)
		return 2
	}
	if input.help || input.version {
		message := helpText
		if !input.help {
			message = version + "\n"
		}
		if _, err := io.WriteString(stdout, message); err != nil {
			fmt.Fprintf(stderr, "artifact-doctor: write output: %s\n", err)
			return 2
		}
		return 0
	}

	candidate, baseline, err := inspect(ctx, input, gh)
	if err != nil {
		fmt.Fprintf(stderr, "artifact-doctor: %s\n", err)
		return 2
	}
	if err := render(stdout, input, candidate, baseline); err != nil {
		fmt.Fprintf(stderr, "artifact-doctor: write report: %s\n", err)
		return 2
	}
	for _, check := range candidate.Checks {
		if check.Status != "available" {
			return 1
		}
	}
	return 0
}
