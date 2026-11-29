package doctor

import (
	"context"
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownLiveReport(t *testing.T) {
	apiRun := `{"id":42,"status":"completed","conclusion":"failure","run_attempt":2,"html_url":"https://github.com/owner/repo_name.foo/actions/runs/42?ignored=1#details","repository":{"full_name":"owner/repo_name.foo"}}`
	apiArtifacts := `[{"total_count":4,"artifacts":[
		{"id":15,"name":"site","expired":false},
		{"id":12,"name":"archive","expired":true},
		{"id":10,"name":"site","expired":false},
		{"id":13,"name":"report","expired":false}
	]}]`
	gh := func(_ context.Context, args ...string) ([]byte, error) {
		if strings.HasSuffix(args[len(args)-1], "/artifacts?per_page=100") {
			return []byte(apiArtifacts), nil
		}
		return []byte(apiRun), nil
	}
	args := []string{"--format=markdown", "https://github.com/owner/repo_name.foo/actions/runs/42?foo=bar#summary",
		"--expect=report", "--expect=unknown", "--expect=archive", "--expect=site"}
	code, stdout, stderr := runCLI(args, gh)
	want := strings.Join([]string{
		"### Artifact Doctor",
		"",
		"[owner/repo&#95;name&#46;foo · run 42](https://github.com/owner/repo_name.foo/actions/runs/42) · Status: completed (failure) · Reported attempt: 2",
		"",
		"| Expected artifact | Status | Active | Expired | Evidence IDs |",
		"| --- | --- | ---: | ---: | --- |",
		"| report | available | 1 | 0 | 13 |",
		"| unknown | missing | 0 | 0 | — |",
		"| archive | expired | 0 | 1 | 12 |",
		"| site | duplicates | 2 | 0 | 10, 15 |",
		"",
	}, "\n")
	if code != 1 || stderr != "" || stdout != want {
		t.Fatalf("code=%d, stderr=%q\nreport:\n%s\nwant:\n%s", code, stderr, stdout, want)
	}

	code, stdout, stderr = runCLI(args[:3], gh)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "| report | available |") {
		t.Fatalf("available: code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
	}
}

func TestMarkdownFixtureEscapesReportTextAndSharesJSONSchema(t *testing.T) {
	directory := t.TempDir()
	name := "β | ``` <img> [link](https://outside.test) &vert; !~\r\n| injected |\t\u2028\u202e"
	safeDisplay := "β | ``` <img> [link](https://outside.test) &vert; !~\\u000d\\u000a| injected |\\u0009\\u2028\\u202e"
	status, conclusion := "_progress_\n### Fake", "[external](https://outside.test)<b>"
	run := runRecord{ID: 9004, Status: status, Conclusion: &conclusion, Attempt: 1}
	run.Repository.FullName = "example/playwright-demo"
	expired := false
	count := int64(1)
	artifacts := []artifactRecord{{ID: 12, Name: name, Expired: &expired}}
	for filename, fixture := range map[string]any{
		"run.json":       run,
		"artifacts.json": artifactPage{TotalCount: &count, Artifacts: &artifacts},
	} {
		data, err := json.Marshal(fixture)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, filename), data, 0600); err != nil {
			t.Fatal(err)
		}
	}

	args := []string{"--fixture", directory, "--expect", name}
	code, stdout, stderr := runCLI(append(args, "--format", "markdown"), noGitHub(t))
	if code != 0 || stderr != "" {
		t.Fatalf("code=%d, stderr=%q, stdout=%q", code, stderr, stdout)
	}
	for _, part := range []string{"Saved snapshot · example/playwright-demo · run 9004", "Findings are provisional until the run completes."} {
		if !strings.Contains(stdout, part) {
			t.Errorf("summary missing %q:\n%s", part, stdout)
		}
	}
	if strings.ContainsAny(stdout, "`[]<~\t\r\u2028\u202e") || strings.Count(stdout, "###") != 1 || strings.Count(stdout, ">") != 1 ||
		strings.Contains(stdout, "https://") || strings.Contains(stdout, "&vert;") {
		t.Errorf("unescaped Markdown syntax in report:\n%s", stdout)
	}
	var rows []string
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, "|") {
			rows = append(rows, line)
		}
	}
	if len(rows) != 3 || strings.Count(rows[2], "|") != 6 {
		t.Fatalf("unexpected table structure: %v", rows)
	}
	if cell := strings.Split(rows[2], "|")[1]; html.UnescapeString(strings.TrimSpace(cell)) != safeDisplay {
		t.Errorf("cell = %q, want %q", html.UnescapeString(strings.TrimSpace(cell)), safeDisplay)
	}
	if want := "_progress_\\u000a### Fake ([external](https://outside.test)<b>)"; !strings.Contains(html.UnescapeString(stdout), want) {
		t.Errorf("status and conclusion did not survive as literal text:\n%s", stdout)
	}

	code, stdout, stderr = runCLI(append(args, "--format=json"), noGitHub(t))
	if code != 0 || stderr != "" {
		t.Fatalf("JSON code=%d, stderr=%q, stdout=%q", code, stderr, stdout)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 4 {
		t.Fatalf("unexpected JSON shape: %+v", fields)
	}
	for _, field := range []string{"schemaVersion", "run", "inventory", "checks"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("missing JSON field %q", field)
		}
	}
	var result report
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatal(err)
	}
	if result.SchemaVersion != 1 || result.Run.Status != status || len(result.Checks) != 1 ||
		result.Checks[0].Name != name || result.Checks[0].Status != "available" {
		t.Errorf("unexpected JSON values: %+v", result)
	}
}

func TestMarkdownOperationalErrorHasNoReport(t *testing.T) {
	code, stdout, stderr := runCLI([]string{"--fixture", t.TempDir(), "--expect", "site", "--format=markdown"}, noGitHub(t))
	if code != 2 || stdout != "" || !strings.Contains(stderr, "read run fixture") {
		t.Fatalf("code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
	}
}
