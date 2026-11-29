package doctor

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const baselineURL = "https://github.com/owner/repository/actions/runs/41"

func comparisonGH(t *testing.T) GHRunner {
	t.Helper()
	return func(_ context.Context, args ...string) ([]byte, error) {
		switch args[len(args)-1] {
		case "repos/Owner/repository/actions/runs/42":
			return []byte(activeRun), nil
		case "repos/Owner/repository/actions/runs/42/artifacts?per_page=100":
			return []byte(`[{"total_count":3,"artifacts":[
				{"id":100,"name":"stable","expired":false},
				{"id":101,"name":"site-1","expired":false},
				{"id":102,"name":"site-2","expired":true}
			]}]`), nil
		case "repos/owner/repository/actions/runs/41":
			return []byte(`{"id":41,"status":"queued","conclusion":null,"run_attempt":2,"repository":{"full_name":"owner/repository"}}`), nil
		case "repos/owner/repository/actions/runs/41/artifacts?per_page=100":
			return []byte(`[{"total_count":2,"artifacts":[
				{"id":51,"name":"stable","expired":false},
				{"id":52,"name":"site-2","expired":false}
			]}]`), nil
		default:
			t.Fatalf("unexpected request: %v", args)
			return nil, nil
		}
	}
}

func TestBaselineJSONAndCandidateExit(t *testing.T) {
	args := []string{"--baseline-run=" + baselineURL, "--expect=stable", runURL, "--format=json", "--shards=site:2"}
	code, stdout, stderr := runCLI(args, comparisonGH(t))
	if code != 1 || stderr != "" {
		t.Fatalf("code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	var got comparisonReport
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != 1 || got.Baseline.SchemaVersion != 1 ||
		got.Run.ID != 42 || got.Baseline.Run.ID != 41 || got.Run.Final || got.Baseline.Run.Final ||
		got.Inventory.TotalArtifacts != 3 || got.Baseline.Inventory.TotalArtifacts != 2 ||
		len(got.Checks) != 3 || len(got.Baseline.Checks) != 3 {
		t.Fatalf("unexpected comparison: %+v", got)
	}

	want := []struct {
		name, baseline, candidate string
		baselineID, candidateID   int64
	}{
		{"stable", "available", "available", 51, 100},
		{"site-1", "missing", "available", 0, 101},
		{"site-2", "available", "expired", 52, 102},
	}
	for i, transition := range want {
		baseline, candidate := got.Baseline.Checks[i], got.Checks[i]
		if baseline.Name != transition.name || candidate.Name != transition.name ||
			baseline.Status != transition.baseline || candidate.Status != transition.candidate {
			t.Errorf("transition %d: baseline=%+v, candidate=%+v", i, baseline, candidate)
		}
		if transition.baselineID == 0 {
			if len(baseline.Artifacts) != 0 {
				t.Errorf("unexpected baseline evidence: %+v", baseline)
			}
		} else if len(baseline.Artifacts) != 1 || baseline.Artifacts[0].ID != transition.baselineID {
			t.Errorf("incorrect baseline evidence: %+v", baseline)
		}
		if len(candidate.Artifacts) != 1 || candidate.Artifacts[0].ID != transition.candidateID {
			t.Errorf("incorrect candidate evidence: %+v", candidate)
		}
	}

	code, stdout, stderr = runCLI(append(args[:4], "--shards=site:1"), comparisonGH(t))
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"status": "missing"`) {
		t.Fatalf("candidate recovered: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}

	code, stdout, stderr = runCLI([]string{runURL, "--expect=stable", "--format=json"}, comparisonGH(t))
	if code != 0 || stderr != "" || strings.Contains(stdout, `"baseline"`) {
		t.Fatalf("single-run result: code=%d stderr=%q stdout=%q", code, stderr, stdout)
	}
	var legacy map[string]json.RawMessage
	if err := json.Unmarshal([]byte(stdout), &legacy); err != nil || len(legacy) != 4 {
		t.Fatalf("unexpected single-run schema: %v, %v", legacy, err)
	}
}

func TestBaselineTextAndMarkdown(t *testing.T) {
	const hostile = "name | `code`\n<b>"
	args := []string{runURL, "--baseline-run", baselineURL + "?ignored=1#old", "--shards=site:2", "--expect", hostile}
	for _, format := range []string{"text", "markdown"} {
		t.Run(format, func(t *testing.T) {
			code, stdout, stderr := runCLI(append(args, "--format", format), comparisonGH(t))
			if code != 1 || stderr != "" || strings.Count(stdout, "Findings are provisional until this run completes.") != 2 {
				t.Fatalf("code=%d stderr=%q stdout=%q", code, stderr, stdout)
			}
			want := []string{
				`"site-1": missing → available`,
				`"site-2": available → expired`,
				"Baseline: 1 active, 0 expired · Evidence IDs: 52",
				"Candidate: 0 active, 1 expired · Evidence IDs: 102",
			}
			if format == "markdown" {
				want = []string{
					"**Baseline** · [owner/repository · run 41](" + baselineURL + ")",
					"**Candidate** · [owner/repository · run 42](https://github.com/owner/repository/actions/runs/42)",
					"| site-1 | missing | available | 0 / 0 | 1 / 0 | — | 101 |",
					"| site-2 | available | expired | 1 / 0 | 0 / 1 | 52 | 102 |",
					"| name &#124; &#96;code&#96;&#92;u000a&#60;b&#62; | missing | missing | 0 / 0 | 0 / 0 | — | — |",
				}
				if strings.Contains(stdout, "ignored") || strings.Contains(stdout, "<b>") {
					t.Errorf("unsafe link or markup entered report:\n%s", stdout)
				}
			}
			for _, line := range want {
				if !strings.Contains(stdout, line) {
					t.Errorf("output missing %q:\n%s", line, stdout)
				}
			}
		})
	}
}

func TestBaselineRejectsInvalidInputsBeforeNetwork(t *testing.T) {
	tests := []struct {
		args      []string
		errorPart string
	}{
		{[]string{runURL, "--baseline-run", "https://evil.invalid/owner/repository/actions/runs/41", "--expect=site"}, "baseline run URL"},
		{[]string{"http://github.com/owner/repository/actions/runs/42", "--baseline-run", baselineURL, "--expect=site"}, "candidate run URL"},
		{[]string{runURL, "--baseline-run", baselineURL + "/attempts/2", "--expect=site"}, "baseline run URL"},
		{[]string{runURL, "--baseline-run", "https://GITHUB.com/owner/Repository/actions/runs/042/?query=abc#here", "--expect=site"}, "distinct runs"},
		{[]string{"--fixture=.", "--baseline-run", baselineURL, "--expect=site"}, "--fixture"},
		{[]string{runURL, "--baseline-run", baselineURL, "--baseline-run", baselineURL, "--expect=site"}, "once"},
		{[]string{runURL, "--baseline-run", baselineURL}, "at least one --expect or --shards"},
		{[]string{"--baseline-run", baselineURL, "--expect=site"}, "specify either one Actions run URL"},
	}
	for _, tc := range tests {
		t.Run(tc.errorPart+"/"+tc.args[0], func(t *testing.T) {
			code, stdout, stderr := runCLI(tc.args, noGitHub(t))
			if code != 2 || stdout != "" || !strings.Contains(stderr, tc.errorPart) {
				t.Errorf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
			}
		})
	}
}

func TestBaselineOperationalErrorHasNoReport(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
		err  error
	}{
		{"network", nil, errors.New("API unavailable")},
		{"incomplete inventory", []byte(`[{"total_count":5,"artifacts":[]}]`), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			responder := comparisonGH(t)
			gh := func(ctx context.Context, args ...string) ([]byte, error) {
				if args[len(args)-1] == "repos/owner/repository/actions/runs/41/artifacts?per_page=100" {
					return tc.data, tc.err
				}
				return responder(ctx, args...)
			}
			code, stdout, stderr := runCLI([]string{runURL, "--baseline-run", baselineURL, "--expect=stable", "--format=json"}, gh)
			if code != 2 || stdout != "" || !strings.Contains(stderr, "inspect baseline run") {
				t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
			}
		})
	}
}
