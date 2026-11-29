package doctor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	runURL      = "https://github.com/Owner/repository/actions/runs/42"
	activeRun   = `{"id":42,"status":"in_progress","conclusion":null,"run_attempt":3,"repository":{"full_name":"owner/repository"}}`
	completeRun = `{"id":42,"status":"completed","conclusion":"success","run_attempt":1,"html_url":"https://github.com/owner/repository/actions/runs/42","repository":{"full_name":"owner/repository"}}`
)

func runCLI(args []string, gh GHRunner) (int, string, string) {
	var out, errOut bytes.Buffer
	code := Run(context.Background(), args, &out, &errOut, gh, "v0.1.0")
	return code, out.String(), errOut.String()
}

func TestLiveRunUsesRunScopedReadOnlyRequests(t *testing.T) {
	wantCalls := [][]string{
		{"api", "--hostname", "github.com", "--method", "GET", "repos/Owner/repository/actions/runs/42"},
		{"api", "--hostname", "github.com", "--method", "GET", "--paginate", "--slurp", "repos/Owner/repository/actions/runs/42/artifacts?per_page=100"},
	}
	responses := []string{
		activeRun,
		`[
			{"total_count":5,"artifacts":[
				{"id":9,"name":"site","expired":false},
				{"id":8,"name":"report","expired":true},
				{"id":3,"name":"previous","expired":true}
			]},
			{"total_count":5,"artifacts":[
				{"id":2,"name":"site","expired":false,"digest":"sha256:abcd","size_in_bytes":56,"created_at":"2026-11-29T08:00:00Z","workflow_run":{"id":42}},
				{"id":4,"name":"report","expired":false}
			]}
		]`,
	}
	call := 0
	gh := func(_ context.Context, got ...string) ([]byte, error) {
		t.Helper()
		if call >= len(wantCalls) || !slices.Equal(got, wantCalls[call]) {
			t.Fatalf("unexpected gh call %d: %v", call, got)
		}
		defer func() { call++ }()
		return []byte(responses[call]), nil
	}
	code, stdout, stderr := runCLI([]string{"--format=json", runURL + "?ignored=1#details", "--expect", "report", "--expect=site", "--expect", "Site", "--expect", "previous"}, gh)
	if code != 1 || stderr != "" || call != len(wantCalls) {
		t.Fatalf("code=%d, stderr=%q, calls=%d", code, stderr, call)
	}
	var result report
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatal(err)
	}
	if result.SchemaVersion != 1 || result.Run.Final || result.Run.ReportedAttempt != 3 ||
		result.Run.Conclusion != nil || result.Run.HeadSHA != nil || result.Inventory != (inventory{Pages: 2, TotalArtifacts: 5}) {
		t.Fatalf("unexpected report: %+v", result)
	}
	expected := []struct {
		name, status    string
		active, expired int
	}{
		{"report", "available", 1, 1},
		{"site", "duplicates", 2, 0},
		{"Site", "missing", 0, 0},
		{"previous", "expired", 0, 1},
	}
	if len(result.Checks) != len(expected) {
		t.Fatalf("expected %d checks, got %+v", len(expected), result.Checks)
	}
	for i, want := range expected {
		got := result.Checks[i]
		if got.Name != want.name || got.Status != want.status || got.ActiveCount != want.active ||
			got.ExpiredCount != want.expired || got.Artifacts == nil || len(got.Artifacts) != want.active+want.expired {
			t.Errorf("check %d = %+v; want %+v", i, got, want)
		}
	}
	matches := result.Checks[1].Artifacts
	if matches[0].ID != 2 || matches[1].ID != 9 || matches[0].Digest == nil ||
		*matches[0].Digest != "sha256:abcd" || matches[0].SizeBytes == nil || *matches[0].SizeBytes != 56 ||
		matches[0].CreatedAt == nil || matches[1].Digest != nil {
		t.Errorf("artifact order or metadata changed: %+v", matches)
	}
}

func noGitHub(t *testing.T) GHRunner {
	t.Helper()
	return func(_ context.Context, args ...string) ([]byte, error) {
		t.Fatalf("unexpected gh invocation: %v", args)
		return nil, nil
	}
}

func TestRationalRouteFixture(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "rational-route")
	args := []string{"--fixture", path, "--expect", "github-pages"}
	code, stdout, stderr := runCLI(args, noGitHub(t))
	if code != 1 || stderr != "" || !strings.Contains(stdout, "vxxqv/rational-route") ||
		!strings.Contains(stdout, "completed (failure)") || !strings.Contains(stdout, "Reported run attempt: 2") ||
		!strings.Contains(stdout, `duplicates "github-pages" (2 active, 0 expired)`) {
		t.Fatalf("code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(append(args, "--format", "json"), noGitHub(t))
	if code != 1 || stderr != "" {
		t.Fatalf("code=%d, stderr=%q", code, stderr)
	}
	var result report
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatal(err)
	}
	if result.Run.ID != 46263619891 || !result.Run.Final || len(result.Checks) != 1 || result.Checks[0].Status != "duplicates" ||
		len(result.Checks[0].Artifacts) != 2 || result.Checks[0].Artifacts[0].Digest == nil || result.Checks[0].Artifacts[1].Digest == nil {
		t.Fatalf("unexpected fixture result: %+v", result)
	}
}

