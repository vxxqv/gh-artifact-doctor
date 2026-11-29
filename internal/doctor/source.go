package doctor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GHRunner executes gh with individual command arguments.
type GHRunner func(context.Context, ...string) ([]byte, error)

// RunGH invokes the local GitHub CLI without a shell.
func RunGH(ctx context.Context, args ...string) ([]byte, error) {
	data, err := exec.CommandContext(ctx, "gh", args...).Output()
	if err == nil {
		return data, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		if message := strings.TrimSpace(string(failed.Stderr)); message != "" {
			return nil, fmt.Errorf("gh: %s", message)
		}
	}
	return nil, fmt.Errorf("run gh: %w", err)
}

func inspect(ctx context.Context, input options, gh GHRunner) (report, error) {
	if input.fixture != "" {
		return inspectFixture(input)
	}
	request, err := parseTarget(input.runURL)
	if err != nil {
		return report{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	runJSON, err := gh(ctx, "api", "--hostname", "github.com", "--method", "GET", request.endpoint())
	if err != nil {
		return report{}, fmt.Errorf("get workflow run: %w", err)
	}
	run, err := decodeRun(runJSON, &request)
	if err != nil {
		return report{}, err
	}
	artifactJSON, err := gh(ctx, "api", "--hostname", "github.com", "--method", "GET",
		"--paginate", "--slurp", request.endpoint()+"/artifacts?per_page=100")
	if err != nil {
		return report{}, fmt.Errorf("list workflow run artifacts: %w", err)
	}
	return reportArtifacts(run, artifactJSON, input.names)
}

func inspectFixture(input options) (report, error) {
	runJSON, err := os.ReadFile(filepath.Join(input.fixture, "run.json"))
	if err != nil {
		return report{}, fmt.Errorf("read run fixture: %w", err)
	}
	run, err := decodeRun(runJSON, nil)
	if err != nil {
		return report{}, err
	}
	artifactJSON, err := os.ReadFile(filepath.Join(input.fixture, "artifacts.json"))
	if err != nil {
		return report{}, fmt.Errorf("read artifact fixture: %w", err)
	}
	return reportArtifacts(run, artifactJSON, input.names)
}

func reportArtifacts(run runSummary, data []byte, names []string) (report, error) {
	artifacts, inventory, err := decodeArtifacts(data, run.ID)
	if err != nil {
		return report{}, err
	}
	return diagnose(run, inventory, artifacts, names), nil
}
