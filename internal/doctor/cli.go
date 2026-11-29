package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const helpText = `Usage:
  gh artifact-doctor <GitHub Actions run URL> --expect <name> [options]
  gh artifact-doctor --fixture <directory> --expect <name> [options]

Options:
  --expect <name>        Check an exact artifact name (repeatable).
  --format <text|json>   Report format (default: text).
  --fixture <directory>  Read run.json and artifacts.json without contacting GitHub.
  -h, --help             Show this help.
  --version              Print the version.

Exit status:
  0  All expected artifacts are available
  1  At least one expected artifact is missing, expired, or duplicated
  2  Usage error or an inventory could not be verified
`

type options struct {
	runURL  string
	fixture string
	format  string
	names   []string
	help    bool
	version bool
}

func parseArgs(args []string) (options, error) {
	input := options{format: "text"}
	seenNames := make(map[string]bool)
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
		case "--expect", "--format", "--fixture":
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
			if seenNames[value] {
				return input, fmt.Errorf("artifact name %q was repeated", value)
			}
			input.names = append(input.names, value)
			seenNames[value] = true
		case "--fixture":
			if input.fixture != "" {
				return input, errors.New("specify one fixture directory")
			}
			input.fixture = value
		case "--format":
			if formatSet || (value != "text" && value != "json") {
				return input, errors.New("specify --format once as text or json")
			}
			input.format = value
			formatSet = true
		}
	}
	if input.help || input.version {
		return input, nil
	}
	if (input.runURL == "") == (input.fixture == "") {
		return input, errors.New("specify either one Actions run URL or --fixture")
	}
	if len(input.names) == 0 {
		return input, errors.New("specify at least one --expect artifact name")
	}
	return input, nil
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

func render(w io.Writer, format string, result report) error {
	if format == "json" {
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}
	return renderText(w, result)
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

	result, err := inspect(ctx, input, gh)
	if err != nil {
		fmt.Fprintf(stderr, "artifact-doctor: %s\n", err)
		return 2
	}
	if err := render(stdout, input.format, result); err != nil {
		fmt.Fprintf(stderr, "artifact-doctor: write report: %s\n", err)
		return 2
	}
	for _, check := range result.Checks {
		if check.Status != "available" {
			return 1
		}
	}
	return 0
}