func TestFixtureExitStatuses(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "run.json"), []byte(completeRun), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "artifacts.json")
	args := []string{"--fixture", directory, "--expect=site", "--format=json"}
	for _, tc := range []struct {
		name, data, status, errorText string
		code                          int
	}{
		{"available", `{"total_count":1,"artifacts":[{"id":5,"name":"site","expired":false}]}`, "available", "", 0},
		{"empty", `{"total_count":0,"artifacts":[]}`, "missing", "", 1},
		{"incomplete", `{"total_count":1,"artifacts":[]}`, "", "incomplete artifact inventory", 2},
		{"unreadable", "", "", "read artifact fixture", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.data != "" {
				if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			code, stdout, stderr := runCLI(args, noGitHub(t))
			if code != tc.code {
				t.Fatalf("code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
			}
			if tc.errorText != "" {
				if stdout != "" || !strings.Contains(stderr, tc.errorText) {
					t.Fatalf("stdout=%q, stderr=%q", stdout, stderr)
				}
				return
			}
			if stderr != "" || !strings.Contains(stdout, `"status": "`+tc.status+`"`) {
				t.Fatalf("stdout=%q, stderr=%q", stdout, stderr)
			}
		})
	}
}

func TestUsageRejectsUnsafeTargetsBeforeRequest(t *testing.T) {
	var invalid = [][]string{
		nil,
		{runURL},
		{runURL, "--fixture", "."},
		{runURL, "--expect", "site", "--expect=site"},
		{runURL, "--expect", " "},
		{runURL, "--expect", "site", "--format", "csv"},
	}
	for _, url := range []string{
		"http://github.com/owner/repo/actions/runs/42",
		"https://github.com.evil.invalid/owner/repo/actions/runs/42",
		"https://someone@github.com/owner/repo/actions/runs/42",
		"https://github.com:443/owner/repo/actions/runs/42",
		"https://github.com/owner/repo/actions/runs/42/attempts/2",
		"https://github.com/owner/repo/actions/runs/%34%32",
		"https://github.com/owner/../actions/runs/42",
		"https://github.com/owner/repo/actions/runs/0",
	} {
		invalid = append(invalid, []string{url, "--expect", "site"})
	}
	for _, args := range invalid {
		code, stdout, stderr := runCLI(args, noGitHub(t))
		if code != 2 || stdout != "" || stderr == "" {
			t.Errorf("args=%v code=%d, stdout=%q, stderr=%q", args, code, stdout, stderr)
		}
	}
}

func TestAPIErrorsProduceOnlyStderr(t *testing.T) {
	gh := func(_ context.Context, _ ...string) ([]byte, error) {
		return nil, errors.New("authentication required")
	}
	code, stdout, stderr := runCLI([]string{runURL, "--expect", "site", "--format", "json"}, gh)
	if code != 2 || stdout != "" || !strings.Contains(stderr, "authentication required") {
		t.Fatalf("code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
	}
}

func TestInvalidRunPreventsArtifactQuery(t *testing.T) {
	for _, body := range []string{
		strings.ReplaceAll(completeRun, "42", "73"),
		strings.ReplaceAll(completeRun, "owner/repository", "owner/different"),
		strings.ReplaceAll(completeRun, `"success"`, "null"),
		strings.ReplaceAll(completeRun, `"run_attempt":1`, `"run_attempt":0`),
		strings.ReplaceAll(completeRun, `"id":42`, `"id":0`),
	} {
		calls := 0
		gh := func(_ context.Context, _ ...string) ([]byte, error) {
			calls++
			return []byte(body), nil
		}
		code, stdout, stderr := runCLI([]string{runURL, "--expect", "site"}, gh)
		if code != 2 || calls != 1 || stdout != "" || stderr == "" {
			t.Errorf("body=%q, code=%d, calls=%d, stdout=%q, stderr=%q", body, code, calls, stdout, stderr)
		}
	}
}

func TestArtifactInventoryRejectsBadMetadata(t *testing.T) {
	tests := map[string]string{
		"malformed JSON":      "{",
		"empty pages":         "[]",
		"missing total count": `{"artifacts":[]}`,
		"missing artifacts":   `{"total_count":0}`,
		"null artifacts":      `{"total_count":0,"artifacts":null}`,
		"changed total":       `[{"total_count":2,"artifacts":[{"id":1,"name":"site","expired":false}]},{"total_count":1,"artifacts":[{"id":2,"name":"site","expired":false}]}]`,
		"repeated ID":         `[{"total_count":2,"artifacts":[{"id":1,"name":"site","expired":false}]},{"total_count":2,"artifacts":[{"id":1,"name":"site","expired":false}]}]`,
		"foreign run":         `{"total_count":1,"artifacts":[{"id":1,"name":"site","expired":false,"workflow_run":{"id":73}}]}`,
		"missing expired":     `{"total_count":1,"artifacts":[{"id":1,"name":"site"}]}`,
		"negative size":       `{"total_count":1,"artifacts":[{"id":1,"name":"site","expired":false,"size_in_bytes":-1}]}`,
		"invalid timestamp":   `{"total_count":1,"artifacts":[{"id":1,"name":"site","expired":false,"created_at":"yesterday"}]}`,
		"empty final page":    `[{"total_count":1,"artifacts":[{"id":1,"name":"site","expired":false}]},{"total_count":1,"artifacts":[]}]`,
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if _, _, err := decodeArtifacts([]byte(data), 42); err == nil {
				t.Errorf("invalid inventory accepted: %s", data)
			}
		})
	}
}

func TestHelpAndVersion(t *testing.T) {
	code, stdout, stderr := runCLI([]string{"--help"}, noGitHub(t))
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Usage:") {
		t.Fatalf("help: code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI([]string{"--version"}, noGitHub(t))
	if code != 0 || stdout != "v0.1.0\n" || stderr != "" {
		t.Fatalf("version: code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
	}
}
