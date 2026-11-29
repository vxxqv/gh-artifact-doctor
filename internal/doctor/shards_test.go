package doctor

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestShardsFindsMissingMiddleArtifact(t *testing.T) {
	calls := 0
	gh := func(_ context.Context, args ...string) ([]byte, error) {
		calls++
		switch calls {
		case 1:
			return []byte(completeRun), nil
		case 2:
			return []byte(`[{"total_count":4,"artifacts":[
				{"id":4,"name":"blob-report-4","expired":false},
				{"id":1,"name":"blob-report-1","expired":false},
				{"id":5,"name":"Blob-report-2","expired":false},
				{"id":3,"name":"blob-report-3","expired":false}
			]}]`), nil
		default:
			t.Fatalf("unexpected gh call: %v", args)
			return nil, nil
		}
	}

	code, stdout, stderr := runCLI([]string{runURL, "--shards", "blob-report:4", "--format=json"}, gh)
	if code != 1 || stderr != "" || calls != 2 {
		t.Fatalf("code=%d, stdout=%q, stderr=%q, calls=%d", code, stdout, stderr, calls)
	}
	var result report
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatal(err)
	}
	statuses := []string{"available", "missing", "available", "available"}
	if result.SchemaVersion != 1 || len(result.Checks) != len(statuses) {
		t.Fatalf("unexpected report: %+v", result)
	}
	for i, want := range statuses {
		got := result.Checks[i]
		if got.Name != "blob-report-"+strconv.Itoa(i+1) || got.Status != want {
			t.Errorf("check %d: %+v, want %s", i+1, got, want)
		}
	}
}

func TestShardsAreExpandedInNumericOrder(t *testing.T) {
	input, err := parseArgs([]string{"--shards", "blob-report:100", runURL})
	if err != nil {
		t.Fatal(err)
	}
	if len(input.names) != 100 {
		t.Fatalf("expanded %d names, want 100", len(input.names))
	}
	for i, name := range input.names {
		if want := "blob-report-" + strconv.Itoa(i+1); name != want {
			t.Errorf("name %d = %q, want %q", i+1, name, want)
		}
	}
}

func TestShardGroupsAndExplicitNamesKeepFirstOccurrence(t *testing.T) {
	input, err := parseArgs([]string{
		"--expect=summary",
		"--expect", "blob-report-2",
		"--shards=blob-report:3",
		runURL,
		"--expect=blob-report-1",
		"--shards", "html-report:2",
		"--shards", "blob-report:4",
		"--expect", "coverage",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"summary", "blob-report-2", "blob-report-1", "blob-report-3",
		"html-report-1", "html-report-2", "blob-report-4", "coverage",
	}
	if !slices.Equal(input.names, want) {
		t.Errorf("names = %v, want %v", input.names, want)
	}

	_, err = parseArgs([]string{
		runURL, "--shards=blob-report:3", "--expect=blob-report-2", "--expect", "blob-report-2",
	})
	if err == nil || !strings.Contains(err.Error(), "was repeated") {
		t.Fatalf("expected duplicate --expect error, got %v", err)
	}
}

func TestInvalidShardSpecsAreUsageErrors(t *testing.T) {
	for _, spec := range []string{
		"", "blob-report", ":3", " :3", "blob-report:", "blob-report:0",
		"blob-report:101", "blob-report:999999999999999999999999999999",
		"blob-report:-2", "blob-report:+2", "blob-report:1.5", "blob-report: 2",
		"blob-report:2 ", "blob-report:２", "blob-report:2:3",
	} {
		t.Run(spec, func(t *testing.T) {
			code, stdout, stderr := runCLI([]string{runURL, "--shards=" + spec}, noGitHub(t))
			if code != 2 || stdout != "" || !strings.Contains(stderr, "--shards") {
				t.Fatalf("code=%d, stdout=%q, stderr=%q", code, stdout, stderr)
			}
		})
	}
}
